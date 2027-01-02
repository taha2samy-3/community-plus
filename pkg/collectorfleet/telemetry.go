package collectorfleet

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/valuer"
	"golang.org/x/sync/errgroup"
)

const (
	telemetryQueries = 4
	// maxTelemetryCollectors keeps the filter of the queries short.
	maxTelemetryCollectors = 1000
	instanceLabel          = "service.instance.id"
)

// What the metrics of a collector call the data of each signal.
var telemetryUnits = map[string]string{
	collectorfleettypes.PipelineSignalLogs:    "log_records",
	collectorfleettypes.PipelineSignalTraces:  "spans",
	collectorfleettypes.PipelineSignalMetrics: "metric_points",
}

var telemetrySignals = []string{collectorfleettypes.PipelineSignalLogs, collectorfleettypes.PipelineSignalTraces, collectorfleettypes.PipelineSignalMetrics}

type telemetryValue struct {
	collector string
	part      string
	value     float64
	points    []collectorfleettypes.UsagePoint
}

func (s *service) GetTelemetry(ctx context.Context, orgID valuer.UUID, params collectorfleettypes.TelemetryParams) (*collectorfleettypes.CollectorTelemetry, error) {
	window, duration, err := collectorfleettypes.ParseStatusWindow(params.Window)
	if err != nil {
		return nil, err
	}
	now := s.now()
	out := &collectorfleettypes.CollectorTelemetry{
		Window: window, CheckedAt: now, Signals: []collectorfleettypes.SignalVolume{}, Sources: []collectorfleettypes.SourceVolume{},
		Pipelines: []collectorfleettypes.PipelineVolume{}, Collectors: []collectorfleettypes.CollectorUsage{},
	}
	uids, clusterByUID, err := s.telemetryCollectors(ctx, orgID, params, now.Add(-duration))
	if err != nil || len(uids) == 0 {
		return out, err
	}
	s.mu.RLock()
	q := s.querier
	s.mu.RUnlock()
	if q == nil {
		out.Error = "metrics querier is not configured"
		return out, nil
	}

	// The IDs come from the database, and cannot have characters of a regex.
	selector := strconv.Quote(instanceLabel) + "=~" + strconv.Quote(strings.Join(uids, "|"))
	values := map[string][]telemetryValue{}
	var mu sync.Mutex
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(telemetryQueries)
	// read stores the newest value for each collector and part, or all of them with points.
	read := func(key, expr, part string, withPoints bool) {
		group.Go(func() error {
			start := now.Add(-2 * time.Minute)
			if withPoints {
				start = now.Add(-duration)
			}
			series, err := runPromQuery(groupCtx, q, orgID, uint64(start.UnixMilli()), uint64(now.UnixMilli()), expr)
			if err != nil {
				return err
			}
			mu.Lock()
			defer mu.Unlock()
			values[key] = append(values[key], telemetryValues(series, part, withPoints)...)
			return nil
		})
	}
	increase := func(key, metric, part string) {
		by := strconv.Quote(instanceLabel)
		if part != "" {
			by += ", " + part
		}
		read(key, fmt.Sprintf("sum by (%s) (increase(%s{%s}[%s]))", by, metric, selector, window), part, false)
	}
	for _, signal := range telemetrySignals {
		unit := telemetryUnits[signal]
		increase("received "+signal, "otelcol_receiver_accepted_"+unit, "receiver")
		increase("refused "+signal, "otelcol_receiver_refused_"+unit, "receiver")
		increase("sent "+signal, "otelcol_exporter_sent_"+unit, "exporter")
		increase("failed "+signal, "otelcol_exporter_send_failed_"+unit, "exporter")
	}
	increase("errors", "otelcol_scraper_errored_metric_points", "receiver")
	increase("incoming", "otelcol_processor_incoming_items", "processor")
	increase("outgoing", "otelcol_processor_outgoing_items", "processor")
	by := strconv.Quote(instanceLabel)
	withPoints := params.Collector != ""
	read("cpu", fmt.Sprintf("sum by (%s) (rate(otelcol_process_cpu_seconds{%s}[5m]))", by, selector), "", withPoints)
	read("memory", fmt.Sprintf("max by (%s) (otelcol_process_memory_rss{%s})", by, selector), "", withPoints)
	read("queue", fmt.Sprintf("sum by (%s) (otelcol_exporter_queue_size{%s})", by, selector), "", false)
	read("capacity", fmt.Sprintf("sum by (%s) (otelcol_exporter_queue_capacity{%s})", by, selector), "", false)
	if err := group.Wait(); err != nil {
		out.Error = err.Error()
		return out, nil
	}

	sources, err := s.sourcesByReceiver(ctx, orgID)
	if err != nil {
		return nil, err
	}
	pipelines, err := s.store.ListPipelines(ctx, orgID, "")
	if err != nil {
		return nil, err
	}
	addVolumes(out, values, sources)
	addPipelineVolumes(out, values, pipelines)
	addUsage(out, values, uids, clusterByUID)
	return out, nil
}

// telemetryCollectors leaves out collectors that stopped before the time range.
func (s *service) telemetryCollectors(ctx context.Context, orgID valuer.UUID, params collectorfleettypes.TelemetryParams, since time.Time) ([]string, map[string]string, error) {
	var clusterIDs []valuer.UUID
	if params.Cluster != "" {
		id, err := valuer.NewUUID(params.Cluster)
		if err != nil {
			return nil, nil, err
		}
		if _, err := s.store.GetCluster(ctx, orgID, id); err != nil {
			return nil, nil, err
		}
		clusterIDs = []valuer.UUID{id}
	} else {
		clusters, err := s.store.ListClusters(ctx, orgID)
		if err != nil {
			return nil, nil, err
		}
		for _, cluster := range clusters {
			clusterIDs = append(clusterIDs, cluster.ID)
		}
	}
	instances, err := s.store.ListInstancesByClusters(ctx, clusterIDs)
	if err != nil {
		return nil, nil, err
	}
	var uids []string
	clusterByUID := map[string]string{}
	for _, inst := range instances {
		if len(uids) < maxTelemetryCollectors && inst.LastSeenAt.After(since) && (params.Collector == "" || params.Collector == inst.InstanceUID) {
			uids = append(uids, inst.InstanceUID)
			clusterByUID[inst.InstanceUID] = inst.ClusterID.StringValue()
		}
	}
	return uids, clusterByUID, nil
}

func telemetryValues(series []*qbtypes.TimeSeries, part string, withPoints bool) []telemetryValue {
	var out []telemetryValue
	for _, ts := range series {
		value, _, ok := latestValidPoint(ts)
		if !ok {
			continue
		}
		found := telemetryValue{collector: labelValue(ts.Labels, instanceLabel), value: value}
		if part != "" {
			found.part = labelValue(ts.Labels, part)
		}
		if withPoints {
			for _, point := range ts.Values {
				if point != nil && !math.IsNaN(point.Value) {
					found.points = append(found.points, collectorfleettypes.UsagePoint{At: time.UnixMilli(point.Timestamp).UTC(), Value: point.Value})
				}
			}
		}
		out = append(out, found)
	}
	return out
}

func (s *service) sourcesByReceiver(ctx context.Context, orgID valuer.UUID) (map[string]collectorfleettypes.CollectorSource, error) {
	sources, _, err := s.store.ListSources(ctx, orgID)
	if err != nil {
		return nil, err
	}
	out := map[string]collectorfleettypes.CollectorSource{}
	for _, source := range sources {
		var spec collectorfleettypes.SourceSpec
		if err := json.Unmarshal([]byte(source.Spec), &spec); err != nil {
			continue
		}
		for _, name := range (collectorfleettypes.ClusterConfigSource{Kind: source.Kind, Name: source.Name, Spec: spec}).ReceiverNames() {
			out[name] = source
		}
	}
	return out, nil
}

func addVolumes(out *collectorfleettypes.CollectorTelemetry, values map[string][]telemetryValue, sources map[string]collectorfleettypes.CollectorSource) {
	index := map[string]int{}
	volumeOf := func(receiver, signal string) *collectorfleettypes.SourceVolume {
		volume := collectorfleettypes.SourceVolume{Signal: signal}
		if source, ok := sources[receiver]; ok {
			volume.SourceID, volume.Name, volume.Kind = source.ID.StringValue(), source.Name, source.Kind
		} else {
			volume.Kind, volume.Name = collectorfleettypes.KindOfReceiver(receiver)
		}
		key := signal + " " + cmp.Or(volume.SourceID, volume.Name)
		if _, ok := index[key]; !ok {
			index[key] = len(out.Sources)
			out.Sources = append(out.Sources, volume)
		}
		return &out.Sources[index[key]]
	}
	for _, signal := range telemetrySignals {
		total := collectorfleettypes.SignalVolume{Signal: signal}
		for _, value := range values["received "+signal] {
			if value.part != collectorfleettypes.BalancedReceiver {
				total.Received += value.value
				volumeOf(value.part, signal).Received += value.value
			}
		}
		for _, value := range values["refused "+signal] {
			if value.part != collectorfleettypes.BalancedReceiver {
				total.Refused += value.value
				volumeOf(value.part, signal).Refused += value.value
			}
		}
		for _, value := range values["sent "+signal] {
			if isFinalExporter(value.part) {
				total.Sent += value.value
			}
		}
		for _, value := range values["failed "+signal] {
			if isFinalExporter(value.part) {
				total.Failed += value.value
			}
		}
		out.Signals = append(out.Signals, total)
	}
	for _, value := range values["errors"] {
		if value.value > 0 {
			volumeOf(value.part, collectorfleettypes.PipelineSignalMetrics).Errors += value.value
		}
	}
	slices.SortStableFunc(out.Sources, func(a, b collectorfleettypes.SourceVolume) int { return cmp.Compare(b.Received, a.Received) })
}

// isFinalExporter is false for spans that go to another copy of the gateway.
func isFinalExporter(name string) bool {
	return strings.HasPrefix(name, "otlp_http") ||
		strings.HasPrefix(name, "otlp_grpc") ||
		strings.HasPrefix(name, "file/") ||
		strings.HasPrefix(name, "kafka/")
}

func addPipelineVolumes(out *collectorfleettypes.CollectorTelemetry, values map[string][]telemetryValue, pipelines []collectorfleettypes.CollectorPipeline) {
	type stepKey struct {
		pipeline string
		step     int
	}
	dropped := map[stepKey]float64{}
	add := func(all []telemetryValue, sign float64) {
		for _, value := range all {
			if pipeline, step, ok := collectorfleettypes.StepOfProcessor(value.part); ok {
				dropped[stepKey{pipeline, step}] += sign * value.value
			}
		}
	}
	add(values["incoming"], 1)
	add(values["outgoing"], -1)
	for _, pipeline := range pipelines {
		id := pipeline.ID.StringValue()
		volume := collectorfleettypes.PipelineVolume{ID: id, Steps: []collectorfleettypes.StepVolume{}}
		for key, count := range dropped {
			// The increase of two counters is an estimate, so a small difference means nothing.
			if count = math.Round(count); count > 0 && strings.HasSuffix(id, key.pipeline) {
				volume.Dropped += count
				volume.Steps = append(volume.Steps, collectorfleettypes.StepVolume{Step: key.step, Dropped: count})
			}
		}
		slices.SortFunc(volume.Steps, func(a, b collectorfleettypes.StepVolume) int { return cmp.Compare(a.Step, b.Step) })
		out.Pipelines = append(out.Pipelines, volume)
	}
}

func addUsage(out *collectorfleettypes.CollectorTelemetry, values map[string][]telemetryValue, uids []string, clusterByUID map[string]string) {
	for _, uid := range uids {
		usage := collectorfleettypes.CollectorUsage{InstanceUID: uid, ClusterID: clusterByUID[uid]}
		sum := func(key string, keep func(part string) bool) (total float64, points []collectorfleettypes.UsagePoint) {
			for _, value := range values[key] {
				if value.collector == uid && keep(value.part) {
					total += value.value
					points = append(points, value.points...)
				}
			}
			return total, points
		}
		all := func(string) bool { return true }
		usage.CPU, usage.CPUPoints = sum("cpu", all)
		usage.MemoryBytes, usage.MemoryPoints = sum("memory", all)
		usage.QueueBytes, _ = sum("queue", all)
		usage.QueueCapacity, _ = sum("capacity", all)
		for _, signal := range telemetrySignals {
			received, _ := sum("received "+signal, func(part string) bool { return part != collectorfleettypes.BalancedReceiver })
			sent, _ := sum("sent "+signal, isFinalExporter)
			failed, _ := sum("failed "+signal, isFinalExporter)
			usage.Received, usage.Sent, usage.Failed = usage.Received+received, usage.Sent+sent, usage.Failed+failed
		}
		out.Collectors = append(out.Collectors, usage)
	}
}

const healthTelemetryCacheTTL = 45 * time.Second

type cachedHealthTelemetry struct {
	fetchedAt time.Time
	data      map[string]*collectorfleettypes.HealthTelemetryInput
}

// cachedClusterHealthTelemetry caches org-wide exporter health telemetry for 45s and deduplicates
// concurrent refreshes via singleflight so 10s UI polling never floods the metrics store.
func (s *service) cachedClusterHealthTelemetry(
	ctx context.Context,
	orgID valuer.UUID,
	clusters []collectorfleettypes.CollectorCluster,
	instances []collectorfleettypes.CollectorInstance,
) map[string]*collectorfleettypes.HealthTelemetryInput {
	s.mu.RLock()
	q := s.querier
	entry, ok := s.healthCache[orgID.StringValue()]
	s.mu.RUnlock()
	if q == nil {
		return nil
	}
	now := s.now()
	if ok && now.Sub(entry.fetchedAt) < healthTelemetryCacheTTL {
		return entry.data
	}

	val, _, _ := s.healthGroup.Do(orgID.StringValue(), func() (any, error) {
		s.mu.RLock()
		cached, hit := s.healthCache[orgID.StringValue()]
		s.mu.RUnlock()
		if hit && s.now().Sub(cached.fetchedAt) < healthTelemetryCacheTTL {
			return cached.data, nil
		}
		allClusters := clusters
		allInstances := instances
		if len(allClusters) == 0 {
			var err error
			allClusters, err = s.store.ListClusters(ctx, orgID)
			if err != nil || len(allClusters) == 0 {
				return map[string]*collectorfleettypes.HealthTelemetryInput(nil), nil
			}
			ids := make([]valuer.UUID, len(allClusters))
			for i, c := range allClusters {
				ids[i] = c.ID
			}
			allInstances, err = s.store.ListInstancesByClusters(ctx, ids)
			if err != nil {
				return map[string]*collectorfleettypes.HealthTelemetryInput(nil), nil
			}
		}
		data := s.clusterHealthTelemetry(ctx, orgID, allClusters, allInstances)
		if data != nil {
			s.mu.Lock()
			if s.healthCache == nil {
				s.healthCache = make(map[string]cachedHealthTelemetry)
			}
			s.healthCache[orgID.StringValue()] = cachedHealthTelemetry{fetchedAt: s.now(), data: data}
			s.mu.Unlock()
		}
		return data, nil
	})
	if res, ok := val.(map[string]*collectorfleettypes.HealthTelemetryInput); ok {
		return res
	}
	return nil
}

// clusterHealthTelemetry fetches last-hour exporter delivery and per-exporter peak queue
// utilization per cluster so ComputeClusterHealth reflects real destination drops and saturation.
func (s *service) clusterHealthTelemetry(
	ctx context.Context,
	orgID valuer.UUID,
	clusters []collectorfleettypes.CollectorCluster,
	instances []collectorfleettypes.CollectorInstance,
) map[string]*collectorfleettypes.HealthTelemetryInput {
	s.mu.RLock()
	q := s.querier
	s.mu.RUnlock()
	if q == nil || len(instances) == 0 {
		return nil
	}
	now := s.now()
	since := now.Add(-time.Hour)
	var uids []string
	uidSeen := map[string]bool{}
	clustersByUID := map[string][]string{}
	clusterIDByName := map[string]string{}
	for _, c := range clusters {
		clusterIDByName[c.Name] = c.ID.StringValue()
	}
	for _, inst := range instances {
		if !inst.LastSeenAt.After(since) {
			continue
		}
		cid := inst.ClusterID.StringValue()
		if !uidSeen[inst.InstanceUID] {
			if len(uids) >= maxTelemetryCollectors {
				continue
			}
			uidSeen[inst.InstanceUID] = true
			uids = append(uids, inst.InstanceUID)
		}
		clustersByUID[inst.InstanceUID] = append(clustersByUID[inst.InstanceUID], cid)
	}
	if len(uids) == 0 {
		return nil
	}

	hCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	selector := strconv.Quote(instanceLabel) + "=~" + strconv.Quote(strings.Join(uids, "|"))
	by := strconv.Quote(instanceLabel) + `, "k8s.cluster.name", exporter`
	type scopedValue struct {
		uid      string
		cluster  string
		exporter string
		value    float64
		points   []collectorfleettypes.UsagePoint
	}
	values := map[string][]scopedValue{}
	var mu sync.Mutex
	group, groupCtx := errgroup.WithContext(hCtx)
	group.SetLimit(telemetryQueries)
	read := func(key, expr string, start time.Time, withPoints bool) {
		group.Go(func() error {
			series, err := runPromQuery(groupCtx, q, orgID, uint64(start.UnixMilli()), uint64(now.UnixMilli()), expr)
			if err != nil {
				return err
			}
			mu.Lock()
			defer mu.Unlock()
			for _, ts := range series {
				uid := labelValue(ts.Labels, instanceLabel)
				cname := labelValue(ts.Labels, "k8s.cluster.name")
				exp := labelValue(ts.Labels, "exporter")
				val, _, ok := latestValidPoint(ts)
				if !ok && !withPoints {
					continue
				}
				var pts []collectorfleettypes.UsagePoint
				if withPoints {
					for _, p := range ts.Values {
						if p != nil && !math.IsNaN(p.Value) {
							pts = append(pts, collectorfleettypes.UsagePoint{At: time.UnixMilli(p.Timestamp).UTC(), Value: p.Value})
						}
					}
					if len(pts) == 0 {
						continue
					}
				}
				values[key] = append(values[key], scopedValue{uid: uid, cluster: cname, exporter: exp, value: val, points: pts})
			}
			return nil
		})
	}
	recent := now.Add(-2 * time.Minute)
	for _, signal := range telemetrySignals {
		unit := telemetryUnits[signal]
		read("sent "+signal, fmt.Sprintf("sum by (%s) (increase(otelcol_exporter_sent_%s{%s}[1h]))", by, unit, selector), recent, false)
		read("failed "+signal, fmt.Sprintf("sum by (%s) (increase(otelcol_exporter_send_failed_%s{%s}[1h]))", by, unit, selector), recent, false)
	}
	// Read full 1h window per exporter so a single saturated exporter or earlier peak is never diluted.
	read("queue", fmt.Sprintf("sum by (%s) (otelcol_exporter_queue_size{%s})", by, selector), since, true)
	read("capacity", fmt.Sprintf("sum by (%s) (otelcol_exporter_queue_capacity{%s})", by, selector), since, true)
	if err := group.Wait(); err != nil {
		s.logger.Errorf(ctx, "failed to load cluster health telemetry: %v", err)
		return nil
	}

	resolveCluster := func(uid, clusterName string) string {
		if clusterName != "" {
			if cid, ok := clusterIDByName[clusterName]; ok && slices.Contains(clustersByUID[uid], cid) {
				return cid
			}
		}
		if list := clustersByUID[uid]; len(list) == 1 {
			return list[0]
		}
		return ""
	}

	out := map[string]*collectorfleettypes.HealthTelemetryInput{}
	ensure := func(cid string) *collectorfleettypes.HealthTelemetryInput {
		entry := out[cid]
		if entry == nil {
			entry = &collectorfleettypes.HealthTelemetryInput{}
			out[cid] = entry
		}
		return entry
	}

	type expKey struct{ cid, uid, exporter string }
	queueSeries := map[expKey][]collectorfleettypes.UsagePoint{}
	capSeries := map[expKey]map[time.Time]float64{}
	for _, v := range values["queue"] {
		cid := resolveCluster(v.uid, v.cluster)
		if cid == "" {
			continue
		}
		ensure(cid).HasData = true
		k := expKey{cid, v.uid, v.exporter}
		queueSeries[k] = append(queueSeries[k], v.points...)
	}
	for _, v := range values["capacity"] {
		cid := resolveCluster(v.uid, v.cluster)
		if cid == "" {
			continue
		}
		ensure(cid).HasData = true
		k := expKey{cid, v.uid, v.exporter}
		if capSeries[k] == nil {
			capSeries[k] = map[time.Time]float64{}
		}
		for _, p := range v.points {
			capSeries[k][p.At] = p.Value
		}
	}
	for k, pts := range queueSeries {
		caps := capSeries[k]
		if len(caps) == 0 {
			continue
		}
		entry := ensure(k.cid)
		for _, p := range pts {
			if c := caps[p.At]; c > 0 {
				if pct := (p.Value / c) * 100; pct > entry.QueuePeakPercent {
					entry.QueuePeakPercent = pct
				}
			}
		}
	}
	for _, signal := range telemetrySignals {
		for _, v := range values["sent "+signal] {
			if isFinalExporter(v.exporter) {
				if cid := resolveCluster(v.uid, v.cluster); cid != "" {
					entry := ensure(cid)
					entry.HasData = true
					entry.Sent += v.value
				}
			}
		}
		for _, v := range values["failed "+signal] {
			if isFinalExporter(v.exporter) {
				if cid := resolveCluster(v.uid, v.cluster); cid != "" {
					entry := ensure(cid)
					entry.HasData = true
					entry.Failed += v.value
				}
			}
		}
	}
	return out
}
