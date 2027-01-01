package collectorfleet

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/querier/queriertest"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeData answers the queries of a preview and remembers their filters.
type fakeData struct {
	mu     sync.Mutex
	asked  []string
	rows   func(filter string, from time.Time) []*qbtypes.RawRow
	count  func(filter string) (uint64, error)
	series []*qbtypes.TimeSeries
}

func (d *fakeData) querier() *queriertest.MockQuerier {
	return &queriertest.MockQuerier{QueryRangeFunc: func(_ context.Context, _ valuer.UUID, req *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
		d.mu.Lock()
		defer d.mu.Unlock()
		filter := ""
		switch spec := req.CompositeQuery.Queries[0].Spec.(type) {
		case qbtypes.PromQuery:
			d.asked = append(d.asked, spec.Query)
			return makeTSResp(d.series), nil
		case qbtypes.QueryBuilderQuery[qbtypes.TraceAggregation]:
			filter = spec.Filter.Expression
		case qbtypes.QueryBuilderQuery[qbtypes.LogAggregation]:
			filter = spec.Filter.Expression
		}
		d.asked = append(d.asked, filter)
		if req.RequestType == qbtypes.RequestTypeScalar {
			count, err := d.count(filter)
			if err != nil {
				return nil, err
			}
			return &qbtypes.QueryRangeResponse{Data: qbtypes.QueryData{Results: []any{&qbtypes.ScalarData{Data: [][]any{{count}}}}}}, nil
		}
		if d.rows == nil {
			return &qbtypes.QueryRangeResponse{}, nil
		}
		return &qbtypes.QueryRangeResponse{Data: qbtypes.QueryData{Results: []any{&qbtypes.RawData{Rows: d.rows(filter, time.UnixMilli(int64(req.Start)))}}}}, nil
	}}
}

func (d *fakeData) last() string {
	return d.asked[len(d.asked)-1]
}

func setField(name, value string) collectorfleettypes.PipelineSpec {
	return collectorfleettypes.PipelineSpec{Steps: []collectorfleettypes.PipelineStep{{Type: collectorfleettypes.StepSet, Fields: []collectorfleettypes.StepField{{To: name, Value: value}}}}}
}

func TestPreview_LogsStandForAllOfTheTimeRange(t *testing.T) {
	svc, _, org, _ := newTestFleet(t)
	now := time.Now().UTC()
	var countErr error
	data := &fakeData{
		rows: func(_ string, from time.Time) []*qbtypes.RawRow {
			row := func(severity string, number uint8) *qbtypes.RawRow {
				return &qbtypes.RawRow{Timestamp: from, Data: map[string]any{
					"body": "x", "severity_text": severity, "severity_number": number,
					"resources_string":  map[string]string{"service.name": "pay"},
					"attributes_string": map[string]string{"a": "b"},
					"attributes_number": map[string]float64{"n": 1},
				}}
			}
			// Only the newest part has more logs than are read.
			if now.Sub(from) > 13*time.Minute {
				return []*qbtypes.RawRow{row("INFO", 9)}
			}
			rows := make([]*qbtypes.RawRow, previewPartSamples)
			for i := range rows {
				rows[i] = row("DEBUG", 5)
			}
			return rows
		},
		count: func(string) (uint64, error) { return 10 * previewPartSamples, countErr },
	}
	svc.SetQuerier(data.querier())
	req := &collectorfleettypes.PreviewRequest{Window: "1h", PipelineSpec: collectorfleettypes.PipelineSpec{
		Filter: "service.name = 'pay'",
		Steps:  []collectorfleettypes.PipelineStep{{Type: collectorfleettypes.StepDrop, Where: "severity_number < 9"}},
	}}
	resp, err := svc.PreviewPipeline(t.Context(), org, "logs", req)
	require.NoError(t, err)
	assert.Empty(t, resp.Error)
	assert.InDelta(t, 10*previewPartSamples+4, resp.Total, 0.01)
	assert.InDelta(t, 4, resp.Stored, 0.01)
	assert.Equal(t, previewPartSamples+4, resp.EstimatedFrom)
	require.Len(t, resp.Steps, 1)
	assert.InDelta(t, 10*previewPartSamples, resp.Steps[0].Dropped, 0.01)
	before := resp.Samples[0].Before
	assert.Equal(t, map[string]any{"a": "b", "n": 1.0}, before.Attributes)
	assert.Equal(t, map[string]string{"service.name": "pay"}, before.Resource)

	countErr = errors.NewInternalf(errors.CodeInternal, "too slow")
	resp, err = svc.PreviewPipeline(t.Context(), org, "logs", req)
	require.NoError(t, err)
	assert.Contains(t, resp.Error, "too slow")

	req.Filter = "service.name = "
	data.asked = nil
	_, err = svc.PreviewPipeline(t.Context(), org, "logs", req)
	require.Error(t, err)
	assert.Empty(t, data.asked, "a filter that is not valid must not be run")
}

func TestPreview_SamplesWholeTraces(t *testing.T) {
	svc, handler, org, _ := newTestFleet(t)
	span := func(trace, id, service string, hasError bool) *qbtypes.RawRow {
		return &qbtypes.RawRow{Timestamp: time.Now().UTC(), Data: map[string]any{
			"trace_id": trace, "span_id": id, "name": "POST /pay", "kind_string": "Server", "duration_nano": float64(250_000_000), "has_error": hasError,
			"resource": map[string]string{"service.name": service}, "attributes": map[string]any{"items": float64(2)},
		}}
	}
	first := true
	data := &fakeData{rows: func(filter string, _ time.Time) []*qbtypes.RawRow {
		if strings.Contains(filter, "trace_id IN") {
			return []*qbtypes.RawRow{span("t1", "1", "pay", false), span("t1", "2", "bank", true), span("t2", "3", "pay", false)}
		}
		if !first {
			return nil
		}
		first = false
		return []*qbtypes.RawRow{span("t1", "1", "pay", false), span("t2", "3", "pay", false)}
	}}
	svc.SetQuerier(data.querier())
	zero := 0.0
	resp, err := svc.PreviewPipeline(t.Context(), org, "traces", &collectorfleettypes.PreviewRequest{PipelineSpec: collectorfleettypes.PipelineSpec{
		Filter: "service.name = 'pay'",
		Steps: []collectorfleettypes.PipelineStep{{
			Type: collectorfleettypes.StepSample, Rules: []collectorfleettypes.SampleRule{{Where: "has_error = true", Percent: 100}}, Percent: &zero,
		}},
	}})
	require.NoError(t, err)
	require.Empty(t, resp.Error)
	dropped := map[string]bool{}
	for _, sample := range resp.Samples {
		dropped[sample.Before.SpanID] = sample.Dropped
	}
	assert.Equal(t, map[string]bool{"1": false, "3": true}, dropped, "a span of another service has the error of the trace")
	assert.InDelta(t, 250, resp.Samples[0].Before.DurationMs, 0.01)

	body := `{"samples":[{"traceId":"t1","name":"op"}],"steps":[{"type":"set","fields":[{"to":"k","value":"v"}]}]}`
	recorder := httptest.NewRecorder()
	ctx := authtypes.NewContextWithClaims(t.Context(), authtypes.Claims{OrgID: org.StringValue(), UserID: "u1"})
	handler.PreviewPipeline("traces", recorder, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)).WithContext(ContextWithCanViewYAML(ctx, false)))
	require.Equal(t, http.StatusOK, recorder.Code)
	var viewer struct {
		Data collectorfleettypes.PreviewResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &viewer))
	assert.Empty(t, viewer.Data.GeneratedYAML)
	assert.Equal(t, "v", viewer.Data.Samples[0].After.Attributes["k"])
}

func TestPreview_JoinsTheSeriesOfAHistogram(t *testing.T) {
	svc, _, org, _ := newTestFleet(t)
	series := func(labels ...string) *qbtypes.TimeSeries {
		out := &qbtypes.TimeSeries{Values: []*qbtypes.TimeSeriesValue{{Timestamp: time.Now().UnixMilli(), Value: 1}}}
		for i := 0; i < len(labels); i += 2 {
			out.Labels = append(out.Labels, promLabel(labels[i], labels[i+1]))
		}
		return out
	}
	data := &fakeData{series: []*qbtypes.TimeSeries{
		series("__name__", "latency.bucket", "le", "1", "pod", "a", "service.name", "pay"),
		series("__name__", "latency.bucket", "le", "2", "pod", "a", "service.name", "pay"),
		series("__name__", "latency.count", "pod", "a", "service.name", "pay"),
		series("__name__", "requests.count", "pod", "a"),
	}}
	svc.SetQuerier(data.querier())
	resp, err := svc.PreviewPipeline(t.Context(), org, "metrics", &collectorfleettypes.PreviewRequest{PipelineSpec: collectorfleettypes.PipelineSpec{
		Filter: "metric_name = 'latency'", Steps: []collectorfleettypes.PipelineStep{{Type: collectorfleettypes.StepRemove, Fields: []collectorfleettypes.StepField{{From: "pod"}}, Combine: "sum"}},
	}})
	require.NoError(t, err)
	require.Empty(t, resp.Error)
	assert.InDelta(t, 2, resp.Total, 0.01)
	assert.InDelta(t, 1, resp.Arrived, 0.01)
	assert.Contains(t, data.last(), `__name__=~"(?:latency)(?:[.](?:bucket|count|sum|min|max|quantile))?"`)
}

func TestPreview_OnlyReadsTheChosenClusters(t *testing.T) {
	ctx := t.Context()
	svc, _, org, _ := newTestFleet(t)
	var ids []string
	for _, name := range []string{"prod.eu", "prod-us", "dev"} {
		created, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: name})
		require.NoError(t, err)
		ids = append(ids, created.ID.StringValue())
	}
	data := &fakeData{}
	svc.SetQuerier(data.querier())
	preview := func(signal, search string, ids ...string) error {
		_, err := svc.PreviewPipeline(ctx, org, signal, &collectorfleettypes.PreviewRequest{ClusterIDs: ids, Search: search, PipelineSpec: setField("k", "v")})
		return err
	}
	logs := func(ids ...string) error { return preview("logs", "", ids...) }

	require.NoError(t, logs(ids[2]))
	assert.Equal(t, "resource.k8s.cluster.name IN ('dev')", data.last())
	require.NoError(t, preview("metrics", "", ids[:2]...))
	assert.Contains(t, data.last(), `"k8s.cluster.name"=~"prod-us|prod\\.eu"`)
	require.NoError(t, preview("traces", "a = 1 OR b = 2", ids[:2]...))
	assert.Equal(t, `(a = 1 OR b = 2) AND resource.k8s.cluster.name IN ('prod-us', 'prod.eu')`, data.last())
	require.NoError(t, preview("traces", ""))
	assert.NotContains(t, data.last(), "k8s.cluster.name")

	store := svc.(*service).store
	apply := func(id string, isDelivered bool) {
		clusterID := valuer.MustNewUUID(id)
		_, err := svc.ApplyClusterConfig(ctx, org, "u", clusterID)
		require.NoError(t, err)
		if isDelivered {
			version, err := store.GetLatestConfigVersion(ctx, clusterID)
			require.NoError(t, err)
			require.NoError(t, store.MarkConfigVersionSent(ctx, version.ID, time.Now()))
		}
	}
	rename := func(id, name, env string) {
		_, err := svc.UpdateCluster(ctx, org, valuer.MustNewUUID(id), &collectorfleettypes.UpdatableCluster{Name: name, Labels: map[string]string{"env": env}})
		require.NoError(t, err)
	}
	apply(ids[2], true)
	rename(ids[2], "test", "prod")
	require.NoError(t, logs(ids[2]))
	assert.Equal(t, "resource.k8s.cluster.name IN ('dev', 'test')", data.last(), "data from before the rename has the old name")
	rename(ids[1], "dev", "prod")
	apply(ids[1], false)
	require.NoError(t, logs(ids[2]))
	assert.Equal(t, "resource.k8s.cluster.name IN ('dev', 'test')", data.last(), "no collector of the other cluster has the name yet")
	apply(ids[1], true)
	require.NoError(t, logs(ids[2]))
	assert.Equal(t, "resource.k8s.cluster.name IN ('dev', 'test')", data.last(), "the collectors can still use the name that another cluster got")
	resp, err := svc.PreviewPipeline(ctx, org, "logs", &collectorfleettypes.PreviewRequest{ClusterIDs: ids[1:2], PipelineSpec: setField("k", "v")})
	require.NoError(t, err)
	assert.Equal(t, "resource.k8s.cluster.name IN ('dev')", data.last())
	assert.Equal(t, []string{"Another cluster has used the name dev too, so some of this data can be from there."}, resp.Notes)

	rename(ids[0], "never", "prod")
	apply(ids[0], false)
	rename(ids[0], "first", "prod")
	require.NoError(t, logs(ids[0]))
	assert.Equal(t, "resource.k8s.cluster.name IN ('first')", data.last(), "no collector got the other names")

	unknown := valuer.GenerateUUID().StringValue()
	for _, signal := range []string{"metrics", "traces", "logs"} {
		require.Error(t, preview(signal, "", unknown))
	}
}

func TestPreview_RunsTheSavedPipelinesInTheirOrder(t *testing.T) {
	ctx := t.Context()
	svc, _, org, _ := newTestFleet(t)
	fleet := svc.(*service)
	eu, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "eu"})
	require.NoError(t, err)
	us, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "us"})
	require.NoError(t, err)
	create := func(name string, enabled bool, clusterID string, spec collectorfleettypes.PipelineSpec) string {
		req := collectorfleettypes.UpdatablePipeline{Name: name, Enabled: enabled, PipelineSpec: spec, AllClusters: clusterID == ""}
		if clusterID != "" {
			req.ClusterIDs = []string{clusterID}
		}
		created, err := svc.CreatePipeline(ctx, org, "u", &collectorfleettypes.PostablePipeline{Signal: "logs", UpdatablePipeline: req})
		require.NoError(t, err)
		return created.ID.StringValue()
	}
	parse := create("Read fields", true, "", collectorfleettypes.PipelineSpec{Steps: []collectorfleettypes.PipelineStep{{Type: collectorfleettypes.StepParse, Format: "regex", Pattern: `status=(?P<status>\d+)`}}})
	clean := create("Clean logs", true, eu.ID.StringValue(), dropData("service.name = 'a'"))
	create("Off", false, "", dropData("body EXISTS"))

	log := func(cluster, service, body string) collectorfleettypes.Record {
		return collectorfleettypes.Record{Body: body, Resource: map[string]string{"k8s.cluster.name": cluster, "service.name": service}}
	}
	preview := func(target collectorfleettypes.PreviewTarget, spec collectorfleettypes.PipelineSpec, logs ...collectorfleettypes.Record) *collectorfleettypes.PreviewResponse {
		resp, err := svc.PreviewPipeline(ctx, org, "logs", &collectorfleettypes.PreviewRequest{Pipeline: &target, Samples: logs, PipelineSpec: spec})
		require.NoError(t, err)
		return resp
	}
	// by gives the pipeline of each event of a log, with "!" for the one that drops it.
	by := func(sample collectorfleettypes.PreviewSample) []string {
		var out []string
		for _, event := range sample.Events {
			name := event.Pipeline
			if event.Dropped {
				name += "!"
			}
			out = append(out, name)
		}
		return out
	}

	ok := dropData("status = '200'")
	resp := preview(collectorfleettypes.PreviewTarget{Name: "New"}, ok, log("eu", "b", "status=200"), log("eu", "a", "status=500"), log("us", "a", "status=500"))
	got := map[string][]string{}
	for _, sample := range resp.Samples {
		got[sample.Before.Resource["k8s.cluster.name"]+sample.Before.Resource["service.name"]] = by(sample)
	}
	assert.Equal(t, map[string][]string{
		"eub": {"Read fields", "New!"}, "usa": {"Read fields"},
	}, got, "the saved pipeline drops the other one in its cluster, before the new one")
	assert.Equal(t, parse, resp.Samples[0].Events[0].PipelineID)

	dropB := dropData("service.name = 'b'")
	resp = preview(collectorfleettypes.PreviewTarget{ID: clean, Name: "Clean logs"}, dropB, log("eu", "a", "x"), log("eu", "b", "x"))
	for _, sample := range resp.Samples {
		assert.Equal(t, sample.Before.Resource["service.name"] == "b", sample.Dropped, "the edited steps replace the saved ones")
	}

	now := time.Now().UTC()
	report := func() *collectorfleettypes.CollectorConfigVersion {
		latest, err := fleet.store.GetLatestConfigVersion(ctx, eu.ID)
		require.NoError(t, err)
		require.NoError(t, fleet.store.UpsertInstance(ctx, InstanceHeartbeat{
			ClusterID: eu.ID, InstanceUID: "one", State: collectorfleettypes.StateConnected, HasHealth: true,
			ConfigHash: latest.DeliveryHash(collectorfleettypes.RoleStandalone), ConfigState: collectorfleettypes.VersionStateApplied, SeenAt: now,
		}))
		return latest
	}
	_, err = svc.ApplyClusterConfig(ctx, org, "admin", eu.ID)
	require.NoError(t, err)
	latest := report()
	svc.SetQuerier((&fakeData{rows: func(filter string, _ time.Time) []*qbtypes.RawRow {
		if !strings.HasSuffix(filter, " AND resource.k8s.cluster.name IN ('eu')") || !strings.Contains(filter, "service.name") {
			return nil
		}
		return []*qbtypes.RawRow{{
			Timestamp: now.Add(-48 * time.Hour),
			Data:      map[string]any{"body": "old", "resources_string": map[string]string{"service.name": "a", "k8s.cluster.name": "eu"}},
		}}
	}}).querier())
	older := func(clusterIDs ...string) *collectorfleettypes.PreviewResponse {
		resp, err := svc.PreviewPipeline(ctx, org, "logs", &collectorfleettypes.PreviewRequest{Pipeline: &collectorfleettypes.PreviewTarget{ID: clean, Name: "Clean logs"}, ClusterIDs: clusterIDs, PipelineSpec: dropB})
		require.NoError(t, err)
		return resp
	}
	resp = older()
	require.Len(t, resp.Samples, 1)
	assert.True(t, resp.Samples[0].Older)
	assert.False(t, resp.Samples[0].Dropped, "the edit brings them back")
	assert.Zero(t, resp.Total)
	assert.Contains(t, resp.Notes, `Step 1 of "Clean logs" already runs and drops some logs, so no new ones arrive. Older ones are shown instead.`)
	assert.Empty(t, older(us.ID.StringValue()).Samples, "the step does not run there")

	require.NoError(t, fleet.store.UpdateConfigVersionStateByID(ctx, latest.ID, collectorfleettypes.VersionStateApplied, now))
	_, err = svc.UpdatePipeline(ctx, org, valuer.MustNewUUID(clean), "u", &collectorfleettypes.UpdatablePipeline{Name: "Clean logs", Enabled: true, PipelineSpec: dropB, ClusterIDs: []string{eu.ID.StringValue()}})
	require.NoError(t, err)
	_, err = svc.ApplyClusterConfig(ctx, org, "admin", eu.ID)
	require.NoError(t, err)
	require.Len(t, older(eu.ID.StringValue()).Samples, 1, "the collectors still run the step from before the edit")

	require.NoError(t, fleet.store.MarkConfigVersionSent(ctx, latest.ID, now))
	_, err = svc.UpdateCluster(ctx, org, eu.ID, &collectorfleettypes.UpdatableCluster{Name: "europe"})
	require.NoError(t, err)
	resp = preview(collectorfleettypes.PreviewTarget{Name: "New"}, ok, log("eu", "b", "x"), log("europe", "b", "x"))
	assert.Zero(t, resp.Stored, "the pipeline also runs on data with the former name")

	percent := 1.0
	sample := collectorfleettypes.PipelineSpec{Steps: []collectorfleettypes.PipelineStep{{Type: collectorfleettypes.StepSample, Percent: &percent}}}
	sampling := create("Sample", true, "", sample)
	_, err = svc.ApplyClusterConfig(ctx, org, "admin", eu.ID)
	require.NoError(t, err)
	report()
	plan, err := fleet.planPreview(ctx, org, "logs", &collectorfleettypes.PreviewRequest{Pipeline: &collectorfleettypes.PreviewTarget{ID: sampling}, PipelineSpec: sample})
	require.NoError(t, err)
	edited := plan.pipelines[len(plan.pipelines)-1]
	assert.True(t, edited.Done("europe", sample.Steps[0]))
	assert.True(t, edited.Done("eu", sample.Steps[0]), "stored logs keep the former name of their cluster")
	assert.False(t, edited.Done("us", sample.Steps[0]))
	sample.Filter = "service.name = 'c'"
	plan, err = fleet.planPreview(ctx, org, "logs", &collectorfleettypes.PreviewRequest{Pipeline: &collectorfleettypes.PreviewTarget{ID: sampling}, PipelineSpec: sample})
	require.NoError(t, err)
	assert.False(t, plan.pipelines[len(plan.pipelines)-1].Done("europe", sample.Steps[0]), "another filter changes what the step does")
}

func TestPreview_LooksForOlderSamplesOnlyWhenNeeded(t *testing.T) {
	start := time.Date(2027, 1, 8, 0, 0, 0, 0, time.UTC)
	plan := previewPlan{running: []runningDrop{{pipeline: "a", step: 1, filter: "a"}, {pipeline: "b", step: 2, filter: "b", isEdited: true}}}
	var asked []string
	fetch := func(filter string, from, to time.Time) ([]string, error) {
		asked = append(asked, filter+" "+from.Format("02")+"-"+to.Format("02"))
		if filter == "a" {
			return []string{"old"}, nil
		}
		return nil, nil
	}

	found, _ := olderSamples(plan, "logs", false, start, fetch)
	assert.Empty(t, found)
	assert.Equal(t, []string{"b 07-08", "b 01-07"}, asked, "only the edited step, and the longer range without the first one")

	asked = nil
	found, notes := olderSamples(plan, "logs", true, start, fetch)
	assert.Equal(t, []string{"old"}, found)
	assert.Len(t, notes, 2)
	assert.Equal(t, []string{"a 07-08", "b 07-08", "b 01-07"}, asked)
}
