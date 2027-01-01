package collectorfleet

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/querier/queriertest"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPreviewMetricsRules_AllRulesAndCardinalityCollapse(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)

	now := time.Now().UTC()
	samples := []collectorfleettypes.MetricSample{
		{Name: "http_requests_total", Labels: map[string]string{"pod": "p1", "env": "prod", "old": "v1"}, Value: 10, Timestamp: now},
		{Name: "http_requests_total", Labels: map[string]string{"pod": "p2", "env": "prod", "old": "v1"}, Value: 20, Timestamp: now},
		{Name: "debug_internal_gauge", Labels: map[string]string{"pod": "p1"}, Value: 1, Timestamp: now},
		{Name: "cpu_usage", Labels: map[string]string{"env": "prod", "extra": "x"}, Value: 0.4, Timestamp: now},
	}

	resp, err := svc.PreviewMetricsRules(ctx, orgA, &collectorfleettypes.MetricPreviewRequest{
		Samples: samples,
		Rules: []collectorfleettypes.MetricProcessingRule{
			{Type: collectorfleettypes.MetricRuleDropMetric, Match: "^debug_"},
			{Type: collectorfleettypes.MetricRuleDropLabel, Label: "pod"},
			{Type: collectorfleettypes.MetricRuleRenameLabel, Label: "old", Target: "version"},
			{Type: collectorfleettypes.MetricRuleSetLabel, Label: "tier", Value: "web$1"},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.SampleSourceProvided, resp.SampleSource)
	assert.Equal(t, 4, resp.BeforeCount)
	assert.Equal(t, 3, resp.AfterCount)
	assert.Equal(t, 1, resp.DroppedCount)
	// 4 unique series collapse to 2 (http_requests_total merges after dropping pod, debug dropped, cpu stays).
	assert.Equal(t, 4, resp.UniqueSeriesBefore)
	assert.Equal(t, 2, resp.UniqueSeriesAfter)
	assert.InDelta(t, 50.0, resp.ReductionPercent, 0.1)

	require.Len(t, resp.Diffs, 4)
	assert.False(t, resp.Diffs[0].Dropped)
	assert.Equal(t, map[string]string{"env": "prod", "version": "v1", "tier": "web$1"}, resp.Diffs[0].After.Labels)
	assert.True(t, resp.Diffs[2].Dropped)
	assert.Contains(t, resp.GeneratedYAML, "web$$1")
	assert.Contains(t, resp.GeneratedYAML, "transform/metrics")

	// keep_metric and keep_label rules.
	keepResp, err := svc.PreviewMetricsRules(ctx, orgA, &collectorfleettypes.MetricPreviewRequest{
		Samples: samples,
		Rules: []collectorfleettypes.MetricProcessingRule{
			{Type: collectorfleettypes.MetricRuleKeepMetric, Match: "^cpu_"},
			{Type: collectorfleettypes.MetricRuleKeepLabel, Label: "^env$"},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, 1, keepResp.AfterCount)
	assert.Equal(t, 3, keepResp.DroppedCount)
	assert.Equal(t, map[string]string{"env": "prod"}, keepResp.Diffs[3].After.Labels)
}

func TestPreviewMetricsRules_LiveFetchAndValidation(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)

	nowMs := time.Now().UTC().UnixMilli()
	var capturedExpr string
	svc.SetQuerier(&queriertest.MockQuerier{
		QueryRangeFunc: func(_ context.Context, _ valuer.UUID, req *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
			capturedExpr = req.CompositeQuery.Queries[0].Spec.(qbtypes.PromQuery).Query
			return makeTSResp([]*qbtypes.TimeSeries{{
				Labels: []*qbtypes.Label{
					promLabel("__name__", "http_requests_total"),
					promLabel("job", "payments"),
					promLabel("k8s.cluster.name", "prod"),
				},
				Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 99}},
			}}), nil
		},
	})

	resp, err := svc.PreviewMetricsRules(ctx, orgA, &collectorfleettypes.MetricPreviewRequest{
		Window:      "1h",
		MetricName:  "http_requests_total",
		JobName:     "payments",
		ClusterName: "prod",
		Rules:       []collectorfleettypes.MetricProcessingRule{{Type: collectorfleettypes.MetricRuleDropLabel, Label: "job"}},
	})
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.SampleSourceLive, resp.SampleSource)
	assert.Equal(t, 1, resp.BeforeCount)
	assert.Contains(t, capturedExpr, `__name__="http_requests_total"`)
	assert.Contains(t, capturedExpr, `job="payments"`)
	assert.Contains(t, capturedExpr, `"k8s.cluster.name"="prod"`)

	// Invalid regex and ${...} are rejected.
	_, err = svc.PreviewMetricsRules(ctx, orgA, &collectorfleettypes.MetricPreviewRequest{
		Samples: []collectorfleettypes.MetricSample{{Name: "a"}},
		Rules:   []collectorfleettypes.MetricProcessingRule{{Type: collectorfleettypes.MetricRuleDropMetric, Match: "["}},
	})
	assert.Error(t, err)

	_, err = svc.PreviewMetricsRules(ctx, orgA, &collectorfleettypes.MetricPreviewRequest{
		MetricName: "${env:METRIC}",
	})
	assert.Error(t, err)
}

func TestPreviewTracesRules_AllRulesTailSampleAndLiveFetch(t *testing.T) {
	ctx := t.Context()
	svc, h, orgA, _ := newTestFleet(t)

	now := time.Now().UTC()
	spans := []collectorfleettypes.TraceSampleSpan{
		{TraceID: "t1", SpanID: "s1", ServiceName: "payments", Name: "GET /health", DurationMs: 5, StatusCode: "OK", Timestamp: now},
		{TraceID: "t2", SpanID: "s2", ServiceName: "payments", Name: "POST /charge", DurationMs: 120, StatusCode: "ERROR", Attributes: map[string]any{"user.email": "a@b.com", "old": "1", "drop_me": "bye"}, Timestamp: now},
		{TraceID: "t3", SpanID: "s3", ServiceName: "payments", Name: "GET /slow", DurationMs: 850, StatusCode: "OK", Timestamp: now},
		{TraceID: "t4", SpanID: "s4", ServiceName: "payments", Name: "GET /fast", DurationMs: 12, StatusCode: "OK", Timestamp: now},
	}

	resp, err := svc.PreviewTracesRules(ctx, orgA, &collectorfleettypes.TracePreviewRequest{
		Spans: spans,
		Rules: []collectorfleettypes.TraceProcessingRule{
			{Type: collectorfleettypes.TraceRuleDropSpan, NameMatch: "/health$"},
			{Type: collectorfleettypes.TraceRuleRedactAttribute, Key: "user.email"},
			{Type: collectorfleettypes.TraceRuleRemoveAttribute, Key: "drop_me"},
			{Type: collectorfleettypes.TraceRuleRenameAttribute, Key: "old", Target: "new"},
			{Type: collectorfleettypes.TraceRuleSetAttribute, Key: "env", Value: "prod$1"},
			{Type: collectorfleettypes.TraceRuleTailSample, KeepErrors: true, MinDurationMs: 500, SamplePercent: 0},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.SampleSourceProvided, resp.SampleSource)
	assert.Equal(t, 4, resp.BeforeCount)
	assert.Equal(t, 2, resp.AfterCount) // error span + slow span kept
	assert.Equal(t, 2, resp.DroppedCount)
	assert.InDelta(t, 50.0, resp.ReductionPercent, 0.1)

	assert.True(t, resp.Diffs[0].Dropped)
	assert.Equal(t, []collectorfleettypes.PreviewStep{{Rule: 1, Text: "matches the drop rule", Dropped: true}}, resp.Diffs[0].Steps)

	require.NotNil(t, resp.Diffs[1].After)
	assert.Contains(t, resp.Diffs[1].Steps, collectorfleettypes.PreviewStep{Rule: 6, Text: "kept: trace with an error"})
	assert.Equal(t, "[REDACTED]", resp.Diffs[1].After.Attributes["user.email"])
	assert.Equal(t, "1", resp.Diffs[1].After.Attributes["new"])
	assert.Equal(t, "prod$1", resp.Diffs[1].After.Attributes["env"])
	_, hasDrop := resp.Diffs[1].After.Attributes["drop_me"]
	assert.False(t, hasDrop)

	assert.Contains(t, resp.Diffs[2].Steps, collectorfleettypes.PreviewStep{Rule: 6, Text: "kept: slow trace (>= 500 ms)"})
	assert.True(t, resp.Diffs[3].Dropped)
	assert.Contains(t, resp.GeneratedYAML, "tail_sampling")
	assert.Contains(t, resp.GeneratedYAML, "prod$$1")
	require.Len(t, resp.Notes, 1)
	assert.Contains(t, resp.Notes[0], "same collector")

	// Live raw span fetch via MockQuerier.
	svc.SetQuerier(&queriertest.MockQuerier{
		QueryRangeFunc: func(_ context.Context, _ valuer.UUID, req *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
			assert.Equal(t, qbtypes.RequestTypeRaw, req.RequestType)
			spec := req.CompositeQuery.Queries[0].Spec.(qbtypes.QueryBuilderQuery[qbtypes.TraceAggregation])
			assert.Empty(t, spec.SelectFields)
			assert.Equal(t, `service.name = 'check\\out\'s'`, spec.Filter.Expression)
			return &qbtypes.QueryRangeResponse{
				Type: qbtypes.RequestTypeRaw,
				Data: qbtypes.QueryData{
					Results: []any{
						&qbtypes.RawData{
							QueryName: "A",
							Rows: []*qbtypes.RawRow{{
								Timestamp: now,
								Data: map[string]any{
									"trace_id":           "abc",
									"span_id":            "def",
									"kind_string":        "Server",
									"resource":           map[string]string{"service.name": "checkout"},
									"attributes":         map[string]any{"user.email": "a@b.com", "items": float64(2)},
									"http_method":        "POST",
									"name":               "POST /pay",
									"duration_nano":      float64(250_000_000),
									"status_code_string": "OK",
									"has_error":          true,
								},
							}},
						},
					},
				},
			}, nil
		},
	})
	liveResp, err := svc.PreviewTracesRules(ctx, orgA, &collectorfleettypes.TracePreviewRequest{
		Window:  "15m",
		Service: `check\out's`,
		Rules: []collectorfleettypes.TraceProcessingRule{
			{Type: collectorfleettypes.TraceRuleRedactAttribute, Key: "user.email"},
			{Type: collectorfleettypes.TraceRuleTailSample, KeepErrors: true},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.SampleSourceLive, liveResp.SampleSource)
	assert.Equal(t, 1, liveResp.AfterCount)
	before := liveResp.Diffs[0].Before
	assert.Equal(t, "ERROR", before.StatusCode)
	assert.Equal(t, []string{"abc", "def", "checkout", "Server"}, []string{before.TraceID, before.SpanID, before.ServiceName, before.Kind})
	assert.Equal(t, map[string]any{"user.email": "[REDACTED]", "items": float64(2)}, liveResp.Diffs[0].After.Attributes)
	assert.InDelta(t, 250.0, liveResp.Diffs[0].Before.DurationMs, 0.01)

	// Viewer handler strips generatedYaml while preserving diff results.
	req := httptest.NewRequest(http.MethodPost, "/preview/traces", strings.NewReader(`{"spans":[{"traceId":"t1","spanId":"s1","serviceName":"a","name":"op","durationMs":10,"statusCode":"OK"}],"rules":[{"type":"set_attribute","key":"k","value":"v"}]}`))
	rctx := authtypes.NewContextWithClaims(req.Context(), authtypes.Claims{OrgID: orgA.StringValue(), UserID: "u1"})
	rr := httptest.NewRecorder()
	h.PreviewTracesRules(rr, req.WithContext(ContextWithCanViewYAML(rctx, false)))
	require.Equal(t, http.StatusOK, rr.Code)
	var env struct {
		Data collectorfleettypes.TracePreviewResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &env))
	assert.Empty(t, env.Data.GeneratedYAML)
	assert.Equal(t, 1, env.Data.AfterCount)

	// Invalid samplePercent and invalid regex are rejected.
	_, err = svc.PreviewTracesRules(ctx, orgA, &collectorfleettypes.TracePreviewRequest{
		Spans: spans,
		Rules: []collectorfleettypes.TraceProcessingRule{{Type: collectorfleettypes.TraceRuleTailSample, SamplePercent: 150}},
	})
	assert.Error(t, err)
	_, err = svc.PreviewTracesRules(ctx, orgA, &collectorfleettypes.TracePreviewRequest{
		Spans: spans,
		Rules: []collectorfleettypes.TraceProcessingRule{{Type: collectorfleettypes.TraceRuleDropSpan, NameMatch: "("}},
	})
	assert.Error(t, err)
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
	var asked string
	svc.SetQuerier(&queriertest.MockQuerier{
		QueryRangeFunc: func(_ context.Context, _ valuer.UUID, req *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
			switch spec := req.CompositeQuery.Queries[0].Spec.(type) {
			case qbtypes.PromQuery:
				asked = spec.Query
			case qbtypes.QueryBuilderQuery[qbtypes.TraceAggregation]:
				asked = spec.Filter.Expression
			case qbtypes.QueryBuilderQuery[qbtypes.LogAggregation]:
				asked = spec.Filter.Expression
			}
			return &qbtypes.QueryRangeResponse{}, nil
		},
	})
	metrics := func(ids ...string) error {
		_, err := svc.PreviewMetricsRules(ctx, org, &collectorfleettypes.MetricPreviewRequest{ClusterIDs: ids, Rules: []collectorfleettypes.MetricProcessingRule{{Type: collectorfleettypes.MetricRuleDropLabel, Label: "pod"}}})
		return err
	}
	traces := func(ids ...string) error {
		_, err := svc.PreviewTracesRules(ctx, org, &collectorfleettypes.TracePreviewRequest{ClusterIDs: ids, Filter: "a = 1 OR b = 2", Rules: []collectorfleettypes.TraceProcessingRule{{Type: collectorfleettypes.TraceRuleRedactAttribute, Key: "k"}}})
		return err
	}

	logs := func(ids ...string) error {
		_, err := svc.PreviewLogsRules(ctx, org, &collectorfleettypes.LogPreviewRequest{ClusterIDs: ids, Rules: []collectorfleettypes.LogProcessingRule{{Type: collectorfleettypes.LogRuleRedactAttribute, Key: "k"}}})
		return err
	}

	require.NoError(t, logs(ids[2]))
	assert.Equal(t, "resource.k8s.cluster.name IN ('dev')", asked)
	require.NoError(t, metrics(ids[:2]...))
	assert.Contains(t, asked, `"k8s.cluster.name"=~"prod-us|prod\\.eu"`)
	require.NoError(t, traces(ids[:2]...))
	assert.Equal(t, `(a = 1 OR b = 2) AND resource.k8s.cluster.name IN ('prod-us', 'prod.eu')`, asked)
	require.NoError(t, traces())
	assert.NotContains(t, asked, "k8s.cluster.name")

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
	assert.Equal(t, "resource.k8s.cluster.name IN ('dev', 'test')", asked, "data from before the rename has the old name")
	rename(ids[1], "dev", "prod")
	apply(ids[1], false)
	require.NoError(t, logs(ids[2]))
	assert.Equal(t, "resource.k8s.cluster.name IN ('dev', 'test')", asked, "no collector of the other cluster has the name yet")
	apply(ids[1], true)
	require.NoError(t, logs(ids[2]))
	assert.Equal(t, "resource.k8s.cluster.name IN ('dev', 'test')", asked, "the collectors can still use the name that another cluster got")
	resp, err := svc.PreviewLogsRules(ctx, org, &collectorfleettypes.LogPreviewRequest{ClusterIDs: ids[1:2], Rules: []collectorfleettypes.LogProcessingRule{{Type: collectorfleettypes.LogRuleRedactAttribute, Key: "k"}}})
	require.NoError(t, err)
	assert.Equal(t, "resource.k8s.cluster.name IN ('dev')", asked)
	assert.Equal(t, []string{"Another cluster has used the name dev too, so some of this data can be from there."}, resp.Notes)

	rename(ids[0], "never", "prod")
	apply(ids[0], false)
	rename(ids[0], "first", "prod")
	require.NoError(t, logs(ids[0]))
	assert.Equal(t, "resource.k8s.cluster.name IN ('first')", asked, "no collector got the other names")
	apply(ids[0], true)
	rename(ids[0], "second", "staging")

	svc.SetQuerier(&queriertest.MockQuerier{QueryRangeFunc: func(context.Context, valuer.UUID, *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
		return makeTSResp([]*qbtypes.TimeSeries{{
			Labels: []*qbtypes.Label{promLabel("__name__", "up"), promLabel("env", "prod"), promLabel("pod", "a"), promLabel("k8s.cluster.name", "first")},
			Values: []*qbtypes.TimeSeriesValue{{Timestamp: time.Now().UnixMilli(), Value: 1}},
		}}), nil
	}})
	kept, err := svc.PreviewMetricsRules(ctx, org, &collectorfleettypes.MetricPreviewRequest{Rules: []collectorfleettypes.MetricProcessingRule{{Type: collectorfleettypes.MetricRuleKeepLabel, Label: "^job$"}}})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"env": "prod", "k8s.cluster.name": "first"}, kept.Diffs[0].After.Labels, "collectors still set the name and labels that they got")

	unknown := valuer.GenerateUUID().StringValue()
	require.Error(t, metrics(unknown))
	require.Error(t, traces(unknown))
	require.Error(t, logs(unknown))
}

func TestPreview_RunsTheSavedPipelinesInTheirOrder(t *testing.T) {
	ctx := t.Context()
	svc, _, org, _ := newTestFleet(t)
	fleet := svc.(*service)
	eu, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "eu"})
	require.NoError(t, err)
	us, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "us"})
	require.NoError(t, err)
	create := func(name string, enabled bool, clusterID string, rules ...collectorfleettypes.LogProcessingRule) string {
		req := collectorfleettypes.UpdatablePipeline{Name: name, Enabled: enabled, LogRules: rules, AllClusters: clusterID == ""}
		if clusterID != "" {
			req.ClusterIDs = []string{clusterID}
		}
		created, err := svc.CreatePipeline(ctx, org, "u", &collectorfleettypes.PostablePipeline{Signal: "logs", UpdatablePipeline: req})
		require.NoError(t, err)
		return created.ID.StringValue()
	}
	dropA := collectorfleettypes.LogProcessingRule{Type: collectorfleettypes.LogRuleDrop, Service: "a"}
	parse := create("Read fields", true, "", collectorfleettypes.LogProcessingRule{Type: collectorfleettypes.LogRuleParseRegex, Pattern: `status=(?P<status>\d+)`})
	clean := create("Clean logs", true, eu.ID.StringValue(), dropA)
	create("Off", false, "", collectorfleettypes.LogProcessingRule{Type: collectorfleettypes.LogRuleDrop, BodyMatch: "."})

	log := func(cluster, service, body string) collectorfleettypes.LogSample {
		return collectorfleettypes.LogSample{ServiceName: service, Body: body, Resource: map[string]string{"k8s.cluster.name": cluster, "service.name": service}}
	}
	preview := func(target collectorfleettypes.PreviewTarget, rules []collectorfleettypes.LogProcessingRule, logs ...collectorfleettypes.LogSample) *collectorfleettypes.LogPreviewResponse {
		resp, err := svc.PreviewLogsRules(ctx, org, &collectorfleettypes.LogPreviewRequest{Pipeline: &target, Logs: logs, Rules: rules})
		require.NoError(t, err)
		return resp
	}

	ok := []collectorfleettypes.LogProcessingRule{{Type: collectorfleettypes.LogRuleDrop, AttributeCondition: collectorfleettypes.AttributeCondition{Attribute: "status", AttributeMatch: "^200$"}}}
	resp := preview(collectorfleettypes.PreviewTarget{Name: "New"}, ok, log("eu", "b", "status=200"), log("eu", "a", "status=500"), log("us", "a", "status=500"))
	read := collectorfleettypes.PreviewStep{PipelineID: parse, Pipeline: "Read fields", Rule: 1, Text: "read status"}
	assert.Equal(t, []collectorfleettypes.PreviewStep{read, {Pipeline: "New", Rule: 1, Text: "matches the drop rule", Dropped: true}}, resp.Diffs[0].Steps)
	assert.Equal(t, []collectorfleettypes.PreviewStep{read, {PipelineID: clean, Pipeline: "Clean logs", Rule: 1, Text: "matches the drop rule", Dropped: true}}, resp.Diffs[1].Steps)
	assert.Equal(t, []collectorfleettypes.PreviewStep{read}, resp.Diffs[2].Steps, "the other cluster does not run the pipeline that drops it")

	dropB := []collectorfleettypes.LogProcessingRule{{Type: collectorfleettypes.LogRuleDrop, Service: "b"}}
	resp = preview(collectorfleettypes.PreviewTarget{ID: clean, Name: "Clean logs"}, dropB, log("eu", "a", "x"), log("eu", "b", "x"))
	assert.False(t, resp.Diffs[0].Dropped, "the edited rules replace the saved ones")
	assert.True(t, resp.Diffs[1].Dropped)

	now := time.Now().UTC()
	version, err := svc.ApplyClusterConfig(ctx, org, "admin", eu.ID)
	require.NoError(t, err)
	latest, err := fleet.store.GetLatestConfigVersion(ctx, eu.ID)
	require.NoError(t, err)
	require.Equal(t, version.Version, latest.Version)
	require.NoError(t, fleet.store.UpsertInstance(ctx, InstanceHeartbeat{
		ClusterID: eu.ID, InstanceUID: "one", State: collectorfleettypes.StateConnected, HasHealth: true,
		ConfigHash: latest.DeliveryHash(), ConfigState: collectorfleettypes.VersionStateApplied, SeenAt: now,
	}))
	svc.SetQuerier(&queriertest.MockQuerier{
		QueryRangeFunc: func(_ context.Context, _ valuer.UUID, req *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
			spec := req.CompositeQuery.Queries[0].Spec.(qbtypes.QueryBuilderQuery[qbtypes.LogAggregation])
			if !strings.HasSuffix(spec.Filter.Expression, "resource.service.name = 'a' AND resource.k8s.cluster.name IN ('eu')") {
				return &qbtypes.QueryRangeResponse{}, nil
			}
			return &qbtypes.QueryRangeResponse{Data: qbtypes.QueryData{Results: []any{&qbtypes.RawData{Rows: []*qbtypes.RawRow{{
				Timestamp: now.Add(-48 * time.Hour),
				Data:      map[string]any{"body": "old", "resources_string": map[string]string{"service.name": "a", "k8s.cluster.name": "eu"}},
			}}}}}}, nil
		},
	})
	older := func(clusterID string) *collectorfleettypes.LogPreviewResponse {
		resp, err := svc.PreviewLogsRules(ctx, org, &collectorfleettypes.LogPreviewRequest{Pipeline: &collectorfleettypes.PreviewTarget{ID: clean, Name: "Clean logs"}, ClusterIDs: []string{clusterID}, Rules: dropB})
		require.NoError(t, err)
		return resp
	}
	resp, err = svc.PreviewLogsRules(ctx, org, &collectorfleettypes.LogPreviewRequest{Pipeline: &collectorfleettypes.PreviewTarget{ID: clean, Name: "Clean logs"}, Rules: dropB})
	require.NoError(t, err)
	require.Len(t, resp.Diffs, 1)
	assert.True(t, resp.Diffs[0].Older)
	assert.False(t, resp.Diffs[0].Dropped, "the edit brings them back")
	assert.Zero(t, resp.BeforeCount)
	assert.Contains(t, resp.Notes, `Rule 1 of "Clean logs" already runs and drops some logs, so no new ones arrive. Older ones are shown instead.`)
	assert.Empty(t, older(us.ID.StringValue()).Diffs, "the rule does not run there")

	require.NoError(t, fleet.store.UpdateConfigVersionStateByID(ctx, latest.ID, collectorfleettypes.VersionStateApplied, now))
	_, err = svc.UpdatePipeline(ctx, org, valuer.MustNewUUID(clean), "u", &collectorfleettypes.UpdatablePipeline{Name: "Clean logs", Enabled: true, LogRules: dropB, ClusterIDs: []string{eu.ID.StringValue()}})
	require.NoError(t, err)
	_, err = svc.ApplyClusterConfig(ctx, org, "admin", eu.ID)
	require.NoError(t, err)
	require.Len(t, older(eu.ID.StringValue()).Diffs, 1, "the collectors still run the rule from before the edit")

	require.NoError(t, fleet.store.MarkConfigVersionSent(ctx, latest.ID, now))
	_, err = svc.UpdateCluster(ctx, org, eu.ID, &collectorfleettypes.UpdatableCluster{Name: "europe"})
	require.NoError(t, err)
	resp = preview(collectorfleettypes.PreviewTarget{Name: "New"}, ok, log("eu", "b", "x"), log("europe", "b", "x"))
	assert.Equal(t, 2, resp.DroppedCount, "the pipeline also runs on data with the former name")

	sample := []collectorfleettypes.LogProcessingRule{{Type: collectorfleettypes.LogRuleSample, SamplePercent: 0.0001}}
	sampling := create("Sample", true, "", sample...)
	_, err = svc.ApplyClusterConfig(ctx, org, "admin", eu.ID)
	require.NoError(t, err)
	latest, err = fleet.store.GetLatestConfigVersion(ctx, eu.ID)
	require.NoError(t, err)
	require.NoError(t, fleet.store.UpsertInstance(ctx, InstanceHeartbeat{
		ClusterID: eu.ID, InstanceUID: "one", State: collectorfleettypes.StateConnected, HasHealth: true,
		ConfigHash: latest.DeliveryHash(), ConfigState: collectorfleettypes.VersionStateApplied, SeenAt: now,
	}))
	plan, err := planPreview(ctx, fleet, org, previewRequest[collectorfleettypes.LogProcessingRule]{
		signal: "logs", target: &collectorfleettypes.PreviewTarget{ID: sampling}, draft: sample,
		saved:   func(r collectorfleettypes.ClusterRules) []collectorfleettypes.LogProcessingRule { return r.Logs },
		dropped: collectorfleettypes.LogProcessingRule.DroppedFilter,
	})
	require.NoError(t, err)
	edited := plan.pipelines[len(plan.pipelines)-1]
	assert.True(t, edited.Done("europe", sample[0]))
	assert.True(t, edited.Done("eu", sample[0]), "stored logs keep the former name of their cluster")
	assert.False(t, edited.Done("us", sample[0]))
}

func TestPreview_LooksForOlderSamplesOnlyWhenNeeded(t *testing.T) {
	start := time.Date(2027, 1, 8, 0, 0, 0, 0, time.UTC)
	plan := previewPlan[string]{running: []runningDrop{{pipeline: "a", rule: 1, filter: "a"}, {pipeline: "b", rule: 2, filter: "b", isEdited: true}}}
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
	assert.Equal(t, []string{"b 07-08", "b 01-07"}, asked, "only the edited rule, and the longer range without the first one")

	asked = nil
	found, notes := olderSamples(plan, "logs", true, start, fetch)
	assert.Equal(t, []string{"old"}, found)
	assert.Len(t, notes, 2)
	assert.Equal(t, []string{"a 07-08", "b 07-08", "b 01-07"}, asked)
}
