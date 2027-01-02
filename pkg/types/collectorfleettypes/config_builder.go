package collectorfleettypes

import (
	"maps"
	"path"
	"regexp"
	"slices"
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
	// RoleYAML is what collectors with another role than YAML run.
	RoleYAML  map[string]string `json:"roleYaml,omitempty"`
	Hash      string            `json:"hash"`
	State     string            `json:"state"`
	CreatedBy string            `json:"createdBy"`
	CreatedAt time.Time         `json:"createdAt"`
	UpdatedAt time.Time         `json:"updatedAt"`
}

type RestoreVersionRequest struct {
	Version int `json:"version,omitempty"`
}

const clusterProcessorName = "resource/cluster"

type ClusterConfigSource struct {
	// Kind is Prometheus when it is empty.
	Kind string
	Name string
	Spec SourceSpec
}

// EscapeCollectorDollar prevents OTel Collector env-var expansion of literal "$" values.
func EscapeCollectorDollar(s string) string {
	return strings.ReplaceAll(s, "$", "$$")
}

// SourceSecretFiles returns the names of the files that a source reads from the secrets
// folder. secretFiles maps the names of secrets to their paths.
func SourceSecretFiles(spec SourceSpec, secretFiles map[string]string) []string {
	var paths []string
	switch spec.AuthKind {
	case AuthKindBearer, AuthKindBasic, AuthKindOAuth2:
		paths = append(paths, secretFiles[spec.SecretName])
	case AuthKindMTLS:
		paths = append(paths, spec.CertFile, spec.KeyFile)
	case "":
		paths = append(paths, secretFiles[spec.SecretName], spec.CertFile, spec.KeyFile)
	}
	if spec.CAFile != "" {
		paths = append(paths, spec.CAFile)
	}
	return secretFileNames(paths)
}

// The settings of a user cannot have "${", so this is always a password of a source.
var passwordFilePattern = regexp.MustCompile(`\$\{file:([^}]+)\}`)

// ConfigSecretFiles returns the names of the files that rendered configs read from the
// secrets folder. Credentials always belong to a secret, certificates may also be put
// there by hand.
func ConfigSecretFiles(configs ...string) (credentials, certificates []string, err error) {
	for _, config := range configs {
		var doc struct {
			Receivers map[string]any `yaml:"receivers"`
			Exporters map[string]any `yaml:"exporters"`
			Service   struct {
				Telemetry struct {
					Metrics struct {
						Readers []struct {
							Periodic struct {
								Exporter struct {
									OTLP map[string]any `yaml:"otlp"`
								} `yaml:"exporter"`
							} `yaml:"periodic"`
						} `yaml:"readers"`
					} `yaml:"metrics"`
				} `yaml:"telemetry"`
			} `yaml:"service"`
		}
		if err := yaml.Unmarshal([]byte(config), &doc); err != nil {
			return nil, nil, errors.WrapInternalf(err, errors.CodeInternal, "failed to read the collector config")
		}
		if promRaw, ok := doc.Receivers["prometheus"]; ok {
			for _, job := range scrapeJobs(promRaw) {
				if auth, ok := job["authorization"].(map[string]any); ok {
					if f, ok := auth["credentials_file"].(string); ok {
						credentials = append(credentials, f)
					}
				}
				if basic, ok := job["basic_auth"].(map[string]any); ok {
					if f, ok := basic["password_file"].(string); ok {
						credentials = append(credentials, f)
					}
				}
				if oauth, ok := job["oauth2"].(map[string]any); ok {
					if f, ok := oauth["client_secret_file"].(string); ok {
						credentials = append(credentials, f)
					}
				}
				if tlsCfg, ok := job["tls_config"].(map[string]any); ok {
					for _, key := range []string{"ca_file", "cert_file", "key_file"} {
						if f, ok := tlsCfg[key].(string); ok {
							certificates = append(certificates, f)
						}
					}
				}
			}
		}
		for name, raw := range doc.Receivers {
			if name == "prometheus" {
				continue
			}
			recv, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if tlsCfg, ok := recv["tls"].(map[string]any); ok {
				for _, key := range []string{"ca_file", "client_ca_file", "cert_file", "key_file"} {
					if f, ok := tlsCfg[key].(string); ok {
						certificates = append(certificates, f)
					}
				}
			}
			if tcpCfg, ok := recv["tcp"].(map[string]any); ok {
				if tlsCfg, ok := tcpCfg["tls"].(map[string]any); ok {
					for _, key := range []string{"ca_file", "client_ca_file", "cert_file", "key_file"} {
						if f, ok := tlsCfg[key].(string); ok {
							certificates = append(certificates, f)
						}
					}
				}
			}
			if dsn, ok := recv["datasource"].(string); ok {
				if _, after, found := strings.Cut(dsn, "sslrootcert="); found {
					certPath := after
					if idx := strings.IndexAny(certPath, "& \t;"); idx >= 0 {
						certPath = certPath[:idx]
					}
					certPath = strings.Trim(certPath, `'"`)
					if certPath != "" {
						certificates = append(certificates, certPath)
					}
				}
			}
		}
		for _, raw := range doc.Exporters {
			exp, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if tlsCfg, ok := exp["tls"].(map[string]any); ok {
				for _, key := range []string{"ca_file", "cert_file", "key_file"} {
					if f, ok := tlsCfg[key].(string); ok {
						certificates = append(certificates, f)
					}
				}
			}
		}
		for _, reader := range doc.Service.Telemetry.Metrics.Readers {
			for _, key := range []string{"certificate", "client_certificate", "client_key"} {
				if f, ok := reader.Periodic.Exporter.OTLP[key].(string); ok {
					certificates = append(certificates, f)
				}
			}
		}
		for _, match := range passwordFilePattern.FindAllStringSubmatch(config, -1) {
			credentials = append(credentials, match[1])
		}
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
		if name := path.Base(clean); !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

func buildScrapeJobMap(name string, spec SourceSpec, secretFilePath string) (map[string]any, error) {
	if secretFilePath != "" {
		var err error
		secretFilePath, err = ValidateSecretPath(secretFilePath)
		if err != nil {
			return nil, err
		}
	}

	job := map[string]any{
		"job_name":        EscapeCollectorDollar(name),
		"scrape_interval": spec.ScrapeInterval,
		"scheme":          spec.Scheme,
		"metrics_path":    EscapeCollectorDollar(spec.MetricsPath),
	}
	if spec.ScrapeTimeout != "" {
		job["scrape_timeout"] = spec.ScrapeTimeout
	}
	if spec.SampleLimit > 0 {
		job["sample_limit"] = spec.SampleLimit
	}

	if len(spec.Targets) > 0 {
		if len(spec.TargetLabels) == 0 {
			staticCfg := map[string]any{"targets": escapeSlice(spec.Targets)}
			if len(spec.Labels) > 0 {
				staticCfg["labels"] = escapedLabelsMap(spec.Labels)
			}
			job["static_configs"] = []any{staticCfg}
		} else {
			configs := make([]any, 0, len(spec.Targets))
			for _, target := range spec.Targets {
				entry := map[string]any{"targets": []string{EscapeCollectorDollar(target)}}
				if merged := mergedTargetLabels(spec, target); len(merged) > 0 {
					entry["labels"] = escapedLabelsMap(merged)
				}
				configs = append(configs, entry)
			}
			job["static_configs"] = configs
		}
	}

	if spec.KubernetesPods != nil {
		role := spec.KubernetesPods.Role
		if role == "" {
			role = K8sSDRolePod
		}
		sd := map[string]any{"role": role}
		if len(spec.KubernetesPods.Namespaces) > 0 {
			sd["namespaces"] = map[string]any{"names": spec.KubernetesPods.Namespaces}
		}
		if spec.KubernetesPods.LabelSelector != "" {
			sd["selectors"] = []any{
				map[string]any{
					"role":  role,
					"label": EscapeCollectorDollar(spec.KubernetesPods.LabelSelector),
				},
			}
		}
		job["kubernetes_sd_configs"] = []any{sd}

		var relabels []any
		if role == K8sSDRolePod || role == K8sSDRoleEndpoints {
			relabels = append(relabels, map[string]any{
				"source_labels": []string{"__meta_kubernetes_pod_phase"},
				"regex":         "Pending|Succeeded|Failed|Unknown",
				"action":        "drop",
			})
		}

		// Apply explicit source-wide port first so workload prometheus.io/port annotations can override it.
		port := spec.KubernetesPods.Port
		if port != "" {
			if isNumericPort(port) {
				if role == K8sSDRolePod {
					// Handle IPv6 pod IPs (bracketed) separately from IPv4 pod IPs.
					relabels = append(relabels,
						map[string]any{
							"source_labels": []string{"__meta_kubernetes_pod_ip"},
							"regex":         `^([^:]+)$`,
							"replacement":   "$$1:" + port,
							"target_label":  "__address__",
							"action":        "replace",
						},
						map[string]any{
							"source_labels": []string{"__meta_kubernetes_pod_ip"},
							"regex":         `^(.+:.+)$`,
							"replacement":   "[$$1]:" + port,
							"target_label":  "__address__",
							"action":        "replace",
						},
					)
				} else {
					relabels = append(relabels,
						map[string]any{
							"source_labels": []string{"__address__"},
							"regex":         `^\[([^\]]+)\](?::\d+)?$`,
							"replacement":   "[$$1]:" + port,
							"target_label":  "__address__",
							"action":        "replace",
						},
						map[string]any{
							"source_labels": []string{"__address__"},
							"regex":         `^([^:\[\]]+)(?::\d+)?$`,
							"replacement":   "$$1:" + port,
							"target_label":  "__address__",
							"action":        "replace",
						},
					)
				}
			} else {
				portLabel := "__meta_kubernetes_pod_container_port_name"
				if role == K8sSDRoleEndpoints {
					portLabel = "__meta_kubernetes_endpoint_port_name"
				}
				relabels = append(relabels, map[string]any{
					"source_labels": []string{portLabel},
					"regex":         "^" + regexp.QuoteMeta(EscapeCollectorDollar(port)) + "$",
					"action":        "keep",
				})
			}
		}

		if spec.KubernetesPods.AnnotationScrape {
			annPrefix := "__meta_kubernetes_pod_annotation_prometheus_io_"
			if role == K8sSDRoleService || role == K8sSDRoleEndpoints {
				annPrefix = "__meta_kubernetes_service_annotation_prometheus_io_"
			}
			relabels = append(relabels,
				map[string]any{
					"source_labels": []string{annPrefix + "scrape"},
					"action":        "keep",
					"regex":         "true",
				},
				map[string]any{
					"source_labels": []string{annPrefix + "scheme"},
					"action":        "replace",
					"target_label":  "__scheme__",
					"regex":         "(https?)",
				},
				map[string]any{
					"source_labels": []string{annPrefix + "path"},
					"action":        "replace",
					"target_label":  "__metrics_path__",
					"regex":         "(.+)",
				},
				map[string]any{
					"source_labels": []string{"__address__", annPrefix + "port"},
					"action":        "replace",
					"target_label":  "__address__",
					"regex":         `^\[([^\]]+)\](?::\d+)?;(\d+)$`,
					"replacement":   "[$$1]:$$2",
				},
				map[string]any{
					"source_labels": []string{"__address__", annPrefix + "port"},
					"action":        "replace",
					"target_label":  "__address__",
					"regex":         `^([^:\[\]]+)(?::\d+)?;(\d+)$`,
					"replacement":   "$$1:$$2",
				},
			)
		}

		if role == K8sSDRoleService || role == K8sSDRoleEndpoints {
			relabels = append(relabels, map[string]any{
				"source_labels": []string{"__meta_kubernetes_service_name"},
				"target_label":  "k8s.service.name",
				"action":        "replace",
			})
		}
		if role == K8sSDRolePod || role == K8sSDRoleEndpoints {
			relabels = append(relabels, map[string]any{
				"source_labels": []string{"__meta_kubernetes_pod_name"},
				"target_label":  "k8s.pod.name",
				"action":        "replace",
			})
		}
		relabels = append(relabels, map[string]any{
			"source_labels": []string{"__meta_kubernetes_namespace"},
			"target_label":  "k8s.namespace.name",
			"action":        "replace",
		})
		if role == K8sSDRolePod || role == K8sSDRoleEndpoints {
			relabels = append(relabels, map[string]any{
				"source_labels": []string{"__meta_kubernetes_pod_node_name"},
				"target_label":  "k8s.node.name",
				"action":        "replace",
			})
		}
		for _, key := range slices.Sorted(maps.Keys(spec.Labels)) {
			relabels = append(relabels, map[string]any{
				"target_label": EscapeCollectorDollar(key),
				"replacement":  EscapeCollectorDollar(spec.Labels[key]),
				"action":       "replace",
			})
		}
		job["relabel_configs"] = relabels
	}

	if len(spec.MetricRelabelConfigs) > 0 {
		mrelabels := make([]any, 0, len(spec.MetricRelabelConfigs))
		for _, rule := range spec.MetricRelabelConfigs {
			entry := map[string]any{"action": rule.Action}
			if len(rule.SourceLabels) > 0 && rule.Action != "labeldrop" && rule.Action != "labelkeep" {
				entry["source_labels"] = escapeSlice(rule.SourceLabels)
			}
			if rule.Regex != "" {
				entry["regex"] = EscapeCollectorDollar(rule.Regex)
			}
			if rule.TargetLabel != "" {
				entry["target_label"] = EscapeCollectorDollar(rule.TargetLabel)
			}
			if rule.Replacement != "" {
				entry["replacement"] = EscapeCollectorDollar(rule.Replacement)
			}
			mrelabels = append(mrelabels, entry)
		}
		job["metric_relabel_configs"] = mrelabels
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
	}

	tlsCfg := map[string]any{}
	if spec.CAFile != "" {
		tlsCfg["ca_file"] = spec.CAFile
	}
	if spec.InsecureSkipVerify {
		tlsCfg["insecure_skip_verify"] = true
	}
	if spec.AuthKind == AuthKindMTLS && spec.CertFile != "" {
		tlsCfg["cert_file"] = spec.CertFile
		tlsCfg["key_file"] = spec.KeyFile
	}
	if len(tlsCfg) > 0 {
		job["tls_config"] = tlsCfg
	}
	return job, nil
}

func escapedLabelsMap(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for key, value := range in {
		out[EscapeCollectorDollar(key)] = EscapeCollectorDollar(value)
	}
	return out
}

func sourceLabelProcessorName(receiverName string) string {
	return "resource/source_" + strings.ReplaceAll(receiverName, "/", "_")
}

func sortedUpsertAttributes(labels map[string]string) []any {
	attrs := make([]any, 0, len(labels))
	for _, key := range slices.Sorted(maps.Keys(labels)) {
		attrs = append(attrs, map[string]any{
			"key":    EscapeCollectorDollar(key),
			"value":  EscapeCollectorDollar(labels[key]),
			"action": "upsert",
		})
	}
	return attrs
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
