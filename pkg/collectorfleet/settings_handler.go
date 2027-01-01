package collectorfleet

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/http/binding"
	"github.com/SigNoz/signoz/pkg/http/render"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/types/coretypes"
)

// maxImportBodySize fits the largest file with every byte escaped, and 1 MB of other fields.
const maxImportBodySize = 6*collectorfleettypes.MaxSettingsFileSize + 1<<20

func (h *handler) ExportSettings(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	exported, err := h.service.ExportSettings(ctx, orgID, r.URL.Query().Get("signal"))
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusOK, exported)
}

func (h *handler) ImportSettings(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	claims, err := authtypes.ClaimsFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(rw, r.Body, maxImportBodySize))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			err = errors.NewInvalidInputf(errors.CodeInvalidInput, "the request is larger than %d MB", tooLarge.Limit>>20)
		}
		render.Error(rw, err)
		return
	}
	req := new(collectorfleettypes.SettingsImportRequest)
	if err := binding.JSON.BindBody(bytes.NewReader(body), req); err != nil {
		render.Error(rw, err)
		return
	}
	// The binding ignores what follows the first value.
	if !json.Valid(body) {
		render.Error(rw, errors.NewInvalidInputf(errors.CodeInvalidInput, "the request must be a single JSON object"))
		return
	}
	result, err := h.service.ImportSettings(ctx, orgID, createdBy(claims), req)
	if err != nil {
		if !req.DryRun {
			h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorSettings, orgID.StringValue(), err)
			return
		}
		render.Error(rw, err)
		return
	}
	if !req.DryRun {
		h.auditHTTP(r, http.StatusOK, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorSettings, orgID.StringValue(), nil)
	}
	render.Success(rw, http.StatusOK, result)
}
