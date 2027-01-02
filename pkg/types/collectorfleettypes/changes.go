package collectorfleettypes

import (
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
	"gopkg.in/yaml.v3"
)

const (
	ChangeAdded   = "added"
	ChangeRemoved = "removed"
	ChangeEdited  = "changed"
	ChangeMoved   = "moved"

	ChangeKindPipeline    = "pipeline"
	ChangeKindSource      = "source"
	ChangeKindAddress     = "address"
	ChangeKindLabels      = "labels"
	ChangeKindDestination = "destination"
	ChangeKindRouting     = "routing"
	// ChangeKindOther is a difference that only the generated settings show.
	ChangeKindOther = "other"
)

// ErrCodeSettingsChanged tells that the reviewed changes are not the ones that would be applied.
var ErrCodeSettingsChanged = errors.MustNewCode("collector_settings_changed")

// VersionChange is one thing that is different between two versions.
type VersionChange struct {
	Kind   string `json:"kind"`
	Action string `json:"action"`
	Name   string `json:"name,omitempty"`
	Signal string `json:"signal,omitempty"`
	// Before and After are the pipeline, for changes of pipelines.
	Before *PipelineSpec `json:"before,omitempty"`
	After  *PipelineSpec `json:"after,omitempty"`
}

type ChangesParams struct {
	Version int `query:"version" description:"Version to compare the newest one with. The saved settings when empty."`
}

type ApplyParams struct {
	Revision string `query:"revision" description:"The revision of the changes that were reviewed. Nothing is applied when the saved settings differ from it."`
}

// ClusterChanges is what collectors get when they go from one version to another.
type ClusterChanges struct {
	// FromVersion is 0 when nothing was applied yet.
	FromVersion int `json:"fromVersion"`
	// ToVersion is 0 for the settings that are saved and not applied.
	ToVersion int             `json:"toVersion"`
	Changes   []VersionChange `json:"changes"`
	// Revision names the settings that were compared.
	Revision string `json:"revision"`
	// Rounds is how many collectors get the settings in each round.
	Rounds   []int  `json:"rounds"`
	FromYAML string `json:"fromYaml,omitempty"`
	ToYAML   string `json:"toYaml,omitempty"`
}

// Rounds splits collectors into the rounds of a version.
func Rounds(collectors int) []int {
	out := []int{}
	for done := 0; done < collectors; {
		size := min(RoundSize(done), collectors) - done
		out = append(out, size)
		done += size
	}
	return out
}

// CompareVersions lists what is different in `to`.
func CompareVersions(from, to CollectorConfigVersion) ([]VersionChange, error) {
	changes, err := comparePipelines(from.PipelineRules, to.PipelineRules)
	if err != nil {
		return nil, err
	}
	before, err := readVersion(from)
	if err != nil {
		return nil, err
	}
	after, err := readVersion(to)
	if err != nil {
		return nil, err
	}
	for _, name := range sortedKeys(before.sources, after.sources) {
		if action := compareOne(before.sources, after.sources, name); action != "" {
			changes = append(changes, VersionChange{Kind: ChangeKindSource, Action: action, Name: name})
		}
	}
	if from.YAML != "" {
		if before.endpoint != after.endpoint {
			changes = append(changes, VersionChange{Kind: ChangeKindAddress, Action: ChangeEdited, Name: after.endpoint})
		}
		if !reflect.DeepEqual(before.labels, after.labels) {
			changes = append(changes, VersionChange{Kind: ChangeKindLabels, Action: ChangeEdited})
		}
		if !reflect.DeepEqual(before.delivery, after.delivery) {
			changes = append(changes, VersionChange{Kind: ChangeKindDestination, Action: ChangeEdited})
		}
		if !reflect.DeepEqual(before.routing, after.routing) {
			changes = append(changes, VersionChange{Kind: ChangeKindRouting, Action: ChangeEdited})
		}
	}
	if len(changes) == 0 && from.Hash != to.Hash {
		changes = append(changes, VersionChange{Kind: ChangeKindOther, Action: ChangeEdited})
	}
	return changes, nil
}

func comparePipelines(from, to []VersionPipeline) ([]VersionChange, error) {
	changes := []VersionChange{}
	for _, pipeline := range to {
		after, err := pipeline.Spec()
		if err != nil {
			return nil, err
		}
		change := VersionChange{Kind: ChangeKindPipeline, Action: ChangeAdded, Name: pipeline.Name, Signal: pipeline.Signal, After: &after}
		if old := slices.IndexFunc(from, func(p VersionPipeline) bool { return p.ID == pipeline.ID }); old >= 0 {
			before, err := from[old].Spec()
			if err != nil {
				return nil, err
			}
			change.Action, change.Before = ChangeEdited, &before
			if reflect.DeepEqual(before, after) {
				if !hasMoved(from, to, pipeline) {
					continue
				}
				change.Action = ChangeMoved
			}
		}
		changes = append(changes, change)
	}
	for _, pipeline := range from {
		if slices.ContainsFunc(to, func(p VersionPipeline) bool { return p.ID == pipeline.ID }) {
			continue
		}
		before, err := pipeline.Spec()
		if err != nil {
			return nil, err
		}
		changes = append(changes, VersionChange{Kind: ChangeKindPipeline, Action: ChangeRemoved, Name: pipeline.Name, Signal: pipeline.Signal, Before: &before})
	}
	return changes, nil
}

// hasMoved tells if other pipelines than before run ahead of this one. Pipelines that are
// only in one of the versions do not count.
func hasMoved(from, to []VersionPipeline, pipeline VersionPipeline) bool {
	ahead := func(all, other []VersionPipeline) []string {
		var ids []string
		for _, p := range all {
			if p.ID == pipeline.ID {
				break
			}
			if p.Signal == pipeline.Signal && slices.ContainsFunc(other, func(o VersionPipeline) bool { return o.ID == p.ID }) {
				ids = append(ids, p.ID)
			}
		}
		slices.Sort(ids)
		return ids
	}
	return !slices.Equal(ahead(from, to), ahead(to, from))
}

var targetNumberPattern = regexp.MustCompile(`/[0-9]+$`)

type versionContent struct {
	// sources holds the receivers of each source, by the role and the name of the receiver.
	sources  map[string]map[string]any
	endpoint string
	labels   any
	delivery map[string]any
	routing  map[string]any
}

func readVersion(version CollectorConfigVersion) (versionContent, error) {
	out := versionContent{
		sources:  map[string]map[string]any{},
		delivery: map[string]any{},
		routing:  map[string]any{},
	}
	add := func(source, role, receiver string, config any) {
		if out.sources[source] == nil {
			out.sources[source] = map[string]any{}
		}
		out.sources[source][role+" "+receiver] = config
	}
	configs := maps.Clone(version.RoleYAML)
	if configs == nil {
		configs = map[string]string{}
	}
	configs[RoleStandalone] = version.YAML
	for role, text := range configs {
		var config struct {
			Receivers  map[string]any            `yaml:"receivers"`
			Processors map[string]map[string]any `yaml:"processors"`
			Connectors map[string]map[string]any `yaml:"connectors"`
			Exporters  map[string]map[string]any `yaml:"exporters"`
		}
		if err := yaml.Unmarshal([]byte(text), &config); err != nil {
			return out, errors.WrapInternalf(err, errors.CodeInternal, "failed to read the settings of a version")
		}
		for name, receiver := range config.Receivers {
			if name == "prometheus" {
				for _, job := range scrapeJobs(receiver) {
					if title, ok := job["job_name"].(string); ok {
						add(title, role, name, job)
					}
				}
				continue
			}
			if kind, source, ok := strings.Cut(name, "/"); ok && name != traceReceiver {
				// The other targets of a source have a number at the end.
				if first := targetNumberPattern.ReplaceAllString(source, ""); config.Receivers[kind+"/"+first] != nil {
					source = first
				}
				add(source, role, name, receiver)
				if proc, ok := config.Processors[sourceLabelProcessorName(name)]; ok {
					add(source, role, sourceLabelProcessorName(name), proc)
				}
			}
		}
		if cluster, ok := config.Processors[clusterProcessorName]; ok {
			out.labels = cluster["attributes"]
		}
		if role == RoleStandalone {
			extras := map[string]any{}
			for name, exp := range config.Exporters {
				if name == "otlp_http" || name == "otlp_grpc" {
					out.endpoint, _ = exp["endpoint"].(string)
					primaryCopy := maps.Clone(exp)
					delete(primaryCopy, "endpoint")
					out.delivery["primary_"+name] = primaryCopy
					continue
				}
				if name != traceBalancer {
					extras[name] = exp
				}
			}
			if len(extras) > 0 {
				out.delivery["extras"] = extras
			}
			tuning := map[string]any{}
			if ml, ok := config.Processors["memory_limiter"]; ok {
				tuning["memory_limiter"] = ml
			}
			if b, ok := config.Processors["batch"]; ok {
				tuning["batch"] = b
			}
			if len(tuning) > 0 {
				out.delivery["tuning"] = tuning
			}
			for name, conn := range config.Connectors {
				if strings.HasPrefix(name, "routing/") {
					out.routing[name] = conn
				}
			}
		}
	}
	return out, nil
}

func scrapeJobs(receiver any) []map[string]any {
	var out []map[string]any
	config, _ := receiver.(map[string]any)
	config, _ = config["config"].(map[string]any)
	jobs, _ := config["scrape_configs"].([]any)
	for _, job := range jobs {
		if job, ok := job.(map[string]any); ok {
			out = append(out, job)
		}
	}
	return out
}

func compareOne(before, after map[string]map[string]any, name string) string {
	old, was := before[name]
	current, is := after[name]
	switch {
	case !was:
		return ChangeAdded
	case !is:
		return ChangeRemoved
	case !reflect.DeepEqual(old, current):
		return ChangeEdited
	}
	return ""
}

func sortedKeys(all ...map[string]map[string]any) []string {
	var out []string
	for _, values := range all {
		for key := range values {
			if !slices.Contains(out, key) {
				out = append(out, key)
			}
		}
	}
	slices.Sort(out)
	return out
}
