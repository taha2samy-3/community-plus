package collectorfleet

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/querier/queriertest"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetTelemetry(t *testing.T) {
	ctx := t.Context()
	svc, _, org, other := newTestFleet(t)
	fleet := svc.(*service)
	cluster, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "prod"})
	require.NoError(t, err)
	seen := func(uid string, at time.Time) {
		require.NoError(t, fleet.store.UpsertInstance(ctx, InstanceHeartbeat{ClusterID: cluster.ID, InstanceUID: uid, State: "connected", SeenAt: at}))
	}
	seen("one", time.Now().UTC())
	seen("gone", time.Now().UTC().Add(-time.Hour))
	source, err := svc.CreateSource(ctx, org, &collectorfleettypes.PostableSource{Kind: collectorfleettypes.SourceKindLogFiles, Name: "app_logs", Spec: collectorfleettypes.SourceSpec{Paths: []string{"/var/log/*.log"}}})
	require.NoError(t, err)
	pipeline, err := svc.CreatePipeline(ctx, org, "u", &collectorfleettypes.PostablePipeline{Signal: "logs", UpdatablePipeline: collectorfleettypes.UpdatablePipeline{Name: "p", AllClusters: true, PipelineSpec: dropData("a = 'b'")}})
	require.NoError(t, err)
	id := pipeline.ID.StringValue()
	short := id[len(id)-12:]

	type part struct {
		label, name string
		value       float64
	}
	results := map[string][]part{
		"otelcol_receiver_accepted_log_records": {{"receiver", "otlp", 100}, {"receiver", "file_log/app_logs", 50}},
		"otelcol_receiver_accepted_spans":       {{"receiver", "otlp", 30}, {"receiver", "otlp/traces", 30}},
		"otelcol_exporter_sent_spans":           {{"exporter", "otlp_http", 30}, {"exporter", "load_balancing/traces", 30}},
		"otelcol_exporter_sent_log_records":     {{"exporter", "otlp_http", 120}},
		"otelcol_processor_incoming_items":      {{"processor", "filter/" + short + "_1", 150}, {"processor", "batch", 120}},
		"otelcol_processor_outgoing_items":      {{"processor", "filter/" + short + "_1", 120}, {"processor", "batch", 1}},
		"otelcol_process_cpu_seconds":           {{"", "", 0.25}},
		"otelcol_exporter_queue_capacity":       {{"", "", 1000}},
	}
	var asked []string
	svc.SetQuerier(&queriertest.MockQuerier{QueryRangeFunc: func(_ context.Context, _ valuer.UUID, req *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
		query := req.CompositeQuery.Queries[0].Spec.(qbtypes.PromQuery).Query
		fleet.mu.Lock()
		asked = append(asked, query)
		fleet.mu.Unlock()
		var series []*qbtypes.TimeSeries
		for metric, parts := range results {
			if !strings.Contains(query, metric+"{") {
				continue
			}
			for _, part := range parts {
				labels := []*qbtypes.Label{promLabel("service.instance.id", "one")}
				if part.label != "" {
					labels = append(labels, promLabel(part.label, part.name))
				}
				series = append(series, &qbtypes.TimeSeries{Labels: labels, Values: []*qbtypes.TimeSeriesValue{{Timestamp: time.Now().UnixMilli(), Value: part.value}}})
			}
		}
		return makeTSResp(series), nil
	}})

	got, err := svc.GetTelemetry(ctx, org, collectorfleettypes.TelemetryParams{Window: "15m", Cluster: cluster.ID.StringValue()})
	require.NoError(t, err)
	require.Empty(t, got.Error)
	assert.Contains(t, asked[0], `"service.instance.id"=~"one"`, "only collectors of the time range")
	assert.Equal(t, collectorfleettypes.SignalVolume{Signal: "logs", Received: 150, Sent: 120}, got.Signals[0])
	assert.Equal(t, collectorfleettypes.SignalVolume{Signal: "traces", Received: 30, Sent: 30}, got.Signals[1], "spans that move between gateways count once")
	assert.Equal(t, []collectorfleettypes.SourceVolume{
		{Name: "Apps", Kind: "otlp", Signal: "logs", Received: 100},
		{SourceID: source.ID.StringValue(), Name: "app_logs", Kind: "log_files", Signal: "logs", Received: 50},
		{Name: "Apps", Kind: "otlp", Signal: "traces", Received: 30},
	}, got.Sources)
	assert.Equal(t, []collectorfleettypes.PipelineVolume{{ID: id, Dropped: 30, Steps: []collectorfleettypes.StepVolume{{Step: 1, Dropped: 30}}}}, got.Pipelines)
	assert.Equal(t, []collectorfleettypes.CollectorUsage{{InstanceUID: "one", ClusterID: cluster.ID.StringValue(), CPU: 0.25, QueueCapacity: 1000, Received: 180, Sent: 150}}, got.Collectors)

	_, err = svc.GetTelemetry(ctx, other, collectorfleettypes.TelemetryParams{Cluster: cluster.ID.StringValue()})
	require.Error(t, err, "another organization")
	asked = nil
	got, err = svc.GetTelemetry(ctx, org, collectorfleettypes.TelemetryParams{Collector: `x"} or up{a="`})
	require.NoError(t, err)
	assert.Empty(t, asked)
	assert.Empty(t, got.Collectors)
}
