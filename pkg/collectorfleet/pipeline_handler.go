package collectorfleet

import (
	"context"
	"net/http"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/http/binding"
	"github.com/SigNoz/signoz/pkg/http/render"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/types/coretypes"
	"github.com/SigNoz/signoz/pkg/types/pipelinetypes"
	"github.com/gorilla/mux"
)

func (h *handler) ListPipelines(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	pipelines, err := h.service.ListPipelines(ctx, orgID, r.URL.Query().Get("signal"))
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusOK, pipelines)
}

func (h *handler) CreatePipeline(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, "", err)
		return
	}
	claims, err := authtypes.ClaimsFromContext(ctx)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, "", err)
		return
	}
	req := new(collectorfleettypes.PostablePipeline)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, "", err)
		return
	}
	created, err := h.service.CreatePipeline(ctx, orgID, createdBy(claims), req)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, "", err)
		return
	}
	h.auditHTTP(r, http.StatusCreated, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, created.ID.StringValue(), nil)
	render.Success(rw, http.StatusCreated, created)
}

func (h *handler) UpdatePipeline(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, mux.Vars(r)["id"], err)
		return
	}
	claims, err := authtypes.ClaimsFromContext(ctx)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, id.StringValue(), err)
		return
	}
	req := new(collectorfleettypes.UpdatablePipeline)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, id.StringValue(), err)
		return
	}
	updated, err := h.service.UpdatePipeline(ctx, orgID, id, createdBy(claims), req)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, id.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusOK, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, id.StringValue(), nil)
	render.Success(rw, http.StatusOK, updated)
}

func (h *handler) SwitchPipeline(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, mux.Vars(r)["id"], err)
		return
	}
	claims, err := authtypes.ClaimsFromContext(ctx)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, id.StringValue(), err)
		return
	}
	req := new(collectorfleettypes.PipelineSwitch)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, id.StringValue(), err)
		return
	}
	if req.Enabled == nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, id.StringValue(), errors.NewInvalidInputf(errors.CodeInvalidInput, "enabled is required"))
		return
	}
	updated, err := h.service.SwitchPipeline(ctx, orgID, id, createdBy(claims), *req.Enabled)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, id.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusOK, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, id.StringValue(), nil)
	render.Success(rw, http.StatusOK, updated)
}

func (h *handler) DeletePipeline(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, mux.Vars(r)["id"], err)
		return
	}
	if err := h.service.DeletePipeline(ctx, orgID, id); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, id.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusNoContent, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, id.StringValue(), nil)
	render.Success(rw, http.StatusNoContent, nil)
}

func (h *handler) ReorderPipelines(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, "", err)
		return
	}
	req := new(collectorfleettypes.PipelineOrder)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, "", err)
		return
	}
	if err := h.service.ReorderPipelines(ctx, orgID, req); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, req.Signal, err)
		return
	}
	h.auditHTTP(r, http.StatusNoContent, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorPipeline, req.Signal, nil)
	render.Success(rw, http.StatusNoContent, nil)
}

func (h *handler) ConvertLogPipelines(rw http.ResponseWriter, r *http.Request) {
	req := new(pipelinetypes.PostablePipelines)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusOK, collectorfleettypes.ConvertLogPipelines(*req))
}
