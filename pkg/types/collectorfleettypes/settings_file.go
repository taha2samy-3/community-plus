package collectorfleettypes

import (
	"bytes"
	"encoding/json"
	"io"
	"net/url"
	"slices"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
	"gopkg.in/yaml.v3"
)

const (
	settingsFileVersion = 1

	// MaxSettingsFileSize is in bytes.
	MaxSettingsFileSize = 4 << 20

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
	Name              string              `json:"name"`
	DataEndpoint      string              `json:"dataEndpoint"`
	Labels            map[string]string   `json:"labels,omitempty"`
	DestinationConfig *DestinationConfig  `json:"destinationConfig,omitempty"`
	ExtraDestinations *[]ExtraDestination `json:"extraDestinations,omitempty"`
	RoutingRules      *[]RoutingRule      `json:"routingRules,omitempty"`
}

type SettingsSecret struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	FileName string `json:"fileName"`
}

type SettingsSource struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	// Enabled is true when it is left out, as for a source that is created.
	Enabled          *bool                            `json:"enabled,omitempty"`
	Clusters         []string                         `json:"clusters,omitempty"`
	ClusterOverrides map[string]SourceClusterOverride `json:"clusterOverrides,omitempty"`
	Spec             SourceSpec                       `json:"spec"`
}

type SettingsPipeline struct {
	Signal      string `json:"signal"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Enabled is true when it is left out.
	Enabled       *bool             `json:"enabled,omitempty"`
	AllClusters   bool              `json:"allClusters"`
	Clusters      []string          `json:"clusters,omitempty"`
	LabelSelector map[string]string `json:"labelSelector,omitempty"`
	PipelineSpec

	// The rules of files from before pipelines had steps.
	LogRules    json.RawMessage `json:"logRules,omitempty"`
	MetricRules json.RawMessage `json:"metricRules,omitempty"`
	TraceRules  json.RawMessage `json:"traceRules,omitempty"`
}

// upgrade turns rules into steps.
func (p *SettingsPipeline) upgrade() error {
	for signal, rules := range map[string]json.RawMessage{PipelineSignalLogs: p.LogRules, PipelineSignalMetrics: p.MetricRules, PipelineSignalTraces: p.TraceRules} {
		if len(rules) == 0 {
			continue
		}
		if signal != p.Signal || len(p.Steps) > 0 {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "pipeline %q can only have steps for %s", p.Name, p.Signal)
		}
		spec, err := upgradeRules(signal, rules)
		if err != nil {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "pipeline %q: %v", p.Name, err)
		}
		p.Steps = spec.Steps
	}
	p.LogRules, p.MetricRules, p.TraceRules = nil, nil, nil
	return nil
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
	// Revision of a dry run. The import is refused when the settings changed after it.
	Revision string `json:"revision,omitempty"`
	DryRun   bool   `json:"dryRun"`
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
	// Revision stands for the settings of the organization and for the request.
	Revision string `json:"revision"`
}

func ParseSettingsFile(raw string) (*SettingsFile, error) {
	if len(raw) > MaxSettingsFileSize {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "the file is larger than %d MB", MaxSettingsFileSize>>20)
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
	for i := range file.Pipelines {
		if err := file.Pipelines[i].upgrade(); err != nil {
			return nil, err
		}
	}
	return file, nil
}

// decodeStrict goes through JSON, because the steps only have JSON names.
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

// Validate refuses an export that could not be imported again, or that has a password.
func (f SettingsFile) Validate() error {
	if len(f.Clusters)+len(f.Secrets)+len(f.Sources)+len(f.Pipelines) == 0 {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "there are no settings to export")
	}
	for _, cluster := range f.Clusters {
		if hasCredentials(cluster.DataEndpoint) {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "the data endpoint of cluster %q has a username or password in its URL, so it cannot be exported", cluster.Name)
		}
		if cluster.ExtraDestinations != nil {
			for _, extra := range *cluster.ExtraDestinations {
				if hasCredentials(extra.Endpoint) {
					return errors.NewInvalidInputf(errors.CodeInvalidInput, "extra destination %q of cluster %q has credentials in its URL, so it cannot be exported", extra.Name, cluster.Name)
				}
			}
		}
	}
	for _, source := range f.Sources {
		if slices.ContainsFunc(source.Spec.Targets, func(target string) bool { return strings.Contains(target, "@") }) {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "a target of source %q has a username or password in it, so it cannot be exported", source.Name)
		}
		if hasCredentials(source.Spec.TokenURL) {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "the token URL of source %q has a username or password in it, so it cannot be exported", source.Name)
		}
	}
	return nil
}

func hasCredentials(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && parsed.User != nil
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
