package collectorfleet

import (
	"fmt"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/gorilla/mux"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPipelines_ShowWhatBecameOfThemInEachCluster(t *testing.T) {
	svc, _, org, otherOrg := newTestFleet(t)
	ctx := t.Context()
	fleet := svc.(*service)
	prod, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "prod", DataEndpoint: "http://ingest:4318"})
	require.NoError(t, err)
	_, err = svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "staging", DataEndpoint: "http://ingest:4318"})
	require.NoError(t, err)

	rules := collectorfleettypes.UpdatablePipeline{
		Name: "drop go", Enabled: true, ClusterIDs: []string{prod.ID.StringValue()},
		MetricRules: []collectorfleettypes.MetricProcessingRule{{Type: collectorfleettypes.MetricRuleDropMetric, Match: "^go_"}},
	}
	created, err := svc.CreatePipeline(ctx, org, "admin@example.com", &collectorfleettypes.PostablePipeline{Signal: "metrics", UpdatablePipeline: rules})
	require.NoError(t, err)
	assert.Equal(t, "admin@example.com", created.CreatedBy)

	status := func() collectorfleettypes.PipelineClusterStatus {
		t.Helper()
		list, err := svc.ListPipelines(ctx, org, "metrics")
		require.NoError(t, err)
		require.Len(t, list, 1)
		require.Len(t, list[0].Clusters, 1, "only the chosen cluster")
		return list[0].Clusters[0]
	}
	assert.Equal(t, collectorfleettypes.PipelineStateNotApplied, status().State)

	_, err = svc.ApplyClusterConfig(ctx, org, "admin@example.com", prod.ID)
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.VersionStatePending, status().State)

	report := func(state, reason string) {
		t.Helper()
		latest, err := fleet.store.GetLatestConfigVersion(ctx, prod.ID)
		require.NoError(t, err)
		require.NoError(t, fleet.store.UpsertInstance(ctx, InstanceHeartbeat{
			ClusterID: prod.ID, InstanceUID: "one", State: collectorfleettypes.StateConnected, HasHealth: true,
			ConfigHash: latest.DeliveryHash(), ConfigState: state, ConfigError: reason, SeenAt: time.Now().UTC(),
		}))
	}
	report(collectorfleettypes.VersionStateFailed, "bad rule")
	assert.Equal(t, collectorfleettypes.VersionStateFailed, status().State)
	assert.Equal(t, "bad rule", status().Error)
	report(collectorfleettypes.VersionStateApplied, "")
	assert.Equal(t, collectorfleettypes.VersionStateApplied, status().State)

	rules.MetricRules[0].Match = "^process_"
	_, err = svc.UpdatePipeline(ctx, org, created.ID, "editor@example.com", &rules)
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.PipelineStateNotApplied, status().State)

	_, err = svc.UpdatePipeline(ctx, otherOrg, created.ID, "x", &rules)
	require.Error(t, err, "another organization")
	require.Error(t, svc.DeletePipeline(ctx, otherOrg, created.ID))

	require.NoError(t, svc.DeleteCluster(ctx, org, prod.ID))
	list, err := svc.ListPipelines(ctx, org, "metrics")
	require.NoError(t, err)
	assert.Empty(t, list[0].ClusterIDs)
	assert.Empty(t, list[0].Clusters, "a pipeline of a deleted cluster must not move to the others")
}

func TestPipelines_StateIsTheOneOfThePipeline(t *testing.T) {
	svc, _, org, _ := newTestFleet(t)
	ctx := t.Context()
	fleet := svc.(*service)
	prod, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "prod", DataEndpoint: "http://ingest:4318"})
	require.NoError(t, err)
	create := func(name string) valuer.UUID {
		created, err := svc.CreatePipeline(ctx, org, "u", &collectorfleettypes.PostablePipeline{Signal: "metrics", UpdatablePipeline: collectorfleettypes.UpdatablePipeline{
			Name: name, Enabled: true, ClusterIDs: []string{prod.ID.StringValue()},
			MetricRules: []collectorfleettypes.MetricProcessingRule{{Type: collectorfleettypes.MetricRuleDropMetric, Match: name}},
		}})
		require.NoError(t, err)
		return created.ID
	}
	applyAndReport := func(state string) {
		_, err := svc.ApplyClusterConfig(ctx, org, "u", prod.ID)
		require.NoError(t, err)
		latest, err := fleet.store.GetLatestConfigVersion(ctx, prod.ID)
		require.NoError(t, err)
		require.NoError(t, fleet.store.UpsertInstance(ctx, InstanceHeartbeat{
			ClusterID: prod.ID, InstanceUID: "one", State: collectorfleettypes.StateConnected, HasHealth: true,
			ConfigHash: latest.DeliveryHash(), ConfigState: state, SeenAt: time.Now().UTC(),
		}))
		require.NoError(t, fleet.refreshConfigVersionState(ctx, prod.ID))
	}
	states := func() []string {
		list, err := svc.ListPipelines(ctx, org, "metrics")
		require.NoError(t, err)
		var out []string
		for _, pipeline := range list {
			state := "none"
			if len(pipeline.Clusters) > 0 {
				state = pipeline.Clusters[0].State
			}
			out = append(out, state)
		}
		return out
	}

	first := create("first")
	applyAndReport(collectorfleettypes.VersionStateApplied)
	second := create("second")
	assert.Equal(t, []string{"applied", "not_applied"}, states())
	applyAndReport(collectorfleettypes.VersionStateFailed)
	assert.Equal(t, []string{"applied", "failed"}, states())

	_, err = svc.SwitchPipeline(ctx, org, second, "u", false)
	require.NoError(t, err)
	off, err := svc.SwitchPipeline(ctx, org, first, "switcher", false)
	require.NoError(t, err)
	assert.Equal(t, "switcher", off.UpdatedBy)
	assert.Equal(t, []string{"removing", "none"}, states(), "collectors still run the first one")
	applyAndReport(collectorfleettypes.VersionStateApplied)
	assert.Equal(t, []string{"none", "none"}, states())

	for _, id := range []valuer.UUID{first, second} {
		_, err = svc.SwitchPipeline(ctx, org, id, "u", true)
		require.NoError(t, err)
	}
	third := create("third")
	applyAndReport(collectorfleettypes.VersionStateApplied)
	assert.Equal(t, []string{"applied", "applied", "applied"}, states())
	require.NoError(t, svc.ReorderPipelines(ctx, org, &collectorfleettypes.PipelineOrder{
		Signal: "metrics", IDs: []string{second.StringValue(), first.StringValue(), third.StringValue()},
	}))
	assert.Equal(t, []string{"not_applied", "not_applied", "applied"}, states(), "collectors run the old order")
	applyAndReport(collectorfleettypes.VersionStateFailed)
	assert.Equal(t, []string{"failed", "failed", "applied"}, states())
	applyAndReport(collectorfleettypes.VersionStateApplied)
	assert.Equal(t, []string{"applied", "applied", "applied"}, states())
	require.NoError(t, svc.DeletePipeline(ctx, org, second))
	assert.Equal(t, []string{"applied", "applied"}, states(), "the order of the others is the same")

	require.NoError(t, svc.DeleteCluster(ctx, org, prod.ID))
	_, err = svc.SwitchPipeline(ctx, org, first, "u", false)
	require.NoError(t, err, "a pipeline without clusters can be turned off")
	_, err = svc.SwitchPipeline(ctx, org, first, "u", true)
	require.Error(t, err)

	pipeline, err := fleet.store.GetPipeline(ctx, org, first)
	require.NoError(t, err)
	require.NoError(t, svc.DeletePipeline(ctx, org, first))
	require.Error(t, fleet.store.UpdatePipeline(ctx, pipeline), "deleted by another request")
	require.Error(t, fleet.store.SwitchPipeline(ctx, pipeline))
}

func TestPipelines_Order(t *testing.T) {
	svc, _, org, _ := newTestFleet(t)
	ctx := t.Context()
	ids := map[string]valuer.UUID{}
	for _, name := range []string{"a", "b", "c"} {
		created, err := svc.CreatePipeline(ctx, org, "u", &collectorfleettypes.PostablePipeline{Signal: "traces", UpdatablePipeline: collectorfleettypes.UpdatablePipeline{
			Name: name, AllClusters: true, TraceRules: []collectorfleettypes.TraceProcessingRule{{Type: collectorfleettypes.TraceRuleRedactAttribute, Key: name}},
		}})
		require.NoError(t, err)
		ids[name] = created.ID
	}
	order := func(names ...string) *collectorfleettypes.PipelineOrder {
		req := &collectorfleettypes.PipelineOrder{Signal: "traces"}
		for _, name := range names {
			req.IDs = append(req.IDs, ids[name].StringValue())
		}
		return req
	}
	require.NoError(t, svc.ReorderPipelines(ctx, org, order("c", "a", "b")))
	require.Error(t, svc.ReorderPipelines(ctx, org, order("a", "b")))
	require.Error(t, svc.ReorderPipelines(ctx, org, order("a", "a", "b")))

	list, err := svc.ListPipelines(ctx, org, "traces")
	require.NoError(t, err)
	var names []string
	for _, pipeline := range list {
		names = append(names, pipeline.Name)
	}
	assert.Equal(t, []string{"c", "a", "b"}, names)
}

func TestPipelines_CreatedAtTheSameTimeHaveDistinctPositions(t *testing.T) {
	svc, _, org, _ := newTestFleet(t)
	ctx := t.Context()
	var wg sync.WaitGroup
	errs := make([]error, 6)
	for i := range errs {
		wg.Go(func() {
			_, errs[i] = svc.CreatePipeline(ctx, org, "u", &collectorfleettypes.PostablePipeline{Signal: "traces", UpdatablePipeline: collectorfleettypes.UpdatablePipeline{
				Name: fmt.Sprintf("p%d", i), AllClusters: true, TraceRules: []collectorfleettypes.TraceProcessingRule{{Type: collectorfleettypes.TraceRuleRedactAttribute, Key: "k"}},
			}})
		})
	}
	wg.Wait()
	for _, err := range errs {
		require.NoError(t, err)
	}
	list, err := svc.(*service).store.ListPipelines(ctx, org, "traces")
	require.NoError(t, err)
	positions := map[int]bool{}
	for _, pipeline := range list {
		positions[pipeline.Position] = true
	}
	assert.Len(t, positions, len(errs))
}

func TestHandler_SwitchPipelineNeedsAValue(t *testing.T) {
	svc, h, org, _ := newTestFleet(t)
	ctx := t.Context()
	created, err := svc.CreatePipeline(ctx, org, "u", &collectorfleettypes.PostablePipeline{Signal: "traces", UpdatablePipeline: collectorfleettypes.UpdatablePipeline{
		Name: "p", Enabled: true, AllClusters: true, TraceRules: []collectorfleettypes.TraceProcessingRule{{Type: collectorfleettypes.TraceRuleRedactAttribute, Key: "k"}},
	}})
	require.NoError(t, err)
	router := mux.NewRouter()
	router.HandleFunc("/pipelines/{id}", h.SwitchPipeline)
	for _, tc := range []struct {
		body    string
		code    int
		enabled bool
	}{
		{`{}`, http.StatusBadRequest, true},
		{`{"enabled":null}`, http.StatusBadRequest, true},
		{`{"enabled":false}`, http.StatusOK, false},
	} {
		req := httptest.NewRequest(http.MethodPatch, "/pipelines/"+created.ID.StringValue(), strings.NewReader(tc.body))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req.WithContext(authtypes.NewContextWithClaims(ctx, authtypes.Claims{OrgID: org.StringValue(), UserID: "u"})))
		assert.Equal(t, tc.code, rr.Code, tc.body)
		list, err := svc.ListPipelines(ctx, org, "traces")
		require.NoError(t, err)
		assert.Equal(t, tc.enabled, list[0].Enabled, tc.body)
	}
}
