package collectorfleet

import (
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/SigNoz/signoz/pkg/auditor"
	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/querier"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	opampCommon "github.com/open-telemetry/opamp-go/client/types"
	"github.com/open-telemetry/opamp-go/server"
	opampTypes "github.com/open-telemetry/opamp-go/server/types"
	"github.com/uptrace/bun"
	"golang.org/x/sync/singleflight"
)

type Service interface {
	factory.ServiceWithHealthy

	CreateCluster(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PostableCluster) (*collectorfleettypes.GettableClusterWithToken, error)
	ListClusters(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.GettableCluster, error)
	GetCluster(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.GettableCluster, error)
	GetClusterSupportBundle(ctx context.Context, orgID, clusterID valuer.UUID) (*collectorfleettypes.SupportBundle, error)
	SyncConnectedClustersOnce(ctx context.Context) error
	UpdateCluster(ctx context.Context, orgID, id valuer.UUID, req *collectorfleettypes.UpdatableCluster) (*collectorfleettypes.GettableCluster, error)
	UpdateClusterOptions(ctx context.Context, orgID, id valuer.UUID, req *collectorfleettypes.ClusterOptionsPayload) (*collectorfleettypes.GettableCluster, error)
	UpdateClusterDelivery(ctx context.Context, orgID, id valuer.UUID, req *collectorfleettypes.ClusterDeliveryPayload) (*collectorfleettypes.GettableCluster, error)
	DeleteCluster(ctx context.Context, orgID, id valuer.UUID) error
	DeleteCollectorInstance(ctx context.Context, orgID, clusterID valuer.UUID, instanceUID string) error
	RestartCollector(ctx context.Context, orgID, clusterID valuer.UUID, instanceUID string) error
	RotateClusterToken(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.GettableClusterWithToken, error)
	RotateClusterTokenWithGrace(ctx context.Context, orgID, id valuer.UUID, graceHours int) (*collectorfleettypes.GettableClusterWithToken, error)
	AuthenticateBearerToken(ctx context.Context, authHeader string) (*collectorfleettypes.CollectorCluster, error)
	OpAMPHandler() http.Handler
	OpAMPConnContext() server.ConnContext

	SetQuerier(q querier.Querier)
	SetSecretCipher(c *SecretCipher)
	SetAuditor(a auditor.Auditor)

	ListSources(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.GettableSource, error)
	GetSource(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.GettableSource, error)
	CreateSource(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PostableSource) (*collectorfleettypes.GettableSource, error)
	UpdateSource(ctx context.Context, orgID, id valuer.UUID, req *collectorfleettypes.UpdatableSource) (*collectorfleettypes.GettableSource, error)
	DeleteSource(ctx context.Context, orgID, id valuer.UUID) error
	PreviewSource(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PreviewSourceRequest) *collectorfleettypes.PreviewSourceResponse
	GetSourceStatus(ctx context.Context, orgID, id valuer.UUID, window, cluster string) (*collectorfleettypes.SourceStatusResponse, error)
	GetTelemetry(ctx context.Context, orgID valuer.UUID, params collectorfleettypes.TelemetryParams) (*collectorfleettypes.CollectorTelemetry, error)
	PreviewPipeline(ctx context.Context, orgID valuer.UUID, signal string, req *collectorfleettypes.PreviewRequest) (*collectorfleettypes.PreviewResponse, error)

	ApplyClusterConfig(ctx context.Context, orgID valuer.UUID, userID string, clusterID valuer.UUID) (*collectorfleettypes.GettableConfigVersion, error)
	ListClusterVersions(ctx context.Context, orgID, clusterID valuer.UUID) ([]collectorfleettypes.GettableConfigVersion, error)
	// ApplyReviewedConfig applies the saved settings only when they still are the reviewed ones.
	ApplyReviewedConfig(ctx context.Context, orgID valuer.UUID, userID string, clusterID valuer.UUID, revision string) (*collectorfleettypes.GettableConfigVersion, error)

	// GetClusterChanges compares the newest version with another one, or with what is saved.
	GetClusterChanges(ctx context.Context, orgID, clusterID valuer.UUID, version int) (*collectorfleettypes.ClusterChanges, error)
	CheckRestorePreflight(ctx context.Context, orgID, clusterID valuer.UUID, version int) (*collectorfleettypes.RestorePreflightResponse, error)
	RestoreClusterVersion(ctx context.Context, orgID valuer.UUID, userID string, clusterID valuer.UUID, version int) (*collectorfleettypes.GettableConfigVersion, error)
	PauseRollout(ctx context.Context, orgID, clusterID valuer.UUID) (*collectorfleettypes.GettableCluster, error)
	ResumeRollout(ctx context.Context, orgID, clusterID valuer.UUID) (*collectorfleettypes.GettableCluster, error)
	ContinueRolloutStage(ctx context.Context, orgID, clusterID valuer.UUID) (*collectorfleettypes.GettableCluster, error)
	AbortRollout(ctx context.Context, orgID, clusterID valuer.UUID) (*collectorfleettypes.GettableCluster, error)

	ListPipelines(ctx context.Context, orgID valuer.UUID, signal string) ([]collectorfleettypes.GettablePipeline, error)
	CreatePipeline(ctx context.Context, orgID valuer.UUID, user string, req *collectorfleettypes.PostablePipeline) (*collectorfleettypes.GettablePipeline, error)
	UpdatePipeline(ctx context.Context, orgID, id valuer.UUID, user string, req *collectorfleettypes.UpdatablePipeline) (*collectorfleettypes.GettablePipeline, error)
	SwitchPipeline(ctx context.Context, orgID, id valuer.UUID, user string, enabled bool) (*collectorfleettypes.GettablePipeline, error)
	DeletePipeline(ctx context.Context, orgID, id valuer.UUID) error
	ReorderPipelines(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PipelineOrder) error

	ExportSettings(ctx context.Context, orgID valuer.UUID, signal string) (*collectorfleettypes.SettingsExport, error)
	ImportSettings(ctx context.Context, orgID valuer.UUID, user string, req *collectorfleettypes.SettingsImportRequest) (*collectorfleettypes.SettingsImportResult, error)

	ListSecrets(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.GettableSecret, error)
	CreateSecret(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PostableSecret) (*collectorfleettypes.GettableSecret, error)
	ReplaceSecret(ctx context.Context, orgID, id valuer.UUID, req *collectorfleettypes.UpdatableSecret) (*collectorfleettypes.GettableSecret, error)
	DeleteSecret(ctx context.Context, orgID, id valuer.UUID) error
	FetchClusterSecrets(ctx context.Context, authHeader string) (*collectorfleettypes.ClusterSecretBundle, error)

	ListSnapshots(ctx context.Context, orgID valuer.UUID, signal string) ([]collectorfleettypes.GettableSnapshot, error)
	GetSnapshot(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.GettableSnapshotWithSamples, error)
	CreateSnapshot(ctx context.Context, orgID valuer.UUID, user string, req *collectorfleettypes.PostableSnapshot) (*collectorfleettypes.GettableSnapshot, error)
	DeleteSnapshot(ctx context.Context, orgID, id valuer.UUID) error

	ListBundles(ctx context.Context, orgID valuer.UUID, signal string) ([]collectorfleettypes.GettableBundle, error)
	CreateBundle(ctx context.Context, orgID valuer.UUID, user string, req *collectorfleettypes.PostableBundle) (*collectorfleettypes.GettableBundle, error)
	DeleteBundle(ctx context.Context, orgID, id valuer.UUID) error
}

// liveOpAMPConn is never changed: a collector that gets another UID gets a new entry.
type liveOpAMPConn struct {
	conn           opampTypes.Connection
	instanceUID    string
	rawInstanceUID []byte
	session        *opampSession
	sendMu         *sync.Mutex
}

type service struct {
	store      Store
	querier    querier.Querier
	cipher     *SecretCipher
	auditor    auditor.Auditor
	now        func() time.Time
	staleAfter time.Duration

	mu          sync.RWMutex
	connections map[string]map[opampTypes.Connection]*liveOpAMPConn // clusterID -> conn -> entry
	graceTimers map[string]*time.Timer                              // clusterID -> pending grace disconnect timer
	healthCache map[string]cachedHealthTelemetry
	healthGroup singleflight.Group

	rolloutMu sync.Mutex
	// lostReports holds the collectors whose last report could not be stored.
	lostReports sync.Map

	opampOnce      sync.Once
	opampHandler   http.Handler
	opampConnCtx   server.ConnContext
	opampServer    server.OpAMPServer
	opampErr       error
	logger         opampCommon.Logger
	haSyncInterval time.Duration
	started        atomic.Bool
	healthyOnce    sync.Once
	healthyC       chan struct{}
	stopOnce       sync.Once
	stopC          chan struct{}
	stoppedOnce    sync.Once
	stoppedC       chan struct{}
}

func sliceToExpr(values []string) any {
	return bun.In(values)
}

func NewService(store Store, logger opampCommon.Logger) Service {
	if logger == nil {
		logger = noopOpAMPLogger{}
	}
	cipher, err := NewSecretCipherFromEnv()
	if err != nil {
		logger.Errorf(context.Background(), "collector secrets are unavailable: %v", err)
	}
	return &service{
		store:          store,
		cipher:         cipher,
		now:            func() time.Time { return time.Now().UTC() },
		staleAfter:     collectorfleettypes.DefaultStaleAfter,
		connections:    make(map[string]map[opampTypes.Connection]*liveOpAMPConn),
		graceTimers:    make(map[string]*time.Timer),
		healthCache:    make(map[string]cachedHealthTelemetry),
		logger:         logger,
		haSyncInterval: defaultHASyncInterval,
		healthyC:       make(chan struct{}),
		stopC:          make(chan struct{}),
		stoppedC:       make(chan struct{}),
	}
}

func (s *service) SetQuerier(q querier.Querier) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.querier = q
}

func (s *service) SetSecretCipher(c *SecretCipher) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cipher = c
}

func (s *service) SetAuditor(a auditor.Auditor) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.auditor = a
}

func (s *service) CreateCluster(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PostableCluster) (*collectorfleettypes.GettableClusterWithToken, error) {
	name, endpoint, err := collectorfleettypes.ValidateClusterInput(req.Name, req.DataEndpoint)
	if err != nil {
		return nil, err
	}
	labels, err := collectorfleettypes.ValidateClusterLabels(req.Labels)
	if err != nil {
		return nil, err
	}
	token, err := collectorfleettypes.GenerateClusterToken()
	if err != nil {
		return nil, err
	}
	now := s.now()
	cluster := &collectorfleettypes.CollectorCluster{
		Identifiable:  types.Identifiable{ID: valuer.GenerateUUID()},
		TimeAuditable: types.TimeAuditable{CreatedAt: now, UpdatedAt: now},
		OrgID:         orgID,
		Name:          name,
		TokenHash:     collectorfleettypes.HashClusterToken(token),
		DataEndpoint:  endpoint,
		Labels:        labels,
	}
	if err := s.store.CreateCluster(ctx, cluster); err != nil {
		return nil, err
	}
	return &collectorfleettypes.GettableClusterWithToken{
		GettableCluster: s.buildClusterView(*cluster, nil, false),
		Token:           token,
	}, nil
}

func (s *service) ListClusters(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.GettableCluster, error) {
	clusters, err := s.store.ListClusters(ctx, orgID)
	if err != nil {
		return nil, err
	}
	if len(clusters) == 0 {
		return []collectorfleettypes.GettableCluster{}, nil
	}
	ids := make([]valuer.UUID, len(clusters))
	now := s.now()
	for i, c := range clusters {
		ids[i] = c.ID
		_ = s.store.DeleteExpiredEphemeralInstances(ctx, c.ID, now, s.staleAfter)
	}
	instances, err := s.store.ListInstancesByClusters(ctx, ids)
	if err != nil {
		return nil, err
	}
	healthTelemetry := s.cachedClusterHealthTelemetry(ctx, orgID, clusters, instances)
	byCluster := make(map[string][]collectorfleettypes.CollectorInstance, len(clusters))
	for _, inst := range instances {
		key := inst.ClusterID.StringValue()
		byCluster[key] = append(byCluster[key], inst)
	}
	out := make([]collectorfleettypes.GettableCluster, len(clusters))
	for i, c := range clusters {
		out[i] = s.buildClusterView(c, byCluster[c.ID.StringValue()], false)
		if err := s.addConfigStatusWithTelemetry(ctx, c, byCluster[c.ID.StringValue()], &out[i], healthTelemetry[c.ID.StringValue()]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *service) GetCluster(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.GettableCluster, error) {
	cluster, err := s.store.GetCluster(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	_ = s.store.DeleteExpiredEphemeralInstances(ctx, id, s.now(), s.staleAfter)
	instances, err := s.store.ListInstancesByCluster(ctx, id)
	if err != nil {
		return nil, err
	}
	healthTelemetry := s.cachedClusterHealthTelemetry(ctx, orgID, nil, nil)
	view := s.buildClusterView(*cluster, instances, true)
	if err := s.addConfigStatusWithTelemetry(ctx, *cluster, instances, &view, healthTelemetry[id.StringValue()]); err != nil {
		return nil, err
	}
	return &view, nil
}

func (s *service) UpdateCluster(ctx context.Context, orgID, id valuer.UUID, req *collectorfleettypes.UpdatableCluster) (*collectorfleettypes.GettableCluster, error) {
	name, endpoint, err := collectorfleettypes.ValidateClusterInput(req.Name, req.DataEndpoint)
	if err != nil {
		return nil, err
	}
	labels, err := collectorfleettypes.ValidateClusterLabels(req.Labels)
	if err != nil {
		return nil, err
	}
	cluster, err := s.store.GetCluster(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	cluster.Name = name
	cluster.DataEndpoint = endpoint
	cluster.Labels = labels
	cluster.UpdatedAt = s.now()
	if err := s.store.UpdateCluster(ctx, cluster); err != nil {
		return nil, err
	}
	instances, err := s.store.ListInstancesByCluster(ctx, id)
	if err != nil {
		return nil, err
	}
	view := s.buildClusterView(*cluster, instances, true)
	if err := s.addConfigStatus(ctx, *cluster, instances, &view); err != nil {
		return nil, err
	}
	return &view, nil
}

func (s *service) DeleteCluster(ctx context.Context, orgID, id valuer.UUID) error {
	if err := s.store.DeleteCluster(ctx, orgID, id); err != nil {
		return err
	}
	s.disconnectCluster(id, false)
	return nil
}

func (s *service) DeleteCollectorInstance(ctx context.Context, orgID, clusterID valuer.UUID, instanceUID string) error {
	if _, err := s.store.GetCluster(ctx, orgID, clusterID); err != nil {
		return err
	}
	instances, err := s.store.ListInstancesByCluster(ctx, clusterID)
	if err != nil {
		return err
	}
	now := s.now()
	for _, inst := range instances {
		if inst.InstanceUID != instanceUID {
			continue
		}
		if collectorfleettypes.EffectiveInstanceState(inst.State, inst.LastSeenAt, now, s.staleAfter) != collectorfleettypes.StateDisconnected {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "cannot remove a connected collector; stop it first")
		}
		return s.store.DeleteInstance(ctx, clusterID, instanceUID)
	}
	return errors.NewNotFoundf(errors.CodeNotFound, "collector %q not found", instanceUID)
}

func (s *service) RotateClusterToken(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.GettableClusterWithToken, error) {
	return s.RotateClusterTokenWithGrace(ctx, orgID, id, 0)
}

func (s *service) RotateClusterTokenWithGrace(ctx context.Context, orgID, id valuer.UUID, graceHours int) (*collectorfleettypes.GettableClusterWithToken, error) {
	grace, err := collectorfleettypes.ValidateTokenGraceHours(graceHours)
	if err != nil {
		return nil, err
	}
	cluster, err := s.store.GetCluster(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	token, err := collectorfleettypes.GenerateClusterToken()
	if err != nil {
		return nil, err
	}
	updatedAt := s.now()
	newTokenHash := collectorfleettypes.HashClusterToken(token)
	var prevHash string
	var prevExpiresAt *time.Time
	if grace > 0 {
		prevHash = cluster.TokenHash
		exp := updatedAt.Add(grace)
		prevExpiresAt = &exp
	}
	if err := s.store.UpdateClusterTokenHashWithGrace(ctx, orgID, id, newTokenHash, prevHash, prevExpiresAt, updatedAt); err != nil {
		return nil, err
	}
	cluster.UpdatedAt = updatedAt
	cluster.PrevTokenHash = prevHash
	cluster.PrevTokenExpiresAt = prevExpiresAt
	if grace == 0 {
		s.cancelGraceTimer(id)
		s.disconnectCluster(id, true)
	} else {
		// Immediately revoke any older-generation sessions that match neither the new nor permitted previous token.
		s.disconnectDisallowedSessions(id, newTokenHash, prevHash)
		s.scheduleGraceDisconnect(id, prevHash, grace)
	}
	instances, err := s.store.ListInstancesByCluster(ctx, id)
	if err != nil {
		return nil, err
	}
	view := s.buildClusterView(*cluster, instances, true)
	if err := s.addConfigStatus(ctx, *cluster, instances, &view); err != nil {
		return nil, err
	}
	return &collectorfleettypes.GettableClusterWithToken{
		GettableCluster: view,
		Token:           token,
	}, nil
}

func (s *service) UpdateClusterOptions(ctx context.Context, orgID, id valuer.UUID, req *collectorfleettypes.ClusterOptionsPayload) (*collectorfleettypes.GettableCluster, error) {
	healthOpts, err := collectorfleettypes.ValidateHealthOptions(req.HealthOptions)
	if err != nil {
		return nil, err
	}
	rolloutOpts, err := collectorfleettypes.ValidateRolloutOptions(req.RolloutOptions)
	if err != nil {
		return nil, err
	}
	cluster, err := s.store.GetCluster(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	now := s.now()
	if err := s.store.UpdateClusterOptions(ctx, orgID, id, &healthOpts, &rolloutOpts, now); err != nil {
		return nil, err
	}
	cluster.HealthOptions = &healthOpts
	cluster.RolloutOptions = &rolloutOpts
	cluster.UpdatedAt = now
	instances, err := s.store.ListInstancesByCluster(ctx, id)
	if err != nil {
		return nil, err
	}
	view := s.buildClusterView(*cluster, instances, true)
	if err := s.addConfigStatus(ctx, *cluster, instances, &view); err != nil {
		return nil, err
	}
	return &view, nil
}

func (s *service) UpdateClusterDelivery(ctx context.Context, orgID, id valuer.UUID, req *collectorfleettypes.ClusterDeliveryPayload) (*collectorfleettypes.GettableCluster, error) {
	clean, err := collectorfleettypes.ValidateClusterDeliveryPayload(*req)
	if err != nil {
		return nil, err
	}
	for _, secretName := range collectorfleettypes.DeliverySecretNames(&clean.DestinationConfig, clean.ExtraDestinations) {
		if _, err := s.store.GetSecretByName(ctx, orgID, secretName); err != nil {
			return nil, err
		}
	}
	cluster, err := s.store.GetCluster(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	now := s.now()
	if err := s.store.UpdateClusterDelivery(ctx, orgID, id, &clean.DestinationConfig, clean.ExtraDestinations, clean.RoutingRules, now); err != nil {
		return nil, err
	}
	cluster.DestinationConfig = &clean.DestinationConfig
	cluster.ExtraDestinations = clean.ExtraDestinations
	cluster.RoutingRules = clean.RoutingRules
	cluster.UpdatedAt = now
	instances, err := s.store.ListInstancesByCluster(ctx, id)
	if err != nil {
		return nil, err
	}
	view := s.buildClusterView(*cluster, instances, true)
	if err := s.addConfigStatus(ctx, *cluster, instances, &view); err != nil {
		return nil, err
	}
	return &view, nil
}

func (s *service) RestartCollector(ctx context.Context, orgID, clusterID valuer.UUID, instanceUID string) error {
	if _, err := s.store.GetCluster(ctx, orgID, clusterID); err != nil {
		return err
	}
	now := s.now()
	if target := s.localConnForInstance(clusterID, instanceUID); target != nil {
		if err := sendRestartCommand(ctx, target); err != nil {
			return err
		}
		_ = s.store.CompleteInstanceRestart(ctx, clusterID, instanceUID, now)
		return nil
	}
	// Multi-replica HA fallback: queue restart only when the collector has an active WebSocket on another replica.
	stored, err := s.storedInstance(ctx, clusterID, instanceUID)
	if err != nil {
		return err
	}
	if stored.InstanceUID == "" || !stored.WSConnected || collectorfleettypes.EffectiveInstanceState(stored.State, stored.LastSeenAt, now, s.staleAfter) == collectorfleettypes.StateDisconnected {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "collector %q is not connected over WebSocket and cannot be restarted remotely", instanceUID)
	}
	return s.store.RequestInstanceRestart(ctx, clusterID, instanceUID, now)
}

func (s *service) AuthenticateBearerToken(ctx context.Context, authHeader string) (*collectorfleettypes.CollectorCluster, error) {
	token, ok := collectorfleettypes.ParseBearerToken(authHeader)
	if !ok {
		return nil, errors.NewUnauthenticatedf(errors.CodeUnauthenticated, "missing or invalid bearer token")
	}
	hash := collectorfleettypes.HashClusterToken(token)
	cluster, err := s.store.GetClusterByTokenHash(ctx, hash)
	if err != nil {
		return nil, errors.NewUnauthenticatedf(errors.CodeUnauthenticated, "invalid cluster token")
	}
	if collectorfleettypes.VerifyClusterTokenHash(token, cluster.TokenHash) {
		return cluster, nil
	}
	if cluster.PrevTokenHash != "" && cluster.PrevTokenExpiresAt != nil && s.now().Before(*cluster.PrevTokenExpiresAt) &&
		collectorfleettypes.VerifyClusterTokenHash(token, cluster.PrevTokenHash) {
		return cluster, nil
	}
	return nil, errors.NewUnauthenticatedf(errors.CodeUnauthenticated, "invalid cluster token")
}

func (s *service) buildClusterView(cluster collectorfleettypes.CollectorCluster, instances []collectorfleettypes.CollectorInstance, includeCollectors bool) collectorfleettypes.GettableCluster {
	now := s.now()
	var healthOpts collectorfleettypes.HealthOptions
	if cluster.HealthOptions != nil {
		healthOpts = *cluster.HealthOptions
	}
	var rolloutOpts collectorfleettypes.RolloutOptions
	if cluster.RolloutOptions != nil {
		rolloutOpts = *cluster.RolloutOptions
	}
	var destCfg collectorfleettypes.DestinationConfig
	if cluster.DestinationConfig != nil {
		destCfg = *cluster.DestinationConfig
	}
	extras := cluster.ExtraDestinations
	if extras == nil {
		extras = []collectorfleettypes.ExtraDestination{}
	}
	rules := cluster.RoutingRules
	if rules == nil {
		rules = []collectorfleettypes.RoutingRule{}
	}
	view := collectorfleettypes.GettableCluster{
		ID:                 cluster.ID,
		OrgID:              cluster.OrgID,
		Name:               cluster.Name,
		DataEndpoint:       cluster.DataEndpoint,
		Labels:             cluster.Labels,
		CollectorCount:     len(instances),
		State:              collectorfleettypes.StateDisconnected,
		HealthOptions:      healthOpts,
		RolloutOptions:     rolloutOpts,
		DestinationConfig:  destCfg,
		ExtraDestinations:  extras,
		RoutingRules:       rules,
		PrevTokenExpiresAt: cluster.PrevTokenExpiresAt,
		CreatedAt:          cluster.CreatedAt,
		UpdatedAt:          cluster.UpdatedAt,
	}
	if includeCollectors {
		view.Collectors = make([]collectorfleettypes.GettableCollectorInstance, 0, len(instances))
	}
	hasError := false
	for _, inst := range instances {
		eff := collectorfleettypes.EffectiveInstanceState(inst.State, inst.LastSeenAt, now, s.staleAfter)
		if eff == collectorfleettypes.StateConnected {
			view.ConnectedCount++
		} else if eff == collectorfleettypes.StateError {
			hasError = true
		}
		if view.LastSeenAt == nil || inst.LastSeenAt.After(*view.LastSeenAt) {
			ts := inst.LastSeenAt
			view.LastSeenAt = &ts
		}
		if includeCollectors {
			view.Collectors = append(view.Collectors, collectorfleettypes.GettableCollectorInstance{
				ID:          inst.ID,
				ClusterID:   inst.ClusterID,
				InstanceUID: inst.InstanceUID,
				Version:     inst.Version,
				State:       eff,
				LastSeenAt:  inst.LastSeenAt,
				LastError:   inst.LastError,
				ConfigHash:  inst.ConfigHash,
				ConfigState: inst.SettingsState(),
				ConfigError: inst.ConfigError,
				Labels:      inst.Labels,
				Ephemeral:   inst.Ephemeral,
				FirstSeenAt: inst.CreatedAt,
			})
			if inst.Details != nil {
				view.Collectors[len(view.Collectors)-1].Details = *inst.Details
			}
		}
	}
	switch {
	case view.ConnectedCount > 0:
		view.State = collectorfleettypes.StateConnected
	case hasError:
		view.State = collectorfleettypes.StateError
	default:
		view.State = collectorfleettypes.StateDisconnected
	}
	return view
}

// addConfigStatus fills in what the collectors of a cluster were last told to run.
func (s *service) addConfigStatus(ctx context.Context, cluster collectorfleettypes.CollectorCluster, instances []collectorfleettypes.CollectorInstance, view *collectorfleettypes.GettableCluster) error {
	return s.addConfigStatusWithTelemetry(ctx, cluster, instances, view, nil)
}

func (s *service) addConfigStatusWithTelemetry(ctx context.Context, cluster collectorfleettypes.CollectorCluster, instances []collectorfleettypes.CollectorInstance, view *collectorfleettypes.GettableCluster, tel *collectorfleettypes.HealthTelemetryInput) error {
	sources, err := s.store.ListEnabledSourcesForCluster(ctx, cluster.ID)
	if err != nil {
		return err
	}
	now := s.now()
	latest, err := s.store.GetLatestConfigVersion(ctx, cluster.ID)
	if err != nil {
		if !errors.Ast(err, errors.TypeNotFound) {
			return err
		}
		view.UnappliedChanges = true
		health := collectorfleettypes.ComputeClusterHealth(
			view.CollectorCount, view.ConnectedCount, "", true, nil, 0, view.HealthOptions, tel,
		)
		view.Health = &health
		return nil
	}
	rolloutOpts := view.RolloutOptions
	view.ConfigVersion = latest.Version
	view.ConfigState = latest.RolloutStateWithOptions(instances, now, s.staleAfter, rolloutOpts)
	rollout := latest.RolloutWithOptions(instances, now, s.staleAfter, rolloutOpts)
	view.Rollout = &rollout
	wanted, err := s.renderClusterConfig(ctx, cluster, sources)
	// A config that cannot be built is reported by Apply, and must not hide the cluster.
	view.UnappliedChanges = err != nil || wanted.Hash != latest.Hash || !maps.Equal(wanted.Pipelines, latest.Pipelines)

	// Check component compatibility across all connected collectors even in ListClusters.
	incompatibleCount := 0
	reqCache := map[string][]string{}
	missingByUID := map[string][]string{}
	for _, inst := range instances {
		variant := inst.RoleVariant()
		req, ok := reqCache[variant]
		if !ok {
			req = collectorfleettypes.RequiredComponents(latest.Config(variant))
			reqCache[variant] = req
		}
		missing := collectorfleettypes.MissingComponents(req, inst.AvailableComponents)
		if len(missing) > 0 {
			missingByUID[inst.InstanceUID] = missing
			if collectorfleettypes.EffectiveInstanceState(inst.State, inst.LastSeenAt, now, s.staleAfter) != collectorfleettypes.StateDisconnected {
				incompatibleCount++
			}
		}
	}

	health := collectorfleettypes.ComputeClusterHealth(
		view.CollectorCount, view.ConnectedCount, view.ConfigState, view.UnappliedChanges, view.Rollout, incompatibleCount, view.HealthOptions, tel,
	)
	view.Health = &health

	if len(view.Collectors) == 0 {
		return nil
	}
	var latestApplied *collectorfleettypes.CollectorConfigVersion
	if rollout.Paused || rollout.Aborted {
		if ver, aErr := s.store.GetLatestAppliedConfigVersion(ctx, cluster.ID); aErr == nil {
			latestApplied = ver
		}
	}
	versions, err := s.store.ListConfigVersions(ctx, cluster.ID)
	if err != nil {
		return err
	}
	numbers := make(map[string]int, len(versions))
	for _, ver := range versions {
		for _, hash := range ver.DeliveryHashes() {
			numbers[hash] = ver.Version
		}
	}
	for i := range view.Collectors {
		col := &view.Collectors[i]
		if missing := missingByUID[col.InstanceUID]; len(missing) > 0 {
			col.Incompatible = true
			col.MissingComponents = missing
		}
		variant := collectorfleettypes.RoleVariant(col.Details.Role, col.Details.OS)
		if col.State != collectorfleettypes.StateDisconnected && !col.Details.ReadOnly && !col.Incompatible &&
			col.ConfigHash != "" && col.ConfigHash != latest.DeliveryHash(variant) {
			switch {
			case view.ConfigState == collectorfleettypes.VersionStateApplied:
				col.Drifted = true
			case (rollout.Paused || rollout.Aborted) && (latestApplied == nil || col.ConfigHash != latestApplied.DeliveryHash(variant)):
				col.Drifted = true
			}
		}
		verNum := numbers[col.ConfigHash]
		col.ConfigVersion = verNum
		if verNum == 0 {
			continue
		}
		if verNum == latest.Version {
			col.EffectiveYAML = latest.Config(variant)
			continue
		}
		if ver, verErr := s.store.GetConfigVersion(ctx, cluster.ID, verNum); verErr == nil && ver != nil {
			col.EffectiveYAML = ver.Config(variant)
		}
	}
	return nil
}

// renderClusterConfig returns the config that the saved settings stand for. It is not stored.
func (s *service) renderClusterConfig(ctx context.Context, cluster collectorfleettypes.CollectorCluster, sources []collectorfleettypes.CollectorSource) (*collectorfleettypes.CollectorConfigVersion, error) {
	secretFiles, err := s.secretFileMap(ctx, cluster.OrgID)
	if err != nil {
		return nil, err
	}
	configSources := make([]collectorfleettypes.ClusterConfigSource, 0, len(sources))
	clusterIDStr := cluster.ID.StringValue()
	for _, src := range sources {
		var spec collectorfleettypes.SourceSpec
		if err := json.Unmarshal([]byte(src.Spec), &spec); err != nil {
			return nil, errors.WrapInternalf(err, errors.CodeInternal, "failed to decode source spec for %q", src.Name)
		}
		if ov, ok := src.ClusterOverrides[clusterIDStr]; ok {
			if ov.Paused {
				continue
			}
			if !ov.IsEmpty() {
				merged := collectorfleettypes.ApplyClusterOverride(spec, ov)
				_, norm, err := collectorfleettypes.ValidateAndNormalizeSource(src.Kind, src.Name, merged)
				if err != nil {
					return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "source %q cluster override: %v", src.Name, err)
				}
				spec = norm
			}
		}
		configSources = append(configSources, collectorfleettypes.ClusterConfigSource{Kind: src.Kind, Name: src.Name, Spec: spec})
	}
	pipelines, err := s.store.ListPipelines(ctx, cluster.OrgID, "")
	if err != nil {
		return nil, err
	}
	steps, err := collectorfleettypes.ProcessorsForClusterTarget(pipelines, cluster)
	if err != nil {
		return nil, err
	}
	yamlStr, roleYAML, hash, err := collectorfleettypes.BuildClusterConfigs(cluster, configSources, steps, secretFiles)
	if err != nil {
		return nil, err
	}
	return &collectorfleettypes.CollectorConfigVersion{
		ClusterID: cluster.ID, YAML: yamlStr, RoleYAML: roleYAML, Hash: hash, Pipelines: collectorfleettypes.SnapshotPipelinesForCluster(pipelines, cluster),
		ClusterName: cluster.Name, ClusterLabels: cluster.Labels, PipelineRules: collectorfleettypes.NewVersionPipelinesForCluster(pipelines, cluster),
	}, nil
}

func (s *service) ApplyClusterConfig(ctx context.Context, orgID valuer.UUID, userID string, clusterID valuer.UUID) (*collectorfleettypes.GettableConfigVersion, error) {
	return s.ApplyReviewedConfig(ctx, orgID, userID, clusterID, "")
}

func (s *service) ApplyReviewedConfig(ctx context.Context, orgID valuer.UUID, userID string, clusterID valuer.UUID, revision string) (*collectorfleettypes.GettableConfigVersion, error) {
	cluster, err := s.store.GetCluster(ctx, orgID, clusterID)
	if err != nil {
		return nil, err
	}
	sources, err := s.store.ListEnabledSourcesForCluster(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	wanted, err := s.renderClusterConfig(ctx, *cluster, sources)
	if err != nil {
		return nil, err
	}
	if revision != "" && revision != wanted.Hash {
		return nil, errors.Newf(errors.TypeAlreadyExists, collectorfleettypes.ErrCodeSettingsChanged, "the saved settings changed after this review, so look at the changes again")
	}
	latest, err := s.store.GetLatestConfigVersion(ctx, clusterID)
	if err != nil && !errors.Ast(err, errors.TypeNotFound) {
		return nil, err
	}
	if err == nil && latest.Hash == wanted.Hash {
		instances, err := s.store.ListInstancesByCluster(ctx, clusterID)
		if err != nil {
			return nil, err
		}
		latest.State = latest.RolloutState(instances, s.now(), s.staleAfter)
		if latest.State != collectorfleettypes.VersionStateFailed {
			if !maps.Equal(latest.Pipelines, wanted.Pipelines) {
				latest.Pipelines = wanted.Pipelines
				if err := s.store.UpdateConfigVersionPipelines(ctx, latest); err != nil {
					return nil, err
				}
			}
			unchanged := toGettableConfigVersion(*latest)
			return &unchanged, nil
		}
	}
	return s.saveAndPushConfigVersion(ctx, wanted, userID)
}

func (s *service) ListClusterVersions(ctx context.Context, orgID, clusterID valuer.UUID) ([]collectorfleettypes.GettableConfigVersion, error) {
	if _, err := s.store.GetCluster(ctx, orgID, clusterID); err != nil {
		return nil, err
	}
	versions, err := s.store.ListConfigVersions(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	if len(versions) > 0 {
		instances, err := s.store.ListInstancesByCluster(ctx, clusterID)
		if err != nil {
			return nil, err
		}
		versions[0].State = versions[0].RolloutState(instances, s.now(), s.staleAfter)
	}
	out := make([]collectorfleettypes.GettableConfigVersion, len(versions))
	for i, v := range versions {
		out[i] = toGettableConfigVersion(v)
	}
	return out, nil
}

func (s *service) GetClusterChanges(ctx context.Context, orgID, clusterID valuer.UUID, version int) (*collectorfleettypes.ClusterChanges, error) {
	cluster, err := s.store.GetCluster(ctx, orgID, clusterID)
	if err != nil {
		return nil, err
	}
	from := &collectorfleettypes.CollectorConfigVersion{}
	if latest, err := s.store.GetLatestConfigVersion(ctx, clusterID); err == nil {
		from = latest
	} else if !errors.Ast(err, errors.TypeNotFound) {
		return nil, err
	}
	var to *collectorfleettypes.CollectorConfigVersion
	if version > 0 {
		to, err = s.store.GetConfigVersion(ctx, clusterID, version)
	} else {
		var sources []collectorfleettypes.CollectorSource
		if sources, err = s.store.ListEnabledSourcesForCluster(ctx, clusterID); err == nil {
			to, err = s.renderClusterConfig(ctx, *cluster, sources)
		}
	}
	if err != nil {
		return nil, err
	}
	changes, err := collectorfleettypes.CompareVersions(*from, *to)
	if err != nil {
		return nil, err
	}
	instances, err := s.store.ListInstancesByCluster(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	return &collectorfleettypes.ClusterChanges{
		FromVersion: from.Version, ToVersion: to.Version, Changes: changes, FromYAML: from.YAML, ToYAML: to.YAML, Revision: to.Hash,
		Rounds: collectorfleettypes.Rounds(to.Rollout(instances, s.now(), s.staleAfter).Total),
	}, nil
}

func (s *service) CheckRestorePreflight(ctx context.Context, orgID, clusterID valuer.UUID, version int) (*collectorfleettypes.RestorePreflightResponse, error) {
	if version <= 0 {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "version must be greater than 0")
	}
	if _, err := s.store.GetCluster(ctx, orgID, clusterID); err != nil {
		return nil, err
	}
	target, err := s.store.GetConfigVersion(ctx, clusterID, version)
	if err != nil {
		return nil, err
	}
	files, _, err := collectorfleettypes.ConfigSecretFiles(target.Configs()...)
	if err != nil {
		return nil, err
	}
	secrets, err := s.store.ListSecrets(ctx, orgID)
	if err != nil {
		return nil, err
	}
	have := make(map[string]bool, len(secrets))
	for _, sec := range secrets {
		have[sec.FileName] = true
	}
	missing := make([]string, 0)
	for _, f := range files {
		if !have[f] {
			missing = append(missing, f)
		}
	}
	return &collectorfleettypes.RestorePreflightResponse{
		OK:             len(missing) == 0,
		Version:        version,
		MissingSecrets: missing,
	}, nil
}

func (s *service) RestoreClusterVersion(ctx context.Context, orgID valuer.UUID, userID string, clusterID valuer.UUID, version int) (*collectorfleettypes.GettableConfigVersion, error) {
	if version <= 0 {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "version must be greater than 0")
	}
	if _, err := s.store.GetCluster(ctx, orgID, clusterID); err != nil {
		return nil, err
	}
	target, err := s.store.GetConfigVersion(ctx, clusterID, version)
	if err != nil {
		return nil, err
	}
	if err := s.checkCredentialsExist(ctx, orgID, target); err != nil {
		return nil, err
	}
	return s.saveAndPushConfigVersion(ctx, &collectorfleettypes.CollectorConfigVersion{
		ClusterID: clusterID, YAML: target.YAML, RoleYAML: target.RoleYAML, Hash: target.Hash, Pipelines: target.Pipelines,
		ClusterName: target.ClusterName, ClusterLabels: target.ClusterLabels, PipelineRules: target.PipelineRules,
	}, userID)
}

func (s *service) PauseRollout(ctx context.Context, orgID, clusterID valuer.UUID) (*collectorfleettypes.GettableCluster, error) {
	return s.updateRolloutState(ctx, orgID, clusterID, func(ver *collectorfleettypes.CollectorConfigVersion, _ collectorfleettypes.RolloutOptions) (bool, bool, int, bool, error) {
		if ver.RolloutAborted {
			return false, false, 0, false, errors.NewInvalidInputf(errors.CodeInvalidInput, "cannot pause an aborted rollout")
		}
		return true, false, ver.CurrentStage, false, nil
	})
}

func (s *service) ResumeRollout(ctx context.Context, orgID, clusterID valuer.UUID) (*collectorfleettypes.GettableCluster, error) {
	return s.updateRolloutState(ctx, orgID, clusterID, func(ver *collectorfleettypes.CollectorConfigVersion, _ collectorfleettypes.RolloutOptions) (bool, bool, int, bool, error) {
		if ver.RolloutAborted {
			return false, false, 0, false, errors.NewInvalidInputf(errors.CodeInvalidInput, "cannot resume an aborted rollout")
		}
		return false, false, ver.CurrentStage, true, nil
	})
}

func (s *service) ContinueRolloutStage(ctx context.Context, orgID, clusterID valuer.UUID) (*collectorfleettypes.GettableCluster, error) {
	return s.updateRolloutState(ctx, orgID, clusterID, func(ver *collectorfleettypes.CollectorConfigVersion, opts collectorfleettypes.RolloutOptions) (bool, bool, int, bool, error) {
		if ver.RolloutAborted {
			return false, false, 0, false, errors.NewInvalidInputf(errors.CodeInvalidInput, "cannot advance an aborted rollout")
		}
		if len(opts.Stages) == 0 {
			return false, false, 0, false, errors.NewInvalidInputf(errors.CodeInvalidInput, "cluster has no progressive rollout stages configured")
		}
		next := ver.CurrentStage + 1
		if next > len(opts.Stages) {
			return false, false, ver.CurrentStage, false, errors.NewInvalidInputf(errors.CodeInvalidInput, "rollout is already on its final stage")
		}
		return false, false, next, true, nil
	})
}

func (s *service) AbortRollout(ctx context.Context, orgID, clusterID valuer.UUID) (*collectorfleettypes.GettableCluster, error) {
	return s.updateRolloutState(ctx, orgID, clusterID, func(ver *collectorfleettypes.CollectorConfigVersion, _ collectorfleettypes.RolloutOptions) (bool, bool, int, bool, error) {
		return false, true, ver.CurrentStage, false, nil
	})
}

func (s *service) updateRolloutState(
	ctx context.Context,
	orgID, clusterID valuer.UUID,
	mutate func(ver *collectorfleettypes.CollectorConfigVersion, opts collectorfleettypes.RolloutOptions) (paused, aborted bool, stage int, push bool, err error),
) (*collectorfleettypes.GettableCluster, error) {
	cluster, err := s.store.GetCluster(ctx, orgID, clusterID)
	if err != nil {
		return nil, err
	}
	latest, err := s.store.GetLatestConfigVersion(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	var opts collectorfleettypes.RolloutOptions
	if cluster.RolloutOptions != nil {
		opts = *cluster.RolloutOptions
	}
	paused, aborted, stage, push, err := mutate(latest, opts)
	if err != nil {
		return nil, err
	}
	now := s.now()
	if err := s.store.UpdateConfigVersionRollout(ctx, latest.ID, paused, aborted, stage, now); err != nil {
		return nil, err
	}
	if push {
		if _, err := s.continueRollout(ctx, clusterID); err != nil {
			s.logger.Errorf(ctx, "failed to push rollout for cluster %s: %v", clusterID.StringValue(), err)
		}
	}
	instances, err := s.store.ListInstancesByCluster(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	view := s.buildClusterView(*cluster, instances, true)
	if err := s.addConfigStatus(ctx, *cluster, instances, &view); err != nil {
		return nil, err
	}
	return &view, nil
}

func (s *service) saveAndPushConfigVersion(ctx context.Context, ver *collectorfleettypes.CollectorConfigVersion, userID string) (*collectorfleettypes.GettableConfigVersion, error) {
	now := s.now()
	ver.TimeAuditable = types.TimeAuditable{CreatedAt: now, UpdatedAt: now}
	ver.State = collectorfleettypes.VersionStatePending
	ver.CreatedBy = userID
	if err := s.store.CreateNextConfigVersion(ctx, ver); err != nil {
		return nil, err
	}
	sent, err := s.continueRollout(ctx, ver.ClusterID)
	if err != nil {
		return nil, err
	}
	if sent {
		ver.State = collectorfleettypes.VersionStateSent
		ver.UpdatedAt = s.now()
	}
	out := toGettableConfigVersion(*ver)
	return &out, nil
}

func toGettableConfigVersion(v collectorfleettypes.CollectorConfigVersion) collectorfleettypes.GettableConfigVersion {
	return collectorfleettypes.GettableConfigVersion{
		ID:        v.ID,
		ClusterID: v.ClusterID,
		Version:   v.Version,
		YAML:      v.YAML,
		RoleYAML:  v.RoleYAML,
		Hash:      v.Hash,
		State:     v.State,
		CreatedBy: v.CreatedBy,
		CreatedAt: v.CreatedAt,
		UpdatedAt: v.UpdatedAt,
	}
}

func (s *service) trackConnection(session *opampSession, conn opampTypes.Connection, instanceUID string, rawInstanceUID []byte) {
	clusterID := session.cluster.ID.StringValue()
	rawCopy := make([]byte, len(rawInstanceUID))
	copy(rawCopy, rawInstanceUID)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.connections[clusterID] == nil {
		s.connections[clusterID] = make(map[opampTypes.Connection]*liveOpAMPConn)
	}
	sendMu := &sync.Mutex{}
	if existing, ok := s.connections[clusterID][conn]; ok {
		if existing.instanceUID == instanceUID {
			return
		}
		sendMu = existing.sendMu
	}
	s.connections[clusterID][conn] = &liveOpAMPConn{
		conn:           conn,
		instanceUID:    instanceUID,
		rawInstanceUID: rawCopy,
		session:        session,
		sendMu:         sendMu,
	}
}

// untrackConnection reports whether the collector is gone, and since when. It is not gone
// if it has already opened another connection.
func (s *service) untrackConnection(clusterID string, conn opampTypes.Connection) (string, time.Time, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	closedAt := s.now()
	bucket := s.connections[clusterID]
	entry, ok := bucket[conn]
	if !ok {
		return "", closedAt, false
	}
	delete(bucket, conn)
	if len(bucket) == 0 {
		delete(s.connections, clusterID)
	}
	for _, other := range bucket {
		if other.instanceUID == entry.instanceUID {
			return "", closedAt, false
		}
	}
	return entry.instanceUID, closedAt, entry.instanceUID != ""
}

func (s *service) cancelGraceTimer(clusterID valuer.UUID) {
	key := clusterID.StringValue()
	s.mu.Lock()
	defer s.mu.Unlock()
	if timer, ok := s.graceTimers[key]; ok {
		timer.Stop()
		delete(s.graceTimers, key)
	}
}

func (s *service) disconnectMatchingSessions(clusterID valuer.UUID, shouldClose func(*liveOpAMPConn) bool) {
	key := clusterID.StringValue()
	var toClose []*liveOpAMPConn
	var markGone []string
	s.mu.Lock()
	bucket := s.connections[key]
	for conn, entry := range bucket {
		if shouldClose(entry) {
			delete(bucket, conn)
			toClose = append(toClose, entry)
		}
	}
	if len(bucket) == 0 {
		delete(s.connections, key)
	}
	for _, entry := range toClose {
		if entry.instanceUID == "" {
			continue
		}
		stillConnected := false
		for _, other := range bucket {
			if other.instanceUID == entry.instanceUID {
				stillConnected = true
				break
			}
		}
		if !stillConnected {
			markGone = append(markGone, entry.instanceUID)
		}
	}
	s.mu.Unlock()

	now := s.now()
	for _, entry := range toClose {
		_ = entry.conn.Disconnect()
	}
	for _, uid := range markGone {
		_ = s.store.MarkInstanceDisconnected(context.Background(), clusterID, uid, now)
	}
}

func (s *service) disconnectDisallowedSessions(clusterID valuer.UUID, currentHash, prevHash string) {
	s.disconnectMatchingSessions(clusterID, func(entry *liveOpAMPConn) bool {
		if entry.session == nil {
			return true
		}
		return entry.session.tokenHash != currentHash && (prevHash == "" || entry.session.tokenHash != prevHash)
	})
}

func (s *service) scheduleGraceDisconnect(clusterID valuer.UUID, prevHash string, grace time.Duration) {
	key := clusterID.StringValue()
	s.mu.Lock()
	if timer, ok := s.graceTimers[key]; ok {
		timer.Stop()
	}
	s.graceTimers[key] = time.AfterFunc(grace, func() {
		s.mu.Lock()
		delete(s.graceTimers, key)
		s.mu.Unlock()
		s.disconnectMatchingSessions(clusterID, func(entry *liveOpAMPConn) bool {
			return entry.session != nil && entry.session.tokenHash == prevHash
		})
	})
	s.mu.Unlock()
}

func (s *service) disconnectCluster(clusterID valuer.UUID, markDisconnected bool) {
	key := clusterID.StringValue()
	s.mu.Lock()
	if timer, ok := s.graceTimers[key]; ok {
		timer.Stop()
		delete(s.graceTimers, key)
	}
	bucket := s.connections[key]
	delete(s.connections, key)
	s.mu.Unlock()
	now := s.now()
	for _, entry := range bucket {
		_ = entry.conn.Disconnect()
		if markDisconnected && entry.instanceUID != "" {
			_ = s.store.MarkInstanceDisconnected(context.Background(), clusterID, entry.instanceUID, now)
		}
	}
}
