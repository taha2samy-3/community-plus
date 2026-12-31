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

type ClusterConfigSource struct {
	Name string
	Spec PrometheusSourceSpec
}

// EscapeCollectorDollar prevents OTel Collector env-var expansion of literal "$" values.
func EscapeCollectorDollar(s string) string {
	return strings.ReplaceAll(s, "$", "$$")
}

// SourceSecretRefs returns every secret name or secret file basename referenced by a source,
// including mTLS certificate files under /etc/signoz-secrets/.
func SourceSecretRefs(spec PrometheusSourceSpec) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, 4)
	add := func(ref string) {
		trimmed := strings.TrimSpace(ref)
		if trimmed == "" {
			return
		}
		if _, dup := seen[trimmed]; dup {
			return
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	add(spec.SecretName)
	for _, p := range []string{spec.CAFile, spec.CertFile, spec.KeyFile} {
		if clean, err := ValidateSecretPath(p); err == nil {
			add(filepath.Base(clean))
		}
	}
	return out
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
func BuildClusterCollectorYAML(cluster CollectorCluster, sources []ClusterConfigSource, secretFiles map[string]string) (string, string, error) {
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
		"resource/cluster": map[string]any{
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

	pipeline := func(receivers []string) map[string]any {
		return map[string]any{
			"receivers":  receivers,
			"processors": []string{"memory_limiter", "resource/cluster", "batch"},
			"exporters":  []string{exporterName},
		}
	}
	pipelines := map[string]any{
		"metrics": pipeline(metricReceivers),
		"logs":    pipeline([]string{"otlp"}),
		"traces":  pipeline([]string{"otlp"}),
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
