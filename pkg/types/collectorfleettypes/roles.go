package collectorfleettypes

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"net"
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

	windowsSuffix   = "/windows"
	containerSuffix = "/container"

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
	{name: RoleStandalone + containerSuffix, platform: platformContainer, runs: []string{runsOnMachine, runsOnce}},
	{name: RoleMachine + containerSuffix, platform: platformContainer, runs: []string{runsOnMachine}},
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

// RoleVariantForDetails picks the config variant for a collector, gating container
// deployments (Docker/Alpine image) separately from native Linux systemd hosts.
func RoleVariantForDetails(d *CollectorDetails) string {
	if d == nil {
		return RoleStandalone
	}
	if strings.EqualFold(d.OS, platformWindows) {
		return RoleVariant(d.Role, d.OS)
	}
	base := cmp.Or(d.Role, RoleStandalone)
	isContainer := strings.EqualFold(d.Runtime, platformContainer) ||
		strings.Contains(strings.ToLower(d.OSDetails), "alpine")
	if isContainer && (base == RoleStandalone || base == RoleMachine) {
		return base + containerSuffix
	}
	return RoleVariant(d.Role, d.OS)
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
	pipe := map[string]any{"receivers": receivers, "exporters": exporters}
	if len(processors) > 0 {
		pipe["processors"] = processors
	}
	c.pipelines[name] = pipe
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

func buildMemoryLimiterConfig(cfg DestinationConfig) map[string]any {
	if cfg.MemoryLimitMiB > 0 {
		spike := cfg.MemorySpikeMiB
		if spike == 0 {
			spike = max(32, cfg.MemoryLimitMiB/4)
		}
		return map[string]any{
			"check_interval":  "1s",
			"limit_mib":       cfg.MemoryLimitMiB,
			"spike_limit_mib": spike,
		}
	}
	return map[string]any{"check_interval": "1s", "limit_percentage": 80, "spike_limit_percentage": 20}
}

func buildBatchConfig(cfg DestinationConfig) map[string]any {
	sendSize := DefaultBatchSize
	if cfg.BatchSize > 0 {
		sendSize = cfg.BatchSize
	}
	maxSize := DefaultBatchMaxSize
	if cfg.BatchMaxSize > 0 {
		maxSize = cfg.BatchMaxSize
	} else if sendSize > maxSize {
		maxSize = sendSize
	}
	timeout := DefaultBatchTimeout
	if cfg.BatchTimeout != "" {
		timeout = cfg.BatchTimeout
	}
	return map[string]any{
		"send_batch_size":     sendSize,
		"send_batch_max_size": maxSize,
		"timeout":             timeout,
	}
}

func buildOTLPExporterConfig(
	kind, rawEndpoint, compression string,
	caFile, certFile, keyFile string,
	tlsInsecure, tlsSkipVerify bool,
	headers map[string]string,
	secretName, secretHeader, secretPrefix string,
	secretFiles map[string]string,
	queueEnabled, persistentQueue bool,
	queueSizeBytes, numConsumers int,
) (map[string]any, error) {
	endpoint := EscapeCollectorDollar(strings.TrimRight(strings.TrimSpace(rawEndpoint), "/"))
	exp := map[string]any{
		"endpoint":         endpoint,
		"retry_on_failure": map[string]any{"max_elapsed_time": "0s"},
	}
	if compression != "" && compression != CompressionGzip {
		exp["compression"] = compression
	}
	if !queueEnabled {
		exp["sending_queue"] = map[string]any{"enabled": false}
	} else {
		sq := map[string]any{"sizer": "bytes", "queue_size": queueSizeBytes}
		if persistentQueue {
			sq["storage"] = storageExtension
		}
		if numConsumers > 0 {
			sq["num_consumers"] = numConsumers
		}
		exp["sending_queue"] = sq
	}
	tlsCfg := map[string]any{}
	if caFile != "" {
		tlsCfg["ca_file"] = caFile
	}
	if certFile != "" && keyFile != "" {
		tlsCfg["cert_file"] = certFile
		tlsCfg["key_file"] = keyFile
	}
	if tlsSkipVerify {
		tlsCfg["insecure_skip_verify"] = true
	}
	if kind == DestinationProtocolGRPC && (tlsInsecure || (strings.HasPrefix(strings.ToLower(strings.TrimSpace(rawEndpoint)), "http://") && caFile == "" && certFile == "")) {
		tlsCfg["insecure"] = true
	} else if tlsInsecure {
		tlsCfg["insecure"] = true
	}
	if len(tlsCfg) > 0 {
		exp["tls"] = tlsCfg
	}
	if len(headers) > 0 || secretName != "" {
		hdrs := make(map[string]string, len(headers)+1)
		for k, v := range headers {
			hdrs[k] = EscapeCollectorDollar(v)
		}
		if secretName != "" {
			secPath := secretFiles[secretName]
			if secPath == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "secret %q could not be resolved to a file path", secretName)
			}
			secPath, err := ValidateSecretPath(secPath)
			if err != nil {
				return nil, err
			}
			hdrs[secretHeader] = EscapeCollectorDollar(secretPrefix) + "${file:" + secPath + "}"
		}
		exp["headers"] = hdrs
	}
	return exp, nil
}

func buildExtraExporterConfig(d ExtraDestination, primaryCfg DestinationConfig, secretFiles map[string]string) (map[string]any, error) {
	switch d.Kind {
	case ExtraDestKindOTLPHTTP, ExtraDestKindOTLPGRPC:
		qEnabled := boolValue(primaryCfg.QueueEnabled, true)
		persistent := boolValue(primaryCfg.PersistentQueue, true)
		qBytes := 256 << 20
		if primaryCfg.QueueSizeMB > 0 {
			qBytes = min(primaryCfg.QueueSizeMB<<20, 256<<20)
		}
		return buildOTLPExporterConfig(
			d.Kind, d.Endpoint, d.Compression,
			d.CAFile, d.CertFile, d.KeyFile,
			d.TLSInsecure, d.TLSInsecureSkipVerify,
			d.Headers, d.SecretName, d.SecretHeader, d.SecretPrefix,
			secretFiles, qEnabled, persistent, qBytes, 0,
		)
	case ExtraDestKindFile:
		return map[string]any{
			"path": EscapeCollectorDollar(d.FilePath),
			"rotation": map[string]any{
				"max_megabytes": 100,
				"max_days":      7,
				"max_backups":   3,
			},
		}, nil
	case ExtraDestKindKafka:
		cfg := map[string]any{"brokers": escapeSlice(d.Brokers)}
		topic := EscapeCollectorDollar(d.Topic)
		for _, sig := range d.Signals {
			cfg[sig] = map[string]any{"topic": topic}
		}
		return cfg, nil
	default:
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "unsupported extra destination kind %q", d.Kind)
	}
}

func (c *roleConfig) configureExportersAndRouting(cluster CollectorCluster, secretFiles map[string]string) (map[string][]string, error) {
	var destCfg DestinationConfig
	if cluster.DestinationConfig != nil {
		destCfg = *cluster.DestinationConfig
	}
	rawEndpoint := strings.TrimSpace(cluster.DataEndpoint)
	primaryExporter := ""
	if rawEndpoint != "" && !destCfg.Paused {
		proto := DestinationProtocolHTTP
		if destCfg.Protocol == DestinationProtocolGRPC {
			proto = DestinationProtocolGRPC
		}
		qEnabled := boolValue(destCfg.QueueEnabled, true)
		persistent := boolValue(destCfg.PersistentQueue, true)
		qBytes := queueBytes
		if destCfg.QueueSizeMB > 0 {
			qBytes = destCfg.QueueSizeMB << 20
		}
		expCfg, err := buildOTLPExporterConfig(
			proto, rawEndpoint, destCfg.Compression,
			destCfg.CAFile, destCfg.CertFile, destCfg.KeyFile,
			destCfg.TLSInsecure, destCfg.TLSInsecureSkipVerify,
			destCfg.Headers, destCfg.SecretName, destCfg.SecretHeader, destCfg.SecretPrefix,
			secretFiles, qEnabled, persistent, qBytes, destCfg.NumConsumers,
		)
		if err != nil {
			return nil, err
		}
		primaryExporter = proto
		c.exporters[primaryExporter] = expCfg
	}

	extras := slices.Clone(cluster.ExtraDestinations)
	slices.SortFunc(extras, func(a, b ExtraDestination) int { return cmp.Compare(a.ID, b.ID) })
	activeExtraByID := map[string]ExtraDestination{}
	for _, extra := range extras {
		if extra.Paused {
			continue
		}
		expCfg, err := buildExtraExporterConfig(extra, destCfg, secretFiles)
		if err != nil {
			return nil, err
		}
		c.exporters[extra.exporterName()] = expCfg
		activeExtraByID[extra.ID] = extra
	}

	signalOutputs := make(map[string][]string, 3)
	for _, signal := range []string{PipelineSignalMetrics, PipelineSignalLogs, PipelineSignalTraces} {
		var signalRules []RoutingRule
		routedDestIDs := map[string]struct{}{}
		for _, rule := range cluster.RoutingRules {
			if rule.Signal == signal {
				signalRules = append(signalRules, rule)
				for _, did := range rule.DestinationIDs {
					routedDestIDs[did] = struct{}{}
				}
			}
		}

		var signalExtras []ExtraDestination
		for _, extra := range extras {
			if !extra.Paused && slices.Contains(extra.Signals, signal) {
				signalExtras = append(signalExtras, extra)
			}
		}

		// Direct fan-out when no conditional routing rules exist for this signal.
		if len(signalRules) == 0 {
			var outs []string
			if primaryExporter != "" {
				outs = append(outs, primaryExporter)
			}
			for _, extra := range signalExtras {
				outs = append(outs, extra.exporterName())
			}
			if len(outs) == 0 {
				c.exporters["nop"] = map[string]any{}
				outs = []string{"nop"}
			}
			signalOutputs[signal] = outs
			continue
		}

		// Conditional routing via routing/<signal> connector.
		routerName := "routing/" + signal
		primaryPipe := signal + "/primary"
		nopPipe := signal + "/nop"
		usedPipes := map[string]string{} // pipeName -> exporterName
		var defaultBase []string
		if primaryExporter != "" {
			defaultBase = append(defaultBase, primaryPipe)
			usedPipes[primaryPipe] = primaryExporter
		}
		for _, extra := range signalExtras {
			if _, routed := routedDestIDs[extra.ID]; !routed {
				p := signal + "/dest_" + extra.ID
				defaultBase = append(defaultBase, p)
				usedPipes[p] = extra.exporterName()
			}
		}

		table := make([]any, 0, len(signalRules))
		for _, rule := range signalRules {
			ctxName, expr, err := CompileRoutingCondition(signal, rule.Condition)
			if err != nil {
				return nil, err
			}
			var destPipes []string
			for _, did := range rule.DestinationIDs {
				if extra, ok := activeExtraByID[did]; ok && slices.Contains(extra.Signals, signal) {
					p := signal + "/dest_" + extra.ID
					if !slices.Contains(destPipes, p) {
						destPipes = append(destPipes, p)
					}
					usedPipes[p] = extra.exporterName()
				}
			}
			if rule.DropFromPrimary {
				if len(destPipes) == 0 {
					c.exporters["nop"] = map[string]any{}
					usedPipes[nopPipe] = "nop"
					destPipes = []string{nopPipe}
				}
				table = append(table, map[string]any{
					"context":   ctxName,
					"condition": expr,
					"action":    "move",
					"pipelines": destPipes,
				})
				continue
			}
			if len(destPipes) == 0 {
				continue
			}
			// action: copy keeps matched items in the batch so later overlapping rules and default_pipelines still evaluate them.
			table = append(table, map[string]any{
				"context":   ctxName,
				"condition": expr,
				"action":    "copy",
				"pipelines": destPipes,
			})
		}

		if len(table) == 0 {
			// All rules targeted paused destinations without dropping from primary: fall back to direct fan-out.
			var outs []string
			if primaryExporter != "" {
				outs = append(outs, primaryExporter)
			}
			for _, extra := range signalExtras {
				if _, routed := routedDestIDs[extra.ID]; !routed {
					outs = append(outs, extra.exporterName())
				}
			}
			if len(outs) == 0 {
				c.exporters["nop"] = map[string]any{}
				outs = []string{"nop"}
			}
			signalOutputs[signal] = outs
			continue
		}

		defaultPipes := slices.Clone(defaultBase)
		if len(defaultPipes) == 0 {
			c.exporters["nop"] = map[string]any{}
			usedPipes[nopPipe] = "nop"
			defaultPipes = []string{nopPipe}
		}
		c.connectors[routerName] = map[string]any{
			"default_pipelines": defaultPipes,
			"error_mode":        "ignore",
			"table":             table,
		}
		for pipeName, expName := range usedPipes {
			c.pipeline(pipeName, []string{routerName}, nil, []string{expName})
		}
		signalOutputs[signal] = []string{routerName}
	}
	return signalOutputs, nil
}

func buildRoleConfig(role collectorRole, cluster CollectorCluster, sources []ClusterConfigSource, steps ClusterProcessors, secretFiles map[string]string) (map[string]any, error) {
	otlpHost := otlpAnyHost
	if role.name == RoleNode || role.name == RoleCluster {
		// Apps send to the gateway. A config without any receiver would not start.
		otlpHost = "127.0.0.1"
	}
	var destCfg DestinationConfig
	if cluster.DestinationConfig != nil {
		destCfg = *cluster.DestinationConfig
	}
	c := &roleConfig{
		role:      role,
		receivers: map[string]any{"otlp": otlpReceiver(otlpHost)},
		processors: map[string]any{
			"memory_limiter":     buildMemoryLimiterConfig(destCfg),
			clusterProcessorName: map[string]any{"attributes": clusterAttributes(cluster)},
			"batch":              buildBatchConfig(destCfg),
		},
		connectors: map[string]any{},
		exporters:  map[string]any{},
		extensions: map[string]any{storageExtension: map[string]any{"directory": storageDirectory, "create_directory": true}},
		pipelines:  map[string]any{},
	}
	signalExporters, err := c.configureExportersAndRouting(cluster, secretFiles)
	if err != nil {
		return nil, err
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
			c.addTraces(receivers[signal], names, count, signalExporters[PipelineSignalTraces], signalExporters[PipelineSignalMetrics])
			continue
		}
		if signal == PipelineSignalLogs && len(logConnectors) > 0 {
			c.addLogsWithConnectors(receivers[signal], names, logConnectors, signalExporters[PipelineSignalLogs], signalExporters[PipelineSignalMetrics])
			continue
		}
		c.pipeline(signal, receivers[signal], names, signalExporters[signal])
	}

	telemetryCfg, err := ownTelemetry(cluster.DataEndpoint, destCfg, secretFiles)
	if err != nil {
		return nil, err
	}
	doc := map[string]any{"receivers": c.receivers, "processors": c.processors, "exporters": c.exporters, "extensions": c.extensions}
	if len(c.connectors) > 0 {
		doc["connectors"] = c.connectors
	}
	doc["service"] = map[string]any{
		"extensions": []string{storageExtension},
		"pipelines":  c.pipelines,
		"telemetry":  telemetryCfg,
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
	type listenerBind struct {
		source    string
		transport string
		host      string
		port      string
	}
	var syslogBinds []listenerBind
	for _, source := range sources {
		kind := SourceKindOf(source.Kind)
		definition := receiverKinds[kind]
		if !c.role.reads(definition) {
			continue
		}
		if kind == SourceKindPrometheus && source.Spec.KubernetesPods != nil && len(source.Spec.Targets) == 0 && !c.role.isKubernetes() {
			continue
		}
		if kind == SourceKindSyslog {
			host, port, splitErr := net.SplitHostPort(source.Spec.ListenAddress)
			if splitErr == nil {
				transport := strings.ToLower(cmp.Or(source.Spec.Transport, "udp"))
				if transport == "tcp" && (port == "4317" || port == "4318" || (c.role.name == RoleGateway && port == "4319")) {
					return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "syslog source %q cannot bind TCP port %s because it conflicts with the collector's built-in OTLP listener", source.Name, port)
				}
				normHost := normalizeBindHost(host)
				for _, prev := range syslogBinds {
					if prev.transport == transport && prev.port == port && hostsOverlap(prev.host, normHost) {
						return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "syslog sources %q and %q conflict on %s port %s", prev.source, source.Name, strings.ToUpper(transport), port)
					}
				}
				syslogBinds = append(syslogBinds, listenerBind{
					source:    source.Name,
					transport: transport,
					host:      normHost,
					port:      port,
				})
			}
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

func (c *roleConfig) addLogsWithConnectors(receivers, processors []string, splits []logConnectorSplit, logExporters, metricExporters []string) {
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
	c.pipeline(pipeName, curReceivers, processors[cursor:], logExporters)
	c.pipeline("metrics/logs_count", countReceivers, []string{"memory_limiter", "batch"}, metricExporters)
}

// addTraces splits the pipeline where requests are counted, before the sampler. Copies of a
// gateway first bring the spans of each trace together, because a trace is kept as a whole.
func (c *roleConfig) addTraces(receivers, processors []string, count int, traceExporters, metricExporters []string) {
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
		c.pipeline(PipelineSignalTraces, receivers, processors, traceExporters)
		return
	}
	c.connectors[sampledPipeline] = map[string]any{}
	c.connectors[requestCounter] = map[string]any{
		"namespace": "traces.span.metrics", "histogram": map[string]any{"unit": "ms", "exponential": map[string]any{}},
		"aggregation_temporality": "AGGREGATION_TEMPORALITY_DELTA", "metrics_flush_interval": "60s",
	}
	c.pipeline(PipelineSignalTraces, receivers, processors[:count], []string{requestCounter, sampledPipeline})
	c.pipeline("traces/sampled", []string{sampledPipeline}, processors[count:], traceExporters)
	c.pipeline("metrics/requests", []string{requestCounter}, []string{"memory_limiter", "batch"}, metricExporters)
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
// Pausing user data export (DestinationConfig.Paused) intentionally leaves ownTelemetry on so
// fleet health monitoring stays visible while user pipelines are paused.
func ownTelemetry(rawEndpoint string, cfg DestinationConfig, secretFiles map[string]string) (map[string]any, error) {
	endpoint := EscapeCollectorDollar(strings.TrimRight(strings.TrimSpace(rawEndpoint), "/"))
	if endpoint == "" {
		return map[string]any{"metrics": map[string]any{"level": "none"}}, nil
	}
	otlp := map[string]any{}
	if cfg.Protocol == DestinationProtocolGRPC {
		otlp["protocol"] = "grpc"
		otlp["endpoint"] = endpoint
		if cfg.TLSInsecure || (strings.HasPrefix(strings.ToLower(strings.TrimSpace(rawEndpoint)), "http://") && cfg.CAFile == "" && cfg.CertFile == "") {
			otlp["insecure"] = true
		}
	} else {
		otlp["protocol"] = "http/protobuf"
		otlp["endpoint"] = endpoint + "/v1/metrics"
	}
	if cfg.CAFile != "" {
		otlp["certificate"] = cfg.CAFile
	}
	if cfg.CertFile != "" && cfg.KeyFile != "" {
		otlp["client_certificate"] = cfg.CertFile
		otlp["client_key"] = cfg.KeyFile
	}
	if len(cfg.Headers) > 0 || cfg.SecretName != "" {
		hdrs := make(map[string]string, len(cfg.Headers)+1)
		for k, v := range cfg.Headers {
			hdrs[k] = EscapeCollectorDollar(v)
		}
		if cfg.SecretName != "" {
			secPath := secretFiles[cfg.SecretName]
			if secPath == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "secret %q could not be resolved to a file path", cfg.SecretName)
			}
			secPath, err := ValidateSecretPath(secPath)
			if err != nil {
				return nil, err
			}
			hdrs[cfg.SecretHeader] = EscapeCollectorDollar(cfg.SecretPrefix) + "${file:" + secPath + "}"
		}
		otlp["headers"] = hdrs
	}
	return map[string]any{"metrics": map[string]any{"level": "normal", "readers": []any{map[string]any{"periodic": map[string]any{
		"interval": 30000,
		"exporter": map[string]any{"otlp": otlp},
	}}}}}, nil
}

func normalizeBindHost(host string) string {
	trimmed := strings.TrimSpace(strings.Trim(host, "[]"))
	switch trimmed {
	case "", "0.0.0.0", "::":
		return "*"
	default:
		return strings.ToLower(trimmed)
	}
}

func hostsOverlap(a, b string) bool {
	return a == "*" || b == "*" || a == b
}

// CheckSyslogBindConflict checks whether two syslog specs would collide on the same collector role.
func CheckSyslogBindConflict(nameA string, specA SourceSpec, nameB string, specB SourceSpec) error {
	hostA, portA, errA := net.SplitHostPort(specA.ListenAddress)
	hostB, portB, errB := net.SplitHostPort(specB.ListenAddress)
	if errA != nil || errB != nil {
		return nil
	}
	tA := strings.ToLower(cmp.Or(specA.Transport, "udp"))
	tB := strings.ToLower(cmp.Or(specB.Transport, "udp"))
	if tA == tB && portA == portB && hostsOverlap(normalizeBindHost(hostA), normalizeBindHost(hostB)) {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "syslog sources %q and %q conflict on %s port %s", nameA, nameB, strings.ToUpper(tA), portA)
	}
	return nil
}

// CheckSyslogBuiltInConflict rejects TCP binds that collide with built-in OTLP receiver ports.
func CheckSyslogBuiltInConflict(name string, spec SourceSpec) error {
	_, port, err := net.SplitHostPort(spec.ListenAddress)
	if err != nil {
		return nil
	}
	if strings.ToLower(cmp.Or(spec.Transport, "udp")) == "tcp" && (port == "4317" || port == "4318") {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "syslog source %q cannot bind TCP port %s because it conflicts with the collector's built-in OTLP listener", name, port)
	}
	return nil
}
