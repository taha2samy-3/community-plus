package collectorfleettypes

import (
	"maps"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// SupportBundle is a redacted diagnostic snapshot of one collector cluster.
// It never includes cluster OpAMP tokens, secret values, ciphertexts, or static HTTP headers.
type SupportBundle struct {
	SchemaVersion int                         `json:"schemaVersion"`
	GeneratedAt   time.Time                   `json:"generatedAt"`
	Cluster       GettableCluster             `json:"cluster"`
	Collectors    []GettableCollectorInstance `json:"collectors"`
	Sources       []GettableSource            `json:"sources"`
	Pipelines     []GettablePipeline          `json:"pipelines"`
	Versions      []SupportBundleVersion      `json:"versions"`
	Secrets       []SupportBundleSecret       `json:"secrets"`
}

type SupportBundleVersion struct {
	Version   int               `json:"version"`
	Hash      string            `json:"hash"`
	State     string            `json:"state"`
	CreatedBy string            `json:"createdBy"`
	CreatedAt time.Time         `json:"createdAt"`
	YAML      string            `json:"yaml,omitempty"`
	RoleYAML  map[string]string `json:"roleYaml,omitempty"`
}

type SupportBundleSecret struct {
	Name       string   `json:"name"`
	Kind       string   `json:"kind"`
	FileName   string   `json:"fileName"`
	FilePath   string   `json:"filePath"`
	HasValue   bool     `json:"hasValue"`
	UsedBy     []string `json:"usedBy,omitempty"`
	DeployedBy []string `json:"deployedBy,omitempty"`
}

const redactedYAMLParseError = "# [REDACTED: unable to parse collector config YAML]\n"

var secretFileRefPattern = regexp.MustCompile(`\$\{file:([^}]+)\}`)

// RedactSupportBundleCluster strips static delivery headers and secret header prefixes
// from a cluster view before including it in a diagnostic support bundle.
func RedactSupportBundleCluster(cluster *GettableCluster) {
	if cluster == nil {
		return
	}
	RedactDeliveryHeaders(cluster)
	cluster.DestinationConfig.SecretPrefix = ""
	if len(cluster.ExtraDestinations) > 0 {
		extras := make([]ExtraDestination, len(cluster.ExtraDestinations))
		copy(extras, cluster.ExtraDestinations)
		for i := range extras {
			extras[i].SecretPrefix = ""
		}
		cluster.ExtraDestinations = extras
	}
}

// RedactYAMLHeaders scrubs static header values and static prefixes around ${file:...}
// references from rendered collector YAML before exporting a diagnostic support bundle.
// It fails closed when non-empty YAML cannot be decoded or re-encoded safely.
func RedactYAMLHeaders(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil || len(doc) == 0 {
		return redactedYAMLParseError
	}
	if !scrubHeadersRecursive(doc) {
		return raw
	}
	out, err := yaml.Marshal(doc)
	if err != nil {
		return redactedYAMLParseError
	}
	return string(out)
}

func redactHeaderValue(val string) (string, bool) {
	matches := secretFileRefPattern.FindAllStringSubmatch(val, -1)
	if len(matches) == 0 {
		return "[REDACTED]", true
	}
	validRefs := make([]string, 0, len(matches))
	for _, m := range matches {
		if clean, err := ValidateSecretPath(m[1]); err == nil {
			validRefs = append(validRefs, "${file:"+clean+"}")
		}
	}
	if len(validRefs) == 0 {
		return "[REDACTED]", true
	}
	if len(validRefs) == 1 && strings.TrimSpace(val) == validRefs[0] {
		return val, false
	}
	return "[REDACTED] " + strings.Join(validRefs, " "), true
}

func scrubHeadersRecursive(node any) bool {
	changed := false
	switch typed := node.(type) {
	case map[string]any:
		for k, v := range typed {
			if k == "headers" {
				switch h := v.(type) {
				case map[string]any:
					clean := maps.Clone(h)
					for hk, hv := range clean {
						if s, ok := hv.(string); ok {
							if redacted, didChange := redactHeaderValue(s); didChange {
								clean[hk] = redacted
								changed = true
							}
						} else {
							clean[hk] = "[REDACTED]"
							changed = true
						}
					}
					typed[k] = clean
				case []any:
					for i, item := range h {
						if entry, ok := item.(map[string]any); ok {
							if s, ok := entry["value"].(string); ok {
								if redacted, didChange := redactHeaderValue(s); didChange {
									entry["value"] = redacted
									changed = true
								}
							} else if _, hasVal := entry["value"]; hasVal {
								entry["value"] = "[REDACTED]"
								changed = true
							}
							h[i] = entry
						}
					}
				}
				continue
			}
			if scrubHeadersRecursive(v) {
				changed = true
			}
		}
	case []any:
		for _, item := range typed {
			if scrubHeadersRecursive(item) {
				changed = true
			}
		}
	}
	return changed
}
