package collectorfleettypes

import (
	"cmp"
	"maps"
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

	platformKubernetes = "kubernetes"
	platformWindows    = "windows"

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
		supportsTLS := definition.address == addressHost && kind != "memcached"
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
		if out.TargetLabels, err = validateTargetLabels(spec.TargetLabels, out.Targets); err != nil {
			return SourceSpec{}, err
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
