package collectorfleet

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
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

func (s *sqlStore) CreateSnapshot(ctx context.Context, snapshot *collectorfleettypes.CollectorSnapshot) error {
	_, err := s.sqlstore.BunDBCtx(ctx).NewInsert().Model(snapshot).Exec(ctx)
	if err != nil {
		return s.sqlstore.WrapAlreadyExistsErrf(err, errors.CodeAlreadyExists, "snapshot recording %q already exists", snapshot.Name)
	}
	return nil
}

func (s *sqlStore) GetSnapshot(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.CollectorSnapshot, error) {
	snapshot := new(collectorfleettypes.CollectorSnapshot)
	err := s.sqlstore.BunDBCtx(ctx).NewSelect().
		Model(snapshot).
		Where("org_id = ?", orgID).
		Where("id = ?", id).
		Scan(ctx)
	if err != nil {
		return nil, s.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "snapshot recording %q not found", id.StringValue())
	}
	return snapshot, nil
}

func (s *sqlStore) ListSnapshots(ctx context.Context, orgID valuer.UUID, signal string) ([]collectorfleettypes.CollectorSnapshot, error) {
	var snapshots []collectorfleettypes.CollectorSnapshot
	q := s.sqlstore.BunDBCtx(ctx).NewSelect().
		Model(&snapshots).
		Column("id", "org_id", "signal", "name", "sample_count", "created_by", "updated_by", "created_at", "updated_at").
		Where("org_id = ?", orgID)
	if signal != "" {
		q = q.Where("signal = ?", signal)
	}
	if err := q.OrderExpr("created_at DESC, name ASC").Scan(ctx); err != nil {
		return nil, err
	}
	return snapshots, nil
}

func (s *sqlStore) CountSnapshots(ctx context.Context, orgID valuer.UUID, signal string) (int, error) {
	return s.sqlstore.BunDBCtx(ctx).NewSelect().
		Model((*collectorfleettypes.CollectorSnapshot)(nil)).
		Where("org_id = ?", orgID).
		Where("signal = ?", signal).
		Count(ctx)
}

func (s *sqlStore) DeleteSnapshot(ctx context.Context, orgID, id valuer.UUID) error {
	res, err := s.sqlstore.BunDBCtx(ctx).NewDelete().
		Model((*collectorfleettypes.CollectorSnapshot)(nil)).
		Where("org_id = ?", orgID).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return errors.NewNotFoundf(errors.CodeNotFound, "snapshot recording %q not found", id.StringValue())
	}
	return nil
}

func toGettableSnapshot(snap collectorfleettypes.CollectorSnapshot) collectorfleettypes.GettableSnapshot {
	return collectorfleettypes.GettableSnapshot{
		ID:          snap.ID,
		Signal:      snap.Signal,
		Name:        snap.Name,
		SampleCount: snap.SampleCount,
		CreatedBy:   snap.CreatedBy,
		CreatedAt:   snap.CreatedAt,
	}
}

func (s *service) ListSnapshots(ctx context.Context, orgID valuer.UUID, signal string) ([]collectorfleettypes.GettableSnapshot, error) {
	if signal != "" {
		if err := collectorfleettypes.ValidatePipelineSignal(signal); err != nil {
			return nil, err
		}
	}
	rows, err := s.store.ListSnapshots(ctx, orgID, signal)
	if err != nil {
		return nil, err
	}
	out := make([]collectorfleettypes.GettableSnapshot, len(rows))
	for i, row := range rows {
		out[i] = toGettableSnapshot(row)
	}
	return out, nil
}

func (s *service) GetSnapshot(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.GettableSnapshotWithSamples, error) {
	row, err := s.store.GetSnapshot(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	records, err := s.decryptSnapshotRecords(row.Ciphertext)
	if err != nil {
		return nil, err
	}
	return &collectorfleettypes.GettableSnapshotWithSamples{
		GettableSnapshot: toGettableSnapshot(*row),
		Samples:          records,
	}, nil
}

func (s *service) CreateSnapshot(ctx context.Context, orgID valuer.UUID, user string, req *collectorfleettypes.PostableSnapshot) (*collectorfleettypes.GettableSnapshot, error) {
	if err := collectorfleettypes.ValidatePipelineSignal(req.Signal); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > collectorfleettypes.MaxSnapshotNameLength {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "name must have 1 to %d characters", collectorfleettypes.MaxSnapshotNameLength)
	}
	if len(req.Samples) == 0 {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "a snapshot recording must contain at least 1 sample")
	}
	samples := req.Samples
	if len(samples) > collectorfleettypes.MaxPreviewSamples {
		samples = samples[:collectorfleettypes.MaxPreviewSamples]
	}
	payload, err := json.Marshal(samples)
	if err != nil {
		return nil, errors.WrapInternalf(err, errors.CodeInternal, "failed to encode snapshot samples")
	}
	if len(payload) > collectorfleettypes.MaxSnapshotPayload {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "snapshot recording exceeds the %d MB size limit", collectorfleettypes.MaxSnapshotPayload>>20)
	}

	s.mu.RLock()
	cipher := s.cipher
	s.mu.RUnlock()
	ciphertext, err := cipher.Encrypt(string(payload))
	if err != nil {
		return nil, err
	}

	now := s.now()
	row := &collectorfleettypes.CollectorSnapshot{
		Identifiable:  types.Identifiable{ID: valuer.GenerateUUID()},
		TimeAuditable: types.TimeAuditable{CreatedAt: now, UpdatedAt: now},
		UserAuditable: types.UserAuditable{CreatedBy: user, UpdatedBy: user},
		OrgID:         orgID,
		Signal:        req.Signal,
		Name:          name,
		SampleCount:   len(samples),
		Ciphertext:    ciphertext,
	}
	err = s.store.RunInTx(ctx, func(txCtx context.Context) error {
		count, countErr := s.store.CountSnapshots(txCtx, orgID, req.Signal)
		if countErr != nil {
			return countErr
		}
		if count >= collectorfleettypes.MaxSnapshotsPerSignal {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "an organization can store at most %d %s snapshots", collectorfleettypes.MaxSnapshotsPerSignal, req.Signal)
		}
		return s.store.CreateSnapshot(txCtx, row)
	})
	if err != nil {
		return nil, err
	}
	created := toGettableSnapshot(*row)
	return &created, nil
}

func (s *service) DeleteSnapshot(ctx context.Context, orgID, id valuer.UUID) error {
	return s.store.DeleteSnapshot(ctx, orgID, id)
}

func (s *service) decryptSnapshotRecords(ciphertext string) ([]collectorfleettypes.Record, error) {
	s.mu.RLock()
	cipher := s.cipher
	s.mu.RUnlock()
	plaintext, err := cipher.Decrypt(ciphertext)
	if err != nil {
		return nil, err
	}
	var records []collectorfleettypes.Record
	if err := json.Unmarshal([]byte(plaintext), &records); err != nil {
		return nil, errors.WrapInternalf(err, errors.CodeInternal, "failed to decode snapshot samples")
	}
	return records, nil
}

func (s *service) loadSnapshotPreviewData(ctx context.Context, orgID valuer.UUID, signal, rawID, search string) (collectorfleettypes.PreviewData, error) {
	id, err := valuer.NewUUID(rawID)
	if err != nil {
		return collectorfleettypes.PreviewData{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "invalid snapshotId %q", rawID)
	}
	row, err := s.store.GetSnapshot(ctx, orgID, id)
	if err != nil {
		return collectorfleettypes.PreviewData{}, err
	}
	if row.Signal != signal {
		return collectorfleettypes.PreviewData{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "snapshot %q is for %s, not %s", row.Name, row.Signal, signal)
	}
	records, err := s.decryptSnapshotRecords(row.Ciphertext)
	if err != nil {
		return collectorfleettypes.PreviewData{}, err
	}
	if trimmed := strings.TrimSpace(search); trimmed != "" {
		filter, parseErr := collectorfleettypes.ParseFilter(signal, trimmed)
		if parseErr != nil {
			return collectorfleettypes.PreviewData{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "search: %v", parseErr)
		}
		records = slices.DeleteFunc(records, func(rec collectorfleettypes.Record) bool {
			return !filter.Matches(rec)
		})
	}
	return collectorfleettypes.PreviewData{
		Source:  collectorfleettypes.SampleSourceSnapshot,
		Records: records,
	}, nil
}

func (h *handler) ListSnapshots(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	snapshots, err := h.service.ListSnapshots(ctx, orgID, r.URL.Query().Get("signal"))
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusOK, snapshots)
}

func (h *handler) GetSnapshot(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	snapshot, err := h.service.GetSnapshot(ctx, orgID, id)
	if err != nil {
		render.Error(rw, err)
		return
	}
	rw.Header().Set("Cache-Control", "no-store")
	render.Success(rw, http.StatusOK, snapshot)
}

func (h *handler) CreateSnapshot(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorSnapshot, "", err)
		return
	}
	claims, err := authtypes.ClaimsFromContext(ctx)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorSnapshot, "", err)
		return
	}
	req := new(collectorfleettypes.PostableSnapshot)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorSnapshot, "", err)
		return
	}
	created, err := h.service.CreateSnapshot(ctx, orgID, createdBy(claims), req)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorSnapshot, "", err)
		return
	}
	h.auditHTTP(r, http.StatusCreated, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorSnapshot, created.ID.StringValue(), nil)
	render.Success(rw, http.StatusCreated, created)
}

func (h *handler) DeleteSnapshot(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorSnapshot, mux.Vars(r)["id"], err)
		return
	}
	if err := h.service.DeleteSnapshot(ctx, orgID, id); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorSnapshot, id.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusNoContent, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorSnapshot, id.StringValue(), nil)
	render.Success(rw, http.StatusNoContent, nil)
}
