package signozapiserver

import (
	"encoding/json"
	"net/http"

	"github.com/SigNoz/signoz/pkg/collectorfleet"
	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/http/handler"
	"github.com/SigNoz/signoz/pkg/querybuilder"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/types/coretypes"
	"github.com/SigNoz/signoz/pkg/types/pipelinetypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/gorilla/mux"
)

func (provider *provider) withCollectorYAMLVisibility(next http.HandlerFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, req *http.Request) {
		ctx := req.Context()
		allowYAML := false
		isAdmin := false
		if claims, err := authtypes.ClaimsFromContext(ctx); err == nil {
			adminSelectors := []coretypes.Selector{
				coretypes.TypeRole.MustSelector(authtypes.SigNozAdminRoleName),
			}
			if err := provider.authzService.CheckWithTupleCreation(
				ctx,
				claims,
				valuer.MustNewUUID(claims.OrgID),
				authtypes.Relation{Verb: coretypes.VerbAssignee},
				coretypes.NewResourceRole(),
				adminSelectors,
				adminSelectors,
			); err == nil {
				isAdmin = true
				allowYAML = true
			} else {
				editorSelectors := []coretypes.Selector{
					coretypes.TypeRole.MustSelector(authtypes.SigNozEditorRoleName),
				}
				if err := provider.authzService.CheckWithTupleCreation(
					ctx,
					claims,
					valuer.MustNewUUID(claims.OrgID),
					authtypes.Relation{Verb: coretypes.VerbAssignee},
					coretypes.NewResourceRole(),
					editorSelectors,
					editorSelectors,
				); err == nil {
					allowYAML = true
				}
			}
		}
		ctx = collectorfleet.ContextWithCanViewYAML(ctx, allowYAML)
		ctx = collectorfleet.ContextWithIsAdmin(ctx, isAdmin)
		next(rw, req.WithContext(ctx))
	}
}

func (provider *provider) addCollectorFleetRoutes(router *mux.Router) error {
	if provider.collectorFleetHandler == nil {
		return nil
	}

	if err := router.Handle("/api/v1/collectors/clusters", handler.New(
		provider.authzMiddleware.ViewAccess(provider.withCollectorYAMLVisibility(provider.collectorFleetHandler.ListClusters)),
		handler.OpenAPIDef{
			ID:                  "ListCollectorClusters",
			Tags:                []string{"collectors"},
			Summary:             "List collector clusters",
			Description:         "Returns collector clusters and their live state for the organization.",
			Response:            new([]collectorfleettypes.GettableCluster),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.CreateCluster),
		handler.OpenAPIDef{
			ID:                  "CreateCollectorCluster",
			Tags:                []string{"collectors"},
			Summary:             "Create collector cluster",
			Description:         "Creates a collector cluster and returns its OpAMP bearer token once.",
			Request:             new(collectorfleettypes.PostableCluster),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableClusterWithToken),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusCreated,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}", handler.New(
		provider.authzMiddleware.ViewAccess(provider.withCollectorYAMLVisibility(provider.collectorFleetHandler.GetCluster)),
		handler.OpenAPIDef{
			ID:                  "GetCollectorCluster",
			Tags:                []string{"collectors"},
			Summary:             "Get collector cluster",
			Description:         "Returns one collector cluster and its collector instances. Effective YAML is omitted for viewers.",
			Response:            new(collectorfleettypes.GettableCluster),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}/support-bundle", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.GetClusterSupportBundle),
		handler.OpenAPIDef{
			ID:                  "GetCollectorClusterSupportBundle",
			Tags:                []string{"collectors"},
			Summary:             "Download redacted collector cluster support bundle",
			Description:         "Returns a redacted diagnostic bundle for a cluster including collector status, sources, pipelines, recent versions, and secret references without secret values or headers.",
			Response:            new(collectorfleettypes.SupportBundle),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.UpdateCluster),
		handler.OpenAPIDef{
			ID:                  "UpdateCollectorCluster",
			Tags:                []string{"collectors"},
			Summary:             "Update collector cluster",
			Description:         "Updates a collector cluster's name and data endpoint.",
			Request:             new(collectorfleettypes.UpdatableCluster),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableCluster),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPut).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.DeleteCluster),
		handler.OpenAPIDef{
			ID:                "DeleteCollectorCluster",
			Tags:              []string{"collectors"},
			Summary:           "Delete collector cluster",
			Description:       "Deletes a collector cluster and disconnects its active collectors.",
			SuccessStatusCode: http.StatusNoContent,
			ErrorStatusCodes:  []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:   []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodDelete).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}/collectors/{uid}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.DeleteCollectorInstance),
		handler.OpenAPIDef{
			ID:                "DeleteCollectorInstance",
			Tags:              []string{"collectors"},
			Summary:           "Remove a disconnected collector instance",
			Description:       "Deletes a disconnected collector record from the cluster before automatic retention expires.",
			SuccessStatusCode: http.StatusNoContent,
			ErrorStatusCodes:  []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:   []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodDelete).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}/options", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.UpdateClusterOptions),
		handler.OpenAPIDef{
			ID:                  "UpdateCollectorClusterOptions",
			Tags:                []string{"collectors"},
			Summary:             "Update cluster health and rollout options",
			Description:         "Configures opt-in health checks, max error tolerance, and optional progressive rollout label stages.",
			Request:             new(collectorfleettypes.ClusterOptionsPayload),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableCluster),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPut).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}/delivery", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.UpdateClusterDelivery),
		handler.OpenAPIDef{
			ID:                  "UpdateCollectorClusterDelivery",
			Tags:                []string{"collectors"},
			Summary:             "Update cluster destinations, queue tuning, and routing rules",
			Description:         "Configures primary OTLP protocol/compression/TLS/queue/memory/batch tuning, pause toggle, extra destinations, and conditional routing rules.",
			Request:             new(collectorfleettypes.ClusterDeliveryPayload),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableCluster),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPut).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}/collectors/{uid}/restart", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.RestartCollector),
		handler.OpenAPIDef{
			ID:                "RestartCollectorInstance",
			Tags:              []string{"collectors"},
			Summary:           "Request remote restart of a connected collector",
			Description:       "Sends an OpAMP Restart command to a collector connected over WebSocket.",
			SuccessStatusCode: http.StatusAccepted,
			ErrorStatusCodes:  []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:   []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}/versions/{version}/preflight", handler.New(
		provider.authzMiddleware.ViewAccess(provider.collectorFleetHandler.CheckRestorePreflight),
		handler.OpenAPIDef{
			ID:                  "CheckCollectorRestorePreflight",
			Tags:                []string{"collectors"},
			Summary:             "Check if secrets referenced by a historical version still exist",
			Description:         "Verifies every secret file referenced by the config version exists before restoring it.",
			Response:            new(collectorfleettypes.RestorePreflightResponse),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	for _, action := range []struct {
		path, id, summary, desc string
		fn                      http.HandlerFunc
	}{
		{"/api/v1/collectors/clusters/{id}/rollout/pause", "PauseCollectorRollout", "Pause active rollout", "Stops delivering the latest version to additional waiting collectors.", provider.collectorFleetHandler.PauseRollout},
		{"/api/v1/collectors/clusters/{id}/rollout/resume", "ResumeCollectorRollout", "Resume paused rollout", "Continues delivering the latest version to waiting collectors.", provider.collectorFleetHandler.ResumeRollout},
		{"/api/v1/collectors/clusters/{id}/rollout/continue", "ContinueCollectorRolloutStage", "Advance progressive rollout stage", "Moves the active progressive rollout to the next label stage.", provider.collectorFleetHandler.ContinueRolloutStage},
		{"/api/v1/collectors/clusters/{id}/rollout/abort", "AbortCollectorRollout", "Abort active rollout", "Cancels delivery of the latest version to remaining waiting collectors.", provider.collectorFleetHandler.AbortRollout},
	} {
		if err := router.Handle(action.path, handler.New(
			provider.authzMiddleware.AdminAccess(action.fn),
			handler.OpenAPIDef{
				ID:                  action.id,
				Tags:                []string{"collectors"},
				Summary:             action.summary,
				Description:         action.desc,
				Response:            new(collectorfleettypes.GettableCluster),
				ResponseContentType: "application/json",
				SuccessStatusCode:   http.StatusOK,
				ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
				SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
			},
		)).Methods(http.MethodPost).GetError(); err != nil {
			return err
		}
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}/token", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.RotateClusterToken),
		handler.OpenAPIDef{
			ID:                  "RotateCollectorClusterToken",
			Tags:                []string{"collectors"},
			Summary:             "Rotate collector cluster token",
			Description:         "Replaces the cluster's OpAMP token, optionally keeping the previous token valid during a grace period, and returns the new token once.",
			Request:             new(collectorfleettypes.RotateTokenRequest),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableClusterWithToken),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}/apply", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.ApplyClusterConfig),
		handler.OpenAPIDef{
			ID:                  "ApplyCollectorClusterConfig",
			Tags:                []string{"collectors"},
			Summary:             "Apply cluster collector configuration",
			Description:         "Builds a merged collector YAML for the cluster's enabled sources, saves a new version, and pushes it over OpAMP. With a revision, only when the saved settings are still the reviewed ones.",
			RequestQuery:        new(collectorfleettypes.ApplyParams),
			Response:            new(collectorfleettypes.GettableConfigVersion),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusCreated,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden, http.StatusConflict},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}/versions", handler.New(
		provider.authzMiddleware.ViewAccess(provider.withCollectorYAMLVisibility(provider.collectorFleetHandler.ListClusterVersions)),
		handler.OpenAPIDef{
			ID:                  "ListCollectorClusterVersions",
			Tags:                []string{"collectors"},
			Summary:             "List cluster config versions",
			Description:         "Returns configuration version history for the cluster. YAML is omitted for viewers.",
			Response:            new([]collectorfleettypes.GettableConfigVersion),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}/changes", handler.New(
		provider.authzMiddleware.ViewAccess(provider.withCollectorYAMLVisibility(provider.collectorFleetHandler.GetClusterChanges)),
		handler.OpenAPIDef{
			ID:                  "GetCollectorClusterChanges",
			Tags:                []string{"collectors"},
			Summary:             "Compare config versions of a cluster",
			Description:         "Lists what is different between the newest version and another one, or the saved settings that are not applied yet. YAML is omitted for viewers.",
			RequestQuery:        new(collectorfleettypes.ChangesParams),
			Response:            new(collectorfleettypes.ClusterChanges),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/clusters/{id}/versions", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.CreateOrRestoreClusterVersion),
		handler.OpenAPIDef{
			ID:                  "CreateOrRestoreCollectorClusterVersion",
			Tags:                []string{"collectors"},
			Summary:             "Apply new config version or restore an earlier one",
			Description:         "When version > 0, copies that version's YAML into a new version and pushes it; otherwise builds and applies the current enabled sources.",
			Request:             new(collectorfleettypes.RestoreVersionRequest),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableConfigVersion),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusCreated,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/sources", handler.New(
		provider.authzMiddleware.ViewAccess(provider.withCollectorYAMLVisibility(provider.collectorFleetHandler.ListSources)),
		handler.OpenAPIDef{
			ID:                  "ListCollectorSources",
			Tags:                []string{"collectors"},
			Summary:             "List collector sources",
			Description:         "Returns configured scrape sources and their generated YAML.",
			Response:            new([]collectorfleettypes.GettableSource),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/sources", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.CreateSource),
		handler.OpenAPIDef{
			ID:                  "CreateCollectorSource",
			Tags:                []string{"collectors"},
			Summary:             "Create collector source",
			Description:         "Creates a Prometheus scrape source linked to clusters.",
			Request:             new(collectorfleettypes.PostableSource),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableSource),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusCreated,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/sources/preview", handler.New(
		provider.authzMiddleware.EditAccess(provider.collectorFleetHandler.PreviewSource),
		handler.OpenAPIDef{
			ID:                  "PreviewCollectorSource",
			Tags:                []string{"collectors"},
			Summary:             "Preview collector source YAML",
			Description:         "Validates a source and returns generated collector YAML without saving.",
			Request:             new(collectorfleettypes.PreviewSourceRequest),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.PreviewSourceResponse),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/sources/{id}", handler.New(
		provider.authzMiddleware.ViewAccess(provider.withCollectorYAMLVisibility(provider.collectorFleetHandler.GetSource)),
		handler.OpenAPIDef{
			ID:                  "GetCollectorSource",
			Tags:                []string{"collectors"},
			Summary:             "Get collector source",
			Description:         "Returns one scrape source by id.",
			Response:            new(collectorfleettypes.GettableSource),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/sources/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.UpdateSource),
		handler.OpenAPIDef{
			ID:                  "UpdateCollectorSource",
			Tags:                []string{"collectors"},
			Summary:             "Update collector source",
			Description:         "Updates a scrape source and its assigned clusters.",
			Request:             new(collectorfleettypes.UpdatableSource),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableSource),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPut).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/sources/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.DeleteSource),
		handler.OpenAPIDef{
			ID:                "DeleteCollectorSource",
			Tags:              []string{"collectors"},
			Summary:           "Delete collector source",
			Description:       "Deletes a scrape source and its cluster links.",
			SuccessStatusCode: http.StatusNoContent,
			ErrorStatusCodes:  []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:   []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodDelete).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/sources/{id}/status", handler.New(
		provider.authzMiddleware.ViewAccess(provider.collectorFleetHandler.GetSourceStatus),
		handler.OpenAPIDef{
			ID:                  "GetCollectorSourceStatus",
			Tags:                []string{"collectors"},
			Summary:             "Check collector source scrape status and values",
			Description:         "Queries up, scrape_duration_seconds, scrape_samples_scraped, and sample metric values for the source job.",
			RequestQuery:        new(collectorfleettypes.SourceStatusParams),
			Response:            new(collectorfleettypes.SourceStatusResponse),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/telemetry", handler.New(
		provider.authzMiddleware.ViewAccess(provider.collectorFleetHandler.GetTelemetry),
		handler.OpenAPIDef{
			ID:                  "GetCollectorTelemetry",
			Tags:                []string{"collectors"},
			Summary:             "Show the work of the collectors",
			Description:         "Returns how much data the collectors received, dropped and sent in a time range, and what CPU, memory and disk they use. The numbers are metrics of the collectors themselves.",
			RequestQuery:        new(collectorfleettypes.TelemetryParams),
			Response:            new(collectorfleettypes.CollectorTelemetry),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/pipelines", handler.New(
		provider.authzMiddleware.ViewAccess(provider.collectorFleetHandler.ListPipelines),
		handler.OpenAPIDef{
			ID:                  "ListCollectorPipelines",
			Tags:                []string{"collectors"},
			Summary:             "List collector pipelines",
			Description:         "Returns the pipelines of a signal in the order in which they run, and what became of them in each cluster.",
			RequestQuery:        new(collectorfleettypes.PipelineParams),
			Response:            new([]collectorfleettypes.GettablePipeline),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/pipelines", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.CreatePipeline),
		handler.OpenAPIDef{
			ID:                  "CreateCollectorPipeline",
			Tags:                []string{"collectors"},
			Summary:             "Create collector pipeline",
			Description:         "Saves rules for metrics, traces or logs. Collectors run them after the cluster is applied.",
			Request:             new(collectorfleettypes.PostablePipeline),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettablePipeline),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusCreated,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/pipelines/order", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.ReorderPipelines),
		handler.OpenAPIDef{
			ID:                 "ReorderCollectorPipelines",
			Tags:               []string{"collectors"},
			Summary:            "Reorder collector pipelines",
			Description:        "Sets the order in which the pipelines of a signal run.",
			Request:            new(collectorfleettypes.PipelineOrder),
			RequestContentType: "application/json",
			SuccessStatusCode:  http.StatusNoContent,
			ErrorStatusCodes:   []int{http.StatusBadRequest, http.StatusForbidden},
			SecuritySchemes:    []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPut).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/pipelines/convert", handler.New(
		provider.authzMiddleware.ViewAccess(provider.collectorFleetHandler.ConvertLogPipelines),
		handler.OpenAPIDef{
			ID:                  "ConvertLogPipelines",
			Tags:                []string{"collectors"},
			Summary:             "Convert log pipelines to collector pipelines",
			Description:         "Takes pipelines as the log pipelines API returns them, and returns equal steps for collectors, with what has no equal. It saves nothing.",
			Request:             new(pipelinetypes.PostablePipelines),
			RequestContentType:  "application/json",
			Response:            new([]collectorfleettypes.MovablePipeline),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/pipelines/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.UpdatePipeline),
		handler.OpenAPIDef{
			ID:                  "UpdateCollectorPipeline",
			Tags:                []string{"collectors"},
			Summary:             "Update collector pipeline",
			Description:         "Replaces the rules and clusters of a pipeline.",
			Request:             new(collectorfleettypes.UpdatablePipeline),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettablePipeline),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPut).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/pipelines/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.SwitchPipeline),
		handler.OpenAPIDef{
			ID:                  "SwitchCollectorPipeline",
			Tags:                []string{"collectors"},
			Summary:             "Turn a collector pipeline on or off",
			Description:         "Changes nothing else, so it cannot undo an edit that was made at the same time.",
			Request:             new(collectorfleettypes.PipelineSwitch),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettablePipeline),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPatch).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/pipelines/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.DeletePipeline),
		handler.OpenAPIDef{
			ID:                "DeleteCollectorPipeline",
			Tags:              []string{"collectors"},
			Summary:           "Delete collector pipeline",
			Description:       "Deletes a pipeline. Collectors stop running it after the cluster is applied.",
			SuccessStatusCode: http.StatusNoContent,
			ErrorStatusCodes:  []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:   []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodDelete).GetError(); err != nil {
		return err
	}

	for _, preview := range []struct {
		signal, id, summary string
		resources           coretypes.ResourceExtractor
	}{
		{collectorfleettypes.PipelineSignalMetrics, "PreviewCollectorMetricPipeline", "Preview a metric pipeline", querybuilder.PromQLResources},
		{collectorfleettypes.PipelineSignalLogs, "PreviewCollectorLogPipeline", "Preview a log pipeline", previewResources(collectorfleettypes.PipelineSignalLogs, coretypes.ResourceTelemetryResourceLogs)},
		{collectorfleettypes.PipelineSignalTraces, "PreviewCollectorTracePipeline", "Preview a trace pipeline", previewResources(collectorfleettypes.PipelineSignalTraces, coretypes.ResourceTelemetryResourceTraces)},
	} {
		run := func(rw http.ResponseWriter, r *http.Request) {
			provider.collectorFleetHandler.PreviewPipeline(preview.signal, rw, r)
		}
		if err := router.Handle("/api/v1/collectors/preview/"+preview.signal, handler.New(
			provider.authzMiddleware.CheckResources(provider.withCollectorYAMLVisibility(run), authtypes.SigNozAdminRoleName, authtypes.SigNozEditorRoleName, authtypes.SigNozViewerRoleName),
			handler.OpenAPIDef{
				ID:                  preview.id,
				Tags:                []string{"collectors"},
				Summary:             preview.summary,
				Description:         "Runs the steps on stored or given data without changing it. Returns what each step does to the amount of data, and samples before and after. YAML is omitted for viewers.",
				Request:             new(collectorfleettypes.PreviewRequest),
				RequestContentType:  "application/json",
				Response:            new(collectorfleettypes.PreviewResponse),
				ResponseContentType: "application/json",
				SuccessStatusCode:   http.StatusOK,
				ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
				SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
			},
			previewAuthorization(preview.resources),
		)).Methods(http.MethodPost).GetError(); err != nil {
			return err
		}
	}

	if err := router.Handle("/api/v1/collectors/settings", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.ExportSettings),
		handler.OpenAPIDef{
			ID:                  "ExportCollectorSettings",
			Tags:                []string{"collectors"},
			Summary:             "Export collector settings",
			Description:         "Returns the clusters, sources and pipelines as YAML, or only the pipelines of a signal. Secrets are named, and their values are left out.",
			RequestQuery:        new(collectorfleettypes.SettingsExportParams),
			Response:            new(collectorfleettypes.SettingsExport),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/settings", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.ImportSettings),
		handler.OpenAPIDef{
			ID:                  "ImportCollectorSettings",
			Tags:                []string{"collectors"},
			Summary:             "Import collector settings",
			Description:         "Adds what is new in an exported file and changes what has the same name. It deletes nothing, and collectors get the settings after their cluster is applied. A dry run only returns the changes.",
			Request:             new(collectorfleettypes.SettingsImportRequest),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.SettingsImportResult),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/secrets", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.ListSecrets),
		handler.OpenAPIDef{
			ID:                  "ListCollectorSecrets",
			Tags:                []string{"collectors"},
			Summary:             "List collector secrets",
			Description:         "Returns secret names, kinds, file paths, and referencing sources. Values are never returned.",
			Response:            new([]collectorfleettypes.GettableSecret),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/secrets", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.CreateSecret),
		handler.OpenAPIDef{
			ID:                  "CreateCollectorSecret",
			Tags:                []string{"collectors"},
			Summary:             "Create collector secret",
			Description:         "Stores an encrypted UI secret or a Kubernetes Secret file reference. Values are never returned.",
			Request:             new(collectorfleettypes.PostableSecret),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableSecret),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusCreated,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/secrets/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.ReplaceSecret),
		handler.OpenAPIDef{
			ID:                  "ReplaceCollectorSecret",
			Tags:                []string{"collectors"},
			Summary:             "Replace collector secret value",
			Description:         "Replaces the encrypted value of a UI secret without returning it.",
			Request:             new(collectorfleettypes.UpdatableSecret),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableSecret),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPut).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/secrets/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.DeleteSecret),
		handler.OpenAPIDef{
			ID:                "DeleteCollectorSecret",
			Tags:              []string{"collectors"},
			Summary:           "Delete collector secret",
			Description:       "Deletes a secret that is not referenced by any source.",
			SuccessStatusCode: http.StatusNoContent,
			ErrorStatusCodes:  []int{http.StatusBadRequest, http.StatusNotFound, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:   []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodDelete).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/snapshots", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.ListSnapshots),
		handler.OpenAPIDef{
			ID:                  "ListCollectorSnapshots",
			Tags:                []string{"collectors"},
			Summary:             "List collector snapshot recordings",
			Description:         "Returns saved encrypted snapshot recording metadata for pipeline replay.",
			RequestQuery:        new(collectorfleettypes.SnapshotParams),
			Response:            new([]collectorfleettypes.GettableSnapshot),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/snapshots", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.CreateSnapshot),
		handler.OpenAPIDef{
			ID:                  "CreateCollectorSnapshot",
			Tags:                []string{"collectors"},
			Summary:             "Save a collector snapshot recording",
			Description:         "Encrypts and saves telemetry samples so pipeline edits can be tested against a consistent baseline.",
			Request:             new(collectorfleettypes.PostableSnapshot),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableSnapshot),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusCreated,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/snapshots/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.GetSnapshot),
		handler.OpenAPIDef{
			ID:                  "GetCollectorSnapshot",
			Tags:                []string{"collectors"},
			Summary:             "Get a collector snapshot recording",
			Description:         "Decrypts and returns a saved snapshot recording and its telemetry samples.",
			Response:            new(collectorfleettypes.GettableSnapshotWithSamples),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/snapshots/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.DeleteSnapshot),
		handler.OpenAPIDef{
			ID:                "DeleteCollectorSnapshot",
			Tags:              []string{"collectors"},
			Summary:           "Delete a collector snapshot recording",
			Description:       "Permanently deletes an encrypted snapshot recording.",
			SuccessStatusCode: http.StatusNoContent,
			ErrorStatusCodes:  []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:   []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodDelete).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/bundles", handler.New(
		provider.authzMiddleware.ViewAccess(provider.collectorFleetHandler.ListBundles),
		handler.OpenAPIDef{
			ID:                  "ListCollectorBundles",
			Tags:                []string{"collectors"},
			Summary:             "List saved processor bundles",
			Description:         "Returns reusable user-created processor bundles, optionally filtered by signal.",
			RequestQuery:        new(collectorfleettypes.BundleParams),
			Response:            new([]collectorfleettypes.GettableBundle),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusOK,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodGet).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/bundles", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.CreateBundle),
		handler.OpenAPIDef{
			ID:                  "CreateCollectorBundle",
			Tags:                []string{"collectors"},
			Summary:             "Create a reusable processor bundle",
			Description:         "Validates and stores a named group of pipeline steps that can be inserted into any pipeline of the same signal.",
			Request:             new(collectorfleettypes.PostableBundle),
			RequestContentType:  "application/json",
			Response:            new(collectorfleettypes.GettableBundle),
			ResponseContentType: "application/json",
			SuccessStatusCode:   http.StatusCreated,
			ErrorStatusCodes:    []int{http.StatusBadRequest, http.StatusConflict, http.StatusForbidden},
			SecuritySchemes:     []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodPost).GetError(); err != nil {
		return err
	}

	if err := router.Handle("/api/v1/collectors/bundles/{id}", handler.New(
		provider.authzMiddleware.AdminAccess(provider.collectorFleetHandler.DeleteBundle),
		handler.OpenAPIDef{
			ID:                "DeleteCollectorBundle",
			Tags:              []string{"collectors"},
			Summary:           "Delete a processor bundle",
			Description:       "Deletes a saved processor bundle without affecting pipelines that already inserted its steps.",
			SuccessStatusCode: http.StatusNoContent,
			ErrorStatusCodes:  []int{http.StatusBadRequest, http.StatusNotFound, http.StatusForbidden},
			SecuritySchemes:   []handler.OpenAPISecurityScheme{{Name: authtypes.IdentNProviderTokenizer.StringValue()}},
		},
	)).Methods(http.MethodDelete).GetError(); err != nil {
		return err
	}

	return nil
}

// previewAuthorization asks for the same right as a query for the data that a preview reads.
func previewAuthorization(resources coretypes.ResourceExtractor) handler.Option {
	return handler.WithResourceDefs(handler.TelemetryResourceDef{
		Verb:      coretypes.VerbRead,
		Category:  coretypes.ActionCategoryDataAccess,
		Selector:  querybuilder.TelemetrySelector,
		Resources: resources,
	})
}

func previewResources(signal string, resource coretypes.Resource) coretypes.ResourceExtractor {
	return func(ec coretypes.ExtractorContext) ([]coretypes.ResourceWithID, error) {
		var req collectorfleettypes.PreviewRequest
		if err := json.Unmarshal(ec.RequestBody, &req); err != nil {
			return nil, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "invalid request body")
		}
		// The other spans of a trace are only limited by the search.
		if signal == collectorfleettypes.PipelineSignalTraces {
			req.Filter = ""
		}
		expression, err := req.FilterExpression(signal)
		if err != nil {
			return nil, err
		}
		return querybuilder.BuilderQueryResources(resource, expression)
	}
}
