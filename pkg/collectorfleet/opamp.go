package collectorfleet

import (
	"cmp"
	"context"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"slices"
	"strings"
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

const maxDetailLength = 256

const opampProtobufContentType = "application/x-protobuf"

type opampSession struct {
	cluster   *collectorfleettypes.CollectorCluster
	tokenHash string
	isHTTP    bool
	address   string

	mu sync.Mutex
	// knownHash is the config last sent to or reported by the collector on this connection.
	// Collectors leave unchanged fields out, so most messages do not repeat it.
	knownHash string
	// offeredHash is the version last sent on this connection, whatever the collector reports later.
	offeredHash string
	// variant is the role that the collector told, which it does only once.
	variant             string
	componentsChecked   bool
	componentsRequested bool
	componentsHash      string
}

func (s *opampSession) takeComponentsRequested() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	was := s.componentsRequested
	s.componentsRequested = false
	return was
}

func (s *opampSession) markComponentsRequested() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.componentsRequested = true
}

func (s *opampSession) hasCheckedComponents() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.componentsChecked
}

func (s *opampSession) knownComponentsHash() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.componentsHash
}

func (s *opampSession) markComponentsChecked(hash string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.componentsChecked = true
	s.componentsHash = hash
}

func (s *opampSession) role() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.variant
}

func (s *opampSession) setRole(variant string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.variant = variant
}

func (s *opampSession) setKnownHash(hash string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.knownHash = hash
}

func (s *opampSession) markOffered(hash string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.knownHash, s.offeredHash = hash, hash
}

func (s *opampSession) hasConfig(hash string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.knownHash == hash || s.offeredHash == hash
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
	authHeader := req.Header.Get("Authorization")
	cluster, err := s.AuthenticateBearerToken(req.Context(), authHeader)
	if err != nil {
		s.emitOpAMPAuthFailure(req.Context(), req, "/api/v1/collectors/opamp")
		return opampTypes.ConnectionResponse{
			Accept:         false,
			HTTPStatusCode: http.StatusUnauthorized,
		}
	}
	rawToken, _ := collectorfleettypes.ParseBearerToken(authHeader)
	session := &opampSession{
		cluster:   cluster,
		tokenHash: collectorfleettypes.HashClusterToken(rawToken),
		address:   clientAddress(req),
		isHTTP:    req.Header.Get("Content-Type") == opampProtobufContentType,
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
		if session.tokenHash != "" {
			// Revalidate session token on every WebSocket message and fail closed on lookup error.
			current, err := s.store.GetClusterByID(ctx, session.cluster.ID)
			now := s.now()
			valid := err == nil && (session.tokenHash == current.TokenHash ||
				(current.PrevTokenHash != "" && current.PrevTokenExpiresAt != nil && now.Before(*current.PrevTokenExpiresAt) && session.tokenHash == current.PrevTokenHash))
			if !valid {
				_ = conn.Disconnect()
				msgText := "cluster token expired"
				if err != nil {
					msgText = "unable to validate cluster token"
				}
				return &protobufs.ServerToAgent{
					ErrorResponse: &protobufs.ServerErrorResponse{
						Type:         protobufs.ServerErrorResponseType_ServerErrorResponseType_BadRequest,
						ErrorMessage: msgText,
					},
				}
			}
		}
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

	details := collectorDetails(msg, session.address)
	labels := collectorLabels(msg)
	ac := msg.GetAvailableComponents()
	available := extractAvailableComponents(ac)
	// Always consume the pending-request marker when an AvailableComponents message arrives
	// so a later hash-only heartbeat cannot erase stored components.
	wasRequested := ac != nil && session.takeComponentsRequested()
	hasAvailableComponents := len(available) > 0 || wasRequested
	reportedComponentsHash := ""
	if ac != nil && len(ac.GetHash()) > 0 {
		reportedComponentsHash = hex.EncodeToString(ac.GetHash())
	}
	if details != nil {
		session.setRole(collectorfleettypes.RoleVariantForDetails(details))
	}
	heartbeat := InstanceHeartbeat{
		ClusterID:               session.cluster.ID,
		InstanceUID:             uid,
		Version:                 version,
		HasVersion:              hasVersion,
		State:                   state,
		LastError:               lastError,
		HasHealth:               hasHealth,
		Details:                 details,
		Labels:                  labels,
		AvailableComponents:     available,
		HasAvailableComponents:  hasAvailableComponents,
		AvailableComponentsHash: reportedComponentsHash,
		WSConnected:             !session.isHTTP,
		SeenAt:                  s.now(),
	}
	if rcStatus := msg.GetRemoteConfigStatus(); rcStatus != nil && len(rcStatus.GetLastRemoteConfigHash()) > 0 {
		if configState, ok := mapRemoteConfigStatus(rcStatus.GetStatus()); ok {
			heartbeat.ConfigHash = hex.EncodeToString(rcStatus.GetLastRemoteConfigHash())
			heartbeat.ConfigState = configState
			heartbeat.ConfigError = rcStatus.GetErrorMessage()
		}
	}
	latest, err := s.store.GetLatestConfigVersion(ctx, session.cluster.ID)
	if err != nil && !errors.Ast(err, errors.TypeNotFound) {
		return s.skipReport(ctx, session, msg, err)
	}
	rejected := ""
	var stored collectorfleettypes.CollectorInstance
	storedLoaded := false
	loadStored := func() error {
		if storedLoaded {
			return nil
		}
		var loadErr error
		stored, loadErr = s.storedInstance(ctx, session.cluster.ID, uid)
		if loadErr != nil {
			return loadErr
		}
		storedLoaded = true
		return nil
	}
	if latest != nil && (heartbeat.ConfigHash != "" || !session.hasConfig(latest.DeliveryHash(session.role()))) {
		if err = loadStored(); err != nil {
			return s.skipReport(ctx, session, msg, err)
		}
		if session.role() == "" {
			session.setRole(stored.RoleVariant())
		}
		// Only a newer version, such as the one of a retry, is worth sending to a collector
		// that failed to run the newest one.
		hash := latest.DeliveryHash(session.role())
		if hash != heartbeat.ConfigHash && hash == stored.ConfigHash && stored.RejectedConfig() {
			rejected = hash
		}
	}
	if rejected != "" {
		// The collector went back to an earlier version. Storing that, or sending the
		// rejected version again, would hide the failure and make the collector crash in a loop.
		wentBack := heartbeat.ConfigHash != ""
		heartbeat.ConfigHash, heartbeat.ConfigState, heartbeat.ConfigError = "", "", ""
		if wentBack {
			// The next health report is about the earlier version, and would hide a crash.
			heartbeat.ConfigHash = rejected
			heartbeat.ConfigState = collectorfleettypes.VersionStateFailed
			heartbeat.ConfigError = cmp.Or(stored.ConfigError, stored.LastError)
		}
	}
	if err := s.store.UpsertInstance(ctx, heartbeat); err != nil {
		s.logger.Errorf(ctx, "failed to store the state of collector %s: %v", uid, err)
	}

	switch {
	case rejected != "":
		session.setKnownHash(rejected)
	case heartbeat.ConfigHash != "":
		session.setKnownHash(heartbeat.ConfigHash)
	case session.isHTTP && msg.GetAgentDescription() == nil:
		// Every poll is a new session. A message without a description leaves out what did not change.
		session.setKnownHash(stored.ConfigHash)
	}
	hasNews := heartbeat.ConfigHash != "" || hasHealth
	if hasNews {
		if err := s.refreshConfigVersionState(ctx, session.cluster.ID); err != nil {
			s.logger.Errorf(ctx, "failed to update the config state of cluster %s: %v", session.cluster.ID.StringValue(), err)
		}
	}

	resp := &protobufs.ServerToAgent{
		InstanceUid:  msg.GetInstanceUid(),
		Capabilities: uint64(opampCapabilities),
	}

	if _, lost := s.lostReports.LoadAndDelete(lostReportKey{session.cluster.ID, uid}); lost {
		resp.Flags = uint64(protobufs.ServerToAgentFlags_ServerToAgentFlags_ReportFullState)
		return resp
	}
	// Request AvailableComponents only when missing or when the collector's reported hash changed.
	if msg.GetCapabilities()&uint64(protobufs.AgentCapabilities_AgentCapabilities_ReportsAvailableComponents) != 0 {
		if hasAvailableComponents {
			session.markComponentsChecked(reportedComponentsHash)
		} else {
			needCheck := !session.hasCheckedComponents() ||
				(reportedComponentsHash != "" && reportedComponentsHash != session.knownComponentsHash())
			if needCheck {
				if err := loadStored(); err == nil {
					if len(stored.AvailableComponents) == 0 ||
						(reportedComponentsHash != "" && reportedComponentsHash != stored.AvailableComponentsHash) {
						session.markComponentsRequested()
						resp.Flags |= uint64(protobufs.ServerToAgentFlags_ServerToAgentFlags_ReportAvailableComponents)
					} else {
						session.markComponentsChecked(cmp.Or(reportedComponentsHash, stored.AvailableComponentsHash))
					}
				}
			}
		}
	}

	if !isReadOnly(msg) {
		if err := s.offerConfig(ctx, session, uid, resp); err != nil {
			s.logger.Errorf(ctx, "failed to choose the config of collector %s in cluster %s: %v", uid, session.cluster.ID.StringValue(), err)
		}
	}
	if hasNews {
		if _, err := s.continueRollout(ctx, session.cluster.ID); err != nil {
			s.logger.Errorf(ctx, "failed to continue the rollout of cluster %s: %v", session.cluster.ID.StringValue(), err)
		}
	}
	return resp
}

// lostReportKey has the cluster, because two clusters can have a collector with the same UID.
type lostReportKey struct {
	clusterID valuer.UUID
	uid       string
}

// skipReport sends no config, because without the database a rejected one cannot be told
// from a new one. It asks for the lost report with the next answer: a collector replies at
// once, so asking now would repeat for as long as the database is gone.
func (s *service) skipReport(ctx context.Context, session *opampSession, msg *protobufs.AgentToServer, err error) *protobufs.ServerToAgent {
	uid := formatInstanceUID(msg.GetInstanceUid())
	s.lostReports.Store(lostReportKey{session.cluster.ID, uid}, struct{}{})
	s.logger.Errorf(ctx, "failed to read the state of collector %s in cluster %s: %v", uid, session.cluster.ID.StringValue(), err)
	return &protobufs.ServerToAgent{InstanceUid: msg.GetInstanceUid(), Capabilities: uint64(opampCapabilities)}
}

// storedInstance is empty for a collector that was not seen before.
func (s *service) storedInstance(ctx context.Context, clusterID valuer.UUID, instanceUID string) (collectorfleettypes.CollectorInstance, error) {
	instances, err := s.store.ListInstancesByCluster(ctx, clusterID)
	if err != nil {
		return collectorfleettypes.CollectorInstance{}, err
	}
	for _, inst := range instances {
		if inst.InstanceUID == instanceUID {
			return inst, nil
		}
	}
	return collectorfleettypes.CollectorInstance{}, nil
}

// refreshConfigVersionState stores the state of the newest version, for the time when no
// collector is connected and for the history.
func (s *service) refreshConfigVersionState(ctx context.Context, clusterID valuer.UUID) error {
	// Answers that arrive together must not store an older view over a newer one.
	s.rolloutMu.Lock()
	defer s.rolloutMu.Unlock()
	latest, err := s.store.GetLatestConfigVersion(ctx, clusterID)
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
	var opts collectorfleettypes.RolloutOptions
	if cluster, cErr := s.store.GetClusterByID(ctx, clusterID); cErr == nil && cluster != nil && cluster.RolloutOptions != nil {
		opts = *cluster.RolloutOptions
	}
	state := latest.RolloutStateWithOptions(instances, now, s.staleAfter, opts)
	if state == latest.State {
		return nil
	}
	return s.store.UpdateConfigVersionStateByID(ctx, latest.ID, state, now)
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

func buildAgentRemoteConfig(ver *collectorfleettypes.CollectorConfigVersion, variant string) (*protobufs.AgentRemoteConfig, error) {
	hashBytes, err := hex.DecodeString(ver.DeliveryHash(variant))
	if err != nil {
		return nil, err
	}
	return &protobufs.AgentRemoteConfig{
		Config: &protobufs.AgentConfigMap{
			ConfigMap: map[string]*protobufs.AgentConfigFile{
				opampConfigFileName: {
					Body:        []byte(ver.Config(variant)),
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
	uid, closedAt, gone := s.untrackConnection(session.cluster.ID.StringValue(), conn)
	if !gone {
		return
	}
	ctx := context.Background()
	if err := s.store.MarkInstanceDisconnected(ctx, session.cluster.ID, uid, closedAt); err != nil {
		s.logger.Errorf(ctx, "failed to store the state of collector %s: %v", uid, err)
	}
	if err := s.refreshConfigVersionState(ctx, session.cluster.ID); err != nil {
		s.logger.Errorf(ctx, "failed to update the config state of cluster %s: %v", session.cluster.ID.StringValue(), err)
	}
	// The next round does not wait for a collector that is gone.
	if _, err := s.continueRollout(ctx, session.cluster.ID); err != nil {
		s.logger.Errorf(ctx, "failed to continue the rollout of cluster %s: %v", session.cluster.ID.StringValue(), err)
	}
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

func clientAddress(req *http.Request) string {
	if forwarded, _, _ := strings.Cut(req.Header.Get("X-Forwarded-For"), ","); strings.TrimSpace(forwarded) != "" {
		if address, err := netip.ParseAddr(strings.TrimSpace(forwarded)); err == nil {
			return address.String()
		}
	}
	address, err := netip.ParseAddrPort(req.RemoteAddr)
	if err != nil {
		return ""
	}
	return address.Addr().Unmap().String()
}

// isReadOnly is false for a collector that does not tell its capabilities.
func isReadOnly(msg *protobufs.AgentToServer) bool {
	return msg.GetCapabilities() != 0 && msg.GetCapabilities()&uint64(protobufs.AgentCapabilities_AgentCapabilities_AcceptsRemoteConfig) == 0
}

// collectorDetails is nil for a message without a description.
func collectorDetails(msg *protobufs.AgentToServer, address string) *collectorfleettypes.CollectorDetails {
	description := msg.GetAgentDescription()
	if description == nil {
		return nil
	}
	values := map[string]string{}
	for _, attribute := range slices.Concat(description.GetIdentifyingAttributes(), description.GetNonIdentifyingAttributes()) {
		text := attribute.GetValue().GetStringValue()
		values[attribute.GetKey()] = text[:min(len(text), maxDetailLength)]
	}
	return &collectorfleettypes.CollectorDetails{
		Role: values["signoz.collector.role"], Runtime: values["signoz.collector.runtime"], Host: values["host.name"], OS: values["os.type"], OSDetails: values["os.description"],
		Arch: values["host.arch"], Address: address, Distribution: values["service.name"], Node: values["k8s.node.name"], Pod: values["k8s.pod.name"],
		ReadOnly: isReadOnly(msg),
	}
}

const (
	maxCollectorLabels     = 64
	maxAvailableComponents = 500
)

func collectorLabels(msg *protobufs.AgentToServer) map[string]string {
	description := msg.GetAgentDescription()
	if description == nil {
		return nil
	}
	out := map[string]string{}
	for _, attribute := range slices.Concat(description.GetIdentifyingAttributes(), description.GetNonIdentifyingAttributes()) {
		if len(out) >= maxCollectorLabels {
			break
		}
		key := attribute.GetKey()
		if key == "" {
			continue
		}
		text := attribute.GetValue().GetStringValue()
		out[key] = text[:min(len(text), maxDetailLength)]
	}
	return out
}

func extractAvailableComponents(msg *protobufs.AvailableComponents) []string {
	if msg == nil || len(msg.GetComponents()) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var walk func(prefix string, m map[string]*protobufs.ComponentDetails)
	walk = func(prefix string, m map[string]*protobufs.ComponentDetails) {
		for k, details := range m {
			if len(seen) >= maxAvailableComponents {
				return
			}
			key := k
			if prefix != "" {
				key = prefix + ":" + k
			}
			seen[key] = true
			if details != nil && len(details.GetSubComponentMap()) > 0 {
				walk(key, details.GetSubComponentMap())
			}
		}
	}
	walk("", msg.GetComponents())
	out := make([]string, 0, len(seen))
	for item := range seen {
		out = append(out, item)
	}
	slices.Sort(out)
	return out
}
