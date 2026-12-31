package collectorfleet

import (
	"context"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"sync"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	opampCommon "github.com/open-telemetry/opamp-go/client/types"
	"github.com/open-telemetry/opamp-go/protobufs"
	"github.com/open-telemetry/opamp-go/server"
	opampTypes "github.com/open-telemetry/opamp-go/server/types"
)

const opampCapabilities = protobufs.ServerCapabilities_ServerCapabilities_AcceptsStatus |
	protobufs.ServerCapabilities_ServerCapabilities_AcceptsEffectiveConfig |
	protobufs.ServerCapabilities_ServerCapabilities_OffersRemoteConfig

const opampConfigFileName = "collector.yaml"

const opampProtobufContentType = "application/x-protobuf"

type opampSession struct {
	cluster *collectorfleettypes.CollectorCluster
	isHTTP  bool

	mu sync.Mutex
	// knownHash is the config last sent to or reported by the collector on this connection.
	// Collectors leave unchanged fields out, so most messages do not repeat it.
	knownHash string
}

func (s *opampSession) setKnownHash(hash string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.knownHash = hash
}

func (s *opampSession) getKnownHash() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.knownHash
}

type noopOpAMPLogger struct{}

func (noopOpAMPLogger) Debugf(context.Context, string, ...any) {}
func (noopOpAMPLogger) Errorf(context.Context, string, ...any) {}

type slogOpAMPLogger struct{ logger *slog.Logger }

func NewSlogLogger(logger *slog.Logger) opampCommon.Logger {
	if logger == nil {
		return noopOpAMPLogger{}
	}
	return slogOpAMPLogger{logger: logger.With(slog.String("pkg", "collectorfleet.opamp"))}
}

func (l slogOpAMPLogger) Debugf(ctx context.Context, format string, args ...any) {
	l.logger.DebugContext(ctx, fmt.Sprintf(format, args...))
}

func (l slogOpAMPLogger) Errorf(ctx context.Context, format string, args ...any) {
	l.logger.ErrorContext(ctx, fmt.Sprintf(format, args...))
}

func (s *service) OpAMPHandler() http.Handler {
	s.opampOnce.Do(func() {
		logger := s.logger
		if logger == nil {
			logger = noopOpAMPLogger{}
		}
		srv := server.New(logger)
		handler, connCtx, err := srv.Attach(server.Settings{
			Callbacks: opampTypes.Callbacks{
				OnConnecting: s.onConnecting,
			},
		})
		if err != nil {
			s.opampErr = err
			s.opampHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "opamp endpoint unavailable", http.StatusInternalServerError)
			})
			return
		}
		s.opampServer = srv
		s.opampConnCtx = connCtx
		s.opampHandler = http.HandlerFunc(handler)
	})
	return s.opampHandler
}

func (s *service) OpAMPConnContext() server.ConnContext {
	_ = s.OpAMPHandler()
	return s.opampConnCtx
}

func (s *service) onConnecting(req *http.Request) opampTypes.ConnectionResponse {
	cluster, err := s.AuthenticateBearerToken(req.Context(), req.Header.Get("Authorization"))
	if err != nil {
		return opampTypes.ConnectionResponse{
			Accept:         false,
			HTTPStatusCode: http.StatusUnauthorized,
		}
	}
	session := &opampSession{
		cluster: cluster,
		isHTTP:  req.Header.Get("Content-Type") == opampProtobufContentType,
	}
	return opampTypes.ConnectionResponse{
		Accept: true,
		ConnectionCallbacks: opampTypes.ConnectionCallbacks{
			OnMessage: func(ctx context.Context, conn opampTypes.Connection, msg *protobufs.AgentToServer) *protobufs.ServerToAgent {
				return s.onMessage(ctx, session, conn, msg)
			},
			OnConnectionClose: func(conn opampTypes.Connection) {
				s.onConnectionClose(session, conn)
			},
		},
	}
}

func (s *service) onMessage(ctx context.Context, session *opampSession, conn opampTypes.Connection, msg *protobufs.AgentToServer) *protobufs.ServerToAgent {
	uid := formatInstanceUID(msg.GetInstanceUid())
	if uid == "" {
		return &protobufs.ServerToAgent{
			ErrorResponse: &protobufs.ServerErrorResponse{
				Type:         protobufs.ServerErrorResponseType_ServerErrorResponseType_BadRequest,
				ErrorMessage: "instance_uid is required",
			},
		}
	}

	if !session.isHTTP {
		s.trackConnection(session, conn, uid, msg.GetInstanceUid())
	}

	version, hasVersion := extractAgentVersion(msg.GetAgentDescription())
	state := collectorfleettypes.StateConnected
	lastError := ""
	hasHealth := msg.GetHealth() != nil
	if hasHealth && !msg.GetHealth().GetHealthy() {
		state = collectorfleettypes.StateError
		lastError = msg.GetHealth().GetLastError()
	}

	heartbeat := InstanceHeartbeat{
		ClusterID:   session.cluster.ID,
		InstanceUID: uid,
		Version:     version,
		HasVersion:  hasVersion,
		State:       state,
		LastError:   lastError,
		HasHealth:   hasHealth,
		SeenAt:      s.now(),
	}
	if rcStatus := msg.GetRemoteConfigStatus(); rcStatus != nil && len(rcStatus.GetLastRemoteConfigHash()) > 0 {
		if configState, ok := mapRemoteConfigStatus(rcStatus.GetStatus()); ok {
			heartbeat.ConfigHash = hex.EncodeToString(rcStatus.GetLastRemoteConfigHash())
			heartbeat.ConfigState = configState
			heartbeat.ConfigError = rcStatus.GetErrorMessage()
		}
	}
	if err := s.store.UpsertInstance(ctx, heartbeat); err != nil {
		s.logger.Errorf(ctx, "failed to store the state of collector %s: %v", uid, err)
	}

	switch {
	case heartbeat.ConfigHash != "":
		session.setKnownHash(heartbeat.ConfigHash)
		if err := s.refreshConfigVersionState(ctx, session.cluster.ID, heartbeat.ConfigHash); err != nil {
			s.logger.Errorf(ctx, "failed to update the config state of cluster %s: %v", session.cluster.ID.StringValue(), err)
		}
	case session.isHTTP && msg.GetAgentDescription() == nil:
		// Every poll is a new session. A message without a description leaves out what did not change.
		session.setKnownHash(s.storedConfigHash(ctx, session.cluster.ID, uid))
	}

	resp := &protobufs.ServerToAgent{
		InstanceUid:  msg.GetInstanceUid(),
		Capabilities: uint64(opampCapabilities),
	}

	latest, err := s.store.GetLatestConfigVersion(ctx, session.cluster.ID)
	if err != nil {
		if !errors.Ast(err, errors.TypeNotFound) {
			s.logger.Errorf(ctx, "failed to read the config of cluster %s: %v", session.cluster.ID.StringValue(), err)
		}
		return resp
	}
	if latest.Hash == session.getKnownHash() {
		return resp
	}
	rc, err := buildAgentRemoteConfig(latest)
	if err != nil {
		s.logger.Errorf(ctx, "failed to build the config of cluster %s: %v", session.cluster.ID.StringValue(), err)
		return resp
	}
	resp.RemoteConfig = rc
	session.setKnownHash(latest.Hash)
	if latest.State == collectorfleettypes.VersionStatePending {
		if err := s.store.UpdateConfigVersionStateByID(ctx, latest.ID, collectorfleettypes.VersionStateSent, s.now()); err != nil {
			s.logger.Errorf(ctx, "failed to update the config state of cluster %s: %v", session.cluster.ID.StringValue(), err)
		}
	}
	return resp
}

func (s *service) storedConfigHash(ctx context.Context, clusterID valuer.UUID, instanceUID string) string {
	instances, err := s.store.ListInstancesByCluster(ctx, clusterID)
	if err != nil {
		return ""
	}
	for _, inst := range instances {
		if inst.InstanceUID == instanceUID {
			return inst.ConfigHash
		}
	}
	return ""
}

// refreshConfigVersionState derives the state of a version from its connected collectors:
// failed if one refused it, applied once all of them run it.
func (s *service) refreshConfigVersionState(ctx context.Context, clusterID valuer.UUID, hash string) error {
	ver, err := s.store.GetLatestConfigVersionByHash(ctx, clusterID, hash)
	if err != nil {
		if errors.Ast(err, errors.TypeNotFound) {
			return nil
		}
		return err
	}
	instances, err := s.store.ListInstancesByCluster(ctx, clusterID)
	if err != nil {
		return err
	}
	now := s.now()
	connected, applied, failed := 0, 0, 0
	for _, inst := range instances {
		if collectorfleettypes.EffectiveInstanceState(inst.State, inst.LastSeenAt, now, s.staleAfter) == collectorfleettypes.StateDisconnected {
			continue
		}
		connected++
		if inst.ConfigHash != hash {
			continue
		}
		switch inst.ConfigState {
		case collectorfleettypes.VersionStateApplied:
			applied++
		case collectorfleettypes.VersionStateFailed:
			failed++
		}
	}
	state := collectorfleettypes.VersionStateSent
	switch {
	case failed > 0:
		state = collectorfleettypes.VersionStateFailed
	case connected > 0 && applied == connected:
		state = collectorfleettypes.VersionStateApplied
	}
	if state == ver.State {
		return nil
	}
	return s.store.UpdateConfigVersionStateByID(ctx, ver.ID, state, now)
}

func mapRemoteConfigStatus(status protobufs.RemoteConfigStatuses) (string, bool) {
	switch status {
	case protobufs.RemoteConfigStatuses_RemoteConfigStatuses_APPLIED:
		return collectorfleettypes.VersionStateApplied, true
	case protobufs.RemoteConfigStatuses_RemoteConfigStatuses_FAILED:
		return collectorfleettypes.VersionStateFailed, true
	case protobufs.RemoteConfigStatuses_RemoteConfigStatuses_APPLYING:
		return collectorfleettypes.VersionStateSent, true
	default:
		return "", false
	}
}

func buildAgentRemoteConfig(ver *collectorfleettypes.CollectorConfigVersion) (*protobufs.AgentRemoteConfig, error) {
	hashBytes, err := hex.DecodeString(ver.Hash)
	if err != nil {
		return nil, err
	}
	return &protobufs.AgentRemoteConfig{
		Config: &protobufs.AgentConfigMap{
			ConfigMap: map[string]*protobufs.AgentConfigFile{
				opampConfigFileName: {
					Body:        []byte(ver.YAML),
					ContentType: "text/yaml",
				},
			},
		},
		ConfigHash: hashBytes,
	}, nil
}

func (s *service) onConnectionClose(session *opampSession, conn opampTypes.Connection) {
	if session.isHTTP {
		// Plain HTTP OpAMP polling closes the virtual connection after every poll.
		return
	}
	uid, ok := s.untrackConnection(session.cluster.ID.StringValue(), conn)
	if !ok || uid == "" {
		return
	}
	_ = s.store.MarkInstanceDisconnected(context.Background(), session.cluster.ID, uid, s.now())
}

func formatInstanceUID(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	if id, err := valuer.NewUUIDFromBytes(raw); err == nil {
		return id.StringValue()
	}
	return hex.EncodeToString(raw)
}

func extractAgentVersion(desc *protobufs.AgentDescription) (string, bool) {
	if desc == nil {
		return "", false
	}
	for _, kv := range desc.GetIdentifyingAttributes() {
		if kv.GetKey() == "service.version" {
			return kv.GetValue().GetStringValue(), true
		}
	}
	return "", false
}
