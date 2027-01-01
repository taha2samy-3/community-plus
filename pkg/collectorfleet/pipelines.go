package collectorfleet

import (
	"context"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

func (s *service) ListPipelines(ctx context.Context, orgID valuer.UUID, signal string) ([]collectorfleettypes.GettablePipeline, error) {
	if err := collectorfleettypes.ValidatePipelineSignal(signal); err != nil {
		return nil, err
	}
	pipelines, err := s.store.ListPipelines(ctx, orgID, signal)
	if err != nil {
		return nil, err
	}
	return s.describePipelines(ctx, orgID, signal, pipelines)
}

func (s *service) CreatePipeline(ctx context.Context, orgID valuer.UUID, user string, req *collectorfleettypes.PostablePipeline) (*collectorfleettypes.GettablePipeline, error) {
	if err := collectorfleettypes.ValidatePipelineSignal(req.Signal); err != nil {
		return nil, err
	}
	now := s.now()
	pipeline := &collectorfleettypes.CollectorPipeline{
		Identifiable:  types.Identifiable{ID: valuer.GenerateUUID()},
		TimeAuditable: types.TimeAuditable{CreatedAt: now, UpdatedAt: now},
		UserAuditable: types.UserAuditable{CreatedBy: user, UpdatedBy: user},
		OrgID:         orgID,
		Signal:        req.Signal,
	}
	if err := s.setPipeline(ctx, pipeline, req.UpdatablePipeline); err != nil {
		return nil, err
	}
	if err := s.store.CreatePipeline(ctx, pipeline); err != nil {
		return nil, err
	}
	return s.describePipeline(ctx, pipeline)
}

func (s *service) UpdatePipeline(ctx context.Context, orgID, id valuer.UUID, user string, req *collectorfleettypes.UpdatablePipeline) (*collectorfleettypes.GettablePipeline, error) {
	pipeline, err := s.store.GetPipeline(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	if err := s.setPipeline(ctx, pipeline, *req); err != nil {
		return nil, err
	}
	pipeline.UpdatedBy = user
	pipeline.UpdatedAt = s.now()
	if err := s.store.UpdatePipeline(ctx, pipeline); err != nil {
		return nil, err
	}
	return s.describePipeline(ctx, pipeline)
}

func (s *service) DeletePipeline(ctx context.Context, orgID, id valuer.UUID) error {
	return s.store.DeletePipeline(ctx, orgID, id)
}

func (s *service) ReorderPipelines(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PipelineOrder) error {
	if err := collectorfleettypes.ValidatePipelineSignal(req.Signal); err != nil {
		return err
	}
	ids := make([]valuer.UUID, len(req.IDs))
	for i, raw := range req.IDs {
		id, err := valuer.NewUUID(raw)
		if err != nil {
			return err
		}
		ids[i] = id
	}
	return s.store.ReorderPipelines(ctx, orgID, req.Signal, ids)
}

func (s *service) setPipeline(ctx context.Context, pipeline *collectorfleettypes.CollectorPipeline, req collectorfleettypes.UpdatablePipeline) error {
	clusterIDs, err := s.validateClusterIDs(ctx, pipeline.OrgID, req.ClusterIDs)
	if err != nil {
		return err
	}
	if !req.AllClusters && len(clusterIDs) == 0 {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "choose at least one cluster, or all clusters")
	}
	req.ClusterIDs = make([]string, len(clusterIDs))
	for i, id := range clusterIDs {
		req.ClusterIDs[i] = id.StringValue()
	}
	return pipeline.Set(req)
}

func (s *service) describePipeline(ctx context.Context, pipeline *collectorfleettypes.CollectorPipeline) (*collectorfleettypes.GettablePipeline, error) {
	views, err := s.describePipelines(ctx, pipeline.OrgID, pipeline.Signal, []collectorfleettypes.CollectorPipeline{*pipeline})
	if err != nil {
		return nil, err
	}
	return &views[0], nil
}

// describePipelines adds what became of the rules of a signal in each cluster that runs them.
func (s *service) describePipelines(ctx context.Context, orgID valuer.UUID, signal string, pipelines []collectorfleettypes.CollectorPipeline) ([]collectorfleettypes.GettablePipeline, error) {
	clusters, err := s.store.ListClusters(ctx, orgID)
	if err != nil {
		return nil, err
	}
	statuses := make([]collectorfleettypes.PipelineClusterStatus, len(clusters))
	known := make(map[string]struct{}, len(clusters))
	for i, cluster := range clusters {
		known[cluster.ID.StringValue()] = struct{}{}
		if statuses[i], err = s.signalStatus(ctx, cluster, signal); err != nil {
			return nil, err
		}
	}
	views := make([]collectorfleettypes.GettablePipeline, len(pipelines))
	for i, pipeline := range pipelines {
		used := []collectorfleettypes.PipelineClusterStatus{}
		for j, cluster := range clusters {
			if pipeline.RunsIn(cluster.ID) {
				used = append(used, statuses[j])
			}
		}
		if views[i], err = pipeline.ToGettable(used, known); err != nil {
			return nil, err
		}
	}
	return views, nil
}

func (s *service) signalStatus(ctx context.Context, cluster collectorfleettypes.CollectorCluster, signal string) (collectorfleettypes.PipelineClusterStatus, error) {
	status := collectorfleettypes.PipelineClusterStatus{
		ClusterID:   cluster.ID,
		ClusterName: cluster.Name,
		State:       collectorfleettypes.PipelineStateNotApplied,
	}
	latest, err := s.store.GetLatestConfigVersion(ctx, cluster.ID)
	if err != nil {
		if errors.Ast(err, errors.TypeNotFound) {
			return status, nil
		}
		return status, err
	}
	sources, err := s.store.ListEnabledSourcesForCluster(ctx, cluster.ID)
	if err != nil {
		return status, err
	}
	wanted, _, err := s.renderClusterConfig(ctx, cluster, sources)
	if err != nil {
		// Apply reports the same problem. It must not hide the pipelines.
		status.Error = err.Error()
		return status, nil
	}
	if !collectorfleettypes.SameSignalRules(latest.YAML, wanted, signal) {
		return status, nil
	}
	instances, err := s.store.ListInstancesByCluster(ctx, cluster.ID)
	if err != nil {
		return status, err
	}
	status.State = latest.RolloutState(instances, s.now(), s.staleAfter)
	if status.State != collectorfleettypes.VersionStateFailed {
		return status, nil
	}
	for _, instance := range instances {
		if instance.ConfigHash != latest.DeliveryHash() || instance.SettingsState() != collectorfleettypes.VersionStateFailed {
			continue
		}
		if status.Error = instance.ConfigError; status.Error == "" {
			status.Error = instance.LastError
		}
		break
	}
	return status, nil
}
