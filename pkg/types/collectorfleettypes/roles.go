package collectorfleettypes

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
	"gopkg.in/yaml.v3"
)

// What a collector does in its cluster. It gets its role from the command that installs it.
const (
	// RoleStandalone does everything that one machine can.
	RoleStandalone = "standalone"
	// RoleMachine leaves out the sources that only one collector of a cluster may read.
	RoleMachine = "machine"
	// RoleNode runs on every node of a Kubernetes cluster, and RoleGateway and RoleCluster
	// do the work that is not about one node. There is only one RoleCluster.
	RoleNode    = "node"
	RoleGateway = "gateway"
	RoleCluster = "cluster"

	windowsSuffix = "/windows"

	// A test or an own folder can move the queue. The default is the volume of the installers.
	storageDirectory = "${env:SIGNOZ_STORAGE_DIR:-/var/lib/otelcol/supervisor/queue}"
	queueBytes       = 512 << 20

	machinePipelines     = "forward/machine"
	sourceLabelPipelines = "forward/source_labels"
	sampledPipeline      = "forward/sampled"
	requestCounter       = "span_metrics/requests"
	traceBalancer        = "load_balancing/traces"
	traceReceiver        = "otlp/traces"
)

type collectorRole struct {
	name     string
	platform string
	runs     []string
}

// The first one is the config of collectors that do not tell their role.
var collectorRoles = []collectorRole{
	{name: RoleStandalone, runs: []string{runsOnMachine, runsOnce}},
	{name: RoleMachine, runs: []string{runsOnMachine}},
	{name: RoleNode, platform: platformKubernetes, runs: []string{runsOnMachine}},
	{name: RoleGateway, platform: platformKubernetes},
	{name: RoleCluster, platform: platformKubernetes, runs: []string{runsOnce}},
	{name: RoleStandalone + windowsSuffix, platform: platformWindows, runs: []string{runsOnMachine, runsOnce}},
	{name: RoleMachine + windowsSuffix, platform: platformWindows, runs: []string{runsOnMachine}},
}

// RoleVariant is the name of the config for a collector.
func RoleVariant(role, os string) string {
	if strings.EqualFold(os, platformWindows) {
		role += windowsSuffix
	}
	if slices.ContainsFunc(collectorRoles, func(r collectorRole) bool { return r.name == role }) {
		return role
	}
	return RoleStandalone
}

func (r collectorRole) reads(definition receiverKind) bool {
	return slices.Contains(r.runs, definition.runs) && (definition.platform == "" || definition.platform == r.platform)
}

func (r collectorRole) isKubernetes() bool {
	return r.platform == platformKubernetes
}

// BuildClusterConfigs returns a complete collector config for each role, and a hash of all
// of them. Every config also receives metrics, logs and traces from apps over OTLP, and all
// data gets the name and labels of the cluster.
func BuildClusterConfigs(cluster CollectorCluster, sources []ClusterConfigSource, steps ClusterProcessors, secretFiles map[string]string) (string, map[string]string, string, error) {
	sources = slices.SortedFunc(slices.Values(sources), func(a, b ClusterConfigSource) int { return cmp.Compare(a.Name, b.Name) })
	var first string
	others := make(map[string]string, len(collectorRoles)-1)
	hash := sha256.New()
	for i, role := range collectorRoles {
		config, err := buildRoleConfig(role, cluster, sources, steps, secretFiles)
		if err != nil {
			return "", nil, "", err
		}
		encoded, err := yaml.Marshal(config)
		if err != nil {
			return "", nil, "", errors.WrapInternalf(err, errors.CodeInternal, "failed to marshal cluster collector yaml")
		}
		hash.Write(encoded)
		if i == 0 {
			first = string(encoded)
			continue
		}
		others[role.name] = string(encoded)
	}
	return first, others, hex.EncodeToString(hash.Sum(nil)), nil
}

type roleConfig struct {
	role       collectorRole
	receivers  map[string]any
	processors map[string]any
	connectors map[string]any
	exporters  map[string]any
	extensions map[string]any
	pipelines  map[string]any
}

func (c *roleConfig) pipeline(name string, receivers, processors, exporters []string) {
	c.pipelines[name] = map[string]any{"receivers": receivers, "processors": processors, "exporters": exporters}
}

// The install commands for machines set these, and everything else keeps the usual address.
const (
	otlpAnyHost  = "${env:SIGNOZ_OTLP_HOST:-0.0.0.0}"
	otlpGRPCPort = "${env:SIGNOZ_OTLP_GRPC_PORT:-4317}"
	otlpHTTPPort = "${env:SIGNOZ_OTLP_HTTP_PORT:-4318}"
)

func otlpReceiver(host string) map[string]any {
	return map[string]any{"protocols": map[string]any{
		"grpc": map[string]any{"endpoint": host + ":" + otlpGRPCPort},
		"http": map[string]any{"endpoint": host + ":" + otlpHTTPPort},
	}}
}

func buildRoleConfig(role collectorRole, cluster CollectorCluster, sources []ClusterConfigSource, steps ClusterProcessors, secretFiles map[string]string) (map[string]any, error) {
	otlpHost := otlpAnyHost
	if role.name == RoleNode || role.name == RoleCluster {
		// Apps send to the gateway. A config without any receiver would not start.
		otlpHost = "127.0.0.1"
	}
	c := &roleConfig{
		role:      role,
		receivers: map[string]any{"otlp": otlpReceiver(otlpHost)},
		processors: map[string]any{
			"memory_limiter":     map[string]any{"check_interval": "1s", "limit_percentage": 80, "spike_limit_percentage": 20},
			clusterProcessorName: map[string]any{"attributes": clusterAttributes(cluster)},
			"batch":              map[string]any{"send_batch_size": 8192, "send_batch_max_size": 10000, "timeout": "5s"},
		},
		connectors: map[string]any{},
		exporters:  map[string]any{},
		extensions: map[string]any{storageExtension: map[string]any{"directory": storageDirectory, "create_directory": true}},
		pipelines:  map[string]any{},
	}
	exporter := "nop"
	c.exporters["nop"] = map[string]any{}
	endpoint := EscapeCollectorDollar(strings.TrimRight(strings.TrimSpace(cluster.DataEndpoint), "/"))
	if endpoint != "" {
		exporter = "otlp_http"
		c.exporters = map[string]any{exporter: map[string]any{
			"endpoint": endpoint,
			// Data waits on disk while SigNoz cannot be reached, also through a restart.
			"sending_queue":    map[string]any{"storage": storageExtension, "sizer": "bytes", "queue_size": queueBytes},
			"retry_on_failure": map[string]any{"max_elapsed_time": "0s"},
		}}
	}

	receivers, err := c.addSources(sources, secretFiles)
	if err != nil {
		return nil, err
	}

	// Steps can choose by the cluster and its labels, so these come first.
	first := []string{"memory_limiter"}
	if role.isKubernetes() {
		c.processors["k8s_attributes"] = kubernetesAttributes(role.name == RoleNode)
		first = append(first, "k8s_attributes")
	}
	first = append(first, clusterProcessorName)
	for _, signal := range []string{PipelineSignalMetrics, PipelineSignalLogs, PipelineSignalTraces} {
		names, count, labels := slices.Clone(first), -1, false
		var logConnectors []logConnectorSplit
		for _, processor := range steps[signal] {
			if processor.IsConnector && signal == PipelineSignalLogs {
				c.connectors[processor.Name] = processor.Config
				logConnectors = append(logConnectors, logConnectorSplit{connector: processor.Name, at: len(names)})
				continue
			}
			if processor.CountBefore && count < 0 {
				count = len(names)
			}
			labels = labels || processor.RemovesLabels
			c.processors[processor.Name] = processor.Config
			names = append(names, processor.Name)
		}
		if labels {
			c.processors[clusterProcessorName+"_again"] = c.processors[clusterProcessorName]
			names = append(names, clusterProcessorName+"_again")
		}
		names = append(names, "batch")
		if signal == PipelineSignalTraces {
			c.addTraces(receivers[signal], names, count, exporter)
			continue
		}
		if signal == PipelineSignalLogs && len(logConnectors) > 0 {
			c.addLogsWithConnectors(receivers[signal], names, logConnectors, exporter)
			continue
		}
		c.pipeline(signal, receivers[signal], names, []string{exporter})
	}

	doc := map[string]any{"receivers": c.receivers, "processors": c.processors, "exporters": c.exporters, "extensions": c.extensions}
	if len(c.connectors) > 0 {
		doc["connectors"] = c.connectors
	}
	doc["service"] = map[string]any{
		"extensions": []string{storageExtension},
		"pipelines":  c.pipelines,
		"telemetry":  ownTelemetry(endpoint),
	}
	return doc, nil
}

// addSources returns the receivers of the pipeline of each signal. Data of the machine goes
// through a pipeline that adds the name of the machine, which data of apps must not get.
func (c *roleConfig) addSources(sources []ClusterConfigSource, secretFiles map[string]string) (map[string][]string, error) {
	out := map[string][]string{PipelineSignalMetrics: {"otlp"}, PipelineSignalLogs: {"otlp"}, PipelineSignalTraces: {"otlp"}}
	machine := map[string][]string{}
	labeledSignals := map[string]bool{}
	var jobs []any
	for _, source := range sources {
		kind := SourceKindOf(source.Kind)
		definition := receiverKinds[kind]
		if !c.role.reads(definition) {
			continue
		}
		if kind == SourceKindPrometheus && source.Spec.KubernetesPods != nil && len(source.Spec.Targets) == 0 && !c.role.isKubernetes() {
			continue
		}
		receivers, err := source.receivers(secretFiles[source.Spec.SecretName], c.role.platform)
		if err != nil {
			return nil, err
		}
		for _, receiver := range receivers {
			if definition.receiver == "prometheus" {
				jobs = append(jobs, receiver.Config["config"].(map[string]any)["scrape_configs"].([]any)...)
				continue
			}
			c.receivers[receiver.Name] = receiver.Config
			if definition.runs == runsOnMachine {
				machine[definition.signal] = append(machine[definition.signal], receiver.Name)
			} else if len(receiver.Labels) > 0 {
				procName := sourceLabelProcessorName(receiver.Name)
				c.processors[procName] = map[string]any{"attributes": sortedUpsertAttributes(receiver.Labels)}
				c.connectors[sourceLabelPipelines] = map[string]any{}
				safe := strings.ReplaceAll(receiver.Name, "/", "_")
				c.pipeline(definition.signal+"/source_"+safe, []string{receiver.Name}, []string{"memory_limiter", procName}, []string{sourceLabelPipelines})
				labeledSignals[definition.signal] = true
			} else {
				out[definition.signal] = append(out[definition.signal], receiver.Name)
			}
		}
	}
	for signal := range labeledSignals {
		out[signal] = append(out[signal], sourceLabelPipelines)
	}
	if len(jobs) > 0 {
		c.receivers["prometheus"] = map[string]any{"config": map[string]any{"scrape_configs": jobs}}
		out[PipelineSignalMetrics] = append(out[PipelineSignalMetrics], "prometheus")
	}
	for signal, receivers := range machine {
		c.connectors[machinePipelines] = map[string]any{}
		name := "resource_detection/machine"
		if c.role.isKubernetes() {
			name = "resource/machine"
			c.processors[name] = map[string]any{"attributes": []any{
				map[string]any{"key": "host.name", "value": "${env:K8S_NODE_NAME}", "action": "insert"},
				map[string]any{"key": "k8s.node.name", "value": "${env:K8S_NODE_NAME}", "action": "insert"},
			}}
		} else {
			c.processors[name] = map[string]any{"detectors": []string{"env", "system"}, "override": false, "system": map[string]any{"hostname_sources": []string{"os"}}}
		}
		c.pipeline(signal+"/machine", receivers, []string{"memory_limiter", name}, []string{machinePipelines})
		out[signal] = append(out[signal], machinePipelines)
	}
	return out, nil
}

type logConnectorSplit struct {
	connector string
	at        int
}

func (c *roleConfig) addLogsWithConnectors(receivers, processors []string, splits []logConnectorSplit, exporter string) {
	pipeName := PipelineSignalLogs
	curReceivers := receivers
	cursor := 0
	countReceivers := make([]string, 0, len(splits))
	for _, split := range splits {
		suffix := strings.TrimPrefix(split.connector, "count/")
		forward := "forward/logs_" + suffix
		c.connectors[forward] = map[string]any{}
		c.pipeline(pipeName, curReceivers, processors[cursor:split.at], []string{split.connector, forward})
		pipeName = "logs/after_" + suffix
		curReceivers = []string{forward}
		cursor = split.at
		countReceivers = append(countReceivers, split.connector)
	}
	c.pipeline(pipeName, curReceivers, processors[cursor:], []string{exporter})
	c.pipeline("metrics/logs_count", countReceivers, []string{"memory_limiter", "batch"}, []string{exporter})
}

// addTraces splits the pipeline where requests are counted, before the sampler. Copies of a
// gateway first bring the spans of each trace together, because a trace is kept as a whole.
func (c *roleConfig) addTraces(receivers, processors []string, count int, exporter string) {
	samples := slices.ContainsFunc(processors, func(name string) bool { return strings.HasPrefix(name, "tail_sampling/") })
	if samples && c.role.name == RoleGateway {
		c.receivers[traceReceiver] = map[string]any{"protocols": map[string]any{"grpc": map[string]any{"endpoint": "0.0.0.0:4319"}}}
		c.exporters[traceBalancer] = map[string]any{
			"routing_key": "traceID",
			"protocol":    map[string]any{"otlp": map[string]any{"tls": map[string]any{"insecure": true}}},
			"resolver":    map[string]any{"dns": map[string]any{"hostname": "${env:SIGNOZ_GATEWAY_HOST:-localhost}", "port": "4319"}},
		}
		// Only here the address of the app is known, which tells its pod.
		c.pipeline("traces/balance", receivers, []string{"memory_limiter", "k8s_attributes"}, []string{traceBalancer})
		receivers = []string{traceReceiver}
	}
	if count < 0 {
		c.pipeline(PipelineSignalTraces, receivers, processors, []string{exporter})
		return
	}
	c.connectors[sampledPipeline] = map[string]any{}
	c.connectors[requestCounter] = map[string]any{
		"namespace": "traces.span.metrics", "histogram": map[string]any{"unit": "ms", "exponential": map[string]any{}},
		"aggregation_temporality": "AGGREGATION_TEMPORALITY_DELTA", "metrics_flush_interval": "60s",
	}
	c.pipeline(PipelineSignalTraces, receivers, processors[:count], []string{requestCounter, sampledPipeline})
	c.pipeline("traces/sampled", []string{sampledPipeline}, processors[count:], []string{exporter})
	c.pipeline("metrics/requests", []string{requestCounter}, []string{"memory_limiter", "batch"}, []string{exporter})
}

func kubernetesAttributes(isNode bool) map[string]any {
	from := func(name string) any {
		return map[string]any{"sources": []any{map[string]any{"from": "resource_attribute", "name": name}}}
	}
	config := map[string]any{
		"auth_type": "serviceAccount",
		"extract": map[string]any{"metadata": []string{
			"k8s.namespace.name", "k8s.pod.name", "k8s.pod.uid", "k8s.node.name", "k8s.deployment.name", "k8s.statefulset.name",
			"k8s.daemonset.name", "k8s.job.name", "k8s.cronjob.name", "service.name",
		}},
		"pod_association": []any{from("k8s.pod.uid"), from("k8s.pod.ip"), map[string]any{"sources": []any{map[string]any{"from": "connection"}}}},
	}
	if isNode {
		config["filter"] = map[string]any{"node_from_env_var": "K8S_NODE_NAME"}
	}
	return config
}

// ownTelemetry sends the numbers of the collector itself, which the pages about collectors
// show. The supervisor adds the ID of the collector to them.
func ownTelemetry(endpoint string) map[string]any {
	if endpoint == "" {
		return map[string]any{"metrics": map[string]any{"level": "none"}}
	}
	return map[string]any{"metrics": map[string]any{"level": "normal", "readers": []any{map[string]any{"periodic": map[string]any{
		"interval": 30000,
		"exporter": map[string]any{"otlp": map[string]any{"protocol": "http/protobuf", "endpoint": endpoint + "/v1/metrics"}},
	}}}}}
}
