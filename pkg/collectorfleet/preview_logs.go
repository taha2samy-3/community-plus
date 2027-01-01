package collectorfleet

import (
	"context"
	"fmt"
	"strings"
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
	if len(req.Logs) > 0 {
		return collectorfleettypes.SimulateLogsPreview(req.Logs[:min(len(req.Logs), limit)], req.Rules, collectorfleettypes.SampleSourceProvided)
	}
	_, duration, err := collectorfleettypes.ParseStatusWindow(req.Window)
	if err != nil {
		return nil, err
	}

	simulate := func(logs []collectorfleettypes.LogSample, failure string) (*collectorfleettypes.LogPreviewResponse, error) {
		resp, err := collectorfleettypes.SimulateLogsPreview(logs, req.Rules, collectorfleettypes.SampleSourceLive)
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

	var filters []string
	if name := strings.TrimSpace(req.Service); name != "" {
		filters = append(filters, "service.name = "+collectorfleettypes.QuoteFilterValue(name))
	}
	if extra := strings.TrimSpace(req.Filter); extra != "" {
		filters = append(filters, "("+extra+")")
	}
	query := logQuery{querier: q, orgID: orgID, end: s.now(), filters: filters}
	query.start = query.end.Add(-duration)

	logs, err := query.newest(ctx, limit)
	if err != nil {
		return simulate(nil, err.Error())
	}
	resp, err := simulate(logs, "")
	if err != nil {
		return nil, err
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
	filters    []string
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
	parts := l.filters
	if extra != "" {
		parts = append(parts[:len(parts):len(parts)], extra)
	}
	return &qbtypes.Filter{Expression: strings.Join(parts, " AND ")}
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

// effect counts the logs of the time range that the rules drop. Nil when no rule drops logs.
func (l logQuery) effect(ctx context.Context, rules []collectorfleettypes.LogProcessingRule) (*collectorfleettypes.LogEffect, error) {
	parts := collectorfleettypes.LogKeptQueries(rules)
	if len(parts) == 0 {
		return nil, nil
	}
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
		return nil, err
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
	return collectorfleettypes.NewLogEffect(int64(total), kept), nil
}
