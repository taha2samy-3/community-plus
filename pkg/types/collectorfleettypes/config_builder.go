package collectorfleettypes

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/valuer"
	"gopkg.in/yaml.v3"
)

type GettableConfigVersion struct {
	ID        valuer.UUID `json:"id"`
	ClusterID valuer.UUID `json:"clusterId"`
	Version   int         `json:"version"`
	YAML      string      `json:"yaml,omitempty"`
	Hash      string      `json:"hash"`
	State     string      `json:"state"`
	CreatedBy string      `json:"createdBy"`
	CreatedAt time.Time   `json:"createdAt"`
	UpdatedAt time.Time   `json:"updatedAt"`
}

type RestoreVersionRequest struct {
	Version int `json:"version,omitempty"`
}

const clusterProcessorName = "resource/cluster"

// clusterNameProcessorName sets the name again after rules that can hide it.
const clusterNameProcessorName = "resource/cluster_name"

type ClusterConfigSource struct {
	Name string
	Spec PrometheusSourceSpec
}

// ClusterRules are the rules of all enabled pipelines of a cluster, in order.
type ClusterRules struct {
	Logs    []LogProcessingRule
	Metrics []MetricProcessingRule
	Traces  []TraceProcessingRule
}

// EscapeCollectorDollar prevents OTel Collector env-var expansion of literal "$" values.
func EscapeCollectorDollar(s string) string {
	return strings.ReplaceAll(s, "$", "$$")
}

// SourceSecretFiles returns the names of the files that a source reads from the secrets
// folder. secretFiles maps the names of secrets to their paths.
func SourceSecretFiles(spec PrometheusSourceSpec, secretFiles map[string]string) []string {
	var paths []string
	switch spec.AuthKind {
	case AuthKindBearer, AuthKindBasic, AuthKindOAuth2:
		paths = []string{secretFiles[spec.SecretName]}
	case AuthKindMTLS:
		paths = []string{spec.CAFile, spec.CertFile, spec.KeyFile}
	}
	return secretFileNames(paths)
}

// ConfigSecretFiles returns the names of the files that a rendered config reads from the
// secrets folder. Credentials always belong to a secret, certificates may also be put
// there by hand.
func ConfigSecretFiles(yamlText string) (credentials, certificates []string, err error) {
	var doc struct {
		Receivers struct {
			Prometheus struct {
				Config struct {
					ScrapeConfigs []struct {
						Authorization struct {
							File string `yaml:"credentials_file"`
						} `yaml:"authorization"`
						BasicAuth struct {
							File string `yaml:"password_file"`
						} `yaml:"basic_auth"`
						OAuth2 struct {
							File string `yaml:"client_secret_file"`
						} `yaml:"oauth2"`
						TLS struct {
							CA   string `yaml:"ca_file"`
							Cert string `yaml:"cert_file"`
							Key  string `yaml:"key_file"`
						} `yaml:"tls_config"`
					} `yaml:"scrape_configs"`
				} `yaml:"config"`
			} `yaml:"prometheus"`
		} `yaml:"receivers"`
	}
	if err := yaml.Unmarshal([]byte(yamlText), &doc); err != nil {
		return nil, nil, errors.WrapInternalf(err, errors.CodeInternal, "failed to read the collector config")
	}
	for _, job := range doc.Receivers.Prometheus.Config.ScrapeConfigs {
		credentials = append(credentials, job.Authorization.File, job.BasicAuth.File, job.OAuth2.File)
		certificates = append(certificates, job.TLS.CA, job.TLS.Cert, job.TLS.Key)
	}
	return secretFileNames(credentials), secretFileNames(certificates), nil
}

func secretFileNames(paths []string) []string {
	var names []string
	for _, p := range paths {
		clean, err := ValidateSecretPath(p)
		if p == "" || err != nil {
			continue
		}
		if name := filepath.Base(clean); !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

func buildScrapeJobMap(name string, spec PrometheusSourceSpec, secretFilePath string) (map[string]any, error) {
	if secretFilePath != "" {
		var err error
		secretFilePath, err = ValidateSecretPath(secretFilePath)
		if err != nil {
			return nil, err
		}
	}

	staticCfg := map[string]any{
		"targets": escapeSlice(spec.Targets),
	}
	if len(spec.Labels) > 0 {
		keys := make([]string, 0, len(spec.Labels))
		for k := range spec.Labels {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		labels := make(map[string]string, len(keys))
		for _, k := range keys {
			labels[EscapeCollectorDollar(k)] = EscapeCollectorDollar(spec.Labels[k])
		}
		staticCfg["labels"] = labels
	}

	job := map[string]any{
		"job_name":        EscapeCollectorDollar(name),
		"scrape_interval": spec.ScrapeInterval,
		"scheme":          spec.Scheme,
		"metrics_path":    EscapeCollectorDollar(spec.MetricsPath),
		"static_configs":  []any{staticCfg},
	}
	if spec.ScrapeTimeout != "" {
		job["scrape_timeout"] = spec.ScrapeTimeout
	}

	switch spec.AuthKind {
	case AuthKindBearer:
		if secretFilePath == "" {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "secret %q could not be resolved to a file path", spec.SecretName)
		}
		job["authorization"] = map[string]any{
			"type":             "Bearer",
			"credentials_file": secretFilePath,
		}
	case AuthKindBasic:
		if secretFilePath == "" {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "secret %q could not be resolved to a file path", spec.SecretName)
		}
		job["basic_auth"] = map[string]any{
			"username":      EscapeCollectorDollar(spec.Username),
			"password_file": secretFilePath,
		}
	case AuthKindOAuth2:
		if secretFilePath == "" {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "secret %q could not be resolved to a file path", spec.SecretName)
		}
		job["oauth2"] = map[string]any{
			"client_id":          EscapeCollectorDollar(spec.ClientID),
			"client_secret_file": secretFilePath,
			"token_url":          EscapeCollectorDollar(spec.TokenURL),
		}
	case AuthKindMTLS:
		tlsCfg := map[string]any{}
		if spec.CAFile != "" {
			tlsCfg["ca_file"] = spec.CAFile
		}
		if spec.CertFile != "" {
			tlsCfg["cert_file"] = spec.CertFile
			tlsCfg["key_file"] = spec.KeyFile
		}
		job["tls_config"] = tlsCfg
	}
	return job, nil
}

// BuildClusterCollectorYAML merges all enabled sources for a cluster into one complete,
// valid OpenTelemetry Collector configuration. Applications in the cluster can also send
// metrics, logs and traces to it over OTLP. All data gets the name and labels of the cluster.
func BuildClusterCollectorYAML(cluster CollectorCluster, sources []ClusterConfigSource, rules ClusterRules, secretFiles map[string]string) (string, string, error) {
	sorted := make([]ClusterConfigSource, len(sources))
	copy(sorted, sources)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Name < sorted[j].Name
	})

	receivers := map[string]any{
		"otlp": map[string]any{
			"protocols": map[string]any{
				"grpc": map[string]any{"endpoint": "0.0.0.0:4317"},
				"http": map[string]any{"endpoint": "0.0.0.0:4318"},
			},
		},
	}
	metricReceivers := []string{"otlp"}
	if len(sorted) > 0 {
		jobs := make([]any, 0, len(sorted))
		for _, src := range sorted {
			secretPath := ""
			if src.Spec.SecretName != "" {
				secretPath = secretFiles[src.Spec.SecretName]
			}
			job, err := buildScrapeJobMap(src.Name, src.Spec, secretPath)
			if err != nil {
				return "", "", err
			}
			jobs = append(jobs, job)
		}
		receivers["prometheus"] = map[string]any{
			"config": map[string]any{
				"scrape_configs": jobs,
			},
		}
		metricReceivers = append(metricReceivers, "prometheus")
	}

	processors := map[string]any{
		"memory_limiter": map[string]any{
			"check_interval":         "1s",
			"limit_percentage":       80,
			"spike_limit_percentage": 20,
		},
		clusterProcessorName: map[string]any{
			"attributes": clusterAttributes(cluster),
		},
		"batch": map[string]any{},
	}

	exporters := map[string]any{}
	exporterName := "nop"
	if strings.TrimSpace(cluster.DataEndpoint) != "" {
		exporterName = "otlphttp"
		exporters["otlphttp"] = map[string]any{
			"endpoint": EscapeCollectorDollar(cluster.DataEndpoint),
		}
	} else {
		exporters["nop"] = map[string]any{}
	}

	pipeline := func(receivers []string, before []string, rules []NamedProcessor, after ...string) map[string]any {
		names := append([]string{"memory_limiter"}, before...)
		for _, processor := range rules {
			processors[processor.Name] = processor.Config
			names = append(names, processor.Name)
		}
		return map[string]any{
			"receivers":  receivers,
			"processors": append(append(names, after...), "batch"),
			"exporters":  []string{exporterName},
		}
	}
	// Rules for logs and traces can choose by the cluster and its labels. Rules for metrics can
	// remove labels, but never those of the cluster.
	otlp, label := []string{"otlp"}, []string{clusterProcessorName}
	var nameAgain []string
	if slices.ContainsFunc(rules.Logs, func(r LogProcessingRule) bool { return r.Type == LogRuleHideData }) {
		processors[clusterNameProcessorName] = map[string]any{"attributes": clusterAttributes(CollectorCluster{Name: cluster.Name})}
		nameAgain = []string{clusterNameProcessorName}
	}
	pipelines := map[string]any{
		"metrics": pipeline(metricReceivers, nil, MetricRuleProcessors(rules.Metrics), clusterProcessorName),
		"logs":    pipeline(otlp, label, LogRuleProcessors(rules.Logs), nameAgain...),
		"traces":  pipeline(otlp, label, TraceRuleProcessors(rules.Traces)),
	}

	doc := map[string]any{
		"receivers":  receivers,
		"processors": processors,
		"exporters":  exporters,
		"service": map[string]any{
			"pipelines": pipelines,
		},
	}

	encoded, err := yaml.Marshal(doc)
	if err != nil {
		return "", "", errors.WrapInternalf(err, errors.CodeInternal, "failed to marshal cluster collector yaml")
	}
	sum := sha256.Sum256(encoded)
	return string(encoded), hex.EncodeToString(sum[:]), nil
}

// ClusterName is the name that the collectors put on their data with this version. Empty when
// it cannot be read.
func (v CollectorConfigVersion) ClusterName() string {
	var config struct {
		Processors map[string]struct {
			Attributes []struct {
				Key   string `json:"key"`
				Value string `json:"value"`
			} `json:"attributes"`
		} `json:"processors"`
	}
	if err := yaml.Unmarshal([]byte(v.YAML), &config); err != nil {
		return ""
	}
	for _, attribute := range config.Processors[clusterProcessorName].Attributes {
		if attribute.Key == clusterNameAttribute {
			return strings.ReplaceAll(attribute.Value, "$$", "$")
		}
	}
	return ""
}

func clusterAttributes(cluster CollectorCluster) []any {
	attribute := func(key, value string) any {
		return map[string]any{"key": key, "value": EscapeCollectorDollar(value), "action": "upsert"}
	}
	attributes := []any{attribute(clusterNameAttribute, cluster.Name)}
	for _, key := range slices.Sorted(maps.Keys(cluster.Labels)) {
		attributes = append(attributes, attribute(key, cluster.Labels[key]))
	}
	return attributes
}

func escapeSlice(in []string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = EscapeCollectorDollar(s)
	}
	return out
}
