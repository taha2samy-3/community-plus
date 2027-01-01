package collectorfleet

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

func (s *service) PreviewMetricsRules(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.MetricPreviewRequest) (*collectorfleettypes.MetricPreviewResponse, error) {
	if req == nil {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "request body is required")
	}
	limit := collectorfleettypes.NormalizePreviewLimit(req.Limit)
	clusters, err := s.store.ListClusters(ctx, orgID)
	if err != nil {
		return nil, err
	}

	if len(req.Samples) > 0 {
		samples := req.Samples
		if len(samples) > limit {
			samples = samples[:limit]
		}
		return collectorfleettypes.SimulateMetricsPreview(samples, req.Rules, collectorfleettypes.SampleSourceProvided, clusters...)
	}

	_, duration, err := collectorfleettypes.ParseStatusWindow(req.Window)
	if err != nil {
		return nil, err
	}
	for _, field := range []string{req.MetricName, req.JobName, req.ClusterName} {
		if strings.Contains(field, "${") {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
		}
	}

	s.mu.RLock()
	q := s.querier
	s.mu.RUnlock()
	if q == nil {
		resp, err := collectorfleettypes.SimulateMetricsPreview(nil, req.Rules, collectorfleettypes.SampleSourceLive)
		if err != nil {
			return nil, err
		}
		resp.Error = "metrics querier is not configured"
		return resp, nil
	}

	var matchers []string
	if m := strings.TrimSpace(req.MetricName); m != "" {
		matchers = append(matchers, "__name__="+strconv.Quote(m))
	}
	if j := strings.TrimSpace(req.JobName); j != "" {
		matchers = append(matchers, "job="+strconv.Quote(j))
	}
	if c := strings.TrimSpace(req.ClusterName); c != "" {
		matchers = append(matchers, `"k8s.cluster.name"=`+strconv.Quote(c))
	}
	names, err := chosenClusters(clusters, req.ClusterIDs)
	if err != nil {
		return nil, err
	}
	if len(names) > 0 {
		for i, name := range names {
			names[i] = regexp.QuoteMeta(name)
		}
		matchers = append(matchers, `"k8s.cluster.name"=~`+strconv.Quote(strings.Join(names, "|")))
	}
	if len(matchers) == 0 {
		matchers = append(matchers, `__name__!=""`)
	}

	now := s.now()
	series, err := runPromQuery(ctx, q, orgID, uint64(now.Add(-duration).UnixMilli()), uint64(now.UnixMilli()), "{"+strings.Join(matchers, ",")+"}")
	if err != nil {
		resp, simErr := collectorfleettypes.SimulateMetricsPreview(nil, req.Rules, collectorfleettypes.SampleSourceLive)
		if simErr != nil {
			return nil, simErr
		}
		resp.Error = err.Error()
		return resp, nil
	}

	samples := make([]collectorfleettypes.MetricSample, 0, min(len(series), limit))
	for _, ts := range series {
		name := labelValue(ts.Labels, "__name__")
		if name == "" {
			continue
		}
		val, tsTime, ok := latestValidPoint(ts)
		if !ok {
			continue
		}
		labels := map[string]string{}
		for _, lbl := range ts.Labels {
			if lbl == nil || lbl.Key.Name == "__name__" {
				continue
			}
			if str, ok := lbl.Value.(string); ok {
				labels[lbl.Key.Name] = str
			}
		}
		if len(labels) == 0 {
			labels = nil
		}
		samples = append(samples, collectorfleettypes.MetricSample{
			Name:      name,
			Labels:    labels,
			Value:     val,
			Timestamp: tsTime,
		})
		if len(samples) >= limit {
			break
		}
	}
	return collectorfleettypes.SimulateMetricsPreview(samples, req.Rules, collectorfleettypes.SampleSourceLive, clusters...)
}

// chosenClusters returns the names of the clusters with these IDs.
func chosenClusters(clusters []collectorfleettypes.CollectorCluster, ids []string) ([]string, error) {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		index := slices.IndexFunc(clusters, func(c collectorfleettypes.CollectorCluster) bool { return c.ID.StringValue() == id })
		if index < 0 {
			return nil, errors.NewNotFoundf(errors.CodeNotFound, "collector cluster %q not found", id)
		}
		names = append(names, clusters[index].Name)
	}
	return names, nil
}

// clusterFilter limits logs and traces to these clusters. It is empty for all of them.
func (s *service) clusterFilter(ctx context.Context, orgID valuer.UUID, ids []string) (string, error) {
	if len(ids) == 0 {
		return "", nil
	}
	clusters, err := s.store.ListClusters(ctx, orgID)
	if err != nil {
		return "", err
	}
	names, err := chosenClusters(clusters, ids)
	if err != nil {
		return "", err
	}
	escape := strings.NewReplacer(`\`, `\\`, `'`, `\'`)
	for i, name := range names {
		names[i] = "'" + escape.Replace(name) + "'"
	}
	return "resource.k8s.cluster.name IN (" + strings.Join(names, ", ") + ")", nil
}

func (s *service) PreviewTracesRules(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.TracePreviewRequest) (*collectorfleettypes.TracePreviewResponse, error) {
	if req == nil {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "request body is required")
	}
	limit := collectorfleettypes.NormalizePreviewLimit(req.Limit)

	if len(req.Spans) > 0 {
		spans := req.Spans
		if len(spans) > limit {
			spans = spans[:limit]
		}
		return collectorfleettypes.SimulateTracesPreview(spans, req.Rules, collectorfleettypes.SampleSourceProvided)
	}

	_, duration, err := collectorfleettypes.ParseStatusWindow(req.Window)
	if err != nil {
		return nil, err
	}
	for _, field := range []string{req.Service, req.Filter} {
		if strings.Contains(field, "${") {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
		}
	}

	s.mu.RLock()
	q := s.querier
	s.mu.RUnlock()
	if q == nil {
		resp, err := collectorfleettypes.SimulateTracesPreview(nil, req.Rules, collectorfleettypes.SampleSourceLive)
		if err != nil {
			return nil, err
		}
		resp.Error = "traces querier is not configured"
		return resp, nil
	}

	var filterParts []string
	if svcName := strings.TrimSpace(req.Service); svcName != "" {
		escaped := strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(svcName)
		filterParts = append(filterParts, fmt.Sprintf(`service.name = '%s'`, escaped))
	}
	if extra := strings.TrimSpace(req.Filter); extra != "" {
		filterParts = append(filterParts, "("+extra+")")
	}

	inClusters, err := s.clusterFilter(ctx, orgID, req.ClusterIDs)
	if err != nil {
		return nil, err
	}
	if inClusters != "" {
		filterParts = append(filterParts, inClusters)
	}

	now := s.now()
	res, err := q.QueryRange(ctx, orgID, &qbtypes.QueryRangeRequest{
		SchemaVersion: "v1",
		Start:         uint64(now.Add(-duration).UnixMilli()),
		End:           uint64(now.UnixMilli()),
		RequestType:   qbtypes.RequestTypeRaw,
		NoCache:       true,
		CompositeQuery: qbtypes.CompositeQuery{
			Queries: []qbtypes.QueryEnvelope{{
				Type: qbtypes.QueryTypeBuilder,
				Spec: qbtypes.QueryBuilderQuery[qbtypes.TraceAggregation]{
					Name:   "A",
					Signal: telemetrytypes.SignalTraces,
					Filter: &qbtypes.Filter{Expression: strings.Join(filterParts, " AND ")},
					// Without selected fields, a span comes with its IDs and all attributes.
					Limit: limit,
				},
			}},
		},
	})
	if err != nil {
		resp, simErr := collectorfleettypes.SimulateTracesPreview(nil, req.Rules, collectorfleettypes.SampleSourceLive)
		if simErr != nil {
			return nil, simErr
		}
		resp.Error = err.Error()
		return resp, nil
	}

	spans := extractRawSpans(res, limit)
	return collectorfleettypes.SimulateTracesPreview(spans, req.Rules, collectorfleettypes.SampleSourceLive)
}

func extractRawSpans(res *qbtypes.QueryRangeResponse, limit int) []collectorfleettypes.TraceSampleSpan {
	if res == nil {
		return nil
	}
	var out []collectorfleettypes.TraceSampleSpan
	for _, r := range res.Data.Results {
		raw, ok := r.(*qbtypes.RawData)
		if !ok {
			continue
		}
		for _, row := range raw.Rows {
			if row == nil {
				continue
			}
			span := collectorfleettypes.TraceSampleSpan{
				Timestamp: row.Timestamp.UTC(),
			}
			hasError := false
			for k, v := range row.Data {
				switch k {
				case "trace_id", "traceId":
					span.TraceID = fmt.Sprint(v)
				case "span_id", "spanId":
					span.SpanID = fmt.Sprint(v)
				case "resource":
					if resource, ok := v.(map[string]string); ok {
						span.ServiceName = resource["service.name"]
					}
				case "attributes":
					if attrs, ok := v.(map[string]any); ok && len(attrs) > 0 {
						span.Attributes = attrs
					}
				case "name":
					span.Name = fmt.Sprint(v)
				case "kind_string":
					span.Kind = fmt.Sprint(v)
				case "duration_nano":
					if ns, ok := toFloat64(v); ok {
						span.DurationMs = ns / 1e6
					}
				case "duration_ms", "durationMs":
					if ms, ok := toFloat64(v); ok {
						span.DurationMs = ms
					}
				case "status_code_string", "statusCode":
					span.StatusCode = fmt.Sprint(v)
				case "has_error":
					if b, ok := v.(bool); ok && b {
						hasError = true
					}
				case "timestamp":
					if span.Timestamp.IsZero() {
						if t, ok := v.(time.Time); ok {
							span.Timestamp = t.UTC()
						}
					}
				}
			}
			if hasError {
				span.StatusCode = "ERROR"
			} else if span.StatusCode == "" {
				span.StatusCode = "OK"
			}
			out = append(out, span)
			if len(out) >= limit {
				return out
			}
		}
	}
	return out
}

func toFloat64(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case uint64:
		return float64(n), true
	case string:
		parsed, err := strconv.ParseFloat(n, 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}
