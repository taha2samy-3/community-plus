package collectorfleet

import (
	"archive/tar"
	"bytes"
	"context"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/SigNoz/signoz/pkg/auditor"
	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/http/binding"
	"github.com/SigNoz/signoz/pkg/http/render"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/types/coretypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/gorilla/mux"
)

type yamlVisibilityKey struct{}
type adminAccessKey struct{}

// ContextWithCanViewYAML marks whether the caller may view rendered collector YAML.
// Viewers cannot see YAML; Editors and Admins can.
func ContextWithCanViewYAML(ctx context.Context, allowed bool) context.Context {
	return context.WithValue(ctx, yamlVisibilityKey{}, allowed)
}

func canViewYAML(ctx context.Context) bool {
	allowed, ok := ctx.Value(yamlVisibilityKey{}).(bool)
	return ok && allowed
}

// ContextWithIsAdmin marks whether the caller holds the signoz-admin role.
func ContextWithIsAdmin(ctx context.Context, isAdmin bool) context.Context {
	return context.WithValue(ctx, adminAccessKey{}, isAdmin)
}

func isAdminInContext(ctx context.Context) bool {
	allowed, ok := ctx.Value(adminAccessKey{}).(bool)
	return ok && allowed
}

type Handler interface {
	ListClusters(http.ResponseWriter, *http.Request)
	CreateCluster(http.ResponseWriter, *http.Request)
	GetCluster(http.ResponseWriter, *http.Request)
	GetClusterSupportBundle(http.ResponseWriter, *http.Request)
	UpdateCluster(http.ResponseWriter, *http.Request)
	UpdateClusterOptions(http.ResponseWriter, *http.Request)
	UpdateClusterDelivery(http.ResponseWriter, *http.Request)
	DeleteCluster(http.ResponseWriter, *http.Request)
	DeleteCollectorInstance(http.ResponseWriter, *http.Request)
	RestartCollector(http.ResponseWriter, *http.Request)
	RotateClusterToken(http.ResponseWriter, *http.Request)
	ApplyClusterConfig(http.ResponseWriter, *http.Request)
	ListClusterVersions(http.ResponseWriter, *http.Request)
	GetClusterChanges(http.ResponseWriter, *http.Request)
	CheckRestorePreflight(http.ResponseWriter, *http.Request)
	CreateOrRestoreClusterVersion(http.ResponseWriter, *http.Request)
	PauseRollout(http.ResponseWriter, *http.Request)
	ResumeRollout(http.ResponseWriter, *http.Request)
	ContinueRolloutStage(http.ResponseWriter, *http.Request)
	AbortRollout(http.ResponseWriter, *http.Request)

	ListSources(http.ResponseWriter, *http.Request)
	GetSource(http.ResponseWriter, *http.Request)
	CreateSource(http.ResponseWriter, *http.Request)
	UpdateSource(http.ResponseWriter, *http.Request)
	DeleteSource(http.ResponseWriter, *http.Request)
	PreviewSource(http.ResponseWriter, *http.Request)
	GetSourceStatus(http.ResponseWriter, *http.Request)
	GetTelemetry(http.ResponseWriter, *http.Request)
	InstallScript(http.ResponseWriter, *http.Request)
	PreviewPipeline(signal string, rw http.ResponseWriter, r *http.Request)

	ListPipelines(http.ResponseWriter, *http.Request)
	CreatePipeline(http.ResponseWriter, *http.Request)
	UpdatePipeline(http.ResponseWriter, *http.Request)
	SwitchPipeline(http.ResponseWriter, *http.Request)
	DeletePipeline(http.ResponseWriter, *http.Request)
	ReorderPipelines(http.ResponseWriter, *http.Request)
	ConvertLogPipelines(http.ResponseWriter, *http.Request)

	ExportSettings(http.ResponseWriter, *http.Request)
	ImportSettings(http.ResponseWriter, *http.Request)

	ListSecrets(http.ResponseWriter, *http.Request)
	CreateSecret(http.ResponseWriter, *http.Request)
	ReplaceSecret(http.ResponseWriter, *http.Request)
	DeleteSecret(http.ResponseWriter, *http.Request)
	FetchClusterSecrets(http.ResponseWriter, *http.Request)

	ListSnapshots(http.ResponseWriter, *http.Request)
	GetSnapshot(http.ResponseWriter, *http.Request)
	CreateSnapshot(http.ResponseWriter, *http.Request)
	DeleteSnapshot(http.ResponseWriter, *http.Request)

	ListBundles(http.ResponseWriter, *http.Request)
	CreateBundle(http.ResponseWriter, *http.Request)
	DeleteBundle(http.ResponseWriter, *http.Request)
}

type handler struct {
	service Service
	auditor auditor.Auditor
}

func NewHandler(service Service) Handler {
	return &handler{service: service}
}

func NewHandlerWithAuditor(service Service, a auditor.Auditor) Handler {
	return &handler{service: service, auditor: a}
}

func (h *handler) ListClusters(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	clusters, err := h.service.ListClusters(ctx, orgID)
	if err != nil {
		render.Error(rw, err)
		return
	}
	if !canViewYAML(ctx) {
		for i := range clusters {
			collectorfleettypes.RedactDeliveryHeaders(&clusters[i])
		}
	}
	render.Success(rw, http.StatusOK, clusters)
}

func (h *handler) CreateCluster(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, "", err)
		return
	}
	req := new(collectorfleettypes.PostableCluster)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, "", err)
		return
	}
	created, err := h.service.CreateCluster(ctx, orgID, req)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, "", err)
		return
	}
	h.auditHTTP(r, http.StatusCreated, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, created.ID.StringValue(), nil)
	rw.Header().Set("Cache-Control", "no-store")
	render.Success(rw, http.StatusCreated, created)
}

func (h *handler) GetCluster(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	cluster, err := h.service.GetCluster(ctx, orgID, clusterID)
	if err != nil {
		render.Error(rw, err)
		return
	}
	if !canViewYAML(ctx) {
		collectorfleettypes.RedactDeliveryHeaders(cluster)
		for i := range cluster.Collectors {
			cluster.Collectors[i].EffectiveYAML = ""
		}
	}
	render.Success(rw, http.StatusOK, cluster)
}

func (h *handler) UpdateCluster(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, mux.Vars(r)["id"], err)
		return
	}
	req := new(collectorfleettypes.UpdatableCluster)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), err)
		return
	}
	updated, err := h.service.UpdateCluster(ctx, orgID, clusterID, req)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusOK, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), nil)
	render.Success(rw, http.StatusOK, updated)
}

func (h *handler) DeleteCluster(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, mux.Vars(r)["id"], err)
		return
	}
	if err := h.service.DeleteCluster(ctx, orgID, clusterID); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusNoContent, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), nil)
	render.Success(rw, http.StatusNoContent, nil)
}

func (h *handler) DeleteCollectorInstance(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	uid := mux.Vars(r)["uid"]
	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, uid, err)
		return
	}
	if uid == "" {
		h.renderErrorAndAudit(rw, r, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), errors.NewInvalidInputf(errors.CodeInvalidInput, "collector uid is required"))
		return
	}
	if err := h.service.DeleteCollectorInstance(ctx, orgID, clusterID, uid); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, uid, err)
		return
	}
	h.auditHTTP(r, http.StatusNoContent, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, uid, nil)
	render.Success(rw, http.StatusNoContent, nil)
}

func (h *handler) RotateClusterToken(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryAccessControl, resourceCollectorCluster, mux.Vars(r)["id"], err)
		return
	}
	req := new(collectorfleettypes.RotateTokenRequest)
	if r.Body != nil && r.ContentLength != 0 {
		if err := binding.JSON.BindBody(r.Body, req); err != nil {
			h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryAccessControl, resourceCollectorCluster, clusterID.StringValue(), err)
			return
		}
	}
	rotated, err := h.service.RotateClusterTokenWithGrace(ctx, orgID, clusterID, req.GraceHours)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryAccessControl, resourceCollectorCluster, clusterID.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusOK, coretypes.VerbUpdate, coretypes.ActionCategoryAccessControl, resourceCollectorCluster, clusterID.StringValue(), nil)
	rw.Header().Set("Cache-Control", "no-store")
	render.Success(rw, http.StatusOK, rotated)
}

func (h *handler) UpdateClusterOptions(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, mux.Vars(r)["id"], err)
		return
	}
	req := new(collectorfleettypes.ClusterOptionsPayload)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), err)
		return
	}
	updated, err := h.service.UpdateClusterOptions(ctx, orgID, clusterID, req)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusOK, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), nil)
	render.Success(rw, http.StatusOK, updated)
}

func (h *handler) UpdateClusterDelivery(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, mux.Vars(r)["id"], err)
		return
	}
	req := new(collectorfleettypes.ClusterDeliveryPayload)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), err)
		return
	}
	updated, err := h.service.UpdateClusterDelivery(ctx, orgID, clusterID, req)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusOK, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), nil)
	render.Success(rw, http.StatusOK, updated)
}

func (h *handler) RestartCollector(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	uid := mux.Vars(r)["uid"]
	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, uid, err)
		return
	}
	if uid == "" {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), errors.NewInvalidInputf(errors.CodeInvalidInput, "collector uid is required"))
		return
	}
	if err := h.service.RestartCollector(ctx, orgID, clusterID, uid); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, uid, err)
		return
	}
	h.auditHTTP(r, http.StatusAccepted, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, uid, nil)
	render.Success(rw, http.StatusAccepted, map[string]string{"status": "restart_requested"})
}

func (h *handler) CheckRestorePreflight(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	version, err := strconv.Atoi(mux.Vars(r)["version"])
	if err != nil || version < 1 {
		render.Error(rw, errors.NewInvalidInputf(errors.CodeInvalidInput, "version must be a number from 1"))
		return
	}
	res, err := h.service.CheckRestorePreflight(ctx, orgID, clusterID, version)
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusOK, res)
}

func (h *handler) PauseRollout(rw http.ResponseWriter, r *http.Request) {
	h.handleRolloutAction(rw, r, h.service.PauseRollout)
}

func (h *handler) ResumeRollout(rw http.ResponseWriter, r *http.Request) {
	h.handleRolloutAction(rw, r, h.service.ResumeRollout)
}

func (h *handler) ContinueRolloutStage(rw http.ResponseWriter, r *http.Request) {
	h.handleRolloutAction(rw, r, h.service.ContinueRolloutStage)
}

func (h *handler) AbortRollout(rw http.ResponseWriter, r *http.Request) {
	h.handleRolloutAction(rw, r, h.service.AbortRollout)
}

func (h *handler) handleRolloutAction(
	rw http.ResponseWriter,
	r *http.Request,
	fn func(ctx context.Context, orgID, clusterID valuer.UUID) (*collectorfleettypes.GettableCluster, error),
) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, mux.Vars(r)["id"], err)
		return
	}
	updated, err := fn(ctx, orgID, clusterID)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusOK, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), nil)
	render.Success(rw, http.StatusOK, updated)
}

func (h *handler) ApplyClusterConfig(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, mux.Vars(r)["id"], err)
		return
	}
	claims, err := authtypes.ClaimsFromContext(ctx)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), err)
		return
	}
	ver, err := h.service.ApplyReviewedConfig(ctx, orgID, createdBy(claims), clusterID, r.URL.Query().Get("revision"))
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusCreated, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), nil)
	render.Success(rw, http.StatusCreated, ver)
}

func (h *handler) ListClusterVersions(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	versions, err := h.service.ListClusterVersions(ctx, orgID, clusterID)
	if err != nil {
		render.Error(rw, err)
		return
	}
	if !canViewYAML(ctx) {
		for i := range versions {
			versions[i].YAML = ""
		}
	}
	render.Success(rw, http.StatusOK, versions)
}

func (h *handler) GetClusterChanges(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	version := 0
	if raw := r.URL.Query().Get("version"); raw != "" {
		if version, err = strconv.Atoi(raw); err != nil || version < 1 {
			render.Error(rw, errors.NewInvalidInputf(errors.CodeInvalidInput, "version must be a number from 1"))
			return
		}
	}
	changes, err := h.service.GetClusterChanges(ctx, orgID, clusterID, version)
	if err != nil {
		render.Error(rw, err)
		return
	}
	if !canViewYAML(ctx) {
		changes.FromYAML, changes.ToYAML = "", ""
	}
	render.Success(rw, http.StatusOK, changes)
}

func (h *handler) CreateOrRestoreClusterVersion(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, mux.Vars(r)["id"], err)
		return
	}
	claims, err := authtypes.ClaimsFromContext(ctx)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), err)
		return
	}
	req := new(collectorfleettypes.RestoreVersionRequest)
	if r.Body != nil && r.ContentLength != 0 {
		if err := binding.JSON.BindBody(r.Body, req); err != nil {
			h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), err)
			return
		}
	}
	var ver *collectorfleettypes.GettableConfigVersion
	if req.Version > 0 {
		ver, err = h.service.RestoreClusterVersion(ctx, orgID, createdBy(claims), clusterID, req.Version)
	} else {
		ver, err = h.service.ApplyClusterConfig(ctx, orgID, createdBy(claims), clusterID)
	}
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusCreated, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorCluster, clusterID.StringValue(), nil)
	render.Success(rw, http.StatusCreated, ver)
}

func (h *handler) ListSources(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	sources, err := h.service.ListSources(ctx, orgID)
	if err != nil {
		render.Error(rw, err)
		return
	}
	if !canViewYAML(ctx) {
		for i := range sources {
			sources[i].YAML = ""
		}
	}
	render.Success(rw, http.StatusOK, sources)
}

func (h *handler) GetSource(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	src, err := h.service.GetSource(ctx, orgID, id)
	if err != nil {
		render.Error(rw, err)
		return
	}
	if !canViewYAML(ctx) {
		src.YAML = ""
	}
	render.Success(rw, http.StatusOK, src)
}

func (h *handler) CreateSource(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorSource, "", err)
		return
	}
	req := new(collectorfleettypes.PostableSource)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorSource, "", err)
		return
	}
	created, err := h.service.CreateSource(ctx, orgID, req)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorSource, "", err)
		return
	}
	h.auditHTTP(r, http.StatusCreated, coretypes.VerbCreate, coretypes.ActionCategoryConfigurationChange, resourceCollectorSource, created.ID.StringValue(), nil)
	render.Success(rw, http.StatusCreated, created)
}

func (h *handler) UpdateSource(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorSource, mux.Vars(r)["id"], err)
		return
	}
	req := new(collectorfleettypes.UpdatableSource)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorSource, id.StringValue(), err)
		return
	}
	updated, err := h.service.UpdateSource(ctx, orgID, id, req)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorSource, id.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusOK, coretypes.VerbUpdate, coretypes.ActionCategoryConfigurationChange, resourceCollectorSource, id.StringValue(), nil)
	render.Success(rw, http.StatusOK, updated)
}

func (h *handler) DeleteSource(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorSource, mux.Vars(r)["id"], err)
		return
	}
	if err := h.service.DeleteSource(ctx, orgID, id); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorSource, id.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusNoContent, coretypes.VerbDelete, coretypes.ActionCategoryConfigurationChange, resourceCollectorSource, id.StringValue(), nil)
	render.Success(rw, http.StatusNoContent, nil)
}

func (h *handler) PreviewSource(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	req := new(collectorfleettypes.PreviewSourceRequest)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		render.Error(rw, err)
		return
	}
	preview := h.service.PreviewSource(ctx, orgID, req)
	render.Success(rw, http.StatusOK, preview)
}

func (h *handler) GetSourceStatus(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		render.Error(rw, err)
		return
	}
	status, err := h.service.GetSourceStatus(ctx, orgID, id, r.URL.Query().Get("window"), r.URL.Query().Get("cluster"))
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusOK, status)
}

func (h *handler) GetTelemetry(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	query := r.URL.Query()
	telemetry, err := h.service.GetTelemetry(ctx, orgID, collectorfleettypes.TelemetryParams{
		Window: query.Get("window"), Cluster: query.Get("cluster"), Collector: query.Get("collector"),
	})
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusOK, telemetry)
}

func (h *handler) PreviewPipeline(signal string, rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	req := new(collectorfleettypes.PreviewRequest)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		render.Error(rw, err)
		return
	}
	if req.SnapshotID != "" && !isAdminInContext(ctx) {
		render.Error(rw, errors.NewForbiddenf(errors.CodeForbidden, "only admins can preview saved snapshot recordings"))
		return
	}
	resp, err := h.service.PreviewPipeline(ctx, orgID, signal, req)
	if err != nil {
		render.Error(rw, err)
		return
	}
	if !canViewYAML(ctx) {
		resp.GeneratedYAML = ""
	}
	render.Success(rw, http.StatusOK, resp)
}

func (h *handler) ListSecrets(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		render.Error(rw, err)
		return
	}
	secrets, err := h.service.ListSecrets(ctx, orgID)
	if err != nil {
		render.Error(rw, err)
		return
	}
	render.Success(rw, http.StatusOK, secrets)
}

func (h *handler) CreateSecret(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryAccessControl, resourceCollectorSecret, "", err)
		return
	}
	req := new(collectorfleettypes.PostableSecret)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryAccessControl, resourceCollectorSecret, "", err)
		return
	}
	created, err := h.service.CreateSecret(ctx, orgID, req)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbCreate, coretypes.ActionCategoryAccessControl, resourceCollectorSecret, "", err)
		return
	}
	h.auditHTTP(r, http.StatusCreated, coretypes.VerbCreate, coretypes.ActionCategoryAccessControl, resourceCollectorSecret, created.ID.StringValue(), nil)
	rw.Header().Set("Cache-Control", "no-store")
	render.Success(rw, http.StatusCreated, created)
}

func (h *handler) ReplaceSecret(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryAccessControl, resourceCollectorSecret, mux.Vars(r)["id"], err)
		return
	}
	req := new(collectorfleettypes.UpdatableSecret)
	if err := binding.JSON.BindBody(r.Body, req); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryAccessControl, resourceCollectorSecret, id.StringValue(), err)
		return
	}
	updated, err := h.service.ReplaceSecret(ctx, orgID, id, req)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbUpdate, coretypes.ActionCategoryAccessControl, resourceCollectorSecret, id.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusOK, coretypes.VerbUpdate, coretypes.ActionCategoryAccessControl, resourceCollectorSecret, id.StringValue(), nil)
	rw.Header().Set("Cache-Control", "no-store")
	render.Success(rw, http.StatusOK, updated)
}

func (h *handler) DeleteSecret(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgID, id, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbDelete, coretypes.ActionCategoryAccessControl, resourceCollectorSecret, mux.Vars(r)["id"], err)
		return
	}
	if err := h.service.DeleteSecret(ctx, orgID, id); err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbDelete, coretypes.ActionCategoryAccessControl, resourceCollectorSecret, id.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusNoContent, coretypes.VerbDelete, coretypes.ActionCategoryAccessControl, resourceCollectorSecret, id.StringValue(), nil)
	render.Success(rw, http.StatusNoContent, nil)
}

func (h *handler) FetchClusterSecrets(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	bundle, err := h.service.FetchClusterSecrets(ctx, r.Header.Get("Authorization"))
	if err != nil {
		if errors.Ast(err, errors.TypeUnauthenticated) {
			h.auditHTTP(r, http.StatusUnauthorized, coretypes.VerbUpdate, coretypes.ActionCategoryAccessControl, resourceCollectorCluster, "", err)
		}
		render.Error(rw, err)
		return
	}
	rw.Header().Set("Cache-Control", "no-store")
	if r.URL.Query().Get("format") == "tar" {
		writeSecretsTar(rw, bundle.Secrets)
		return
	}
	render.Success(rw, http.StatusOK, bundle)
}

// writeSecretsTar lets a collector container store the files with wget and tar alone.
func writeSecretsTar(rw http.ResponseWriter, secrets map[string]string) {
	names := make([]string, 0, len(secrets))
	for name := range secrets {
		names = append(names, name)
	}
	sort.Strings(names)
	var buf bytes.Buffer
	archive := tar.NewWriter(&buf)
	for _, name := range names {
		value := secrets[name]
		header := &tar.Header{Name: name, Mode: 0o600, Size: int64(len(value))}
		if err := archive.WriteHeader(header); err != nil {
			render.Error(rw, errors.WrapInternalf(err, errors.CodeInternal, "failed to pack secrets"))
			return
		}
		if _, err := archive.Write([]byte(value)); err != nil {
			render.Error(rw, errors.WrapInternalf(err, errors.CodeInternal, "failed to pack secrets"))
			return
		}
	}
	if err := archive.Close(); err != nil {
		render.Error(rw, errors.WrapInternalf(err, errors.CodeInternal, "failed to pack secrets"))
		return
	}
	rw.Header().Set("Content-Type", "application/x-tar")
	_, _ = rw.Write(buf.Bytes())
}

func createdBy(claims authtypes.Claims) string {
	if claims.Email != "" {
		return claims.Email
	}
	return claims.IdentityID()
}

func orgIDFromContext(ctx context.Context) (valuer.UUID, error) {
	claims, err := authtypes.ClaimsFromContext(ctx)
	if err != nil {
		return valuer.UUID{}, err
	}
	return valuer.NewUUID(claims.OrgID)
}

func orgAndClusterID(ctx context.Context, r *http.Request) (valuer.UUID, valuer.UUID, error) {
	orgID, err := orgIDFromContext(ctx)
	if err != nil {
		return valuer.UUID{}, valuer.UUID{}, err
	}
	clusterID, err := valuer.NewUUID(mux.Vars(r)["id"])
	if err != nil {
		return valuer.UUID{}, valuer.UUID{}, err
	}
	return orgID, clusterID, nil
}
