package collectorfleettypes

import (
	"bytes"
	"encoding/json"
	"io"
	"slices"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
	"gopkg.in/yaml.v3"
)

const (
	settingsFileVersion = 1

	// MaxSettingsFileSize is in bytes.
	MaxSettingsFileSize = 1 << 20

	SettingsKindCluster  = "cluster"
	SettingsKindSecret   = "secret"
	SettingsKindSource   = "source"
	SettingsKindPipeline = "pipeline"
	// SettingsKindOrder is the order of all pipelines of a signal.
	SettingsKindOrder = "order"

	SettingsActionAdd    = "add"
	SettingsActionChange = "change"
	SettingsActionSame   = "same"
)

// SettingsFile names everything instead of using IDs, so that another SigNoz can read it.
// It never holds the value of a secret.
type SettingsFile struct {
	Version   int                `json:"version"`
	Clusters  []SettingsCluster  `json:"clusters,omitempty"`
	Secrets   []SettingsSecret   `json:"secrets,omitempty"`
	Sources   []SettingsSource   `json:"sources,omitempty"`
	Pipelines []SettingsPipeline `json:"pipelines,omitempty"`
}

type SettingsCluster struct {
	Name         string            `json:"name"`
	DataEndpoint string            `json:"dataEndpoint"`
	Labels       map[string]string `json:"labels,omitempty"`
}

type SettingsSecret struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	FileName string `json:"fileName"`
}

type SettingsSource struct {
	Name     string               `json:"name"`
	Kind     string               `json:"kind"`
	Enabled  bool                 `json:"enabled"`
	Clusters []string             `json:"clusters,omitempty"`
	Spec     PrometheusSourceSpec `json:"spec"`
}

type SettingsPipeline struct {
	Signal      string                 `json:"signal"`
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Enabled     bool                   `json:"enabled"`
	AllClusters bool                   `json:"allClusters"`
	Clusters    []string               `json:"clusters,omitempty"`
	LogRules    []LogProcessingRule    `json:"logRules,omitempty"`
	MetricRules []MetricProcessingRule `json:"metricRules,omitempty"`
	TraceRules  []TraceProcessingRule  `json:"traceRules,omitempty"`
}

type SettingsExportParams struct {
	Signal string `query:"signal" required:"false" enum:"logs,metrics,traces" description:"Exports only the pipelines of this signal."`
}

type SettingsExport struct {
	YAML string `json:"yaml"`
}

type SettingsImportRequest struct {
	YAML string `json:"yaml"`
	// Clusters maps the name of a cluster that does not exist here to one that does.
	Clusters map[string]string `json:"clusters,omitempty"`
	// SecretValues holds a value for every secret in MissingSecrets, by name.
	SecretValues map[string]string `json:"secretValues,omitempty"`
	DryRun       bool              `json:"dryRun"`
}

type SettingsChange struct {
	Kind   string `json:"kind"`
	Signal string `json:"signal,omitempty"`
	Name   string `json:"name,omitempty"`
	Action string `json:"action"`
	// Fields tells what is different when Action is "change".
	Fields []string `json:"fields,omitempty"`
}

type MissingCluster struct {
	Name string `json:"name"`
	// CanCreate is true when the file has the settings of the cluster, and not only its name.
	CanCreate bool `json:"canCreate"`
}

type SettingsImportResult struct {
	Saved   bool             `json:"saved"`
	Changes []SettingsChange `json:"changes"`
	// MissingClusters are all those of the file that do not exist here.
	MissingClusters []MissingCluster `json:"missingClusters"`
	MissingSecrets  []string         `json:"missingSecrets"`
}

func ParseSettingsFile(raw string) (*SettingsFile, error) {
	if len(raw) > MaxSettingsFileSize {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "the file is larger than %d KB", MaxSettingsFileSize/1024)
	}
	file := new(SettingsFile)
	if err := decodeStrict(raw, file); err != nil {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "the file cannot be read: %s", err.Error())
	}
	if file.Version != settingsFileVersion {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "the file must have version: %d", settingsFileVersion)
	}
	if len(file.Clusters)+len(file.Secrets)+len(file.Sources)+len(file.Pipelines) == 0 {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "the file has no settings")
	}
	return file, nil
}

// decodeStrict goes through JSON, because the rules only have JSON names.
func decodeStrict(raw string, out any) error {
	documents := yaml.NewDecoder(strings.NewReader(raw))
	var content, extra any
	if err := documents.Decode(&content); err != nil {
		return err
	}
	if err := documents.Decode(&extra); err != io.EOF {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "it must be a single YAML document")
	}
	encoded, err := json.Marshal(content)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.DisallowUnknownFields()
	return decoder.Decode(out)
}

// ToYAML keeps the order of the fields in the structs.
func (f SettingsFile) ToYAML() (string, error) {
	f.Version = settingsFileVersion
	encoded, err := json.Marshal(f)
	if err != nil {
		return "", errors.WrapInternalf(err, errors.CodeInternal, "failed to encode the settings")
	}
	// JSON is YAML too. Without the styles of the nodes it is written like a file made by hand.
	var node yaml.Node
	if err := yaml.Unmarshal(encoded, &node); err != nil {
		return "", errors.WrapInternalf(err, errors.CodeInternal, "failed to encode the settings")
	}
	clearStyle(&node)
	var out bytes.Buffer
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	if err := encoder.Encode(&node); err != nil {
		return "", errors.WrapInternalf(err, errors.CodeInternal, "failed to encode the settings")
	}
	return out.String(), nil
}

func clearStyle(node *yaml.Node) {
	node.Style = 0
	for _, child := range node.Content {
		clearStyle(child)
	}
}

// ClusterNames returns every cluster of the file once.
func (f SettingsFile) ClusterNames() []string {
	var names []string
	add := func(name string) {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	for _, cluster := range f.Clusters {
		add(cluster.Name)
	}
	for _, source := range f.Sources {
		for _, name := range source.Clusters {
			add(name)
		}
	}
	for _, pipeline := range f.Pipelines {
		for _, name := range pipeline.Clusters {
			add(name)
		}
	}
	return names
}
