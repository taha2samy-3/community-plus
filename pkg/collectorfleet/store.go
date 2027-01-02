package collectorfleet

import (
	"context"
	"database/sql"
	"slices"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/uptrace/bun"
)

type Store interface {
	// RunInTx fails when a row that cb writes was changed after cb started.
	RunInTx(ctx context.Context, cb func(ctx context.Context) error) error

	CreateCluster(ctx context.Context, cluster *collectorfleettypes.CollectorCluster) error
	GetCluster(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorCluster, error)
	GetClusterByID(ctx context.Context, id valuer.UUID) (*collectorfleettypes.CollectorCluster, error)
	GetClusterByTokenHash(ctx context.Context, tokenHash string) (*collectorfleettypes.CollectorCluster, error)
	ListClusters(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.CollectorCluster, error)
	UpdateCluster(ctx context.Context, cluster *collectorfleettypes.CollectorCluster) error
	UpdateClusterTokenHash(ctx context.Context, orgID, id valuer.UUID, tokenHash string, updatedAt time.Time) error
	UpdateClusterTokenHashWithGrace(ctx context.Context, orgID, id valuer.UUID, tokenHash, prevTokenHash string, prevExpiresAt *time.Time, updatedAt time.Time) error
	UpdateClusterOptions(ctx context.Context, orgID, id valuer.UUID, healthOpts *collectorfleettypes.HealthOptions, rolloutOpts *collectorfleettypes.RolloutOptions, updatedAt time.Time) error
	UpdateClusterDelivery(ctx context.Context, orgID, id valuer.UUID, destCfg *collectorfleettypes.DestinationConfig, extras []collectorfleettypes.ExtraDestination, rules []collectorfleettypes.RoutingRule, updatedAt time.Time) error
	DeleteCluster(ctx context.Context, orgID, id valuer.UUID) error

	ListInstancesByCluster(ctx context.Context, clusterID valuer.UUID) ([]collectorfleettypes.CollectorInstance, error)
	ListInstancesByClusters(ctx context.Context, clusterIDs []valuer.UUID) ([]collectorfleettypes.CollectorInstance, error)
	UpsertInstance(ctx context.Context, update InstanceHeartbeat) error
	MarkInstanceDisconnected(ctx context.Context, clusterID valuer.UUID, instanceUID string, at time.Time) error
	DeleteExpiredEphemeralInstances(ctx context.Context, clusterID valuer.UUID, now time.Time, staleAfter time.Duration) error
	DeleteInstance(ctx context.Context, clusterID valuer.UUID, instanceUID string) error
	RequestInstanceRestart(ctx context.Context, clusterID valuer.UUID, instanceUID string, at time.Time) error
	ClaimInstanceRestart(ctx context.Context, clusterID valuer.UUID, instanceUID string, now time.Time, claimTTL time.Duration) (*time.Time, bool, error)
	CompleteInstanceRestart(ctx context.Context, clusterID valuer.UUID, instanceUID string, requestedAt time.Time) error
	ReleaseInstanceRestartClaim(ctx context.Context, clusterID valuer.UUID, instanceUID string, claimedAt time.Time) error
	ClaimRolloutOffers(ctx context.Context, clusterID valuer.UUID, candidateUIDs []string, now time.Time, staleAfter, offerTimeout time.Duration) ([]RolloutClaim, error)
	ReleaseInstanceOffer(ctx context.Context, clusterID valuer.UUID, instanceUID, configHash string) error

	CreateSource(ctx context.Context, source *collectorfleettypes.CollectorSource, clusterIDs []valuer.UUID) error
	GetSource(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorSource, []valuer.UUID, error)
	ListSources(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.CollectorSource, map[string][]string, error)
	UpdateSource(ctx context.Context, source *collectorfleettypes.CollectorSource, clusterIDs []valuer.UUID) error
	DeleteSource(ctx context.Context, orgID, id valuer.UUID) error
	ListEnabledSourcesForCluster(ctx context.Context, clusterID valuer.UUID) ([]collectorfleettypes.CollectorSource, error)

	CreatePipeline(ctx context.Context, pipeline *collectorfleettypes.CollectorPipeline) error
	GetPipeline(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorPipeline, error)
	// ListPipelines returns them in the order in which they run. An empty signal means all.
	ListPipelines(ctx context.Context, orgID valuer.UUID, signal string) ([]collectorfleettypes.CollectorPipeline, error)
	UpdatePipeline(ctx context.Context, pipeline *collectorfleettypes.CollectorPipeline) error
	// SwitchPipeline stores only whether the pipeline is on, and who changed it.
	SwitchPipeline(ctx context.Context, pipeline *collectorfleettypes.CollectorPipeline) error
	DeletePipeline(ctx context.Context, orgID, id valuer.UUID) error
	ReorderPipelines(ctx context.Context, orgID valuer.UUID, signal string, ids []valuer.UUID) error

	CreateSecret(ctx context.Context, secret *collectorfleettypes.CollectorSecret) error
	GetSecret(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorSecret, error)
	GetSecretByName(ctx context.Context, orgID valuer.UUID, name string) (*collectorfleettypes.CollectorSecret, error)
	ListSecrets(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.CollectorSecret, error)
	UpdateSecretCiphertext(ctx context.Context, orgID, id valuer.UUID, ciphertext string, updatedAt time.Time) error
	DeleteSecret(ctx context.Context, orgID, id valuer.UUID) error

	CreateSnapshot(ctx context.Context, snapshot *collectorfleettypes.CollectorSnapshot) error
	GetSnapshot(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorSnapshot, error)
	ListSnapshots(ctx context.Context, orgID valuer.UUID, signal string) ([]collectorfleettypes.CollectorSnapshot, error)
	CountSnapshots(ctx context.Context, orgID valuer.UUID, signal string) (int, error)
	DeleteSnapshot(ctx context.Context, orgID, id valuer.UUID) error

	CreateBundle(ctx context.Context, bundle *collectorfleettypes.CollectorBundle) error
	GetBundle(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorBundle, error)
	ListBundles(ctx context.Context, orgID valuer.UUID, signal string) ([]collectorfleettypes.CollectorBundle, error)
	CountBundles(ctx context.Context, orgID valuer.UUID, signal string) (int, error)
	DeleteBundle(ctx context.Context, orgID, id valuer.UUID) error

	// CreateNextConfigVersion gives the version its ID and number.
	CreateNextConfigVersion(ctx context.Context, ver *collectorfleettypes.CollectorConfigVersion) error
	GetLatestConfigVersion(ctx context.Context, clusterID valuer.UUID) (*collectorfleettypes.CollectorConfigVersion, error)
	GetConfigVersion(ctx context.Context, clusterID valuer.UUID, version int) (*collectorfleettypes.CollectorConfigVersion, error)
	// ListDeliveredClusters returns the clusters with each name and labels that were sent to
	// their collectors.
	ListDeliveredClusters(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.CollectorCluster, error)
	ListConfigVersions(ctx context.Context, clusterID valuer.UUID) ([]collectorfleettypes.CollectorConfigVersion, error)
	GetLatestAppliedConfigVersion(ctx context.Context, clusterID valuer.UUID) (*collectorfleettypes.CollectorConfigVersion, error)
	MarkConfigVersionSent(ctx context.Context, id valuer.UUID, updatedAt time.Time) error
	UpdateConfigVersionStateByID(ctx context.Context, id valuer.UUID, state string, updatedAt time.Time) error
	UpdateConfigVersionRollout(ctx context.Context, id valuer.UUID, paused, aborted bool, currentStage int, updatedAt time.Time) error
	UpdateConfigVersionPipelines(ctx context.Context, ver *collectorfleettypes.CollectorConfigVersion) error
}

type InstanceHeartbeat struct {
	ClusterID   valuer.UUID
	InstanceUID string
	Version     string
	HasVersion  bool
	State       string
	LastError   string
	HasHealth   bool
	// ConfigHash is empty when the collector did not report about its config.
	ConfigHash  string
	ConfigState string
	ConfigError string
	// Details is nil when the collector did not describe itself.
	Details                 *collectorfleettypes.CollectorDetails
	Labels                  map[string]string
	AvailableComponents     []string
	HasAvailableComponents  bool
	AvailableComponentsHash string
	WSConnected             bool
	SeenAt                  time.Time
}

type RolloutClaim struct {
	InstanceUID string
	Variant     string
	Version     *collectorfleettypes.CollectorConfigVersion
	IsLatest    bool
}

const (
	postgresSerializationFailure = "40001"
	postgresDeadlock             = "40P01"
)

type sqlStore struct {
	sqlstore sqlstore.SQLStore
}

func NewStore(store sqlstore.SQLStore) Store {
	return &sqlStore{sqlstore: store}
}

func (s *sqlStore) RunInTx(ctx context.Context, cb func(ctx context.Context) error) error {
	err := s.sqlstore.RunInTxCtx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable}, cb)
	var state interface{ SQLState() string }
	if errors.As(err, &state) && slices.Contains([]string{postgresSerializationFailure, postgresDeadlock}, state.SQLState()) {
		return errors.Wrapf(err, errors.TypeAlreadyExists, errors.CodeAlreadyExists, "the settings changed at the same time, so try again")
	}
	return err
}

func (s *sqlStore) CreateCluster(ctx context.Context, cluster *collectorfleettypes.CollectorCluster) error {
	_, err := s.sqlstore.BunDBCtx(ctx).NewInsert().Model(cluster).Exec(ctx)
	if err != nil {
		return s.sqlstore.WrapAlreadyExistsErrf(err, errors.CodeAlreadyExists, "collector cluster %q already exists", cluster.Name)
	}
	return nil
}

func (s *sqlStore) GetCluster(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorCluster, error) {
	cluster := new(collectorfleettypes.CollectorCluster)
	err := s.sqlstore.BunDBCtx(ctx).NewSelect().
		Model(cluster).
		Where("org_id = ?", orgID).
		Where("id = ?", id).
		Scan(ctx)
	if err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector cluster %q not found", id.StringValue())
	}
	return cluster, nil
}

func (s *sqlStore) GetClusterByID(ctx context.Context, id valuer.UUID) (*collectorfleettypes.CollectorCluster, error) {
	cluster := new(collectorfleettypes.CollectorCluster)
	err := s.sqlstore.BunDBCtx(ctx).NewSelect().
		Model(cluster).
		Where("id = ?", id).
		Scan(ctx)
	if err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector cluster %q not found", id.StringValue())
	}
	return cluster, nil
}

func (s *sqlStore) GetClusterByTokenHash(ctx context.Context, tokenHash string) (*collectorfleettypes.CollectorCluster, error) {
	cluster := new(collectorfleettypes.CollectorCluster)
	err := s.sqlstore.BunDBCtx(ctx).NewSelect().
		Model(cluster).
		Where("token_hash = ? OR prev_token_hash = ?", tokenHash, tokenHash).
		Scan(ctx)
	if err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector cluster not found")
	}
	return cluster, nil
}

func (s *sqlStore) ListClusters(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.CollectorCluster, error) {
	var clusters []collectorfleettypes.CollectorCluster
	err := s.sqlstore.BunDBCtx(ctx).NewSelect().
		Model(&clusters).
		Where("org_id = ?", orgID).
		OrderExpr("created_at ASC, name ASC").
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return clusters, nil
}

func (s *sqlStore) UpdateCluster(ctx context.Context, cluster *collectorfleettypes.CollectorCluster) error {
	res, err := s.sqlstore.BunDBCtx(ctx).NewUpdate().
		Model(cluster).
		Column("name", "data_endpoint", "labels", "updated_at").
		Where("org_id = ?", cluster.OrgID).
		Where("id = ?", cluster.ID).
		Exec(ctx)
	if err != nil {
		return s.sqlstore.WrapAlreadyExistsErrf(err, errors.CodeAlreadyExists, "collector cluster %q already exists", cluster.Name)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return errors.NewNotFoundf(errors.CodeNotFound, "collector cluster %q not found", cluster.ID.StringValue())
	}
	return nil
}

func (s *sqlStore) UpdateClusterTokenHash(ctx context.Context, orgID, id valuer.UUID, tokenHash string, updatedAt time.Time) error {
	return s.UpdateClusterTokenHashWithGrace(ctx, orgID, id, tokenHash, "", nil, updatedAt)
}

func (s *sqlStore) UpdateClusterTokenHashWithGrace(ctx context.Context, orgID, id valuer.UUID, tokenHash, prevTokenHash string, prevExpiresAt *time.Time, updatedAt time.Time) error {
	res, err := s.sqlstore.BunDBCtx(ctx).NewUpdate().
		Model((*collectorfleettypes.CollectorCluster)(nil)).
		Set("token_hash = ?", tokenHash).
		Set("prev_token_hash = ?", prevTokenHash).
		Set("prev_token_expires_at = ?", prevExpiresAt).
		Set("updated_at = ?", updatedAt).
		Where("org_id = ?", orgID).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return errors.NewNotFoundf(errors.CodeNotFound, "collector cluster %q not found", id.StringValue())
	}
	return nil
}

func (s *sqlStore) UpdateClusterOptions(ctx context.Context, orgID, id valuer.UUID, healthOpts *collectorfleettypes.HealthOptions, rolloutOpts *collectorfleettypes.RolloutOptions, updatedAt time.Time) error {
	res, err := s.sqlstore.BunDBCtx(ctx).NewUpdate().
		Model((*collectorfleettypes.CollectorCluster)(nil)).
		Set("health_options = ?", healthOpts).
		Set("rollout_options = ?", rolloutOpts).
		Set("updated_at = ?", updatedAt).
		Where("org_id = ?", orgID).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return errors.NewNotFoundf(errors.CodeNotFound, "collector cluster %q not found", id.StringValue())
	}
	return nil
}

func (s *sqlStore) UpdateClusterDelivery(ctx context.Context, orgID, id valuer.UUID, destCfg *collectorfleettypes.DestinationConfig, extras []collectorfleettypes.ExtraDestination, rules []collectorfleettypes.RoutingRule, updatedAt time.Time) error {
	res, err := s.sqlstore.BunDBCtx(ctx).NewUpdate().
		Model((*collectorfleettypes.CollectorCluster)(nil)).
		Set("destination_config = ?", destCfg).
		Set("extra_destinations = ?", extras).
		Set("routing_rules = ?", rules).
		Set("updated_at = ?", updatedAt).
		Where("org_id = ?", orgID).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return errors.NewNotFoundf(errors.CodeNotFound, "collector cluster %q not found", id.StringValue())
	}
	return nil
}

func (s *sqlStore) DeleteCluster(ctx context.Context, orgID, id valuer.UUID) error {
	return s.sqlstore.RunInTxCtx(ctx, nil, func(txCtx context.Context) error {
		db := s.sqlstore.BunDBCtx(txCtx)
		existing := new(collectorfleettypes.CollectorCluster)
		if err := db.NewSelect().Model(existing).Where("org_id = ?", orgID).Where("id = ?", id).Scan(txCtx); err != nil {
			return s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector cluster %q not found", id.StringValue())
		}
		for _, model := range []any{
			(*collectorfleettypes.CollectorInstance)(nil),
			(*collectorfleettypes.CollectorSourceCluster)(nil),
			(*collectorfleettypes.CollectorConfigVersion)(nil),
		} {
			if _, err := db.NewDelete().Model(model).Where("cluster_id = ?", id).Exec(txCtx); err != nil {
				return err
			}
		}
		_, err := db.NewDelete().Model((*collectorfleettypes.CollectorCluster)(nil)).Where("org_id = ?", orgID).Where("id = ?", id).Exec(txCtx)
		return err
	})
}

func (s *sqlStore) ListInstancesByCluster(ctx context.Context, clusterID valuer.UUID) ([]collectorfleettypes.CollectorInstance, error) {
	return s.ListInstancesByClusters(ctx, []valuer.UUID{clusterID})
}

func (s *sqlStore) ListInstancesByClusters(ctx context.Context, clusterIDs []valuer.UUID) ([]collectorfleettypes.CollectorInstance, error) {
	if len(clusterIDs) == 0 {
		return nil, nil
	}
	ids := make([]string, len(clusterIDs))
	for i, id := range clusterIDs {
		ids[i] = id.StringValue()
	}
	var instances []collectorfleettypes.CollectorInstance
	err := s.sqlstore.BunDBCtx(ctx).NewSelect().
		Model(&instances).
		Where("cluster_id IN (?)", sliceToExpr(ids)).
		OrderExpr("last_seen_at DESC, instance_uid ASC").
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return instances, nil
}

const (
	forgetInstanceAfter          = collectorfleettypes.DefaultForgetAfter
	forgetEphemeralInstanceAfter = collectorfleettypes.EphemeralForgetAfter
)

func (s *sqlStore) UpsertInstance(ctx context.Context, update InstanceHeartbeat) error {
	return s.sqlstore.RunInTxCtx(ctx, nil, func(txCtx context.Context) error {
		db := s.sqlstore.BunDBCtx(txCtx)
		existing := new(collectorfleettypes.CollectorInstance)
		err := db.NewSelect().
			Model(existing).
			Where("cluster_id = ?", update.ClusterID).
			Where("instance_uid = ?", update.InstanceUID).
			Scan(txCtx)
		if err != nil {
			notFound := s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector instance not found")
			if !errors.Ast(notFound, errors.TypeNotFound) {
				return err
			}
			state := update.State
			if state == "" {
				state = collectorfleettypes.StateConnected
			}
			inst := &collectorfleettypes.CollectorInstance{
				Identifiable:            types.Identifiable{ID: valuer.GenerateUUID()},
				TimeAuditable:           types.TimeAuditable{CreatedAt: update.SeenAt, UpdatedAt: update.SeenAt},
				ClusterID:               update.ClusterID,
				InstanceUID:             update.InstanceUID,
				Version:                 update.Version,
				State:                   state,
				LastSeenAt:              update.SeenAt,
				LastError:               update.LastError,
				ConfigHash:              update.ConfigHash,
				ConfigState:             update.ConfigState,
				ConfigError:             update.ConfigError,
				Details:                 update.Details,
				AvailableComponents:     update.AvailableComponents,
				AvailableComponentsHash: update.AvailableComponentsHash,
				Labels:                  update.Labels,
				Ephemeral:               collectorfleettypes.IsEphemeralLabel(update.Labels),
				WSConnected:             update.WSConnected,
			}
			// Pods and containers that were replaced never come back under their old ID.
			if _, err := db.NewDelete().Model((*collectorfleettypes.CollectorInstance)(nil)).
				Where("cluster_id = ?", update.ClusterID).
				Where("last_seen_at < ?", update.SeenAt.Add(-forgetInstanceAfter)).
				Exec(txCtx); err != nil {
				return err
			}
			// Ephemeral collectors (autoscaling VMs / jobs / HTTP-polling agents) are purged after 15m disconnected or silent.
			if err := deleteExpiredEphemeralTx(txCtx, db, update.ClusterID, update.SeenAt, collectorfleettypes.DefaultStaleAfter); err != nil {
				return err
			}
			_, insertErr := db.NewInsert().Model(inst).Exec(txCtx)
			return insertErr
		}

		if update.HasVersion {
			existing.Version = update.Version
		}
		if update.Details != nil {
			existing.Details = update.Details
		}
		if update.Labels != nil {
			existing.Labels = update.Labels
			existing.Ephemeral = collectorfleettypes.IsEphemeralLabel(update.Labels)
		}
		if update.HasAvailableComponents {
			existing.AvailableComponents = update.AvailableComponents
			existing.AvailableComponentsHash = update.AvailableComponentsHash
		} else if len(update.AvailableComponents) > 0 {
			existing.AvailableComponents = update.AvailableComponents
			existing.AvailableComponentsHash = update.AvailableComponentsHash
		} else if update.AvailableComponentsHash != "" && len(existing.AvailableComponents) > 0 && existing.AvailableComponentsHash == "" {
			existing.AvailableComponentsHash = update.AvailableComponentsHash
		}
		if update.HasHealth {
			existing.LastError = update.LastError
			existing.State = update.State
		} else {
			if existing.LastError != "" && existing.State == collectorfleettypes.StateError {
				existing.State = collectorfleettypes.StateError
			} else {
				existing.State = collectorfleettypes.StateConnected
			}
		}
		if update.ConfigHash != "" {
			existing.ConfigHash = update.ConfigHash
			existing.ConfigState = update.ConfigState
			existing.ConfigError = update.ConfigError
		}
		existing.WSConnected = update.WSConnected
		existing.LastSeenAt = update.SeenAt
		existing.UpdatedAt = update.SeenAt
		_, err = db.NewUpdate().
			Model(existing).
			Column("version", "state", "last_seen_at", "last_error", "config_hash", "config_state", "config_error", "details", "available_components", "available_components_hash", "labels", "ephemeral", "ws_connected", "updated_at").
			Where("id = ?", existing.ID).
			Exec(txCtx)
		return err
	})
}

func deleteExpiredEphemeralTx(ctx context.Context, db bun.IDB, clusterID valuer.UUID, now time.Time, staleAfter time.Duration) error {
	discCutoff := now.Add(-forgetEphemeralInstanceAfter)
	silentCutoff := now.Add(-(forgetEphemeralInstanceAfter + staleAfter))
	_, err := db.NewDelete().Model((*collectorfleettypes.CollectorInstance)(nil)).
		Where("cluster_id = ?", clusterID).
		Where("ephemeral = ?", true).
		Where("(state = ? AND last_seen_at < ?) OR last_seen_at < ?", collectorfleettypes.StateDisconnected, discCutoff, silentCutoff).
		Exec(ctx)
	return err
}

func (s *sqlStore) DeleteExpiredEphemeralInstances(ctx context.Context, clusterID valuer.UUID, now time.Time, staleAfter time.Duration) error {
	return deleteExpiredEphemeralTx(ctx, s.sqlstore.BunDBCtx(ctx), clusterID, now, staleAfter)
}

func (s *sqlStore) MarkInstanceDisconnected(ctx context.Context, clusterID valuer.UUID, instanceUID string, at time.Time) error {
	_, err := s.sqlstore.BunDBCtx(ctx).NewUpdate().
		Model((*collectorfleettypes.CollectorInstance)(nil)).
		Set("state = ?", collectorfleettypes.StateDisconnected).
		Set("ws_connected = ?", false).
		Set("last_seen_at = ?", at).
		Set("updated_at = ?", at).
		Where("cluster_id = ?", clusterID).
		Where("instance_uid = ?", instanceUID).
		// A collector that came back in the meantime has a later message.
		Where("last_seen_at <= ?", at).
		Exec(ctx)
	return err
}

func (s *sqlStore) DeleteInstance(ctx context.Context, clusterID valuer.UUID, instanceUID string) error {
	res, err := s.sqlstore.BunDBCtx(ctx).NewDelete().
		Model((*collectorfleettypes.CollectorInstance)(nil)).
		Where("cluster_id = ?", clusterID).
		Where("instance_uid = ?", instanceUID).
		Exec(ctx)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return errors.NewNotFoundf(errors.CodeNotFound, "collector %q not found", instanceUID)
	}
	return nil
}

func (s *sqlStore) RequestInstanceRestart(ctx context.Context, clusterID valuer.UUID, instanceUID string, at time.Time) error {
	res, err := s.sqlstore.BunDBCtx(ctx).NewUpdate().
		Model((*collectorfleettypes.CollectorInstance)(nil)).
		Set("restart_requested_at = ?", at).
		Set("restart_claimed_at = NULL").
		Set("updated_at = ?", at).
		Where("cluster_id = ?", clusterID).
		Where("instance_uid = ?", instanceUID).
		Exec(ctx)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return errors.NewNotFoundf(errors.CodeNotFound, "collector %q not found", instanceUID)
	}
	return nil
}

func (s *sqlStore) ClaimInstanceRestart(ctx context.Context, clusterID valuer.UUID, instanceUID string, now time.Time, claimTTL time.Duration) (*time.Time, bool, error) {
	var requestedAt *time.Time
	claimed := false
	err := s.RunInTx(ctx, func(txCtx context.Context) error {
		db := s.sqlstore.BunDBCtx(txCtx)
		inst := new(collectorfleettypes.CollectorInstance)
		if err := db.NewSelect().
			Model(inst).
			Column("id", "restart_requested_at", "restart_claimed_at").
			Where("cluster_id = ?", clusterID).
			Where("instance_uid = ?", instanceUID).
			Scan(txCtx); err != nil {
			notFound := s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector %q not found", instanceUID)
			if errors.Ast(notFound, errors.TypeNotFound) {
				return nil
			}
			return err
		}
		if inst.RestartRequestedAt == nil {
			return nil
		}
		if inst.RestartClaimedAt != nil && now.Sub(*inst.RestartClaimedAt) < claimTTL {
			return nil
		}
		if _, err := db.NewUpdate().
			Model((*collectorfleettypes.CollectorInstance)(nil)).
			Set("restart_claimed_at = ?", now).
			Where("id = ?", inst.ID).
			Exec(txCtx); err != nil {
			return err
		}
		reqCopy := *inst.RestartRequestedAt
		requestedAt = &reqCopy
		claimed = true
		return nil
	})
	return requestedAt, claimed, err
}

func (s *sqlStore) CompleteInstanceRestart(ctx context.Context, clusterID valuer.UUID, instanceUID string, requestedAt time.Time) error {
	_, err := s.sqlstore.BunDBCtx(ctx).NewUpdate().
		Model((*collectorfleettypes.CollectorInstance)(nil)).
		Set("restart_requested_at = NULL").
		Set("restart_claimed_at = NULL").
		Where("cluster_id = ?", clusterID).
		Where("instance_uid = ?", instanceUID).
		Where("restart_requested_at IS NOT NULL").
		Where("restart_requested_at <= ?", requestedAt).
		Exec(ctx)
	return err
}

func (s *sqlStore) ReleaseInstanceRestartClaim(ctx context.Context, clusterID valuer.UUID, instanceUID string, claimedAt time.Time) error {
	_, err := s.sqlstore.BunDBCtx(ctx).NewUpdate().
		Model((*collectorfleettypes.CollectorInstance)(nil)).
		Set("restart_claimed_at = NULL").
		Where("cluster_id = ?", clusterID).
		Where("instance_uid = ?", instanceUID).
		Where("restart_claimed_at IS NOT NULL").
		Where("restart_claimed_at <= ?", claimedAt).
		Exec(ctx)
	return err
}

func (s *sqlStore) ClaimRolloutOffers(
	ctx context.Context,
	clusterID valuer.UUID,
	candidateUIDs []string,
	now time.Time,
	staleAfter, offerTimeout time.Duration,
) ([]RolloutClaim, error) {
	if len(candidateUIDs) == 0 {
		return nil, nil
	}
	var claims []RolloutClaim
	err := s.RunInTx(ctx, func(txCtx context.Context) error {
		db := s.sqlstore.BunDBCtx(txCtx)
		latest := new(collectorfleettypes.CollectorConfigVersion)
		if err := db.NewSelect().
			Model(latest).
			Where("cluster_id = ?", clusterID).
			OrderExpr("version DESC").
			Limit(1).
			Scan(txCtx); err != nil {
			notFound := s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "no config version")
			if errors.Ast(notFound, errors.TypeNotFound) {
				return nil
			}
			return err
		}

		cluster := new(collectorfleettypes.CollectorCluster)
		var opts collectorfleettypes.RolloutOptions
		if err := db.NewSelect().Model(cluster).Where("id = ?", clusterID).Scan(txCtx); err == nil && cluster.RolloutOptions != nil {
			opts = *cluster.RolloutOptions
		}

		var instances []collectorfleettypes.CollectorInstance
		if err := db.NewSelect().
			Model(&instances).
			Where("cluster_id = ?", clusterID).
			OrderExpr("last_seen_at DESC, instance_uid ASC").
			Scan(txCtx); err != nil {
			return err
		}

		byUID := make(map[string]collectorfleettypes.CollectorInstance, len(instances))
		taken := 0
		for _, inst := range instances {
			byUID[inst.InstanceUID] = inst
			if inst.IsReadOnly() || collectorfleettypes.EffectiveInstanceState(inst.State, inst.LastSeenAt, now, staleAfter) == collectorfleettypes.StateDisconnected {
				continue
			}
			hash := latest.DeliveryHash(inst.RoleVariant())
			inFlight := inst.OfferedConfigHash == hash && inst.OfferedConfigAt != nil && now.Sub(*inst.OfferedConfigAt) < offerTimeout
			if inst.ConfigHash == hash || inFlight {
				taken++
			}
		}

		rollout := latest.RolloutWithOptions(instances, now, staleAfter, opts)
		canRollout := !rollout.Paused && !rollout.Aborted && !rollout.ExceededMaxErrors()
		roundLimit := collectorfleettypes.RoundSize(rollout.Applied)

		var fallbackApplied *collectorfleettypes.CollectorConfigVersion
		fallbackLoaded := false
		loadFallback := func() (*collectorfleettypes.CollectorConfigVersion, error) {
			if fallbackLoaded {
				return fallbackApplied, nil
			}
			fallbackLoaded = true
			ver := new(collectorfleettypes.CollectorConfigVersion)
			if err := db.NewSelect().
				Model(ver).
				Where("cluster_id = ?", clusterID).
				Where("state = ?", collectorfleettypes.VersionStateApplied).
				OrderExpr("version DESC").
				Limit(1).
				Scan(txCtx); err != nil {
				notFound := s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "no applied config version")
				if errors.Ast(notFound, errors.TypeNotFound) {
					return nil, nil
				}
				return nil, err
			}
			fallbackApplied = ver
			return fallbackApplied, nil
		}

		requiredByVariant := map[string][]string{}
		for _, uid := range candidateUIDs {
			self, ok := byUID[uid]
			if !ok || self.IsReadOnly() {
				continue
			}
			variant := self.RoleVariant()
			latestHash := latest.DeliveryHash(variant)
			if self.ConfigHash == latestHash {
				continue
			}
			alreadyClaimedBySelf := self.OfferedConfigHash == latestHash && self.OfferedConfigAt != nil && now.Sub(*self.OfferedConfigAt) < offerTimeout
			required, cached := requiredByVariant[variant]
			if !cached {
				required = collectorfleettypes.RequiredComponents(latest.Config(variant))
				requiredByVariant[variant] = required
			}
			if len(collectorfleettypes.MissingComponents(required, self.AvailableComponents)) > 0 {
				continue
			}
			inActiveStage := len(opts.Stages) == 0 || collectorfleettypes.StageIndexForInstance(opts.Stages, self) <= latest.CurrentStage
			if canRollout && inActiveStage && (alreadyClaimedBySelf || taken < roundLimit) {
				if _, err := db.NewUpdate().
					Model((*collectorfleettypes.CollectorInstance)(nil)).
					Set("offered_config_hash = ?", latestHash).
					Set("offered_config_at = ?", now).
					Where("id = ?", self.ID).
					Exec(txCtx); err != nil {
					return err
				}
				if !alreadyClaimedBySelf {
					taken++
				}
				claims = append(claims, RolloutClaim{
					InstanceUID: uid,
					Variant:     variant,
					Version:     latest,
					IsLatest:    true,
				})
				continue
			}
			if self.ConfigHash != "" {
				continue
			}
			applied, err := loadFallback()
			if err != nil {
				return err
			}
			if applied != nil {
				claims = append(claims, RolloutClaim{
					InstanceUID: uid,
					Variant:     variant,
					Version:     applied,
					IsLatest:    false,
				})
			}
		}
		return nil
	})
	return claims, err
}

func (s *sqlStore) ReleaseInstanceOffer(ctx context.Context, clusterID valuer.UUID, instanceUID, configHash string) error {
	_, err := s.sqlstore.BunDBCtx(ctx).NewUpdate().
		Model((*collectorfleettypes.CollectorInstance)(nil)).
		Set("offered_config_hash = ''").
		Set("offered_config_at = NULL").
		Where("cluster_id = ?", clusterID).
		Where("instance_uid = ?", instanceUID).
		Where("offered_config_hash = ?", configHash).
		Exec(ctx)
	return err
}

func (s *sqlStore) CreateSource(ctx context.Context, source *collectorfleettypes.CollectorSource, clusterIDs []valuer.UUID) error {
	return s.sqlstore.RunInTxCtx(ctx, nil, func(txCtx context.Context) error {
		db := s.sqlstore.BunDBCtx(txCtx)
		if _, err := db.NewInsert().Model(source).Exec(txCtx); err != nil {
			return s.sqlstore.WrapAlreadyExistsErrf(err, errors.CodeAlreadyExists, "collector source %q already exists", source.Name)
		}
		for _, cid := range clusterIDs {
			link := &collectorfleettypes.CollectorSourceCluster{SourceID: source.ID, ClusterID: cid}
			if _, err := db.NewInsert().Model(link).Exec(txCtx); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *sqlStore) GetSource(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorSource, []valuer.UUID, error) {
	src := new(collectorfleettypes.CollectorSource)
	if err := s.sqlstore.BunDBCtx(ctx).NewSelect().Model(src).Where("org_id = ?", orgID).Where("id = ?", id).Scan(ctx); err != nil {
		return nil, nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector source %q not found", id.StringValue())
	}
	var links []collectorfleettypes.CollectorSourceCluster
	if err := s.sqlstore.BunDBCtx(ctx).NewSelect().Model(&links).Where("source_id = ?", id).Scan(ctx); err != nil {
		return nil, nil, err
	}
	clusterIDs := make([]valuer.UUID, len(links))
	for i, l := range links {
		clusterIDs[i] = l.ClusterID
	}
	return src, clusterIDs, nil
}

func (s *sqlStore) ListSources(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.CollectorSource, map[string][]string, error) {
	var sources []collectorfleettypes.CollectorSource
	if err := s.sqlstore.BunDBCtx(ctx).NewSelect().Model(&sources).Where("org_id = ?", orgID).OrderExpr("created_at ASC, name ASC").Scan(ctx); err != nil {
		return nil, nil, err
	}
	linksMap := make(map[string][]string, len(sources))
	if len(sources) == 0 {
		return sources, linksMap, nil
	}
	ids := make([]string, len(sources))
	for i, src := range sources {
		ids[i] = src.ID.StringValue()
	}
	var links []collectorfleettypes.CollectorSourceCluster
	if err := s.sqlstore.BunDBCtx(ctx).NewSelect().Model(&links).Where("source_id IN (?)", sliceToExpr(ids)).Scan(ctx); err != nil {
		return nil, nil, err
	}
	for _, l := range links {
		k := l.SourceID.StringValue()
		linksMap[k] = append(linksMap[k], l.ClusterID.StringValue())
	}
	return sources, linksMap, nil
}

func (s *sqlStore) UpdateSource(ctx context.Context, source *collectorfleettypes.CollectorSource, clusterIDs []valuer.UUID) error {
	return s.sqlstore.RunInTxCtx(ctx, nil, func(txCtx context.Context) error {
		db := s.sqlstore.BunDBCtx(txCtx)
		res, err := db.NewUpdate().
			Model(source).
			Column("name", "spec", "enabled", "cluster_overrides", "updated_at").
			Where("org_id = ?", source.OrgID).
			Where("id = ?", source.ID).
			Exec(txCtx)
		if err != nil {
			return s.sqlstore.WrapAlreadyExistsErrf(err, errors.CodeAlreadyExists, "collector source %q already exists", source.Name)
		}
		if n, err := res.RowsAffected(); err == nil && n == 0 {
			return errors.NewNotFoundf(errors.CodeNotFound, "collector source %q not found", source.ID.StringValue())
		}
		if _, err := db.NewDelete().Model((*collectorfleettypes.CollectorSourceCluster)(nil)).Where("source_id = ?", source.ID).Exec(txCtx); err != nil {
			return err
		}
		for _, cid := range clusterIDs {
			link := &collectorfleettypes.CollectorSourceCluster{SourceID: source.ID, ClusterID: cid}
			if _, err := db.NewInsert().Model(link).Exec(txCtx); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *sqlStore) DeleteSource(ctx context.Context, orgID, id valuer.UUID) error {
	return s.sqlstore.RunInTxCtx(ctx, nil, func(txCtx context.Context) error {
		db := s.sqlstore.BunDBCtx(txCtx)
		existing := new(collectorfleettypes.CollectorSource)
		if err := db.NewSelect().Model(existing).Where("org_id = ?", orgID).Where("id = ?", id).Scan(txCtx); err != nil {
			return s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector source %q not found", id.StringValue())
		}
		if _, err := db.NewDelete().Model((*collectorfleettypes.CollectorSourceCluster)(nil)).Where("source_id = ?", id).Exec(txCtx); err != nil {
			return err
		}
		_, err := db.NewDelete().Model((*collectorfleettypes.CollectorSource)(nil)).Where("org_id = ?", orgID).Where("id = ?", id).Exec(txCtx)
		return err
	})
}

func (s *sqlStore) ListEnabledSourcesForCluster(ctx context.Context, clusterID valuer.UUID) ([]collectorfleettypes.CollectorSource, error) {
	var links []collectorfleettypes.CollectorSourceCluster
	if err := s.sqlstore.BunDBCtx(ctx).NewSelect().Model(&links).Where("cluster_id = ?", clusterID).Scan(ctx); err != nil {
		return nil, err
	}
	if len(links) == 0 {
		return nil, nil
	}
	ids := make([]string, len(links))
	for i, l := range links {
		ids[i] = l.SourceID.StringValue()
	}
	var sources []collectorfleettypes.CollectorSource
	if err := s.sqlstore.BunDBCtx(ctx).NewSelect().Model(&sources).Where("id IN (?)", sliceToExpr(ids)).Where("enabled = ?", true).Scan(ctx); err != nil {
		return nil, err
	}
	return sources, nil
}

func (s *sqlStore) CreateSecret(ctx context.Context, secret *collectorfleettypes.CollectorSecret) error {
	if _, err := s.sqlstore.BunDBCtx(ctx).NewInsert().Model(secret).Exec(ctx); err != nil {
		return s.sqlstore.WrapAlreadyExistsErrf(err, errors.CodeAlreadyExists, "a collector secret with the name %q or the file name %q already exists", secret.Name, secret.FileName)
	}
	return nil
}

func (s *sqlStore) GetSecret(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorSecret, error) {
	sec := new(collectorfleettypes.CollectorSecret)
	if err := s.sqlstore.BunDBCtx(ctx).NewSelect().Model(sec).Where("org_id = ?", orgID).Where("id = ?", id).Scan(ctx); err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector secret %q not found", id.StringValue())
	}
	return sec, nil
}

func (s *sqlStore) GetSecretByName(ctx context.Context, orgID valuer.UUID, name string) (*collectorfleettypes.CollectorSecret, error) {
	sec := new(collectorfleettypes.CollectorSecret)
	if err := s.sqlstore.BunDBCtx(ctx).NewSelect().Model(sec).Where("org_id = ?", orgID).Where("name = ?", name).Scan(ctx); err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "collector secret %q not found", name)
	}
	return sec, nil
}

func (s *sqlStore) ListSecrets(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.CollectorSecret, error) {
	var secrets []collectorfleettypes.CollectorSecret
	if err := s.sqlstore.BunDBCtx(ctx).NewSelect().Model(&secrets).Where("org_id = ?", orgID).OrderExpr("created_at ASC, name ASC").Scan(ctx); err != nil {
		return nil, err
	}
	return secrets, nil
}

func (s *sqlStore) UpdateSecretCiphertext(ctx context.Context, orgID, id valuer.UUID, ciphertext string, updatedAt time.Time) error {
	res, err := s.sqlstore.BunDBCtx(ctx).NewUpdate().
		Model((*collectorfleettypes.CollectorSecret)(nil)).
		Set("ciphertext = ?", ciphertext).
		Set("updated_at = ?", updatedAt).
		Where("org_id = ?", orgID).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return errors.NewNotFoundf(errors.CodeNotFound, "collector secret %q not found", id.StringValue())
	}
	return nil
}

func (s *sqlStore) DeleteSecret(ctx context.Context, orgID, id valuer.UUID) error {
	res, err := s.sqlstore.BunDBCtx(ctx).NewDelete().
		Model((*collectorfleettypes.CollectorSecret)(nil)).
		Where("org_id = ?", orgID).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return errors.NewNotFoundf(errors.CodeNotFound, "collector secret %q not found", id.StringValue())
	}
	return nil
}

func (s *sqlStore) CreateNextConfigVersion(ctx context.Context, ver *collectorfleettypes.CollectorConfigVersion) error {
	return s.sqlstore.RunInTxCtx(ctx, nil, func(txCtx context.Context) error {
		db := s.sqlstore.BunDBCtx(txCtx)
		// Locks the cluster, so that two versions made at the same time get different numbers.
		_, err := db.NewUpdate().
			Model((*collectorfleettypes.CollectorCluster)(nil)).
			Set("updated_at = updated_at").
			Where("id = ?", ver.ClusterID).
			Exec(txCtx)
		if err != nil {
			return err
		}
		var maxVer int
		err = db.NewSelect().
			Model((*collectorfleettypes.CollectorConfigVersion)(nil)).
			ColumnExpr("COALESCE(MAX(version), 0)").
			Where("cluster_id = ?", ver.ClusterID).
			Scan(txCtx, &maxVer)
		if err != nil {
			return err
		}
		ver.ID = valuer.GenerateUUID()
		ver.Version = maxVer + 1
		_, err = db.NewInsert().Model(ver).Exec(txCtx)
		return err
	})
}

func (s *sqlStore) GetLatestConfigVersion(ctx context.Context, clusterID valuer.UUID) (*collectorfleettypes.CollectorConfigVersion, error) {
	ver := new(collectorfleettypes.CollectorConfigVersion)
	err := s.sqlstore.BunDBCtx(ctx).NewSelect().
		Model(ver).
		Where("cluster_id = ?", clusterID).
		OrderExpr("version DESC").
		Limit(1).
		Scan(ctx)
	if err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "no config versions found for cluster %q", clusterID.StringValue())
	}
	return ver, nil
}

func (s *sqlStore) GetConfigVersion(ctx context.Context, clusterID valuer.UUID, version int) (*collectorfleettypes.CollectorConfigVersion, error) {
	ver := new(collectorfleettypes.CollectorConfigVersion)
	err := s.sqlstore.BunDBCtx(ctx).NewSelect().
		Model(ver).
		Where("cluster_id = ?", clusterID).
		Where("version = ?", version).
		Scan(ctx)
	if err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "config version %d not found for cluster %q", version, clusterID.StringValue())
	}
	return ver, nil
}

func (s *sqlStore) ListConfigVersions(ctx context.Context, clusterID valuer.UUID) ([]collectorfleettypes.CollectorConfigVersion, error) {
	var versions []collectorfleettypes.CollectorConfigVersion
	err := s.sqlstore.BunDBCtx(ctx).NewSelect().
		Model(&versions).
		ExcludeColumn("role_yaml").
		Where("cluster_id = ?", clusterID).
		OrderExpr("version DESC").
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return versions, nil
}

func (s *sqlStore) ListDeliveredClusters(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.CollectorCluster, error) {
	var versions []collectorfleettypes.CollectorConfigVersion
	err := s.sqlstore.BunDBCtx(ctx).NewSelect().
		Model(&versions).
		Distinct().
		Column("cluster_id", "cluster_name", "cluster_labels").
		Where("cluster_id IN (SELECT id FROM collector_cluster WHERE org_id = ?)", orgID).
		Where("state <> ?", collectorfleettypes.VersionStatePending).
		Where("cluster_name <> ''").
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	clusters := make([]collectorfleettypes.CollectorCluster, len(versions))
	for i, version := range versions {
		clusters[i] = collectorfleettypes.CollectorCluster{
			Identifiable: types.Identifiable{ID: version.ClusterID}, OrgID: orgID, Name: version.ClusterName, Labels: version.ClusterLabels,
		}
	}
	return clusters, nil
}

func (s *sqlStore) GetLatestAppliedConfigVersion(ctx context.Context, clusterID valuer.UUID) (*collectorfleettypes.CollectorConfigVersion, error) {
	ver := new(collectorfleettypes.CollectorConfigVersion)
	err := s.sqlstore.BunDBCtx(ctx).NewSelect().
		Model(ver).
		Where("cluster_id = ?", clusterID).
		Where("state = ?", collectorfleettypes.VersionStateApplied).
		OrderExpr("version DESC").
		Limit(1).
		Scan(ctx)
	if err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "no applied config version found for cluster %q", clusterID.StringValue())
	}
	return ver, nil
}

// MarkConfigVersionSent leaves a version alone that a collector has already answered.
func (s *sqlStore) MarkConfigVersionSent(ctx context.Context, id valuer.UUID, updatedAt time.Time) error {
	_, err := s.sqlstore.BunDBCtx(ctx).NewUpdate().
		Model((*collectorfleettypes.CollectorConfigVersion)(nil)).
		Set("state = ?", collectorfleettypes.VersionStateSent).
		Set("updated_at = ?", updatedAt).
		Where("id = ?", id).
		Where("state = ?", collectorfleettypes.VersionStatePending).
		Exec(ctx)
	return err
}

func (s *sqlStore) UpdateConfigVersionStateByID(ctx context.Context, id valuer.UUID, state string, updatedAt time.Time) error {
	_, err := s.sqlstore.BunDBCtx(ctx).NewUpdate().
		Model((*collectorfleettypes.CollectorConfigVersion)(nil)).
		Set("state = ?", state).
		Set("updated_at = ?", updatedAt).
		Where("id = ?", id).
		Exec(ctx)
	return err
}

func (s *sqlStore) UpdateConfigVersionRollout(ctx context.Context, id valuer.UUID, paused, aborted bool, currentStage int, updatedAt time.Time) error {
	_, err := s.sqlstore.BunDBCtx(ctx).NewUpdate().
		Model((*collectorfleettypes.CollectorConfigVersion)(nil)).
		Set("rollout_paused = ?", paused).
		Set("rollout_aborted = ?", aborted).
		Set("current_stage = ?", currentStage).
		Set("updated_at = ?", updatedAt).
		Where("id = ?", id).
		Exec(ctx)
	return err
}

func (s *sqlStore) UpdateConfigVersionPipelines(ctx context.Context, ver *collectorfleettypes.CollectorConfigVersion) error {
	_, err := s.sqlstore.BunDBCtx(ctx).NewUpdate().Model(ver).Column("pipelines").Where("id = ?", ver.ID).Exec(ctx)
	return err
}
