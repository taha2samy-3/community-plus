package collectorfleet

import (
	"context"
	"slices"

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
	return s.describePipelines(ctx, orgID, pipelines)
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
	update := *req
	// Preserve an existing label selector when legacy clients (e.g. MCP tools) omit labelSelector in PUT requests.
	if !update.AllClusters && len(update.ClusterIDs) == 0 && update.LabelSelector == nil && len(pipeline.LabelSelector) > 0 {
		update.LabelSelector = pipeline.LabelSelector
	}
	if err := s.setPipeline(ctx, pipeline, update); err != nil {
		return nil, err
	}
	pipeline.UpdatedBy = user
	pipeline.UpdatedAt = s.now()
	if err := s.store.UpdatePipeline(ctx, pipeline); err != nil {
		return nil, err
	}
	return s.describePipeline(ctx, pipeline)
}

func (s *service) SwitchPipeline(ctx context.Context, orgID, id valuer.UUID, user string, enabled bool) (*collectorfleettypes.GettablePipeline, error) {
	pipeline, err := s.store.GetPipeline(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	if enabled && !pipeline.AllClusters && len(pipeline.LabelSelector) == 0 {
		clusters, err := s.store.ListClusters(ctx, orgID)
		if err != nil {
			return nil, err
		}
		if !slices.ContainsFunc(clusters, func(c collectorfleettypes.CollectorCluster) bool {
			return slices.Contains(pipeline.ClusterIDs, c.ID.StringValue())
		}) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "the clusters of this pipeline were deleted, so choose others first")
		}
	}
	pipeline.Enabled = enabled
	pipeline.UpdatedBy = user
	pipeline.UpdatedAt = s.now()
	if err := s.store.SwitchPipeline(ctx, pipeline); err != nil {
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
	selector, err := collectorfleettypes.ValidatePipelineLabelSelector(req.LabelSelector)
	if err != nil {
		return err
	}
	if !req.AllClusters && len(clusterIDs) == 0 && len(selector) == 0 {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "choose at least one cluster, a label selector, or all clusters")
	}
	if !req.AllClusters && len(clusterIDs) > 0 && len(selector) > 0 {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "choose either specific clusters or a label selector, not both")
	}
	req.ClusterIDs = make([]string, len(clusterIDs))
	for i, id := range clusterIDs {
		req.ClusterIDs[i] = id.StringValue()
	}
	req.LabelSelector = selector
	return pipeline.Set(req)
}

func (s *service) describePipeline(ctx context.Context, pipeline *collectorfleettypes.CollectorPipeline) (*collectorfleettypes.GettablePipeline, error) {
	views, err := s.describePipelines(ctx, pipeline.OrgID, []collectorfleettypes.CollectorPipeline{*pipeline})
	if err != nil {
		return nil, err
	}
	return &views[0], nil
}

// describePipelines adds what became of each pipeline in the clusters that run it.
func (s *service) describePipelines(ctx context.Context, orgID valuer.UUID, pipelines []collectorfleettypes.CollectorPipeline) ([]collectorfleettypes.GettablePipeline, error) {
	views := make([]collectorfleettypes.GettablePipeline, len(pipelines))
	if len(pipelines) == 0 {
		return views, nil
	}
	clusters, err := s.store.ListClusters(ctx, orgID)
	if err != nil {
		return nil, err
	}
	// The order counts, so the status of one pipeline depends on the others.
	saved, err := s.store.ListPipelines(ctx, orgID, "")
	if err != nil {
		return nil, err
	}
	rollouts := make([]collectorfleettypes.PipelineRollout, len(clusters))
	known := make(map[string]struct{}, len(clusters))
	for i, cluster := range clusters {
		known[cluster.ID.StringValue()] = struct{}{}
		if rollouts[i], err = s.pipelineRollout(ctx, cluster); err != nil {
			return nil, err
		}
		rollouts[i].Pipelines = saved
	}
	for i, pipeline := range pipelines {
		used := []collectorfleettypes.PipelineClusterStatus{}
		for _, rollout := range rollouts {
			if status, ok := pipeline.StatusIn(rollout); ok {
				used = append(used, status)
			}
		}
		if views[i], err = pipeline.ToGettable(used, known); err != nil {
			return nil, err
		}
	}
	return views, nil
}

func (s *service) pipelineRollout(ctx context.Context, cluster collectorfleettypes.CollectorCluster) (collectorfleettypes.PipelineRollout, error) {
	rollout := collectorfleettypes.PipelineRollout{Cluster: cluster}
	latest, err := s.store.GetLatestConfigVersion(ctx, cluster.ID)
	if err != nil {
		if errors.Ast(err, errors.TypeNotFound) {
			return rollout, nil
		}
		return rollout, err
	}
	instances, err := s.store.ListInstancesByCluster(ctx, cluster.ID)
	if err != nil {
		return rollout, err
	}
	rollout.Latest = latest
	rollout.State = latest.RolloutState(instances, s.now(), s.staleAfter)
	if rollout.State == collectorfleettypes.VersionStateApplied {
		rollout.Running = latest
		return rollout, nil
	}
	applied, err := s.store.GetLatestAppliedConfigVersion(ctx, cluster.ID)
	if err != nil && !errors.Ast(err, errors.TypeNotFound) {
		return rollout, err
	}
	if applied != nil && applied.ID != latest.ID {
		rollout.Running = applied
	}
	if rollout.State != collectorfleettypes.VersionStateFailed {
		return rollout, nil
	}
	for _, instance := range instances {
		if instance.ConfigHash != latest.DeliveryHash(instance.RoleVariant()) || instance.SettingsState() != collectorfleettypes.VersionStateFailed {
			continue
		}
		if rollout.Error = instance.ConfigError; rollout.Error == "" {
			rollout.Error = instance.LastError
		}
		break
	}
	return rollout, nil
}
