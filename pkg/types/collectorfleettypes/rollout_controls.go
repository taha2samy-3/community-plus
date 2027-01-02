package collectorfleettypes

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"go.yaml.in/yaml/v3"
)

const (
	EphemeralForgetAfter = 15 * time.Minute
	DefaultForgetAfter   = 7 * 24 * time.Hour

	MaxTokenGraceHours = 168 // 7 days
	MaxRolloutStages   = 10
)

// RolloutStage selects a subset of collectors matching every label in Labels.
type RolloutStage struct {
	Name   string            `json:"name"`
	Labels map[string]string `json:"labels"`
}

// RolloutOptions controls automatic error tolerance and optional progressive label stages.
type RolloutOptions struct {
	MaxErrors int            `json:"maxErrors,omitempty"`
	Stages    []RolloutStage `json:"stages,omitempty"`
}

// StageStatus summarizes rollout progress for one stage (including the implicit "Remaining" stage).
type StageStatus struct {
	Name      string `json:"name"`
	Total     int    `json:"total"`
	Applied   int    `json:"applied"`
	Failed    int    `json:"failed"`
	Waiting   int    `json:"waiting"`
	Active    bool   `json:"active"`
	Completed bool   `json:"completed"`
}

func ValidateRolloutOptions(opts RolloutOptions) (RolloutOptions, error) {
	if opts.MaxErrors < 0 {
		return RolloutOptions{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "maxErrors cannot be negative")
	}
	if len(opts.Stages) > MaxRolloutStages {
		return RolloutOptions{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "at most %d rollout stages are allowed", MaxRolloutStages)
	}
	seen := map[string]bool{}
	out := RolloutOptions{MaxErrors: opts.MaxErrors}
	for _, stage := range opts.Stages {
		name := strings.TrimSpace(stage.Name)
		if name == "" {
			return RolloutOptions{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "each rollout stage needs a name")
		}
		if len(name) > 64 {
			return RolloutOptions{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "rollout stage name %q must be 64 characters or fewer", name)
		}
		lower := strings.ToLower(name)
		if seen[lower] {
			return RolloutOptions{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "duplicate rollout stage name %q", name)
		}
		seen[lower] = true
		if len(stage.Labels) == 0 {
			return RolloutOptions{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "rollout stage %q needs at least one label", name)
		}
		labels := make(map[string]string, len(stage.Labels))
		for k, v := range stage.Labels {
			k, v = strings.TrimSpace(k), strings.TrimSpace(v)
			if k == "" || v == "" {
				return RolloutOptions{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "rollout stage %q has an empty label key or value", name)
			}
			labels[k] = v
		}
		out.Stages = append(out.Stages, RolloutStage{Name: name, Labels: labels})
	}
	return out, nil
}

// ClusterOptionsPayload updates both health and rollout options for a cluster.
type ClusterOptionsPayload struct {
	HealthOptions  HealthOptions  `json:"healthOptions"`
	RolloutOptions RolloutOptions `json:"rolloutOptions"`
}

// RotateTokenRequest supports an optional grace period so active collectors stay connected during rotation.
type RotateTokenRequest struct {
	GraceHours int `json:"graceHours,omitempty"`
}

func ValidateTokenGraceHours(hours int) (time.Duration, error) {
	if hours < 0 || hours > MaxTokenGraceHours {
		return 0, errors.NewInvalidInputf(errors.CodeInvalidInput, "graceHours must be between 0 and %d", MaxTokenGraceHours)
	}
	return time.Duration(hours) * time.Hour, nil
}

// RestorePreflightResponse reports missing secrets before restoring an older config version.
type RestorePreflightResponse struct {
	OK             bool     `json:"ok"`
	Version        int      `json:"version"`
	MissingSecrets []string `json:"missingSecrets"`
}

// StageIndexForInstance assigns an instance to the first matching stage, or len(stages) for "Remaining".
func StageIndexForInstance(stages []RolloutStage, inst CollectorInstance) int {
	for i, stage := range stages {
		if matchesAllLabels(inst.Labels, stage.Labels) {
			return i
		}
	}
	return len(stages)
}

func matchesAllLabels(have, want map[string]string) bool {
	if len(want) == 0 {
		return false
	}
	for k, v := range want {
		if have[k] != v {
			return false
		}
	}
	return true
}

// BuildStageStatuses returns counts for every defined stage plus the implicit "Remaining" stage when stages exist.
func (v CollectorConfigVersion) BuildStageStatuses(stages []RolloutStage, instances []CollectorInstance, now time.Time, staleAfter time.Duration) []StageStatus {
	if len(stages) == 0 {
		return nil
	}
	totalStages := len(stages) + 1
	statuses := make([]StageStatus, totalStages)
	for i, stage := range stages {
		statuses[i].Name = stage.Name
		statuses[i].Active = i == v.CurrentStage
		statuses[i].Completed = i < v.CurrentStage
	}
	statuses[len(stages)].Name = "Remaining"
	statuses[len(stages)].Active = len(stages) == v.CurrentStage
	statuses[len(stages)].Completed = len(stages) < v.CurrentStage

	for _, inst := range instances {
		if inst.IsReadOnly() || EffectiveInstanceState(inst.State, inst.LastSeenAt, now, staleAfter) == StateDisconnected {
			continue
		}
		idx := StageIndexForInstance(stages, inst)
		hash := v.DeliveryHash(inst.RoleVariant())
		statuses[idx].Total++
		switch {
		case inst.ConfigHash != hash:
			statuses[idx].Waiting++
		case inst.SettingsState() == VersionStateApplied:
			statuses[idx].Applied++
		case inst.SettingsState() == VersionStateFailed:
			statuses[idx].Failed++
		}
	}
	return statuses
}

// ExceededMaxErrors reports whether failed collectors exceed the configured tolerance.
func (r Rollout) ExceededMaxErrors() bool {
	return r.Failed > r.MaxErrors
}

// IsEphemeralLabel checks whether collector labels mark it as ephemeral (15m auto-purge).
func IsEphemeralLabel(labels map[string]string) bool {
	v := strings.ToLower(strings.TrimSpace(labels["ephemeral"]))
	return v == "true" || v == "1" || v == "yes"
}

// RequiredComponents extracts OTel component type names (without /instance suffix) used by a config YAML.
func RequiredComponents(configYAML string) []string {
	var parsed map[string]any
	if err := yaml.Unmarshal([]byte(configYAML), &parsed); err != nil {
		return nil
	}
	seen := map[string]bool{}
	for _, section := range []string{"receivers", "processors", "exporters", "connectors", "extensions"} {
		block, ok := parsed[section].(map[string]any)
		if !ok {
			continue
		}
		for key := range block {
			kind, _, _ := strings.Cut(key, "/")
			if kind != "" {
				seen[section+":"+kind] = true
			}
		}
	}
	out := make([]string, 0, len(seen))
	for item := range seen {
		out = append(out, item)
	}
	slices.Sort(out)
	return out
}

// MissingComponents returns required components absent from a collector's reported AvailableComponents list.
// When available is empty, the collector did not report AvailableComponents, so compatibility is assumed.
func MissingComponents(required, available []string) []string {
	if len(available) == 0 || len(required) == 0 {
		return nil
	}
	have := make(map[string]bool, len(available))
	for _, entry := range available {
		entry = strings.ToLower(strings.TrimSpace(entry))
		if entry != "" {
			have[entry] = true
		}
	}
	var missing []string
	for _, req := range required {
		section, kind, _ := strings.Cut(req, ":")
		sec := strings.ToLower(section)
		bare := strings.ToLower(kind)
		compact := strings.ReplaceAll(bare, "_", "")
		if have[sec+":"+bare] || have[sec+":"+compact] {
			continue
		}
		singular := strings.TrimSuffix(sec, "s")
		found := false
		for entry := range have {
			// Require section-scoped, whole-segment matching so e.g. receivers:otlp never satisfies
			// exporters:otlp and exporters:otlp never matches .../exporter/otlphttp.
			if strings.HasPrefix(entry, sec+":") {
				rest := strings.TrimPrefix(entry, sec+":")
				if componentMatchesSegment(rest, singular, bare, compact) {
					found = true
					break
				}
				continue
			}
			if componentMatchesSegment(entry, singular, bare, compact) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, fmt.Sprintf("%s/%s", section, kind))
		}
	}
	return missing
}

func componentMatchesSegment(raw, singular, bare, compact string) bool {
	cleaned, _, _ := strings.Cut(raw, "@")
	cleaned = strings.Trim(cleaned, "/")
	if cleaned == "" {
		return false
	}
	matchesName := func(seg string) bool {
		return seg == bare || seg == compact || seg == bare+singular || seg == compact+singular
	}
	parts := strings.Split(cleaned, "/")
	if len(parts) == 1 {
		return matchesName(parts[0])
	}
	// Require the parent section segment (receiver/processor/exporter/connector/extension)
	// immediately preceding the component segment, or matching right before a sub-version like v2.
	for i := 0; i < len(parts)-1; i++ {
		if parts[i] == singular && matchesName(parts[i+1]) {
			return true
		}
	}
	return false
}
