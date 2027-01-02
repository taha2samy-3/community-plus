package collectorfleet

import (
	"context"
	"net/http"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/http/render"
	"github.com/SigNoz/signoz/pkg/types/audittypes"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/coretypes"
	"github.com/gorilla/mux"
	"go.opentelemetry.io/otel/trace"
)

var (
	resourceCollectorCluster  = coretypes.NewResourceMetaResource(coretypes.MustNewKind("collector-cluster"))
	resourceCollectorSource   = coretypes.NewResourceMetaResource(coretypes.MustNewKind("collector-source"))
	resourceCollectorPipeline = coretypes.NewResourceMetaResource(coretypes.MustNewKind("collector-pipeline"))
	resourceCollectorSecret   = coretypes.NewResourceMetaResource(coretypes.MustNewKind("collector-secret"))
	resourceCollectorSettings = coretypes.NewResourceMetaResource(coretypes.MustNewKind("collector-settings"))
	resourceCollectorSnapshot = coretypes.NewResourceMetaResource(coretypes.MustNewKind("collector-snapshot"))
	resourceCollectorBundle   = coretypes.NewResourceMetaResource(coretypes.MustNewKind("collector-bundle"))
)

func (h *handler) auditHTTP(
	r *http.Request,
	statusCode int,
	verb coretypes.Verb,
	category coretypes.ActionCategory,
	resource coretypes.Resource,
	resourceID string,
	err error,
) {
	if h.auditor == nil {
		return
	}

	var errorType string
	if err != nil {
		statusCode, errorType = auditErrorInfo(err)
	} else if statusCode >= 400 {
		errorType = render.ErrorTypeFromStatusCode(statusCode)
	}

	route := r.URL.Path
	if cur := mux.CurrentRoute(r); cur != nil {
		if tpl, tplErr := cur.GetPathTemplate(); tplErr == nil && tpl != "" {
			route = tpl
		}
	}

	claims, _ := authtypes.ClaimsFromContext(r.Context())
	span := trace.SpanFromContext(r.Context())

	h.auditor.Audit(r.Context(), audittypes.NewAuditEventFromHTTPRequest(
		r,
		route,
		statusCode,
		span.SpanContext().TraceID(),
		span.SpanContext().SpanID(),
		verb,
		category,
		claims,
		audittypes.NewResourceAttributes(resource, resourceID),
		audittypes.TargetAttributes{},
		errorType,
	))
}

func (h *handler) renderErrorAndAudit(
	rw http.ResponseWriter,
	r *http.Request,
	verb coretypes.Verb,
	category coretypes.ActionCategory,
	resource coretypes.Resource,
	resourceID string,
	err error,
) {
	h.auditHTTP(r, 0, verb, category, resource, resourceID, err)
	render.Error(rw, err)
}

func (s *service) emitOpAMPAuthFailure(ctx context.Context, r *http.Request, route string) {
	if s.auditor == nil || r == nil {
		return
	}
	span := trace.SpanFromContext(ctx)
	s.auditor.Audit(ctx, audittypes.NewAuditEventFromHTTPRequest(
		r,
		route,
		http.StatusUnauthorized,
		span.SpanContext().TraceID(),
		span.SpanContext().SpanID(),
		coretypes.VerbUpdate,
		coretypes.ActionCategoryAccessControl,
		authtypes.Claims{},
		audittypes.NewResourceAttributes(resourceCollectorCluster, ""),
		audittypes.TargetAttributes{},
		errors.TypeUnauthenticated.String(),
	))
}

func auditErrorInfo(cause error) (int, string) {
	t, _, _, _, _, _ := errors.Unwrapb(cause)
	switch t {
	case errors.TypeInvalidInput:
		return http.StatusBadRequest, t.String()
	case errors.TypeNotFound:
		return http.StatusNotFound, t.String()
	case errors.TypeAlreadyExists:
		return http.StatusConflict, t.String()
	case errors.TypeUnauthenticated:
		return http.StatusUnauthorized, t.String()
	case errors.TypeUnsupported:
		return http.StatusNotImplemented, t.String()
	case errors.TypeForbidden:
		return http.StatusForbidden, t.String()
	case errors.TypeCanceled:
		return 499, t.String()
	case errors.TypeTimeout:
		return http.StatusGatewayTimeout, t.String()
	case errors.TypeTooManyRequests:
		return http.StatusTooManyRequests, t.String()
	default:
		return http.StatusInternalServerError, errors.TypeInternal.String()
	}
}
