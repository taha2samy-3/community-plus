package collectorfleettypes

import (
	"cmp"
	"maps"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
)

const (
	SourceKindHostMetrics       = "host_metrics"
	SourceKindLogFiles          = "log_files"
	SourceKindWindowsEvents     = "windows_events"
	SourceKindKubernetesLogs    = "kubernetes_logs"
	SourceKindKubernetesMetrics = "kubernetes_metrics"
	SourceKindKubernetesEvents  = "kubernetes_events"
	SourceKindKubernetesObjects = "kubernetes_cluster_metrics"
	SourceKindHTTPCheck         = "http_check"
	SourceKindJournald          = "journald"
	SourceKindSyslog            = "syslog"
	SourceKindSQLQuery          = "sql_query"
	SourceKindKafkaMetrics      = "kafka_metrics"
	SourceKindDockerStats       = "docker_stats"
	SourceKindHAProxy           = "haproxy"

	platformKubernetes = "kubernetes"
	platformWindows    = "windows"
	platformContainer  = "container"

	storageExtension = "file_storage"
)

// A source runs in every collector that is next to its data, or in exactly one of a cluster.
const (
	runsOnMachine = "machine"
	runsOnce      = "once"
)

type receiverKind struct {
	// receiver is the type of the component in the collector.
	receiver string
	signal   string
	runs     string
	// platform is where the kind works. Empty for all.
	platform string
	// address tells which form the targets have: host:port, or a URL.
	address string
	login   string
	config  func(spec SourceSpec, target, password string) map[string]any
}

const (
	addressHost = "host"
	addressURL  = "url"

	loginOptional = "optional"
	loginPassword = "password"
	// loginBoth is optional, but a name needs a password and a password needs a name.
	loginBoth = "both"
)

func tlsOf(spec SourceSpec) map[string]any {
	tls := map[string]any{"insecure": !spec.TLS}
	if spec.TLS {
		if spec.CAFile != "" {
			tls["ca_file"] = spec.CAFile
		}
		if spec.InsecureSkipVerify {
			tls["insecure_skip_verify"] = true
		}
	}
	return tls
}

func mergedTargetLabels(spec SourceSpec, target string) map[string]string {
	perTarget := spec.TargetLabels[target]
	if len(spec.Labels) == 0 && len(perTarget) == 0 {
		return nil
	}
	merged := make(map[string]string, len(spec.Labels)+len(perTarget))
	maps.Copy(merged, spec.Labels)
	maps.Copy(merged, perTarget)
	return merged
}

func withLogin(config map[string]any, spec SourceSpec, password string) map[string]any {
	if spec.Username != "" {
		config["username"] = EscapeCollectorDollar(spec.Username)
	}
	if password != "" {
		config["password"] = password
	}
	return config
}

func webServer(path string) func(SourceSpec, string, string) map[string]any {
	return func(_ SourceSpec, target, _ string) map[string]any {
		if parsed, err := url.Parse(target); err == nil && strings.Trim(parsed.Path, "/") == "" {
			target = strings.TrimSuffix(target, "/") + path
		}
		return map[string]any{"endpoint": EscapeCollectorDollar(target)}
	}
}

var receiverKinds = map[string]receiverKind{
	SourceKindPrometheus: {receiver: "prometheus", signal: PipelineSignalMetrics, runs: runsOnce},
	SourceKindHTTPCheck: {
		receiver: "http_check", signal: PipelineSignalMetrics, runs: runsOnce, address: addressURL,
	},
	SourceKindHostMetrics:       {receiver: "host_metrics", signal: PipelineSignalMetrics, runs: runsOnMachine},
	SourceKindLogFiles:          {receiver: "file_log", signal: PipelineSignalLogs, runs: runsOnMachine},
	SourceKindWindowsEvents:     {receiver: "windows_event_log", signal: PipelineSignalLogs, runs: runsOnMachine, platform: platformWindows},
	SourceKindKubernetesLogs:    {receiver: "file_log", signal: PipelineSignalLogs, runs: runsOnMachine, platform: platformKubernetes},
	SourceKindKubernetesMetrics: {receiver: "kubelet_stats", signal: PipelineSignalMetrics, runs: runsOnMachine, platform: platformKubernetes},
	SourceKindKubernetesEvents:  {receiver: "k8s_events", signal: PipelineSignalLogs, runs: runsOnce, platform: platformKubernetes},
	SourceKindKubernetesObjects: {receiver: "k8s_cluster", signal: PipelineSignalMetrics, runs: runsOnce, platform: platformKubernetes},
	"postgresql": {
		receiver: "postgresql", signal: PipelineSignalMetrics, runs: runsOnce, address: addressHost, login: loginPassword,
		config: func(spec SourceSpec, target, password string) map[string]any {
			cfg := withLogin(map[string]any{"endpoint": EscapeCollectorDollar(target), "tls": tlsOf(spec)}, spec, password)
			if len(spec.Databases) > 0 {
				cfg["databases"] = escapeSlice(spec.Databases)
			}
			if len(spec.ExcludeDatabases) > 0 {
				cfg["exclude_databases"] = escapeSlice(spec.ExcludeDatabases)
			}
			return cfg
		},
	},
	"mysql": {
		receiver: "mysql", signal: PipelineSignalMetrics, runs: runsOnce, address: addressHost, login: loginPassword,
		config: func(spec SourceSpec, target, password string) map[string]any {
			return withLogin(map[string]any{"endpoint": EscapeCollectorDollar(target), "tls": tlsOf(spec)}, spec, password)
		},
	},
	"mongodb": {
		receiver: "mongodb", signal: PipelineSignalMetrics, runs: runsOnce, address: addressHost, login: loginBoth,
		config: func(spec SourceSpec, target, password string) map[string]any {
			return withLogin(map[string]any{"hosts": []any{map[string]any{"endpoint": EscapeCollectorDollar(target)}}, "tls": tlsOf(spec)}, spec, password)
		},
	},
	"redis": {
		receiver: "redis", signal: PipelineSignalMetrics, runs: runsOnce, address: addressHost, login: loginOptional,
		config: func(spec SourceSpec, target, password string) map[string]any {
			return withLogin(map[string]any{
				"endpoint": EscapeCollectorDollar(target),
				"tls":      tlsOf(spec),
				"resource_attributes": map[string]any{
					"server.address": map[string]any{"enabled": true},
					"server.port":    map[string]any{"enabled": true},
				},
			}, spec, password)
		},
	},
	"memcached": {
		receiver: "memcached", signal: PipelineSignalMetrics, runs: runsOnce, address: addressHost,
		config: func(_ SourceSpec, target, _ string) map[string]any {
			return map[string]any{"endpoint": EscapeCollectorDollar(target), "transport": "tcp"}
		},
	},
	"rabbitmq": {
		receiver: "rabbitmq", signal: PipelineSignalMetrics, runs: runsOnce, address: addressURL, login: loginPassword,
		config: func(spec SourceSpec, target, password string) map[string]any {
			return withLogin(map[string]any{"endpoint": EscapeCollectorDollar(target)}, spec, password)
		},
	},
	"elasticsearch": {
		receiver: "elasticsearch", signal: PipelineSignalMetrics, runs: runsOnce, address: addressURL, login: loginBoth,
		config: func(spec SourceSpec, target, password string) map[string]any {
			return withLogin(map[string]any{"endpoint": EscapeCollectorDollar(target)}, spec, password)
		},
	},
	"nginx":  {receiver: "nginx", signal: PipelineSignalMetrics, runs: runsOnce, address: addressURL, config: webServer("/status")},
	"apache": {receiver: "apache", signal: PipelineSignalMetrics, runs: runsOnce, address: addressURL, config: webServer("/server-status?auto")},
	SourceKindJournald: {
		receiver: "journald", signal: PipelineSignalLogs, runs: runsOnMachine,
	},
	SourceKindSyslog: {
		receiver: "syslog", signal: PipelineSignalLogs, runs: runsOnce,
	},
	SourceKindSQLQuery: {
		receiver: "sql_query", signal: PipelineSignalMetrics, runs: runsOnce, address: addressHost, login: loginPassword,
	},
	SourceKindKafkaMetrics: {
		receiver: "kafka_metrics", signal: PipelineSignalMetrics, runs: runsOnce, address: addressHost,
	},
	SourceKindDockerStats: {
		receiver: "docker_stats", signal: PipelineSignalMetrics, runs: runsOnMachine,
	},
	SourceKindHAProxy: {
		receiver: "haproxy", signal: PipelineSignalMetrics, runs: runsOnce, address: addressURL,
		config: func(spec SourceSpec, target, _ string) map[string]any {
			cfg := webServer("/stats")(spec, target, "")
			if spec.TLS || spec.CAFile != "" || spec.InsecureSkipVerify {
				tlsCfg := map[string]any{}
				if spec.CAFile != "" {
					tlsCfg["ca_file"] = spec.CAFile
				}
				if spec.InsecureSkipVerify {
					tlsCfg["insecure_skip_verify"] = true
				}
				if len(tlsCfg) > 0 {
					cfg["tls"] = tlsCfg
				}
			}
			return cfg
		},
	},
}

var (
	namespacePattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
	channelPattern   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ./_-]{0,255}$`)
	databasePattern  = regexp.MustCompile(`^[A-Za-z0-9_.*-]{1,128}$`)
)

// SourceKindOf fills in the kind of requests from before there were several.
func SourceKindOf(kind string) string {
	return cmp.Or(kind, SourceKindPrometheus)
}

func platformOf(kind string) string {
	return receiverKinds[kind].platform
}

func invalidSource(format string, args ...any) error {
	return errors.NewInvalidInputf(errors.CodeInvalidInput, format, args...)
}

// normalizeReceiver checks every kind except Prometheus, and removes the fields that the
// kind does not use.
func normalizeReceiver(kind string, spec SourceSpec) (SourceSpec, error) {
	definition, ok := receiverKinds[kind]
	if !ok {
		return SourceSpec{}, invalidSource("unsupported source kind %q", kind)
	}
	var out SourceSpec
	var err error
	if definition.signal == PipelineSignalMetrics && kind != SourceKindKubernetesEvents {
		out.ScrapeInterval = strings.TrimSpace(spec.ScrapeInterval)
		if out.ScrapeInterval == "" {
			out.ScrapeInterval = "60s"
		}
		if interval, err := time.ParseDuration(out.ScrapeInterval); err != nil || interval < 5*time.Second || interval > 24*time.Hour {
			return SourceSpec{}, invalidSource("scrapeInterval must be a duration between 5s and 24h")
		}
	}
	if definition.address != "" {
		if out.Targets, err = cleanTargets(definition.address, spec.Targets); err != nil {
			return SourceSpec{}, err
		}
		supportsTLS := (definition.address == addressHost && kind != "memcached") || kind == SourceKindHAProxy
		if supportsTLS {
			if ca := strings.TrimSpace(spec.CAFile); ca != "" {
				if out.CAFile, err = ValidateSecretPath(ca); err != nil {
					return SourceSpec{}, err
				}
			}
			out.InsecureSkipVerify = spec.InsecureSkipVerify
			out.TLS = spec.TLS || out.CAFile != "" || out.InsecureSkipVerify
		}
		if out.Labels, err = validateLabelsMap(spec.Labels); err != nil {
			return SourceSpec{}, err
		}
		if kind != SourceKindKafkaMetrics {
			if out.TargetLabels, err = validateTargetLabels(spec.TargetLabels, out.Targets); err != nil {
				return SourceSpec{}, err
			}
		} else if len(spec.TargetLabels) > 0 {
			return SourceSpec{}, invalidSource("targetLabels is not supported for %s", kind)
		}
	}
	if definition.login != "" {
		out.Username, out.SecretName = strings.TrimSpace(spec.Username), strings.TrimSpace(spec.SecretName)
		if containsExpansion(out.Username) || containsExpansion(out.SecretName) {
			return SourceSpec{}, invalidSource("variable expansion syntax (${...}) is not allowed")
		}
		if definition.login == loginPassword && (out.Username == "" || out.SecretName == "") {
			return SourceSpec{}, invalidSource("username and secretName are required for %s", kind)
		}
		if out.Username != "" && out.SecretName == "" || definition.login == loginBoth && out.Username == "" && out.SecretName != "" {
			return SourceSpec{}, invalidSource("%s needs both username and secretName, or none of them", kind)
		}
	}
	switch kind {
	case "postgresql":
		if out.Databases, err = cleanNames(spec.Databases, databasePattern, "database"); err != nil {
			return SourceSpec{}, err
		}
		if out.ExcludeDatabases, err = cleanNames(spec.ExcludeDatabases, databasePattern, "database"); err != nil {
			return SourceSpec{}, err
		}
	case SourceKindLogFiles:
		if out.Paths, err = cleanPaths(spec.Paths); err != nil {
			return SourceSpec{}, err
		}
		if len(out.Paths) == 0 {
			return SourceSpec{}, invalidSource("at least one path of a log file is required")
		}
		if out.ExcludePaths, err = cleanPaths(spec.ExcludePaths); err != nil {
			return SourceSpec{}, err
		}
		out.FromStart = spec.FromStart
		if out.LineStart = strings.TrimSpace(spec.LineStart); out.LineStart != "" {
			if _, err := regexp.Compile(out.LineStart); err != nil || containsExpansion(out.LineStart) {
				return SourceSpec{}, invalidSource("lineStart must be a valid regex")
			}
		}
	case SourceKindKubernetesLogs:
		if out.Namespaces, err = cleanNames(spec.Namespaces, namespacePattern, "namespace"); err != nil {
			return SourceSpec{}, err
		}
		if out.ExcludeNamespaces, err = cleanNames(spec.ExcludeNamespaces, namespacePattern, "namespace"); err != nil {
			return SourceSpec{}, err
		}
	case SourceKindWindowsEvents:
		if out.Channels, err = cleanNames(spec.Channels, channelPattern, "channel"); err != nil {
			return SourceSpec{}, err
		}
		if len(out.Channels) == 0 {
			out.Channels = []string{"Application", "System"}
		}
	case SourceKindJournald:
		if out.Units, err = cleanNames(spec.Units, journalUnitPattern, "unit"); err != nil {
			return SourceSpec{}, err
		}
		out.Priority = strings.ToLower(strings.TrimSpace(spec.Priority))
		if out.Priority == "" {
			out.Priority = "info"
		}
		switch out.Priority {
		case "emerg", "alert", "crit", "err", "warning", "notice", "info", "debug":
		default:
			return SourceSpec{}, invalidSource("journald priority %q must be emerg, alert, crit, err, warning, notice, info, or debug", spec.Priority)
		}
		out.FromStart = spec.FromStart
	case SourceKindSyslog:
		addr := strings.TrimSpace(spec.ListenAddress)
		if addr == "" || containsExpansion(addr) || strings.ContainsAny(addr, " \t\n\r") {
			return SourceSpec{}, invalidSource("syslog listenAddress must be host:port (e.g. 0.0.0.0:54526)")
		}
		_, portStr, err := net.SplitHostPort(addr)
		if err != nil || !isNumericPort(portStr) {
			return SourceSpec{}, invalidSource("syslog listenAddress %q must be host:port with port 1-65535", addr)
		}
		out.ListenAddress = addr
		out.Transport = strings.ToLower(strings.TrimSpace(spec.Transport))
		if out.Transport == "" {
			out.Transport = "udp"
		}
		if out.Transport != "udp" && out.Transport != "tcp" {
			return SourceSpec{}, invalidSource("syslog transport must be udp or tcp")
		}
		out.SyslogProtocol = strings.ToLower(strings.TrimSpace(spec.SyslogProtocol))
		if out.SyslogProtocol == "" {
			out.SyslogProtocol = "rfc5424"
		}
		if out.SyslogProtocol != "rfc5424" && out.SyslogProtocol != "rfc3164" {
			return SourceSpec{}, invalidSource("syslogProtocol must be rfc5424 or rfc3164")
		}
		if cert := strings.TrimSpace(spec.CertFile); cert != "" {
			if out.CertFile, err = ValidateSecretPath(cert); err != nil {
				return SourceSpec{}, err
			}
		}
		if key := strings.TrimSpace(spec.KeyFile); key != "" {
			if out.KeyFile, err = ValidateSecretPath(key); err != nil {
				return SourceSpec{}, err
			}
		}
		if ca := strings.TrimSpace(spec.CAFile); ca != "" {
			if out.CAFile, err = ValidateSecretPath(ca); err != nil {
				return SourceSpec{}, err
			}
		}
		if (out.CertFile != "") != (out.KeyFile != "") {
			return SourceSpec{}, invalidSource("syslog TLS requires both certFile and keyFile")
		}
		if out.CAFile != "" && out.CertFile == "" {
			return SourceSpec{}, invalidSource("syslog client CA requires certFile and keyFile")
		}
		if (out.CertFile != "" || out.CAFile != "") && out.Transport != "tcp" {
			return SourceSpec{}, invalidSource("syslog TLS is only supported with tcp transport")
		}
		if out.Labels, err = validateLabelsMap(spec.Labels); err != nil {
			return SourceSpec{}, err
		}
	case SourceKindSQLQuery:
		out.SQLDriver = strings.ToLower(strings.TrimSpace(spec.SQLDriver))
		switch out.SQLDriver {
		case "postgres", "mysql", "sqlserver":
		default:
			return SourceSpec{}, invalidSource("sqlDriver must be postgres, mysql, or sqlserver")
		}
		if out.SQLDriver == "mysql" && strings.ContainsAny(out.Username, ":@/") {
			return SourceSpec{}, invalidSource("mysql sql_query username cannot contain :, @, or /")
		}
		if out.SQLDriver == "sqlserver" && strings.ContainsAny(out.Username, ";\n\r") {
			return SourceSpec{}, invalidSource("sqlserver sql_query username cannot contain semicolons or newlines")
		}
		if out.SQLDriver != "postgres" && out.CAFile != "" {
			return SourceSpec{}, invalidSource("caFile is only supported for postgres sql_query sources")
		}
		out.SQLDatabase = strings.TrimSpace(spec.SQLDatabase)
		if out.SQLDriver == "postgres" && out.SQLDatabase == "" {
			return SourceSpec{}, invalidSource("sqlDatabase is required for postgres sql_query sources")
		}
		if out.SQLDatabase != "" && (!databasePattern.MatchString(out.SQLDatabase) || strings.Contains(out.SQLDatabase, "*") || containsExpansion(out.SQLDatabase)) {
			return SourceSpec{}, invalidSource("sqlDatabase %q is not valid", spec.SQLDatabase)
		}
		if len(spec.SQLQueries) == 0 || len(spec.SQLQueries) > MaxSQLQueriesPerSource {
			return SourceSpec{}, invalidSource("sql_query requires between 1 and %d queries", MaxSQLQueriesPerSource)
		}
		queries := make([]SQLMetricQuery, 0, len(spec.SQLQueries))
		for idx, q := range spec.SQLQueries {
			sqlText := strings.TrimSpace(q.SQL)
			if sqlText == "" || len(sqlText) > MaxSQLQueryLength || containsExpansion(sqlText) {
				return SourceSpec{}, invalidSource("sqlQueries[%d].sql must be a non-empty SQL query without ${...}", idx)
			}
			mName := strings.TrimSpace(q.MetricName)
			if !sqlMetricNamePattern.MatchString(mName) || containsExpansion(mName) {
				return SourceSpec{}, invalidSource("sqlQueries[%d].metricName %q is not valid", idx, q.MetricName)
			}
			valCol := strings.TrimSpace(q.ValueColumn)
			if !sqlColumnPattern.MatchString(valCol) || containsExpansion(valCol) {
				return SourceSpec{}, invalidSource("sqlQueries[%d].valueColumn %q is not valid", idx, q.ValueColumn)
			}
			valType := strings.ToLower(strings.TrimSpace(q.ValueType))
			if valType == "" {
				valType = "double"
			}
			if valType != "int" && valType != "double" {
				return SourceSpec{}, invalidSource("sqlQueries[%d].valueType must be int or double", idx)
			}
			attrs, err := cleanNames(q.AttributeColumns, sqlColumnPattern, "attributeColumn")
			if err != nil {
				return SourceSpec{}, err
			}
			queries = append(queries, SQLMetricQuery{
				SQL:              sqlText,
				MetricName:       mName,
				ValueColumn:      valCol,
				ValueType:        valType,
				AttributeColumns: attrs,
			})
		}
		out.SQLQueries = queries
	case SourceKindKafkaMetrics:
		allowedScrapers := []string{"brokers", "topics", "consumers"}
		var scrapers []string
		for _, s := range spec.Scrapers {
			trimmed := strings.ToLower(strings.TrimSpace(s))
			if trimmed == "" || slices.Contains(scrapers, trimmed) {
				continue
			}
			if !slices.Contains(allowedScrapers, trimmed) {
				return SourceSpec{}, invalidSource("kafka_metrics scraper %q must be brokers, topics, or consumers", s)
			}
			scrapers = append(scrapers, trimmed)
		}
		if len(scrapers) == 0 {
			scrapers = allowedScrapers
		}
		out.Scrapers = scrapers
		if pv := strings.TrimSpace(spec.ProtocolVersion); pv != "" {
			if !semverPattern.MatchString(pv) || containsExpansion(pv) {
				return SourceSpec{}, invalidSource("protocolVersion %q must look like 2.0.0", pv)
			}
			out.ProtocolVersion = pv
		}
	case SourceKindDockerStats:
		ep := strings.TrimSpace(spec.DockerEndpoint)
		if ep == "" {
			ep = "unix:///var/run/docker.sock"
		}
		if containsExpansion(ep) || strings.Contains(ep, "..") || strings.ContainsAny(ep, " \t\n\r") {
			return SourceSpec{}, invalidSource("dockerEndpoint %q is not valid", ep)
		}
		validScheme := strings.HasPrefix(ep, "unix:///") ||
			strings.HasPrefix(ep, "tcp://") ||
			strings.HasPrefix(ep, "http://") ||
			strings.HasPrefix(ep, "https://") ||
			strings.HasPrefix(ep, "npipe://")
		if !validScheme {
			return SourceSpec{}, invalidSource("dockerEndpoint must start with unix:///, tcp://, http://, https://, or npipe://")
		}
		out.DockerEndpoint = ep
		if len(spec.ExcludedImages) > 64 {
			return SourceSpec{}, invalidSource("at most 64 excludedImages are allowed")
		}
		for _, img := range spec.ExcludedImages {
			trimmed := strings.TrimSpace(img)
			if trimmed == "" || slices.Contains(out.ExcludedImages, trimmed) {
				continue
			}
			if containsExpansion(trimmed) || strings.ContainsAny(trimmed, "\n\r") {
				return SourceSpec{}, invalidSource("excludedImages entry %q is not valid", img)
			}
			out.ExcludedImages = append(out.ExcludedImages, trimmed)
		}
	}
	return out, nil
}

func cleanTargets(form string, raw []string) ([]string, error) {
	var out []string
	for _, target := range raw {
		if target = strings.TrimSpace(target); target == "" || slices.Contains(out, target) {
			continue
		}
		// Not with the target in the message, which would show the password.
		if strings.Contains(target, "@") {
			return nil, invalidSource("a target cannot have a username or password, so use the fields for them")
		}
		if containsExpansion(target) || strings.ContainsAny(target, " \t\n\r") {
			return nil, invalidSource("target %q is not valid", target)
		}
		if form == addressURL {
			parsed, err := url.Parse(target)
			if err != nil || parsed.Host == "" || parsed.Scheme != "http" && parsed.Scheme != "https" {
				return nil, invalidSource("target %q must be an http:// or https:// URL", target)
			}
		} else if strings.Contains(target, "/") || !strings.Contains(target, ":") {
			return nil, invalidSource("target %q must be host:port without scheme or path", target)
		}
		out = append(out, target)
	}
	if len(out) == 0 {
		return nil, invalidSource("at least one target is required")
	}
	return out, nil
}

func cleanPaths(raw []string) ([]string, error) {
	var out []string
	for _, path := range raw {
		if path = strings.TrimSpace(path); path == "" || slices.Contains(out, path) {
			continue
		}
		isWindows := len(path) > 2 && path[1] == ':'
		if path == "/" || containsExpansion(path) || strings.ContainsAny(path, "\n\r\x00") || strings.Contains(path, "..") || !strings.HasPrefix(path, "/") && !isWindows {
			return nil, invalidSource("path %q must be a full path, such as /var/log/app/*.log", path)
		}
		out = append(out, path)
	}
	return out, nil
}

func cleanNames(raw []string, pattern *regexp.Regexp, what string) ([]string, error) {
	var out []string
	for _, name := range raw {
		if name = strings.TrimSpace(name); name == "" || slices.Contains(out, name) {
			continue
		}
		if !pattern.MatchString(name) {
			return nil, invalidSource("%s %q is not valid", what, name)
		}
		out = append(out, name)
	}
	return out, nil
}

// receivers returns the receivers of a source. Most kinds need one for each target.
func (s ClusterConfigSource) receivers(secretFilePath, platform string) ([]NamedProcessor, error) {
	kind := SourceKindOf(s.Kind)
	definition, ok := receiverKinds[kind]
	if !ok {
		return nil, invalidSource("unsupported source kind %q", kind)
	}
	name := definition.receiver + "/" + s.Name
	interval := func(config map[string]any) map[string]any {
		config["collection_interval"] = s.Spec.ScrapeInterval
		return config
	}
	one := func(config map[string]any) ([]NamedProcessor, error) {
		return []NamedProcessor{{Name: name, Config: config}}, nil
	}
	switch kind {
	case SourceKindPrometheus:
		job, err := buildScrapeJobMap(s.Name, s.Spec, secretFilePath)
		if err != nil {
			return nil, err
		}
		return []NamedProcessor{{Name: "prometheus", Config: map[string]any{"config": map[string]any{"scrape_configs": []any{job}}}}}, nil
	case SourceKindHTTPCheck:
		if len(s.Spec.TargetLabels) > 0 {
			out := make([]NamedProcessor, len(s.Spec.Targets))
			for i, target := range s.Spec.Targets {
				recvName := name
				if i > 0 {
					recvName += "/" + strconv.Itoa(i+1)
				}
				out[i] = NamedProcessor{
					Name:   recvName,
					Config: interval(map[string]any{"targets": []any{map[string]any{"endpoint": EscapeCollectorDollar(target), "method": "GET"}}}),
					Labels: mergedTargetLabels(s.Spec, target),
				}
			}
			return out, nil
		}
		var targets []any
		for _, target := range s.Spec.Targets {
			targets = append(targets, map[string]any{"endpoint": EscapeCollectorDollar(target), "method": "GET"})
		}
		return []NamedProcessor{{Name: name, Config: interval(map[string]any{"targets": targets}), Labels: maps.Clone(s.Spec.Labels)}}, nil
	case SourceKindHostMetrics:
		return one(interval(hostMetrics(platform)))
	case SourceKindLogFiles:
		config := s.logFiles(platform)
		if config == nil {
			return nil, nil
		}
		return one(config)
	case SourceKindWindowsEvents:
		var out []NamedProcessor
		for _, channel := range s.Spec.Channels {
			out = append(out, NamedProcessor{
				Name:   name + "/" + strings.ReplaceAll(channel, " ", "%20"),
				Config: map[string]any{"channel": channel, "start_at": "end", "storage": storageExtension},
			})
		}
		return out, nil
	case SourceKindKubernetesLogs:
		return one(s.podLogs())
	case SourceKindKubernetesMetrics:
		return one(interval(map[string]any{
			"auth_type": "serviceAccount", "endpoint": "https://${env:K8S_NODE_NAME}:10250", "insecure_skip_verify": true,
			"metric_groups": []string{"node", "pod", "container", "volume"},
		}))
	case SourceKindKubernetesEvents:
		return one(map[string]any{"auth_type": "serviceAccount"})
	case SourceKindKubernetesObjects:
		return one(interval(map[string]any{
			"auth_type": "serviceAccount", "node_conditions_to_report": []string{"Ready", "MemoryPressure", "DiskPressure"},
			"allocatable_types_to_report": []string{"cpu", "memory", "ephemeral-storage"},
		}))
	case SourceKindJournald:
		// journald invokes the host's journalctl binary; skip Windows, Kubernetes, and Docker/Alpine container roles.
		if platform == platformWindows || platform == platformKubernetes || platform == platformContainer {
			return nil, nil
		}
		cfg := map[string]any{
			"priority": s.Spec.Priority,
			"start_at": "end",
			"storage":  storageExtension,
		}
		if s.Spec.FromStart {
			cfg["start_at"] = "beginning"
		}
		if len(s.Spec.Units) > 0 {
			cfg["units"] = escapeSlice(s.Spec.Units)
		}
		return one(cfg)
	case SourceKindSyslog:
		transportCfg := map[string]any{
			"listen_address": EscapeCollectorDollar(s.Spec.ListenAddress),
		}
		if s.Spec.Transport == "tcp" && s.Spec.CertFile != "" && s.Spec.KeyFile != "" {
			tlsCfg := map[string]any{
				"cert_file": s.Spec.CertFile,
				"key_file":  s.Spec.KeyFile,
			}
			if s.Spec.CAFile != "" {
				tlsCfg["client_ca_file"] = s.Spec.CAFile
			}
			transportCfg["tls"] = tlsCfg
		}
		cfg := map[string]any{
			s.Spec.Transport: transportCfg,
			"protocol":       s.Spec.SyslogProtocol,
		}
		return []NamedProcessor{{Name: name, Config: cfg, Labels: maps.Clone(s.Spec.Labels)}}, nil
	case SourceKindKafkaMetrics:
		cfg := interval(map[string]any{
			"brokers":  escapeSlice(s.Spec.Targets),
			"scrapers": s.Spec.Scrapers,
		})
		if s.Spec.ProtocolVersion != "" {
			cfg["protocol_version"] = s.Spec.ProtocolVersion
		}
		if s.Spec.TLS || s.Spec.CAFile != "" || s.Spec.InsecureSkipVerify {
			cfg["tls"] = tlsOf(s.Spec)
		}
		return []NamedProcessor{{Name: name, Config: cfg, Labels: maps.Clone(s.Spec.Labels)}}, nil
	case SourceKindDockerStats:
		endpoint := EscapeCollectorDollar(s.Spec.DockerEndpoint)
		if s.Spec.DockerEndpoint == "" || s.Spec.DockerEndpoint == "unix:///var/run/docker.sock" {
			// Resolve against SIGNOZ_HOST_ROOT (/hostfs in container installs, empty on native hosts).
			endpoint = "unix://" + hostRoot + "/var/run/docker.sock"
		}
		cfg := interval(map[string]any{
			"endpoint": endpoint,
		})
		if len(s.Spec.ExcludedImages) > 0 {
			cfg["excluded_images"] = escapeSlice(s.Spec.ExcludedImages)
		}
		return one(cfg)
	case SourceKindSQLQuery:
		path, err := ValidateSecretPath(secretFilePath)
		if secretFilePath == "" || err != nil {
			return nil, invalidSource("secret %q could not be resolved to a file path", s.Spec.SecretName)
		}
		password := "${file:" + path + "}"
		queries := make([]any, 0, len(s.Spec.SQLQueries))
		for _, q := range s.Spec.SQLQueries {
			metricDef := map[string]any{
				"metric_name":  EscapeCollectorDollar(q.MetricName),
				"value_column": EscapeCollectorDollar(q.ValueColumn),
				"value_type":   q.ValueType,
			}
			if len(q.AttributeColumns) > 0 {
				metricDef["attribute_columns"] = escapeSlice(q.AttributeColumns)
			}
			queries = append(queries, map[string]any{
				"sql":     EscapeCollectorDollar(q.SQL),
				"metrics": []any{metricDef},
			})
		}
		out := make([]NamedProcessor, len(s.Spec.Targets))
		for i, target := range s.Spec.Targets {
			recvName := name
			if i > 0 {
				recvName += "/" + strconv.Itoa(i+1)
			}
			out[i] = NamedProcessor{
				Name: recvName,
				Config: interval(map[string]any{
					"driver":     s.Spec.SQLDriver,
					"datasource": buildSQLDatasource(s.Spec, target, password),
					"queries":    queries,
				}),
				Labels: mergedTargetLabels(s.Spec, target),
			}
		}
		return out, nil
	}
	password := ""
	if s.Spec.SecretName != "" {
		path, err := ValidateSecretPath(secretFilePath)
		if secretFilePath == "" || err != nil {
			return nil, invalidSource("secret %q could not be resolved to a file path", s.Spec.SecretName)
		}
		password = "${file:" + path + "}"
	}
	out := make([]NamedProcessor, len(s.Spec.Targets))
	for i, target := range s.Spec.Targets {
		out[i] = NamedProcessor{
			Name:   name,
			Config: interval(definition.config(s.Spec, target, password)),
			Labels: mergedTargetLabels(s.Spec, target),
		}
		if i > 0 {
			// The name of a source cannot have a slash, so this is never the one of another source.
			out[i].Name += "/" + strconv.Itoa(i+1)
		}
	}
	return out, nil
}

// hostRoot is where the files of the machine are, when the collector runs in a container.
const hostRoot = "${env:SIGNOZ_HOST_ROOT:-}"

func hostMetrics(platform string) map[string]any {
	scrapers := map[string]any{
		"cpu": map[string]any{"metrics": map[string]any{"system.cpu.utilization": map[string]any{"enabled": true}}}, "memory": map[string]any{"metrics": map[string]any{"system.memory.utilization": map[string]any{"enabled": true}}},
		"disk": map[string]any{}, "network": map[string]any{}, "paging": map[string]any{},
		"filesystem": map[string]any{
			"metrics":          map[string]any{"system.filesystem.utilization": map[string]any{"enabled": true}},
			"exclude_fs_types": map[string]any{"match_type": "strict", "fs_types": []string{"autofs", "binfmt_misc", "bpf", "cgroup2", "configfs", "debugfs", "devpts", "devtmpfs", "fusectl", "hugetlbfs", "iso9660", "mqueue", "nsfs", "overlay", "proc", "procfs", "pstore", "rpc_pipefs", "securityfs", "selinuxfs", "squashfs", "sysfs", "tmpfs", "tracefs"}},
		},
	}
	if platform == platformWindows {
		scrapers["filesystem"] = map[string]any{}
		return map[string]any{"scrapers": scrapers}
	}
	scrapers["load"] = map[string]any{}
	return map[string]any{"scrapers": scrapers, "root_path": hostRoot}
}

func (s ClusterConfigSource) logFiles(platform string) map[string]any {
	// A path of another system has no files here. Without paths, the collector does not start.
	paths := func(all []string) []string {
		out := []string{}
		for _, path := range all {
			if isWindows := !strings.HasPrefix(path, "/"); isWindows != (platform == platformWindows) {
				continue
			} else if !isWindows {
				path = hostRoot + EscapeCollectorDollar(path)
			} else {
				path = EscapeCollectorDollar(path)
			}
			out = append(out, path)
		}
		return out
	}
	include := paths(s.Spec.Paths)
	if len(include) == 0 {
		return nil
	}
	config := map[string]any{
		"include": include, "start_at": "end", "storage": storageExtension, "include_file_path": true,
		"retry_on_failure": map[string]any{"enabled": true},
	}
	if s.Spec.FromStart {
		config["start_at"] = "beginning"
	}
	if exclude := paths(s.Spec.ExcludePaths); len(exclude) > 0 {
		config["exclude"] = exclude
	}
	if s.Spec.LineStart != "" {
		config["multiline"] = map[string]any{"line_start_pattern": EscapeCollectorDollar(s.Spec.LineStart)}
	}
	return config
}

func (s ClusterConfigSource) podLogs() map[string]any {
	include := []string{"/var/log/pods/*/*/*.log"}
	if len(s.Spec.Namespaces) > 0 {
		include = nil
		for _, namespace := range s.Spec.Namespaces {
			include = append(include, "/var/log/pods/"+namespace+"_*/*/*.log")
		}
	}
	// Its own logs would make new ones without end.
	exclude := []string{"/var/log/pods/*_signoz-collector-*/*/*.log"}
	for _, namespace := range s.Spec.ExcludeNamespaces {
		exclude = append(exclude, "/var/log/pods/"+namespace+"_*/*/*.log")
	}
	return map[string]any{
		"include": include, "exclude": exclude, "start_at": "end", "storage": storageExtension,
		"include_file_path": true, "include_file_name": false,
		"retry_on_failure": map[string]any{"enabled": true},
		"operators":        []any{map[string]any{"type": "container", "id": "container-parser"}},
	}
}

func quotePGValue(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `'`, `\'`)
	return "'" + EscapeCollectorDollar(s) + "'"
}

func buildSQLDatasource(spec SourceSpec, target, password string) string {
	host, port, err := net.SplitHostPort(target)
	if err != nil {
		host = target
		port = ""
	}
	switch spec.SQLDriver {
	case "mysql":
		dsn := EscapeCollectorDollar(spec.Username) + ":" + password + "@tcp(" + EscapeCollectorDollar(target) + ")/" + EscapeCollectorDollar(spec.SQLDatabase)
		if spec.TLS {
			if spec.InsecureSkipVerify {
				dsn += "?tls=skip-verify"
			} else {
				dsn += "?tls=true"
			}
		}
		return dsn
	case "sqlserver":
		// ADO.NET key=value format preserves special URL characters (#, ?, @, /, :) in passwords safely.
		parts := []string{
			"server=" + EscapeCollectorDollar(host),
		}
		if port != "" {
			parts = append(parts, "port="+EscapeCollectorDollar(port))
		}
		parts = append(parts,
			"user id="+EscapeCollectorDollar(spec.Username),
			"password="+password,
		)
		if spec.SQLDatabase != "" {
			parts = append(parts, "database="+EscapeCollectorDollar(spec.SQLDatabase))
		}
		if spec.TLS {
			parts = append(parts, "encrypt=true")
			if spec.InsecureSkipVerify {
				parts = append(parts, "TrustServerCertificate=true")
			}
		} else {
			parts = append(parts, "encrypt=disable")
		}
		return strings.Join(parts, ";")
	default: // postgres: libpq keyword=value format preserves #, ?, @, :, /, & in passwords safely.
		parts := []string{
			"host=" + quotePGValue(host),
		}
		if port != "" {
			parts = append(parts, "port="+EscapeCollectorDollar(port))
		}
		parts = append(parts,
			"user="+quotePGValue(spec.Username),
			"password='"+password+"'",
			"dbname="+quotePGValue(spec.SQLDatabase),
		)
		if !spec.TLS {
			parts = append(parts, "sslmode=disable")
		} else if spec.InsecureSkipVerify {
			parts = append(parts, "sslmode=require")
		} else {
			parts = append(parts, "sslmode=verify-full")
			if spec.CAFile != "" {
				parts = append(parts, "sslrootcert="+quotePGValue(spec.CAFile))
			}
		}
		return strings.Join(parts, " ")
	}
}
