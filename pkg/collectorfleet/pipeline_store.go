package collectorfleet

import (
	"context"
	"database/sql"
	"slices"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

// lockPipelineOrder makes requests that change the order wait for each other. It locks the
// organization, because there may be no pipeline yet.
func (s *sqlStore) lockPipelineOrder(txCtx context.Context, orgID valuer.UUID) error {
	_, err := s.sqlstore.BunDBCtx(txCtx).NewUpdate().Table("organizations").Set("id = id").Where("id = ?", orgID).Exec(txCtx)
	return err
}

func (s *sqlStore) CreatePipeline(ctx context.Context, pipeline *collectorfleettypes.CollectorPipeline) error {
	return s.sqlstore.RunInTxCtx(ctx, nil, func(txCtx context.Context) error {
		if err := s.lockPipelineOrder(txCtx, pipeline.OrgID); err != nil {
			return err
		}
		last, err := s.ListPipelines(txCtx, pipeline.OrgID, pipeline.Signal)
		if err != nil {
			return err
		}
		if len(last) > 0 {
			pipeline.Position = last[len(last)-1].Position + 1
		}
		if _, err := s.sqlstore.BunDBCtx(txCtx).NewInsert().Model(pipeline).Exec(txCtx); err != nil {
			return s.sqlstore.WrapAlreadyExistsErrf(err, errors.CodeAlreadyExists, "pipeline %q already exists", pipeline.Name)
		}
		return nil
	})
}

func (s *sqlStore) GetPipeline(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorPipeline, error) {
	pipeline := new(collectorfleettypes.CollectorPipeline)
	if err := s.sqlstore.BunDBCtx(ctx).NewSelect().Model(pipeline).Where("org_id = ?", orgID).Where("id = ?", id).Scan(ctx); err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "pipeline %q not found", id.StringValue())
	}
	return pipeline, nil
}

func (s *sqlStore) ListPipelines(ctx context.Context, orgID valuer.UUID, signal string) ([]collectorfleettypes.CollectorPipeline, error) {
	var pipelines []collectorfleettypes.CollectorPipeline
	query := s.sqlstore.BunDBCtx(ctx).NewSelect().Model(&pipelines).Where("org_id = ?", orgID).Order("position ASC", "id ASC")
	if signal != "" {
		query = query.Where("signal = ?", signal)
	}
	if err := query.Scan(ctx); err != nil {
		return nil, err
	}
	return pipelines, nil
}

// UpdatePipeline leaves the position alone, which another request may have changed.
func (s *sqlStore) UpdatePipeline(ctx context.Context, pipeline *collectorfleettypes.CollectorPipeline) error {
	result, err := s.sqlstore.BunDBCtx(ctx).NewUpdate().Model(pipeline).ExcludeColumn("position").Where("org_id = ?", pipeline.OrgID).Where("id = ?", pipeline.ID).Exec(ctx)
	if err != nil {
		return s.sqlstore.WrapAlreadyExistsErrf(err, errors.CodeAlreadyExists, "pipeline %q already exists", pipeline.Name)
	}
	return checkPipelineUpdated(result, pipeline)
}

func (s *sqlStore) SwitchPipeline(ctx context.Context, pipeline *collectorfleettypes.CollectorPipeline) error {
	result, err := s.sqlstore.BunDBCtx(ctx).NewUpdate().Model(pipeline).Column("enabled", "updated_by", "updated_at").Where("org_id = ?", pipeline.OrgID).Where("id = ?", pipeline.ID).Exec(ctx)
	if err != nil {
		return err
	}
	return checkPipelineUpdated(result, pipeline)
}

// checkPipelineUpdated finds out that another request deleted the pipeline after it was read.
func checkPipelineUpdated(result sql.Result, pipeline *collectorfleettypes.CollectorPipeline) error {
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated == 0 {
		return errors.NewNotFoundf(errors.CodeNotFound, "pipeline %q not found", pipeline.Name)
	}
	return nil
}

func (s *sqlStore) DeletePipeline(ctx context.Context, orgID, id valuer.UUID) error {
	if _, err := s.GetPipeline(ctx, orgID, id); err != nil {
		return err
	}
	_, err := s.sqlstore.BunDBCtx(ctx).NewDelete().Model((*collectorfleettypes.CollectorPipeline)(nil)).Where("org_id = ?", orgID).Where("id = ?", id).Exec(ctx)
	return err
}

func (s *sqlStore) ReorderPipelines(ctx context.Context, orgID valuer.UUID, signal string, ids []valuer.UUID) error {
	return s.sqlstore.RunInTxCtx(ctx, nil, func(txCtx context.Context) error {
		if err := s.lockPipelineOrder(txCtx, orgID); err != nil {
			return err
		}
		pipelines, err := s.ListPipelines(txCtx, orgID, signal)
		if err != nil {
			return err
		}
		same := len(pipelines) == len(ids)
		for _, pipeline := range pipelines {
			same = same && slices.Contains(ids, pipeline.ID)
		}
		if !same {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "the order must name every %s pipeline once, so load the list again", signal)
		}
		for position, id := range ids {
			if _, err := s.sqlstore.BunDBCtx(txCtx).NewUpdate().Model((*collectorfleettypes.CollectorPipeline)(nil)).Set("position = ?", position).Where("org_id = ?", orgID).Where("id = ?", id).Exec(txCtx); err != nil {
				return err
			}
		}
		return nil
	})
}
