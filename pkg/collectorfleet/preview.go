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
	"github.com/SigNoz/signoz/pkg/querier"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"golang.org/x/sync/errgroup"
)

const (
	// The newest data can be from one burst, so each part of the time range gives samples.
	previewParts       = 5
	previewPartSamples = 200
	previewTraces      = 100
	previewTraceSpans  = 3000
	previewSeries      = 5000
	// recentSeries is how long ago a series had a value that counts as running.
	recentSeries = 5 * time.Minute
)

func (s *service) PreviewPipeline(ctx context.Context, orgID valuer.UUID, signal string, req *collectorfleettypes.PreviewRequest) (*collectorfleettypes.PreviewResponse, error) {
	limit := collectorfleettypes.NormalizePreviewLimit(req.Limit)
	plan, err := s.planPreview(ctx, orgID, signal, req)
	if err != nil {
		return nil, err
	}
	simulate := func(data collectorfleettypes.PreviewData, failure string) (*collectorfleettypes.PreviewResponse, error) {
		resp, err := collectorfleettypes.SimulatePreview(signal, data, plan.pipelines, limit)
		if err != nil {
			return nil, err
		}
		resp.Error = failure
		return resp, nil
	}
	if req.SnapshotID != "" {
		data, err := s.loadSnapshotPreviewData(ctx, orgID, signal, req.SnapshotID, req.Search)
		if err != nil {
			return nil, err
		}
		return simulate(data, "")
	}
	if len(req.Samples) > 0 {
		records := req.Samples[:min(len(req.Samples), collectorfleettypes.MaxPreviewSamples)]
		return simulate(collectorfleettypes.PreviewData{Source: collectorfleettypes.SampleSourceProvided, Records: records}, "")
	}
	_, duration, err := collectorfleettypes.ParseStatusWindow(req.Window)
	if err != nil {
		return nil, err
	}
	empty := collectorfleettypes.PreviewData{Source: collectorfleettypes.SampleSourceLive}
	s.mu.RLock()
	q := s.querier
	s.mu.RUnlock()
	if q == nil {
		return simulate(empty, signal+" cannot be read: the querier is not configured")
	}
	// Steps that are not valid must not reach the database.
	if _, err := simulate(empty, ""); err != nil {
		return nil, err
	}
	query := previewQuery{querier: q, orgID: orgID, signal: signal, end: s.now()}
	query.start = query.end.Add(-duration)
	data, notes, err := s.readPreview(ctx, query, req)
	if err != nil {
		if errors.Ast(err, errors.TypeInvalidInput) || errors.Ast(err, errors.TypeNotFound) {
			return nil, err
		}
		return simulate(empty, err.Error())
	}
	resp, err := simulate(data, "")
	if err != nil {
		return nil, err
	}
	if data.Total > float64(len(data.Records)) {
		resp.EstimatedFrom = len(data.Records)
	}
	resp.Notes = append(resp.Notes, notes...)
	if err := s.addOlderSamples(ctx, query, req, plan, resp, simulate); err != nil {
		return nil, err
	}
	return resp, nil
}

func (s *service) readPreview(ctx context.Context, query previewQuery, req *collectorfleettypes.PreviewRequest) (collectorfleettypes.PreviewData, []string, error) {
	if query.signal == collectorfleettypes.PipelineSignalMetrics {
		return s.readSeries(ctx, query, req)
	}
	filter, err := req.FilterExpression(query.signal)
	if err != nil {
		return collectorfleettypes.PreviewData{}, nil, err
	}
	filter, notes, err := s.inClusters(ctx, query.orgID, req.ClusterIDs, filter)
	if err != nil {
		return collectorfleettypes.PreviewData{}, nil, err
	}
	samplesTraces := query.signal == collectorfleettypes.PipelineSignalTraces && slices.ContainsFunc(req.Steps, func(step collectorfleettypes.PipelineStep) bool {
		return step.Type == collectorfleettypes.StepSample && !step.Disabled
	})
	parts := make([]collectorfleettypes.PreviewData, previewParts)
	group, groupCtx := errgroup.WithContext(ctx)
	length := query.end.Sub(query.start) / previewParts
	for i := range parts {
		part := query
		part.start = query.start.Add(length * time.Duration(i))
		part.end = part.start.Add(length)
		group.Go(func() error {
			records, err := part.newest(groupCtx, filter, previewPartSamples)
			if err != nil || len(records) == 0 {
				return err
			}
			total := float64(len(records))
			if len(records) == previewPartSamples {
				if total, err = part.count(groupCtx, filter); err != nil {
					return err
				}
				total = max(total, float64(len(records)))
			}
			parts[i] = collectorfleettypes.PreviewData{Records: records, Total: total}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return collectorfleettypes.PreviewData{}, nil, err
	}
	data := collectorfleettypes.PreviewData{Source: collectorfleettypes.SampleSourceLive}
	for _, part := range slices.Backward(parts) {
		for _, record := range part.Records {
			data.Records = append(data.Records, record)
			data.Weights = append(data.Weights, part.Total/float64(len(part.Records)))
		}
		data.Total += part.Total
	}
	if samplesTraces {
		if data, err = query.wholeTraces(ctx, data, req.Search); err != nil {
			return collectorfleettypes.PreviewData{}, nil, err
		}
	}
	return data, notes, nil
}

// previewQuery reads logs or spans of a time range.
type previewQuery struct {
	querier    querier.Querier
	orgID      valuer.UUID
	signal     string
	start, end time.Time
}

func (p previewQuery) run(ctx context.Context, requestType qbtypes.RequestType, filter string, limit int) ([]any, error) {
	var spec any
	order := []qbtypes.OrderBy{{
		Key:       qbtypes.OrderByKey{TelemetryFieldKey: telemetrytypes.TelemetryFieldKey{Name: "timestamp"}},
		Direction: qbtypes.OrderDirectionDesc,
	}}
	isCount := requestType == qbtypes.RequestTypeScalar
	// Without selected fields, data comes with its IDs and all attributes.
	if p.signal == collectorfleettypes.PipelineSignalLogs {
		query := qbtypes.QueryBuilderQuery[qbtypes.LogAggregation]{Name: "A", Signal: telemetrytypes.SignalLogs, Filter: &qbtypes.Filter{Expression: filter}}
		if isCount {
			query.Aggregations = []qbtypes.LogAggregation{{Expression: "count()"}}
		} else {
			query.Limit, query.Order = limit, order
		}
		spec = query
	} else {
		query := qbtypes.QueryBuilderQuery[qbtypes.TraceAggregation]{Name: "A", Signal: telemetrytypes.SignalTraces, Filter: &qbtypes.Filter{Expression: filter}}
		if isCount {
			query.Aggregations = []qbtypes.TraceAggregation{{Expression: "count()"}}
		} else {
			query.Limit, query.Order = limit, order
		}
		spec = query
	}
	res, err := p.querier.QueryRange(ctx, p.orgID, &qbtypes.QueryRangeRequest{
		SchemaVersion:  "v1",
		Start:          uint64(p.start.UnixMilli()),
		End:            uint64(p.end.UnixMilli()),
		RequestType:    requestType,
		NoCache:        true,
		CompositeQuery: qbtypes.CompositeQuery{Queries: []qbtypes.QueryEnvelope{{Type: qbtypes.QueryTypeBuilder, Spec: spec}}},
	})
	if err != nil {
		return nil, err
	}
	return res.Data.Results, nil
}

func (p previewQuery) newest(ctx context.Context, filter string, limit int) ([]collectorfleettypes.Record, error) {
	results, err := p.run(ctx, qbtypes.RequestTypeRaw, filter, limit)
	if err != nil {
		return nil, err
	}
	var records []collectorfleettypes.Record
	for _, result := range results {
		raw, ok := result.(*qbtypes.RawData)
		if !ok {
			continue
		}
		for _, row := range raw.Rows {
			if row == nil || len(records) >= limit {
				continue
			}
			if p.signal == collectorfleettypes.PipelineSignalLogs {
				records = append(records, toLogRecord(row))
			} else {
				records = append(records, toSpanRecord(row))
			}
		}
	}
	return records, nil
}

func (p previewQuery) count(ctx context.Context, filter string) (float64, error) {
	results, err := p.run(ctx, qbtypes.RequestTypeScalar, filter, 0)
	if err != nil {
		return 0, err
	}
	total := 0.0
	for _, result := range results {
		if scalar, ok := result.(*qbtypes.ScalarData); ok && len(scalar.Data) > 0 && len(scalar.Data[0]) > 0 {
			number, _ := toFloat64(scalar.Data[0][len(scalar.Data[0])-1])
			total += number
		}
	}
	return total, nil
}

// wholeTraces adds the other spans of some of the traces, because a trace is kept as a whole.
func (p previewQuery) wholeTraces(ctx context.Context, data collectorfleettypes.PreviewData, search string) (collectorfleettypes.PreviewData, error) {
	var ids []string
	weights := map[string]float64{}
	read := 0.0
	known := map[string]bool{}
	for i, record := range data.Records {
		if record.TraceID == "" || weights[record.TraceID] == 0 && len(ids) >= previewTraces {
			continue
		}
		if weights[record.TraceID] == 0 {
			ids = append(ids, collectorfleettypes.QuoteFilterValue(record.TraceID))
			weights[record.TraceID] = data.Weights[i]
		}
		read += data.Weights[i]
		known[record.SpanID] = true
	}
	if len(ids) == 0 {
		return data, nil
	}
	filter := "trace_id IN (" + strings.Join(ids, ", ") + ")"
	if search != "" {
		filter = "(" + search + ") AND " + filter
	}
	records, err := p.newest(ctx, filter, previewTraceSpans)
	if err != nil {
		return data, err
	}
	out := collectorfleettypes.PreviewData{Source: data.Source}
	for i, record := range data.Records {
		if weights[record.TraceID] > 0 {
			out.Records = append(out.Records, record)
			// The chosen traces stand for all of them.
			out.Weights = append(out.Weights, data.Weights[i]*data.Total/read)
		}
	}
	for _, record := range records {
		if !known[record.SpanID] {
			out.Records = append(out.Records, record)
			out.Weights = append(out.Weights, weights[record.TraceID]*data.Total/read)
		}
	}
	return out, nil
}

// readSeries takes the series that have a recent value, or any in the time range when none has.
func (s *service) readSeries(ctx context.Context, query previewQuery, req *collectorfleettypes.PreviewRequest) (collectorfleettypes.PreviewData, []string, error) {
	data := collectorfleettypes.PreviewData{Source: collectorfleettypes.SampleSourceLive}
	matchers, err := collectorfleettypes.PromMatchers(req.Filter, req.Search)
	if err != nil {
		return data, nil, err
	}
	var notes []string
	if len(req.ClusterIDs) > 0 {
		clusters, err := s.store.ListClusters(ctx, query.orgID)
		if err != nil {
			return data, nil, err
		}
		delivered, err := s.store.ListDeliveredClusters(ctx, query.orgID)
		if err != nil {
			return data, nil, err
		}
		names, note, err := chosenClusters(clusters, delivered, req.ClusterIDs)
		if err != nil {
			return data, nil, err
		}
		notes = clusterNotes(note)
		for i, name := range names {
			names[i] = regexp.QuoteMeta(name)
		}
		matchers = append(matchers, `"k8s.cluster.name"=~`+strconv.Quote(strings.Join(names, "|")))
	}
	matchers = append(matchers, `__name__!=""`)
	expr := "{" + strings.Join(matchers, ",") + "}"
	end := uint64(query.end.UnixMilli())
	series, err := runPromQuery(ctx, query.querier, query.orgID, uint64(query.end.Add(-recentSeries).UnixMilli()), end, expr)
	if err == nil && len(series) == 0 {
		series, err = runPromQuery(ctx, query.querier, query.orgID, uint64(query.start.UnixMilli()), end, expr)
	}
	if err != nil {
		return data, nil, err
	}
	if data.Records, err = collectorfleettypes.SearchRecords(req.Search, toSeriesRecords(series)); err != nil {
		return data, nil, err
	}
	data.Total = float64(len(data.Records))
	if every := (len(data.Records) + previewSeries - 1) / previewSeries; every > 1 {
		var some []collectorfleettypes.Record
		for i := 0; i < len(data.Records); i += every {
			some = append(some, data.Records[i])
		}
		data.Records = some
		data.Weights = make([]float64, len(some))
		for i := range data.Weights {
			data.Weights[i] = data.Total / float64(len(some))
		}
	}
	return data, notes, nil
}

// histogramParts are the series that SigNoz makes from one histogram or summary.
var histogramParts = []string{".bucket", ".count", ".sum", ".min", ".max", ".quantile"}

// toSeriesRecords gives each series the name and labels that it has in a collector.
func toSeriesRecords(series []*qbtypes.TimeSeries) []collectorfleettypes.Record {
	histograms := map[string]bool{}
	for _, ts := range series {
		name := labelValue(ts.Labels, "__name__")
		for _, part := range []string{".bucket", ".quantile"} {
			if base, ok := strings.CutSuffix(name, part); ok {
				histograms[base] = true
			}
		}
	}
	var records []collectorfleettypes.Record
	seen := map[string]bool{}
	for _, ts := range series {
		name := labelValue(ts.Labels, "__name__")
		value, at, ok := latestValidPoint(ts)
		if name == "" || !ok {
			continue
		}
		record := collectorfleettypes.Record{Name: name, Value: &value, Timestamp: at, Attributes: map[string]any{}, Resource: map[string]string{}}
		for _, label := range ts.Labels {
			if text, ok := label.Value.(string); ok && label.Key.Name != "__name__" {
				record.SetLabel(label.Key.Name, text)
			}
		}
		for _, part := range histogramParts {
			if base, ok := strings.CutSuffix(name, part); ok && histograms[base] {
				record.Name, record.Value = base, nil
				delete(record.Attributes, "le")
				delete(record.Attributes, "quantile")
				break
			}
		}
		if record.Value == nil {
			if key := record.SeriesKey(); seen[key] {
				continue
			} else {
				seen[key] = true
			}
		}
		records = append(records, record)
	}
	return records
}

func toLogRecord(row *qbtypes.RawRow) collectorfleettypes.Record {
	text := textOf(row)
	log := collectorfleettypes.Record{
		Timestamp: row.Timestamp.UTC(), SeverityText: text("severity_text"), Body: text("body"), TraceID: text("trace_id"), SpanID: text("span_id"),
		Attributes: map[string]any{},
	}
	if number, ok := toFloat64(row.Data["severity_number"]); ok {
		log.SeverityNumber = int(number)
	}
	log.Resource, _ = row.Data["resources_string"].(map[string]string)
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

func textOf(row *qbtypes.RawRow) func(string) string {
	return func(key string) string {
		if value, ok := row.Data[key]; ok && value != nil {
			return fmt.Sprint(value)
		}
		return ""
	}
}

func toSpanRecord(row *qbtypes.RawRow) collectorfleettypes.Record {
	text := textOf(row)
	span := collectorfleettypes.Record{
		Timestamp: row.Timestamp.UTC(), TraceID: text("trace_id"), SpanID: text("span_id"), Name: text("name"), Kind: text("kind_string"),
		StatusCode: text("status_code_string"),
	}
	if nano, ok := toFloat64(row.Data["duration_nano"]); ok {
		span.DurationMs = nano / 1e6
	}
	if hasError, ok := row.Data["has_error"].(bool); ok && hasError {
		span.StatusCode = "Error"
	} else if span.StatusCode == "" {
		span.StatusCode = "Unset"
	}
	span.Resource, _ = row.Data["resource"].(map[string]string)
	span.Attributes, _ = row.Data["attributes"].(map[string]any)
	return span
}

// chosenClusters returns the names of the clusters with these IDs, also those that their
// collectors had before or still have. The note tells when another cluster had a name too,
// because stored data only has the name.
func chosenClusters(clusters, delivered []collectorfleettypes.CollectorCluster, ids []string) ([]string, string, error) {
	isChosen := func(c collectorfleettypes.CollectorCluster) bool { return slices.Contains(ids, c.ID.StringValue()) }
	var names, shared []string
	for _, id := range ids {
		index := slices.IndexFunc(clusters, func(c collectorfleettypes.CollectorCluster) bool { return c.ID.StringValue() == id })
		if index < 0 {
			return nil, "", errors.NewNotFoundf(errors.CodeNotFound, "collector cluster %q not found", id)
		}
		names = append(names, clusters[index].Name)
	}
	for _, c := range delivered {
		if isChosen(c) {
			names = append(names, c.Name)
		}
	}
	slices.Sort(names)
	names = slices.Compact(names)
	for _, name := range names {
		if slices.ContainsFunc(delivered, func(c collectorfleettypes.CollectorCluster) bool { return c.Name == name && !isChosen(c) }) {
			shared = append(shared, name)
		}
	}
	if len(shared) == 0 {
		return names, "", nil
	}
	return names, fmt.Sprintf("Another cluster has used the name %s too, so some of this data can be from there.", strings.Join(shared, ", ")), nil
}

// inClusters limits a filter for logs or traces to these clusters. No IDs mean all of them.
func (s *service) inClusters(ctx context.Context, orgID valuer.UUID, ids []string, filter string) (string, []string, error) {
	if len(ids) == 0 {
		return filter, nil, nil
	}
	clusters, err := s.store.ListClusters(ctx, orgID)
	if err != nil {
		return "", nil, err
	}
	delivered, err := s.store.ListDeliveredClusters(ctx, orgID)
	if err != nil {
		return "", nil, err
	}
	names, note, err := chosenClusters(clusters, delivered, ids)
	if err != nil {
		return "", nil, err
	}
	chosen := clusterFilter(names)
	if filter != "" {
		chosen = filter + " AND " + chosen
	}
	return chosen, clusterNotes(note), nil
}

func clusterFilter(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = collectorfleettypes.QuoteFilterValue(name)
	}
	return "resource.k8s.cluster.name IN (" + strings.Join(quoted, ", ") + ")"
}

func clusterNotes(note string) []string {
	if note == "" {
		return nil
	}
	return []string{note}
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
