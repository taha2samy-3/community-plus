package collectorfleettypes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
)

// legacyRule is a rule of a pipeline from before pipelines had steps. Saved pipelines, config
// versions and settings files can still have them.
type legacyRule struct {
	Type    string `json:"type"`
	Service string `json:"service"`

	BodyMatch     string `json:"bodyMatch"`
	BelowSeverity string `json:"belowSeverity"`
	NameMatch     string `json:"nameMatch"`

	Attribute      string   `json:"attribute"`
	AttributeMatch string   `json:"attributeMatch"`
	AttributeMin   *float64 `json:"attributeMin"`
	AttributeMax   *float64 `json:"attributeMax"`

	Key     string `json:"key"`
	Target  string `json:"target"`
	Value   string `json:"value"`
	Data    string `json:"data"`
	Pattern string `json:"pattern"`

	// Match is the name of a metric.
	Match string `json:"match"`
	Label string `json:"label"`

	KeepErrors    bool    `json:"keepErrors"`
	MinDurationMs float64 `json:"minDurationMs"`
	SamplePercent float64 `json:"samplePercent"`
}

const legacyRedacted = "[REDACTED]"

// decodeSpec reads the stored form of a pipeline. Rules were a list, and steps are an object.
func decodeSpec(signal, text string) (PipelineSpec, error) {
	trimmed := bytes.TrimSpace([]byte(text))
	if !bytes.HasPrefix(trimmed, []byte("[")) {
		var spec PipelineSpec
		err := json.Unmarshal(trimmed, &spec)
		return spec, err
	}
	return upgradeRules(signal, trimmed)
}

func upgradeRules(signal string, rules []byte) (PipelineSpec, error) {
	var legacy []legacyRule
	if err := json.Unmarshal(rules, &legacy); err != nil {
		return PipelineSpec{}, err
	}
	spec := PipelineSpec{Steps: []PipelineStep{}}
	traceSample := -1
	for i := 0; i < len(legacy); i++ {
		rule := legacy[i]
		switch rule.Type {
		case "sample_log":
			// Rules that followed each other were one decision.
			rest, decided := 100.0, false
			step := PipelineStep{Type: StepSample, Percent: &rest}
			for ; i < len(legacy) && legacy[i].Type == "sample_log"; i++ {
				where := legacy[i].where(signal)
				if decided {
					continue
				}
				if decided = where == ""; decided {
					rest = legacy[i].SamplePercent
				} else {
					step.Rules = append(step.Rules, SampleRule{Where: where, Percent: legacy[i].SamplePercent})
				}
			}
			i--
			spec.Steps = append(spec.Steps, step)
		case "tail_sample":
			// All of them ran together, where the first one was.
			if traceSample < 0 {
				traceSample = len(spec.Steps)
				rest := 0.0
				spec.Steps = append(spec.Steps, PipelineStep{Type: StepSample, Percent: &rest})
			}
			step := &spec.Steps[traceSample]
			if rule.KeepErrors {
				step.Rules = append(step.Rules, SampleRule{Where: "has_error = true", Percent: 100})
			}
			if rule.MinDurationMs > 0 {
				step.Rules = append(step.Rules, SampleRule{Where: fmt.Sprintf("%s >= %s", TraceDurationField, numberText(math.Ceil(rule.MinDurationMs))), Percent: 100})
			}
			*step.Percent = max(*step.Percent, rule.SamplePercent)
		default:
			step, err := rule.step(signal)
			if err != nil {
				return PipelineSpec{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d: %v", i+1, err)
			}
			if step != nil {
				spec.Steps = append(spec.Steps, *step)
			}
		}
	}
	// This one kept everything.
	if traceSample >= 0 && *spec.Steps[traceSample].Percent == 100 {
		spec.Steps = slices.Delete(spec.Steps, traceSample, traceSample+1)
	}
	return spec, nil
}

func (r legacyRule) where(signal string) string {
	var parts []string
	if r.Service != "" {
		parts = append(parts, "resource.service.name = "+QuoteFilterValue(r.Service))
	}
	if r.BelowSeverity != "" {
		parts = append(parts, fmt.Sprintf("severity_number < %d", logSeverities[r.BelowSeverity]))
	}
	if r.BodyMatch != "" {
		parts = append(parts, "body REGEXP "+QuoteFilterValue(r.BodyMatch))
	}
	if r.NameMatch != "" {
		parts = append(parts, "name REGEXP "+QuoteFilterValue(r.NameMatch))
	}
	if r.Match != "" && signal == PipelineSignalMetrics {
		parts = append(parts, "metric_name REGEXP "+QuoteFilterValue(r.Match))
	}
	if r.Attribute != "" {
		parts = append(parts, r.attributeWhere(signal))
	}
	return strings.Join(parts, " AND ")
}

// attributeWhere names the places when a plain name would read something else, such as the
// trace_id of a log. Rules always read the attribute or the resource.
func (r legacyRule) attributeWhere(signal string) string {
	at := func(name string) string {
		var parts []string
		if r.AttributeMatch != "" {
			parts = append(parts, name+" REGEXP "+QuoteFilterValue(r.AttributeMatch))
		}
		if r.AttributeMin != nil {
			parts = append(parts, name+" >= "+numberText(*r.AttributeMin))
		}
		if r.AttributeMax != nil {
			parts = append(parts, name+" <= "+numberText(*r.AttributeMax))
		}
		if len(parts) == 0 {
			parts = append(parts, name+" EXISTS")
		}
		return strings.Join(parts, " AND ")
	}
	plain := at(r.Attribute)
	if filter, err := ParseFilter(signal, plain); err == nil && filter.readsOnly(func(field FieldRef) bool { return field == FieldRef{Name: r.Attribute} }) {
		return plain
	}
	return "((" + at(placeAttribute+"."+r.Attribute) + ") OR (" + at(placeResource+"."+r.Attribute) + "))"
}

func (r legacyRule) step(signal string) (*PipelineStep, error) {
	step := &PipelineStep{Where: r.where(signal)}
	attribute := placeAttribute + "." + r.Key
	// Labels were on the data point, and on the resource when the rule was for all metrics.
	labels := []string{placeAttribute + "." + r.Label}
	if r.Match == "" && r.Label != clusterNameAttribute {
		labels = append(labels, placeResource+"."+r.Label)
	}
	switch r.Type {
	case "drop_log", "drop_span", "drop_metric":
		step.Type = StepDrop
	case "keep_log", "keep_span", "keep_metric":
		step.Type = StepKeep
	case "hide_data":
		step.Type, step.Where = StepMask, ""
		if r.Data == "custom" {
			step.Patterns = []string{r.Pattern}
		} else {
			step.Data = []string{r.Data}
		}
	case "redact_attribute":
		step.Type = StepSet
		step.Fields = []StepField{{To: attribute, Value: legacyRedacted, IfExists: SetExists}}
	case "set_attribute":
		step.Type = StepSet
		step.Fields = []StepField{{To: attribute, Value: r.Value}}
	case "remove_attribute":
		step.Type = StepRemove
		step.Fields = []StepField{{From: attribute}}
	case "rename_attribute":
		if r.Key == r.Target {
			return nil, nil
		}
		step.Type = StepRename
		step.Fields = []StepField{{From: attribute, To: placeAttribute + "." + r.Target}}
	case "parse_json", "parse_regex":
		step.Type, step.Format, step.Pattern = StepParse, strings.TrimPrefix(r.Type, "parse_"), r.Pattern
		if r.Key != "" {
			step.From = attribute
		}
	case "drop_label":
		step.Type = StepRemove
		for _, label := range labels {
			step.Fields = append(step.Fields, StepField{From: label})
		}
	case "keep_label":
		step.Type, step.OnlyListed, step.IncludeResource, step.Pattern = StepRemove, true, true, r.Label
	case "rename_label":
		if r.Label == r.Target {
			return nil, nil
		}
		step.Type = StepRename
		for _, label := range labels {
			place, _, _ := strings.Cut(label, ".")
			if place == placeResource && r.Target == clusterNameAttribute {
				// The name of the cluster was set again after the rules.
				continue
			}
			step.Fields = append(step.Fields, StepField{From: label, To: place + "." + r.Target})
		}
	case "set_label":
		step.Type = StepSet
		step.Fields = []StepField{{To: labels[0], Value: r.Value}}
		if len(labels) > 1 {
			step.Fields = append(step.Fields, StepField{To: labels[1], Value: r.Value, IfExists: SetExists})
		}
	default:
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "there is no rule of type %q", r.Type)
	}
	return step, nil
}
