package collectorfleet

import (
	"context"
	"fmt"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/querier"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

func (s *service) PreviewLogsRules(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.LogPreviewRequest) (*collectorfleettypes.LogPreviewResponse, error) {
	if req == nil {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "request body is required")
	}
	limit := collectorfleettypes.NormalizePreviewLimit(req.Limit)
	plan, err := planPreview(ctx, s, orgID, previewRequest[collectorfleettypes.LogProcessingRule]{
		signal: collectorfleettypes.PipelineSignalLogs, target: req.Pipeline, clusterIDs: req.ClusterIDs, draft: req.Rules,
		saved: func(p collectorfleettypes.GettablePipeline) []collectorfleettypes.LogProcessingRule {
			return p.LogRules
		},
		dropped: collectorfleettypes.LogProcessingRule.DroppedFilter,
	})
	if err != nil {
		return nil, err
	}
	if len(req.Logs) > 0 {
		return collectorfleettypes.SimulateLogsPreview(req.Logs[:min(len(req.Logs), limit)], plan.pipelines, collectorfleettypes.SampleSourceProvided)
	}
	_, duration, err := collectorfleettypes.ParseStatusWindow(req.Window)
	if err != nil {
		return nil, err
	}

	simulate := func(logs []collectorfleettypes.LogSample, failure string) (*collectorfleettypes.LogPreviewResponse, error) {
		resp, err := collectorfleettypes.SimulateLogsPreview(logs, plan.pipelines, collectorfleettypes.SampleSourceLive)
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
		return simulate(nil, "logs querier is not configured")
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
	query := logQuery{querier: q, orgID: orgID, end: now, base: filter}
	query.start = query.end.Add(-duration)

	logs, err := query.newest(ctx, limit)
	if err != nil {
		return simulate(nil, err.Error())
	}
	resp, err := simulate(logs, "")
	if err != nil {
		return nil, err
	}
	resp.Notes = append(resp.Notes, notes...)
	older, notes := olderSamples(plan, "logs", len(logs) == 0, func(dropped string) ([]collectorfleettypes.LogSample, error) {
		past := query
		past.start, past.end = query.end.Add(-olderSampleRange), query.start
		past.base = past.filter(dropped).Expression
		return past.newest(ctx, olderSampleLimit)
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
	if resp.Effect, err = query.effect(ctx, req.Rules); err != nil {
		resp.Notes = append(resp.Notes, "The effect on all logs could not be counted: "+err.Error())
	}
	return resp, nil
}

type logQuery struct {
	querier    querier.Querier
	orgID      valuer.UUID
	start, end time.Time
	base       string
}

func (l logQuery) run(ctx context.Context, requestType qbtypes.RequestType, specs ...qbtypes.QueryBuilderQuery[qbtypes.LogAggregation]) ([]any, error) {
	envelopes := make([]qbtypes.QueryEnvelope, len(specs))
	for i, spec := range specs {
		spec.Signal = telemetrytypes.SignalLogs
		envelopes[i] = qbtypes.QueryEnvelope{Type: qbtypes.QueryTypeBuilder, Spec: spec}
	}
	res, err := l.querier.QueryRange(ctx, l.orgID, &qbtypes.QueryRangeRequest{
		SchemaVersion:  "v1",
		Start:          uint64(l.start.UnixMilli()),
		End:            uint64(l.end.UnixMilli()),
		RequestType:    requestType,
		NoCache:        true,
		CompositeQuery: qbtypes.CompositeQuery{Queries: envelopes},
	})
	if err != nil {
		return nil, err
	}
	return res.Data.Results, nil
}

func (l logQuery) filter(extra string) *qbtypes.Filter {
	if l.base == "" || extra == "" {
		return &qbtypes.Filter{Expression: l.base + extra}
	}
	return &qbtypes.Filter{Expression: l.base + " AND " + extra}
}

func (l logQuery) newest(ctx context.Context, limit int) ([]collectorfleettypes.LogSample, error) {
	results, err := l.run(ctx, qbtypes.RequestTypeRaw, qbtypes.QueryBuilderQuery[qbtypes.LogAggregation]{
		Name:   "A",
		Filter: l.filter(""),
		Limit:  limit,
		Order: []qbtypes.OrderBy{{
			Key:       qbtypes.OrderByKey{TelemetryFieldKey: telemetrytypes.TelemetryFieldKey{Name: "timestamp"}},
			Direction: qbtypes.OrderDirectionDesc,
		}},
	})
	if err != nil {
		return nil, err
	}
	var logs []collectorfleettypes.LogSample
	for _, result := range results {
		raw, ok := result.(*qbtypes.RawData)
		if !ok {
			continue
		}
		for _, row := range raw.Rows {
			if row != nil && len(logs) < limit {
				logs = append(logs, toLogSample(row))
			}
		}
	}
	return logs, nil
}

func toLogSample(row *qbtypes.RawRow) collectorfleettypes.LogSample {
	text := func(key string) string {
		if value, ok := row.Data[key]; ok && value != nil {
			return fmt.Sprint(value)
		}
		return ""
	}
	log := collectorfleettypes.LogSample{
		Timestamp:  row.Timestamp.UTC(),
		Severity:   text("severity_text"),
		Body:       text("body"),
		Attributes: map[string]any{},
	}
	if number, ok := toFloat64(row.Data["severity_number"]); ok {
		log.SeverityNumber = int(number)
	}
	if resource, ok := row.Data["resources_string"].(map[string]string); ok {
		log.ServiceName = resource["service.name"]
		log.Resource = resource
	}
	if attributes, ok := row.Data["attributes_string"].(map[string]string); ok {
		for key, value := range attributes {
			log.Attributes[key] = value
		}
	}
	if attributes, ok := row.Data["attributes_number"].(map[string]float64); ok {
		for key, value := range attributes {
			log.Attributes[key] = value
		}
	}
	if attributes, ok := row.Data["attributes_bool"].(map[string]bool); ok {
		for key, value := range attributes {
			log.Attributes[key] = value
		}
	}
	return log
}

// effectSamples is how many of the newest logs stand for all when queries cannot count them.
const effectSamples = 1000

// effect tells how many logs of the time range the rules drop. Nil when no rule drops logs.
func (l logQuery) effect(ctx context.Context, rules []collectorfleettypes.LogProcessingRule) (*collectorfleettypes.LogEffect, error) {
	parts := collectorfleettypes.LogKeptQueries(rules)
	if len(parts) == 0 {
		return nil, nil
	}
	if collectorfleettypes.LogRulesCountable(rules) {
		total, kept, err := l.count(ctx, parts)
		if err != nil {
			return nil, err
		}
		return collectorfleettypes.NewLogEffect(total, kept), nil
	}
	logs, err := l.newest(ctx, effectSamples)
	if err != nil {
		return nil, err
	}
	sample, err := collectorfleettypes.SimulateLogsPreview(logs, collectorfleettypes.DraftPipeline(rules), collectorfleettypes.SampleSourceLive)
	if err != nil {
		return nil, err
	}
	total, _, err := l.count(ctx, nil)
	if err != nil {
		return nil, err
	}
	share := float64(sample.AfterCount) / float64(max(sample.BeforeCount, 1))
	effect := collectorfleettypes.NewLogEffect(total, float64(total)*share)
	effect.EstimatedFrom = sample.BeforeCount
	return effect, nil
}

// count returns all logs of the time range, and how many of them the parts add up to.
func (l logQuery) count(ctx context.Context, parts []collectorfleettypes.LogKeptQuery) (int64, float64, error) {
	count := func(name, filter string) qbtypes.QueryBuilderQuery[qbtypes.LogAggregation] {
		return qbtypes.QueryBuilderQuery[qbtypes.LogAggregation]{
			Name:         name,
			Filter:       l.filter(filter),
			Aggregations: []qbtypes.LogAggregation{{Expression: "count()"}},
		}
	}
	specs := []qbtypes.QueryBuilderQuery[qbtypes.LogAggregation]{count("total", "")}
	percents := map[string]float64{}
	for i, part := range parts {
		name := fmt.Sprintf("kept%d", i)
		percents[name] = part.Percent
		specs = append(specs, count(name, part.Filter))
	}
	results, err := l.run(ctx, qbtypes.RequestTypeScalar, specs...)
	if err != nil {
		return 0, 0, err
	}
	var total, kept float64
	for _, result := range results {
		scalar, ok := result.(*qbtypes.ScalarData)
		if !ok || len(scalar.Data) == 0 || len(scalar.Data[0]) == 0 {
			continue
		}
		// Results of several queries can share one table, with a column for each query.
		for i, value := range scalar.Data[0] {
			name := scalar.QueryName
			if i < len(scalar.Columns) && scalar.Columns[i].QueryName != "" {
				name = scalar.Columns[i].QueryName
			}
			number, _ := toFloat64(value)
			if name == "total" {
				total += number
			} else {
				kept += number * percents[name] / 100
			}
		}
	}
	return int64(total), kept, nil
}
