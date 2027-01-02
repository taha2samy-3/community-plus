package collectorfleettypes

import (
	"maps"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// SupportBundle is a redacted diagnostic snapshot of one collector cluster.
// It never includes cluster OpAMP tokens, secret values, ciphertexts, or static HTTP headers.
type SupportBundle struct {
	SchemaVersion int                    `json:"schemaVersion"`
	GeneratedAt   time.Time              `json:"generatedAt"`
	Cluster       GettableCluster             `json:"cluster"`
	Collectors    []GettableCollectorInstance `json:"collectors"`
	Sources       []GettableSource       `json:"sources"`
	Pipelines     []GettablePipeline     `json:"pipelines"`
	Versions      []SupportBundleVersion `json:"versions"`
	Secrets       []SupportBundleSecret  `json:"secrets"`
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

// RedactYAMLHeaders scrubs static header values (preserving ${file:...} references)
// from rendered collector YAML before exporting a diagnostic support bundle.
func RedactYAMLHeaders(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return raw
	}
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil || len(doc) == 0 {
		return raw
	}
	if !scrubHeadersRecursive(doc) {
		return raw
	}
	out, err := yaml.Marshal(doc)
	if err != nil {
		return raw
	}
	return string(out)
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
						if s, ok := hv.(string); ok && !strings.Contains(s, "${file:") {
							clean[hk] = "[REDACTED]"
							changed = true
						}
					}
					typed[k] = clean
				case []any:
					for i, item := range h {
						if entry, ok := item.(map[string]any); ok {
							if s, ok := entry["value"].(string); ok && !strings.Contains(s, "${file:") {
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
