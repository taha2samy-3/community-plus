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

	plan, err := planPreview(ctx, s, orgID, previewRequest[collectorfleettypes.MetricProcessingRule]{
		signal: collectorfleettypes.PipelineSignalMetrics, target: req.Pipeline, clusterIDs: req.ClusterIDs, draft: req.Rules,
		saved: func(p collectorfleettypes.GettablePipeline) []collectorfleettypes.MetricProcessingRule {
			return p.MetricRules
		},
		dropped: func(r collectorfleettypes.MetricProcessingRule) string {
			if r.Type == collectorfleettypes.MetricRuleDropMetric {
				return r.Match
			}
			return ""
		},
	})
	if err != nil {
		return nil, err
	}

	if len(req.Samples) > 0 {
		samples := req.Samples
		if len(samples) > limit {
			samples = samples[:limit]
		}
		return collectorfleettypes.SimulateMetricsPreview(samples, plan.pipelines, collectorfleettypes.SampleSourceProvided, clusters...)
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
		resp, err := collectorfleettypes.SimulateMetricsPreview(nil, plan.pipelines, collectorfleettypes.SampleSourceLive)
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
	former, err := s.formerClusterNames(ctx, clusters, s.now().Add(-duration))
	if err != nil {
		return nil, err
	}
	names, clusterNote, err := chosenClusters(clusters, former, req.ClusterIDs)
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
		resp, simErr := collectorfleettypes.SimulateMetricsPreview(nil, plan.pipelines, collectorfleettypes.SampleSourceLive)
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
	resp, err := collectorfleettypes.SimulateMetricsPreview(samples, plan.pipelines, collectorfleettypes.SampleSourceLive, withFormerNames(clusters, former)...)
	if err != nil {
		return nil, err
	}
	resp.Notes = append(resp.Notes, clusterNotes(clusterNote)...)
	_, notes := olderSamples(plan, "metrics", len(samples) == 0, func(string) ([]collectorfleettypes.MetricSample, error) { return nil, nil })
	resp.Notes = append(resp.Notes, notes...)
	return resp, nil
}

// formerClusterNames maps each name that a cluster had since start, and does not have now, to
// the clusters that had it.
func (s *service) formerClusterNames(ctx context.Context, clusters []collectorfleettypes.CollectorCluster, start time.Time) (map[string][]string, error) {
	ids := make([]valuer.UUID, len(clusters))
	current := make(map[valuer.UUID]string, len(clusters))
	for i, cluster := range clusters {
		ids[i], current[cluster.ID] = cluster.ID, cluster.Name
	}
	versions, err := s.store.ListConfigVersionsInUse(ctx, ids, start)
	if err != nil {
		return nil, err
	}
	former := map[string][]string{}
	for _, version := range versions {
		name, id := version.ClusterName(), version.ClusterID.StringValue()
		if name != "" && name != current[version.ClusterID] && !slices.Contains(former[name], id) {
			former[name] = append(former[name], id)
		}
	}
	return former, nil
}

// chosenClusters returns the current and former names of the clusters with these IDs, without
// those that belong to another cluster now. The note tells when another cluster had one of
// them too, because stored data only has the name.
func chosenClusters(clusters []collectorfleettypes.CollectorCluster, former map[string][]string, ids []string) ([]string, string, error) {
	owners := map[string]string{}
	for _, cluster := range clusters {
		owners[cluster.Name] = cluster.ID.StringValue()
	}
	var chosen, shared []string
	for _, id := range ids {
		index := slices.IndexFunc(clusters, func(c collectorfleettypes.CollectorCluster) bool { return c.ID.StringValue() == id })
		if index < 0 {
			return nil, "", errors.NewNotFoundf(errors.CodeNotFound, "collector cluster %q not found", id)
		}
		chosen = append(chosen, clusters[index].Name)
	}
	isChosen := func(id string) bool { return slices.Contains(ids, id) }
	for name, had := range former {
		if _, used := owners[name]; !used && slices.ContainsFunc(had, isChosen) {
			chosen = append(chosen, name)
		}
	}
	slices.Sort(chosen)
	chosen = slices.Compact(chosen)
	for _, name := range chosen {
		if slices.ContainsFunc(former[name], func(id string) bool { return !isChosen(id) }) {
			shared = append(shared, name)
		}
	}
	if len(shared) == 0 {
		return chosen, "", nil
	}
	return chosen, fmt.Sprintf("Another cluster had the name %s in this time range, so some of this data can be from there.", strings.Join(shared, ", ")), nil
}

// withFormerNames adds the clusters once more under each name that only they had, so that data
// from before a rename finds the labels of its cluster.
func withFormerNames(clusters []collectorfleettypes.CollectorCluster, former map[string][]string) []collectorfleettypes.CollectorCluster {
	all := slices.Clone(clusters)
	for name, had := range former {
		if len(had) != 1 || slices.ContainsFunc(clusters, func(c collectorfleettypes.CollectorCluster) bool { return c.Name == name }) {
			continue
		}
		index := slices.IndexFunc(clusters, func(c collectorfleettypes.CollectorCluster) bool { return c.ID.StringValue() == had[0] })
		cluster := clusters[index]
		cluster.Name = name
		all = append(all, cluster)
	}
	return all
}

// inClusters limits a filter for logs or traces to these clusters. No IDs mean all of them.
func (s *service) inClusters(ctx context.Context, orgID valuer.UUID, ids []string, filter string, start time.Time) (string, []string, error) {
	if len(ids) == 0 {
		return filter, nil, nil
	}
	clusters, err := s.store.ListClusters(ctx, orgID)
	if err != nil {
		return "", nil, err
	}
	former, err := s.formerClusterNames(ctx, clusters, start)
	if err != nil {
		return "", nil, err
	}
	names, note, err := chosenClusters(clusters, former, ids)
	if err != nil {
		return "", nil, err
	}
	for i, name := range names {
		names[i] = collectorfleettypes.QuoteFilterValue(name)
	}
	chosen := "resource.k8s.cluster.name IN (" + strings.Join(names, ", ") + ")"
	if filter != "" {
		chosen = filter + " AND " + chosen
	}
	return chosen, clusterNotes(note), nil
}

func clusterNotes(note string) []string {
	if note == "" {
		return nil
	}
	return []string{note}
}

func (s *service) PreviewTracesRules(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.TracePreviewRequest) (*collectorfleettypes.TracePreviewResponse, error) {
	if req == nil {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "request body is required")
	}
	limit := collectorfleettypes.NormalizePreviewLimit(req.Limit)
	plan, err := planPreview(ctx, s, orgID, previewRequest[collectorfleettypes.TraceProcessingRule]{
		signal: collectorfleettypes.PipelineSignalTraces, target: req.Pipeline, clusterIDs: req.ClusterIDs, draft: req.Rules,
		saved: func(p collectorfleettypes.GettablePipeline) []collectorfleettypes.TraceProcessingRule {
			return p.TraceRules
		},
		dropped: collectorfleettypes.TraceProcessingRule.DroppedFilter,
	})
	if err != nil {
		return nil, err
	}
	if len(req.Spans) > 0 {
		return collectorfleettypes.SimulateTracesPreview(req.Spans[:min(len(req.Spans), limit)], plan.pipelines, collectorfleettypes.SampleSourceProvided)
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
	simulate := func(spans []collectorfleettypes.TraceSampleSpan, failure string) (*collectorfleettypes.TracePreviewResponse, error) {
		resp, err := collectorfleettypes.SimulateTracesPreview(spans, plan.pipelines, collectorfleettypes.SampleSourceLive)
		if err != nil {
			return nil, err
		}
		resp.Error = failure
		return resp, nil
	}

	s.mu.RLock()
	q := s.querier
	s.mu.RUnlock()
	if q == nil {
		return simulate(nil, "traces querier is not configured")
	}
	// Invalid rules must not reach the database.
	if _, err := simulate(nil, ""); err != nil {
		return nil, err
	}

	now := s.now()
	filter, notes, err := s.inClusters(ctx, orgID, req.ClusterIDs, req.FilterExpression(), now.Add(-duration))
	if err != nil {
		return nil, err
	}
	fetch := func(filter string, start, end time.Time, limit int) ([]collectorfleettypes.TraceSampleSpan, error) {
		res, err := q.QueryRange(ctx, orgID, &qbtypes.QueryRangeRequest{
			SchemaVersion: "v1",
			Start:         uint64(start.UnixMilli()),
			End:           uint64(end.UnixMilli()),
			RequestType:   qbtypes.RequestTypeRaw,
			NoCache:       true,
			CompositeQuery: qbtypes.CompositeQuery{
				Queries: []qbtypes.QueryEnvelope{{
					Type: qbtypes.QueryTypeBuilder,
					Spec: qbtypes.QueryBuilderQuery[qbtypes.TraceAggregation]{
						Name:   "A",
						Signal: telemetrytypes.SignalTraces,
						Filter: &qbtypes.Filter{Expression: filter},
						// Without selected fields, a span comes with its IDs and all attributes.
						Limit: limit,
					},
				}},
			},
		})
		if err != nil {
			return nil, err
		}
		return extractRawSpans(res, limit), nil
	}

	start := now.Add(-duration)
	spans, err := fetch(filter, start, now, limit)
	if err != nil {
		return simulate(nil, err.Error())
	}
	resp, err := simulate(spans, "")
	if err != nil {
		return nil, err
	}
	resp.Notes = append(resp.Notes, notes...)
	older, notes := olderSamples(plan, "spans", len(spans) == 0, func(dropped string) ([]collectorfleettypes.TraceSampleSpan, error) {
		if filter != "" {
			dropped = filter + " AND " + dropped
		}
		return fetch(dropped, now.Add(-olderSampleRange), start, olderSampleLimit)
	})
	resp.Notes = append(resp.Notes, notes...)
	past, err := simulate(older, "")
	if err != nil {
		return nil, err
	}
	for _, diff := range past.Diffs {
		diff.Older = true
		resp.Diffs = append(resp.Diffs, diff)
	}
	return resp, nil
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
						span.Resource = resource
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
	case uint8:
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
