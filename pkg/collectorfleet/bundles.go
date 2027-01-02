package collectorfleet

import (
	"context"
	"net/http"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/http/binding"
	"github.com/SigNoz/signoz/pkg/http/render"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/types/coretypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/gorilla/mux"
)

func (s *sqlStore) CreateBundle(ctx context.Context, bundle *collectorfleettypes.CollectorBundle) error {
	if _, err := s.sqlstore.BunDBCtx(ctx).NewInsert().Model(bundle).Exec(ctx); err != nil {
		return s.sqlstore.WrapAlreadyExistsErrf(err, errors.CodeAlreadyExists, "processor bundle %q already exists", bundle.Name)
	}
	return nil
}

func (s *sqlStore) GetBundle(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorBundle, error) {
	bundle := new(collectorfleettypes.CollectorBundle)
	err := s.sqlstore.BunDBCtx(ctx).NewSelect().
		Model(bundle).
		Where("org_id = ?", orgID).
		Where("id = ?", id).
		Scan(ctx)
	if err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "processor bundle %q not found", id.StringValue())
	}
	return bundle, nil
}

func (s *sqlStore) ListBundles(ctx context.Context, orgID valuer.UUID, signal string) ([]collectorfleettypes.CollectorBundle, error) {
	var bundles []collectorfleettypes.CollectorBundle
	q := s.sqlstore.BunDBCtx(ctx).NewSelect().
		Model(&bundles).
		Where("org_id = ?", orgID)
	if signal != "" {
		q = q.Where("signal = ?", signal)
	}
	if err := q.OrderExpr("created_at DESC, name ASC").Scan(ctx); err != nil {
		return nil, err
	}
	return bundles, nil
}

func (s *sqlStore) CountBundles(ctx context.Context, orgID valuer.UUID, signal string) (int, error) {
	return s.sqlstore.BunDBCtx(ctx).NewSelect().
		Model((*collectorfleettypes.CollectorBundle)(nil)).
		Where("org_id = ?", orgID).
		Where("signal = ?", signal).
		Count(ctx)
}

func (s *sqlStore) DeleteBundle(ctx context.Context, orgID, id valuer.UUID) error {
	res, err := s.sqlstore.BunDBCtx(ctx).NewDelete().
		Model((*collectorfleettypes.CollectorBundle)(nil)).
		Where("org_id = ?", orgID).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return errors.NewNotFoundf(errors.CodeNotFound, "processor bundle %q not found", id.StringValue())
	}
	return nil
}

func (s *service) ListBundles(ctx context.Context, orgID valuer.UUID, signal string) ([]collectorfleettypes.GettableBundle, error) {
	if signal != "" {
		if err := collectorfleettypes.ValidatePipelineSignal(signal); err != nil {
			return nil, err
		}
	}
	rows, err := s.store.ListBundles(ctx, orgID, signal)
	if err != nil {
		return nil, err
	}
	out := make([]collectorfleettypes.GettableBundle, 0, len(rows))
	for _, row := range rows {
		view, err := row.ToGettable()
		if err != nil {
			return nil, err
		}
		out = append(out, view)
	}
	return out, nil
}

func (s *service) CreateBundle(ctx context.Context, orgID valuer.UUID, user string, req *collectorfleettypes.PostableBundle) (*collectorfleettypes.GettableBundle, error) {
	name, desc, stepsJSON, err := collectorfleettypes.ValidateBundle(*req)
	if err != nil {
		return nil, err
	}
	now := s.now()
	row := &collectorfleettypes.CollectorBundle{
		Identifiable:  types.Identifiable{ID: valuer.GenerateUUID()},
		TimeAuditable: types.TimeAuditable{CreatedAt: now, UpdatedAt: now},
		UserAuditable: types.UserAuditable{CreatedBy: user, UpdatedBy: user},
		OrgID:         orgID,
		Signal:        req.Signal,
		Name:          name,
		Description:   desc,
		Steps:         stepsJSON,
	}
	err = s.store.RunInTx(ctx, func(txCtx context.Context) error {
		count, countErr := s.store.CountBundles(txCtx, orgID, req.Signal)
		if countErr != nil {
			return countErr
		}
		if count >= collectorfleettypes.MaxBundlesPerSignal {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "an organization can store at most %d %s bundles", collectorfleettypes.MaxBundlesPerSignal, req.Signal)
		}
		return s.store.CreateBundle(txCtx, row)
	})
	if err != nil {
		return nil, err
	}
	view, err := row.ToGettable()
	if err != nil {
		return nil, err
	}
	return &view, nil
}

func (s *service) DeleteBundle(ctx context.Context, orgID, id valuer.UUID) error {
	return s.store.DeleteBundle(ctx, orgID, id)
}

func (h *handler) ListBundles(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	bundles, err := h.service.ListBundles(ctx, orgID, r.URL.Query().Get("signal"))
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusOK, bundles)
}

func (h *handler) CreateBundle(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorBundle, "", err)
		return
	}
	req := new(collectorfleettypes.PostableBundle)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorBundle, "", err)
		return
	}
	user := ""
	if claims, cErr := authtypes.ClaimsFromContext(ctx); cErr == nil {
		user = claims.Email
	}
	created, err := h.service.CreateBundle(ctx, orgID, user, req)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorBundle, "", err)
		return
	}
	h.auditHTTP(r, http.StatusCreated, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorBundle, created.ID.StringValue(), nil)
	render.Success(rw, http.StatusCreated, created)
}

func (h *handler) DeleteBundle(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorBundle, mux.Vars(r)["id"], err)
		return
	}
	if err := h.service.DeleteBundle(ctx, orgID, id); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorBundle, id.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusNoContent, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorBundle, id.StringValue(), nil)
	render.Success(rw, http.StatusNoContent, nil)
}
