package collectorfleettypes

import (
	"encoding/hex"
	"fmt"
	"hash/fnv"
	"maps"
	"math"
	"math/big"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"gopkg.in/yaml.v3"
)

const (
	MaxPreviewSamples     = 50
	maxSlowTraceMs        = 24 * 60 * 60 * 1000
	DefaultPreviewSamples = 20

	SampleSourceLive     = "live"
	SampleSourceProvided = "provided"

	MetricRuleDropMetric  = "drop_metric"
	MetricRuleKeepMetric  = "keep_metric"
	MetricRuleDropLabel   = "drop_label"
	MetricRuleKeepLabel   = "keep_label"
	MetricRuleRenameLabel = "rename_label"
	MetricRuleSetLabel    = "set_label"

	TraceRuleDropSpan        = "drop_span"
	TraceRuleKeepSpan        = "keep_span"
	TraceRuleSetAttribute    = "set_attribute"
	TraceRuleRemoveAttribute = "remove_attribute"
	TraceRuleRenameAttribute = "rename_attribute"
	TraceRuleRedactAttribute = "redact_attribute"
	TraceRuleTailSample      = "tail_sample"
)

type MetricSample struct {
	Name      string            `json:"name"`
	Labels    map[string]string `json:"labels,omitempty"`
	Value     float64           `json:"value"`
	Timestamp time.Time         `json:"timestamp"`
}

type MetricProcessingRule struct {
	Type   string `json:"type"`
	Match  string `json:"match,omitempty"`
	Label  string `json:"label,omitempty"`
	Target string `json:"target,omitempty"`
	Value  string `json:"value,omitempty"`
}

type MetricPreviewRequest struct {
	Window      string `json:"window,omitempty"`
	Limit       int    `json:"limit,omitempty"`
	MetricName  string `json:"metricName,omitempty"`
	JobName     string `json:"jobName,omitempty"`
	ClusterName string `json:"clusterName,omitempty"`
	// ClusterIDs limits the samples to these clusters. All when it is empty.
	ClusterIDs []string               `json:"clusterIds,omitempty"`
	Samples    []MetricSample         `json:"samples,omitempty"`
	Rules      []MetricProcessingRule `json:"rules"`
}

type MetricSampleDiff struct {
	Before  MetricSample  `json:"before"`
	After   *MetricSample `json:"after,omitempty"`
	Dropped bool          `json:"dropped"`
	Changes []string      `json:"changes,omitempty"`
}

type MetricPreviewResponse struct {
	SampleSource       string             `json:"sampleSource"`
	BeforeCount        int                `json:"beforeCount"`
	AfterCount         int                `json:"afterCount"`
	DroppedCount       int                `json:"droppedCount"`
	UniqueSeriesBefore int                `json:"uniqueSeriesBefore"`
	UniqueSeriesAfter  int                `json:"uniqueSeriesAfter"`
	ReductionPercent   float64            `json:"reductionPercent"`
	Diffs              []MetricSampleDiff `json:"diffs"`
	GeneratedYAML      string             `json:"generatedYaml,omitempty"`
	Notes              []string           `json:"notes,omitempty"`
	Error              string             `json:"error,omitempty"`
}

type TraceSampleSpan struct {
	TraceID     string            `json:"traceId"`
	SpanID      string            `json:"spanId"`
	ServiceName string            `json:"serviceName"`
	Name        string            `json:"name"`
	Kind        string            `json:"kind,omitempty"`
	DurationMs  float64           `json:"durationMs"`
	StatusCode  string            `json:"statusCode"`
	Attributes  map[string]any    `json:"attributes,omitempty"`
	Resource    map[string]string `json:"resource,omitempty"`
	Timestamp   time.Time         `json:"timestamp"`
}

type TraceProcessingRule struct {
	Type          string  `json:"type"`
	Service       string  `json:"service,omitempty"`
	NameMatch     string  `json:"nameMatch,omitempty"`
	Key           string  `json:"key,omitempty"`
	Target        string  `json:"target,omitempty"`
	Value         string  `json:"value,omitempty"`
	KeepErrors    bool    `json:"keepErrors,omitempty"`
	MinDurationMs float64 `json:"minDurationMs,omitempty"`
	SamplePercent float64 `json:"samplePercent,omitempty"`
	AttributeCondition
}

type TracePreviewRequest struct {
	Window  string `json:"window,omitempty"`
	Limit   int    `json:"limit,omitempty"`
	Service string `json:"service,omitempty"`
	Filter  string `json:"filter,omitempty"`
	// ClusterIDs limits the samples to these clusters. All when it is empty.
	ClusterIDs []string              `json:"clusterIds,omitempty"`
	Spans      []TraceSampleSpan     `json:"spans,omitempty"`
	Rules      []TraceProcessingRule `json:"rules"`
}

// FilterExpression chooses the stored spans that the preview reads.
func (r TracePreviewRequest) FilterExpression() string {
	return previewFilter(r.Service, r.Filter)
}

func previewFilter(service, filter string) string {
	var parts []string
	if name := strings.TrimSpace(service); name != "" {
		parts = append(parts, "service.name = "+QuoteFilterValue(name))
	}
	if extra := strings.TrimSpace(filter); extra != "" {
		parts = append(parts, "("+extra+")")
	}
	return strings.Join(parts, " AND ")
}

type TraceSpanDiff struct {
	Before  TraceSampleSpan  `json:"before"`
	After   *TraceSampleSpan `json:"after,omitempty"`
	Dropped bool             `json:"dropped"`
	Reason  string           `json:"reason,omitempty"`
	Changes []string         `json:"changes,omitempty"`
}

type TracePreviewResponse struct {
	SampleSource     string          `json:"sampleSource"`
	BeforeCount      int             `json:"beforeCount"`
	AfterCount       int             `json:"afterCount"`
	DroppedCount     int             `json:"droppedCount"`
	ReductionPercent float64         `json:"reductionPercent"`
	Diffs            []TraceSpanDiff `json:"diffs"`
	GeneratedYAML    string          `json:"generatedYaml,omitempty"`
	Notes            []string        `json:"notes,omitempty"`
	Error            string          `json:"error,omitempty"`
}

func NormalizePreviewLimit(limit int) int {
	if limit <= 0 {
		return DefaultPreviewSamples
	}
	if limit > MaxPreviewSamples {
		return MaxPreviewSamples
	}
	return limit
}

type compiledMetricRule struct {
	rule    MetricProcessingRule
	nameRe  *regexp.Regexp
	labelRe *regexp.Regexp
}

func compileMetricRules(rules []MetricProcessingRule) ([]compiledMetricRule, error) {
	if err := checkRuleCount(len(rules)); err != nil {
		return nil, err
	}
	out := make([]compiledMetricRule, 0, len(rules))
	for i, r := range rules {
		for _, field := range []string{r.Type, r.Match, r.Label, r.Target, r.Value} {
			if containsExpansion(field) {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d: variable expansion syntax (${...}) is not allowed", i+1)
			}
		}
		cr := compiledMetricRule{rule: r}
		switch r.Type {
		case MetricRuleDropMetric, MetricRuleKeepMetric:
			if strings.TrimSpace(r.Match) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (%s): match regex is required", i+1, r.Type)
			}
			re, err := regexp.Compile(r.Match)
			if err != nil {
				return nil, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "rule %d (%s): invalid match regex", i+1, r.Type)
			}
			cr.nameRe = re
		case MetricRuleDropLabel:
			if strings.TrimSpace(r.Label) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (drop_label): label is required", i+1)
			}
			if r.Match != "" {
				re, err := regexp.Compile(r.Match)
				if err != nil {
					return nil, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "rule %d (drop_label): invalid match regex", i+1)
				}
				cr.nameRe = re
			}
		case MetricRuleKeepLabel:
			if strings.TrimSpace(r.Label) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (keep_label): label regex is required", i+1)
			}
			re, err := regexp.Compile(r.Label)
			if err != nil {
				return nil, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "rule %d (keep_label): invalid label regex", i+1)
			}
			cr.labelRe = re
			if r.Match != "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (keep_label): collectors can only do this for all metrics, so match is not supported", i+1)
			}
		case MetricRuleRenameLabel:
			if strings.TrimSpace(r.Label) == "" || strings.TrimSpace(r.Target) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (rename_label): label and target are required", i+1)
			}
			if r.Match != "" {
				re, err := regexp.Compile(r.Match)
				if err != nil {
					return nil, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "rule %d (rename_label): invalid match regex", i+1)
				}
				cr.nameRe = re
			}
		case MetricRuleSetLabel:
			if strings.TrimSpace(r.Label) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (set_label): label is required", i+1)
			}
			if r.Match != "" {
				re, err := regexp.Compile(r.Match)
				if err != nil {
					return nil, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "rule %d (set_label): invalid match regex", i+1)
				}
				cr.nameRe = re
			}
		default:
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d: unsupported metric rule type %q", i+1, r.Type)
		}
		out = append(out, cr)
	}
	return out, nil
}

// restoreClusterLabels does what a collector does after the rules: it sets the labels of
// its cluster again. In stored samples they are known by their value, because settings can
// have changed since.
func restoreClusterLabels(before MetricSample, after *MetricSample, isStored bool, clusters []CollectorCluster) []string {
	labels := map[string]string{}
	for _, cluster := range clusters {
		if cluster.Name != before.Labels[clusterNameAttribute] {
			continue
		}
		labels[clusterNameAttribute] = cluster.Name
		for key, value := range cluster.Labels {
			if stored, ok := before.Labels[key]; ok && (!isStored || stored == value) {
				labels[key] = value
			}
		}
	}
	var changes []string
	for _, key := range slices.Sorted(maps.Keys(labels)) {
		if after.Labels[key] == labels[key] {
			continue
		}
		if after.Labels == nil {
			after.Labels = map[string]string{}
		}
		after.Labels[key] = labels[key]
		changes = append(changes, fmt.Sprintf("%s stays, it is a label of the cluster", key))
	}
	return changes
}

// SimulateMetricsPreview needs the clusters to keep their labels, as collectors do. A cluster
// can be there several times, with names and labels that it had.
func SimulateMetricsPreview(samples []MetricSample, rules []MetricProcessingRule, sampleSource string, clusters ...CollectorCluster) (*MetricPreviewResponse, error) {
	compiled, err := compileMetricRules(rules)
	if err != nil {
		return nil, err
	}
	if len(samples) > MaxPreviewSamples {
		samples = samples[:MaxPreviewSamples]
	}

	beforeSeries := make(map[string]struct{}, len(samples))
	afterSeries := make(map[string]struct{}, len(samples))
	diffs := make([]MetricSampleDiff, 0, len(samples))
	droppedCount := 0

	for _, s := range samples {
		beforeCopy := cloneMetricSample(s)
		beforeSeries[metricSeriesKey(beforeCopy)] = struct{}{}

		cur := cloneMetricSample(s)
		dropped := false
		var changes []string

		for _, cr := range compiled {
			r := cr.rule
			switch r.Type {
			case MetricRuleDropMetric:
				if cr.nameRe.MatchString(cur.Name) {
					dropped = true
					changes = append(changes, fmt.Sprintf("dropped by drop_metric(%s)", r.Match))
				}
			case MetricRuleKeepMetric:
				if !cr.nameRe.MatchString(cur.Name) {
					dropped = true
					changes = append(changes, fmt.Sprintf("dropped by keep_metric(%s)", r.Match))
				}
			case MetricRuleDropLabel:
				if cr.nameRe != nil && !cr.nameRe.MatchString(cur.Name) {
					continue
				}
				if _, ok := cur.Labels[r.Label]; ok {
					if cr.nameRe != nil && isResourceLabel(r.Label) {
						changes = append(changes, fmt.Sprintf("%s stays, it belongs to the resource", r.Label))
						continue
					}
					delete(cur.Labels, r.Label)
					changes = append(changes, fmt.Sprintf("removed label %s", r.Label))
				}
			case MetricRuleKeepLabel:
				var removed []string
				for k := range cur.Labels {
					if !cr.labelRe.MatchString(k) {
						delete(cur.Labels, k)
						removed = append(removed, k)
					}
				}
				if len(removed) > 0 {
					sort.Strings(removed)
					changes = append(changes, fmt.Sprintf("dropped labels %s", strings.Join(removed, ", ")))
				}
			case MetricRuleRenameLabel:
				if cr.nameRe != nil && !cr.nameRe.MatchString(cur.Name) {
					continue
				}
				if val, ok := cur.Labels[r.Label]; ok {
					if cr.nameRe != nil && isResourceLabel(r.Label) {
						changes = append(changes, fmt.Sprintf("%s stays, it belongs to the resource", r.Label))
						continue
					}
					delete(cur.Labels, r.Label)
					if cur.Labels == nil {
						cur.Labels = map[string]string{}
					}
					cur.Labels[r.Target] = val
					changes = append(changes, fmt.Sprintf("renamed %s -> %s", r.Label, r.Target))
				}
			case MetricRuleSetLabel:
				if cr.nameRe != nil && !cr.nameRe.MatchString(cur.Name) {
					continue
				}
				if cur.Labels == nil {
					cur.Labels = map[string]string{}
				}
				if prev, ok := cur.Labels[r.Label]; !ok || prev != r.Value {
					cur.Labels[r.Label] = r.Value
					changes = append(changes, fmt.Sprintf("set %s=%q", r.Label, r.Value))
				}
			}
			if dropped {
				break
			}
		}

		if !dropped {
			changes = append(changes, restoreClusterLabels(beforeCopy, &cur, sampleSource == SampleSourceLive, clusters)...)
		}
		if len(cur.Labels) == 0 {
			cur.Labels = nil
		}
		if dropped {
			droppedCount++
			diffs = append(diffs, MetricSampleDiff{
				Before:  beforeCopy,
				Dropped: true,
				Changes: changes,
			})
		} else {
			afterSeries[metricSeriesKey(cur)] = struct{}{}
			afterPtr := cur
			diffs = append(diffs, MetricSampleDiff{
				Before:  beforeCopy,
				After:   &afterPtr,
				Changes: changes,
			})
		}
	}

	uniqueBefore := len(beforeSeries)
	uniqueAfter := len(afterSeries)
	reduction := 0.0
	if uniqueBefore > 0 {
		reduction = math.Round((float64(uniqueBefore-uniqueAfter)/float64(uniqueBefore))*1000) / 10
	}

	yamlStr, err := processorsYAML(MetricRuleProcessors(rules))
	if err != nil {
		return nil, err
	}
	var notes []string
	if slices.ContainsFunc(rules, func(r MetricProcessingRule) bool { return r.Match != "" && r.Label != "" }) {
		notes = append(notes, metricResourceNote)
	}
	if uniqueAfter < len(samples)-droppedCount && uniqueAfter < uniqueBefore {
		notes = append(notes, metricMergeNote)
	}
	return &MetricPreviewResponse{
		Notes:              notes,
		SampleSource:       sampleSource,
		BeforeCount:        len(samples),
		AfterCount:         len(samples) - droppedCount,
		DroppedCount:       droppedCount,
		UniqueSeriesBefore: uniqueBefore,
		UniqueSeriesAfter:  uniqueAfter,
		ReductionPercent:   reduction,
		Diffs:              diffs,
		GeneratedYAML:      yamlStr,
	}, nil
}

const metricMergeNote = "Some series now have the same labels. Collectors do not add their values together, so charts of these series can be wrong."

const metricResourceNote = "A rule with a metric name does not change labels of the whole resource, because other metrics share them. The preview knows the standard ones, such as service.name and k8s.pod.name, so a label that your apps add to the resource can look changed here and stay."

var resourceLabelPrefixes = []string{"service.", "k8s.", "host.", "container.", "cloud.", "os.", "process.", "telemetry.", "deployment."}

// isResourceLabel goes by the OpenTelemetry names, because stored series do not tell a
// resource label from a label of the data point.
func isResourceLabel(label string) bool {
	return slices.ContainsFunc(resourceLabelPrefixes, func(prefix string) bool { return strings.HasPrefix(label, prefix) })
}

// MetricRuleProcessors returns the collector processors that do what the rules say, in the
// order in which they must run.
func MetricRuleProcessors(rules []MetricProcessingRule) []NamedProcessor {
	var conditions, statements []string
	edit := func(statement, condition string) {
		if condition != "" {
			statement += " where " + condition
		}
		statements = append(statements, EscapeCollectorDollar(statement))
	}
	and := func(a, b string) string {
		if a == "" || b == "" {
			return a + b
		}
		return a + " and " + b
	}
	for _, r := range rules {
		scope := ""
		// A label is either on the data point or on the resource, which several metrics share.
		owners := []string{"datapoint.attributes", "resource.attributes"}
		if r.Match != "" {
			scope = fmt.Sprintf("IsMatch(metric.name, %q)", r.Match)
			owners = owners[:1]
		}
		switch r.Type {
		case MetricRuleDropMetric:
			conditions = append(conditions, EscapeCollectorDollar(fmt.Sprintf("IsMatch(name, %q)", r.Match)))
		case MetricRuleKeepMetric:
			conditions = append(conditions, EscapeCollectorDollar(fmt.Sprintf("not (IsMatch(name, %q))", r.Match)))
		case MetricRuleDropLabel:
			for _, owner := range owners {
				edit(fmt.Sprintf("delete_key(%s, %q)", owner, r.Label), scope)
			}
		case MetricRuleKeepLabel:
			for _, owner := range owners {
				edit(fmt.Sprintf("keep_matching_keys(%s, %q)", owner, r.Label), scope)
			}
		case MetricRuleRenameLabel:
			if r.Label == r.Target {
				continue
			}
			for _, owner := range owners {
				label := fmt.Sprintf("%s[%q]", owner, r.Label)
				edit(fmt.Sprintf("set(%s[%q], %s)", owner, r.Target, label), and(label+" != nil", scope))
				edit(fmt.Sprintf("delete_key(%s, %q)", owner, r.Label), scope)
			}
		case MetricRuleSetLabel:
			edit(fmt.Sprintf("set(datapoint.attributes[%q], %q)", r.Label, r.Value), scope)
			if scope == "" {
				label := fmt.Sprintf("resource.attributes[%q]", r.Label)
				edit(fmt.Sprintf("set(%s, %q)", label, r.Value), label+" != nil")
			}
		}
	}
	return append(
		filterProcessor("filter/metrics", "metrics", "metric", conditions),
		transformProcessor("transform/metrics", "metric_statements", statements)...,
	)
}

// NamedProcessor is one entry of the processors section of a collector config.
type NamedProcessor struct {
	Name   string
	Config map[string]any
}

// Data that a rule cannot handle must still arrive.
const ruleErrorMode = "ignore"

func filterProcessor(name, signal, context string, conditions []string) []NamedProcessor {
	if len(conditions) == 0 {
		return nil
	}
	return []NamedProcessor{{Name: name, Config: map[string]any{
		"error_mode": ruleErrorMode,
		signal:       map[string]any{context: conditions},
	}}}
}

func transformProcessor(name, key string, statements []string) []NamedProcessor {
	if len(statements) == 0 {
		return nil
	}
	return []NamedProcessor{{Name: name, Config: map[string]any{"error_mode": ruleErrorMode, key: statements}}}
}

func processorsYAML(processors []NamedProcessor) (string, error) {
	byName := make(map[string]any, len(processors))
	for _, p := range processors {
		byName[p.Name] = p.Config
	}
	b, err := yaml.Marshal(map[string]any{"processors": byName})
	if err != nil {
		return "", errors.WrapInternalf(err, errors.CodeInternal, "failed to marshal the processors")
	}
	return string(b), nil
}

type compiledTraceRule struct {
	rule   TraceProcessingRule
	nameRe *regexp.Regexp
	attrRe *regexp.Regexp
}

func compileTraceRules(rules []TraceProcessingRule) ([]compiledTraceRule, error) {
	if err := checkRuleCount(len(rules)); err != nil {
		return nil, err
	}
	out := make([]compiledTraceRule, 0, len(rules))
	for i, r := range rules {
		for _, field := range []string{r.Type, r.Service, r.NameMatch, r.Key, r.Target, r.Value} {
			if containsExpansion(field) {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d: variable expansion syntax (${...}) is not allowed", i+1)
			}
		}
		cr := compiledTraceRule{rule: r}
		if r.NameMatch != "" {
			re, err := regexp.Compile(r.NameMatch)
			if err != nil {
				return nil, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "rule %d (%s): invalid nameMatch regex", i+1, r.Type)
			}
			cr.nameRe = re
		}
		attrRe, err := r.compile()
		if err != nil {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (%s): %v", i+1, r.Type, err)
		}
		cr.attrRe = attrRe
		switch r.Type {
		case TraceRuleDropSpan, TraceRuleKeepSpan:
			if strings.TrimSpace(r.Service) == "" && strings.TrimSpace(r.NameMatch) == "" && r.Attribute == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (%s): choose a service, a span name or an attribute", i+1, r.Type)
			}
		case TraceRuleSetAttribute:
			if strings.TrimSpace(r.Key) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (set_attribute): key is required", i+1)
			}
		case TraceRuleRemoveAttribute, TraceRuleRedactAttribute:
			if strings.TrimSpace(r.Key) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (%s): key is required", i+1, r.Type)
			}
		case TraceRuleRenameAttribute:
			if strings.TrimSpace(r.Key) == "" || strings.TrimSpace(r.Target) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (rename_attribute): key and target are required", i+1)
			}
		case TraceRuleTailSample:
			if r.AttributeCondition != (AttributeCondition{}) {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (tail_sample): whole traces cannot be chosen by an attribute", i+1)
			}
			if r.MinDurationMs < 0 {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (tail_sample): minDurationMs cannot be negative", i+1)
			}
			if r.MinDurationMs > maxSlowTraceMs {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (tail_sample): minDurationMs can be at most 24 hours", i+1)
			}
			if r.SamplePercent < 0 || r.SamplePercent > 100 {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (tail_sample): samplePercent must be between 0 and 100", i+1)
			}
			if !r.KeepErrors && r.MinDurationMs == 0 && r.SamplePercent == 0 {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (tail_sample): choose which traces to keep", i+1)
			}
		default:
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d: unsupported trace rule type %q", i+1, r.Type)
		}
		out = append(out, cr)
	}
	return out, nil
}

func spanMatches(span TraceSampleSpan, cr compiledTraceRule) bool {
	if cr.rule.Service != "" && span.ServiceName != cr.rule.Service {
		return false
	}
	if cr.nameRe != nil && !cr.nameRe.MatchString(span.Name) {
		return false
	}
	return cr.rule.AttributeCondition.matches(cr.attrRe, span.Attributes, span.Resource)
}

func SimulateTracesPreview(spans []TraceSampleSpan, rules []TraceProcessingRule, sampleSource string) (*TracePreviewResponse, error) {
	compiled, err := compileTraceRules(rules)
	if err != nil {
		return nil, err
	}
	if len(spans) > MaxPreviewSamples {
		spans = spans[:MaxPreviewSamples]
	}

	diffs := make([]TraceSpanDiff, len(spans))
	for i, span := range spans {
		after := cloneTraceSpan(span)
		diffs[i] = TraceSpanDiff{Before: cloneTraceSpan(span), After: &after}
	}
	before, hasTailSample := splitAtSample(rules)
	applySpanRules(diffs, compiled[:before])
	if hasTailSample {
		sampleTraces(diffs, rules)
		applySpanRules(diffs, compiled[before:])
	}
	droppedCount := 0
	for _, diff := range diffs {
		if diff.Dropped {
			droppedCount++
		}
	}

	reduction := 0.0
	if len(spans) > 0 {
		reduction = math.Round((float64(droppedCount)/float64(len(spans)))*1000) / 10
	}

	yamlStr, err := processorsYAML(TraceRuleProcessors(rules))
	if err != nil {
		return nil, err
	}
	var notes []string
	if hasTailSample {
		notes = append(notes, "All spans of a trace must reach the same collector, so run one collector in each cluster.")
		if sampleSource == SampleSourceLive {
			notes = append(notes, "A trace may have more spans than this sample, so a collector can keep traces that are dropped here.")
		}
	}

	return &TracePreviewResponse{
		SampleSource:     sampleSource,
		BeforeCount:      len(spans),
		AfterCount:       len(spans) - droppedCount,
		DroppedCount:     droppedCount,
		ReductionPercent: reduction,
		Diffs:            diffs,
		GeneratedYAML:    yamlStr,
		Notes:            notes,
	}, nil
}

// splitAtSample returns how many rules run before the traces are sampled, and whether a rule
// samples at all. All tail_sample rules run together, where the first one stands.
func splitAtSample(rules []TraceProcessingRule) (int, bool) {
	i := slices.IndexFunc(rules, func(r TraceProcessingRule) bool { return r.Type == TraceRuleTailSample })
	if i < 0 {
		return len(rules), false
	}
	return i, true
}

// applySpanRules runs the rules that look at one span at a time on the spans that are left.
func applySpanRules(diffs []TraceSpanDiff, rules []compiledTraceRule) {
	for i := range diffs {
		diff := &diffs[i]
		if diff.Dropped {
			continue
		}
		cur := *diff.After
		dropped := false
		reason := diff.Reason
		changes := diff.Changes

		for _, cr := range rules {
			r := cr.rule
			switch r.Type {
			case TraceRuleDropSpan:
				if spanMatches(cur, cr) {
					dropped = true
					reason = "matched drop_span rule"
				}
			case TraceRuleKeepSpan:
				if !spanMatches(cur, cr) {
					dropped = true
					reason = "excluded by keep_span rule"
				}
			case TraceRuleSetAttribute:
				if !spanMatches(cur, cr) {
					continue
				}
				if cur.Attributes == nil {
					cur.Attributes = map[string]any{}
				}
				cur.Attributes[r.Key] = r.Value
				changes = append(changes, fmt.Sprintf("set %s=%q", r.Key, r.Value))
			case TraceRuleRemoveAttribute:
				if !spanMatches(cur, cr) {
					continue
				}
				if _, ok := cur.Attributes[r.Key]; ok {
					delete(cur.Attributes, r.Key)
					changes = append(changes, fmt.Sprintf("removed %s", r.Key))
				}
			case TraceRuleRenameAttribute:
				if !spanMatches(cur, cr) {
					continue
				}
				if val, ok := cur.Attributes[r.Key]; ok {
					delete(cur.Attributes, r.Key)
					if cur.Attributes == nil {
						cur.Attributes = map[string]any{}
					}
					cur.Attributes[r.Target] = val
					changes = append(changes, fmt.Sprintf("renamed %s -> %s", r.Key, r.Target))
				}
			case TraceRuleRedactAttribute:
				if !spanMatches(cur, cr) {
					continue
				}
				if _, ok := cur.Attributes[r.Key]; ok {
					cur.Attributes[r.Key] = "[REDACTED]"
					changes = append(changes, fmt.Sprintf("redacted %s", r.Key))
				}
			}
			if dropped {
				break
			}
		}

		if len(cur.Attributes) == 0 {
			cur.Attributes = nil
		}
		diff.Dropped, diff.Reason = dropped, reason
		if dropped {
			diff.After, diff.Changes = nil, nil
			continue
		}
		diff.After, diff.Changes = &cur, changes
	}
}

// sampleTraces applies the tail_sample rules to the spans that are left. Like the
// tail_sampling processor, it keeps or drops whole traces, and one match is enough.
func sampleTraces(diffs []TraceSpanDiff, rules []TraceProcessingRule) {
	var policies []TraceProcessingRule
	for _, r := range rules {
		if r.Type == TraceRuleTailSample {
			policies = append(policies, r)
		}
	}
	traces := map[string][]int{}
	for i, diff := range diffs {
		if diff.Dropped {
			continue
		}
		key := "trace:" + diff.After.TraceID
		if diff.After.TraceID == "" {
			key = fmt.Sprintf("span:%d", i)
		}
		traces[key] = append(traces[key], i)
	}
	for _, members := range traces {
		spans := make([]TraceSampleSpan, len(members))
		for i, member := range members {
			spans[i] = *diffs[member].After
		}
		reason, kept := sampleTrace(spans, policies)
		for _, member := range members {
			diffs[member].Reason = reason
			if !kept {
				diffs[member].Dropped = true
				diffs[member].After, diffs[member].Changes = nil, nil
			}
		}
	}
}

func sampleTrace(spans []TraceSampleSpan, policies []TraceProcessingRule) (string, bool) {
	hasError := false
	start, end := spans[0].Timestamp, spans[0].Timestamp
	for _, span := range spans {
		hasError = hasError || strings.EqualFold(span.StatusCode, "ERROR")
		if span.Timestamp.Before(start) {
			start = span.Timestamp
		}
		if spanEnd := span.Timestamp.Add(time.Duration(span.DurationMs * float64(time.Millisecond))); spanEnd.After(end) {
			end = spanEnd
		}
	}
	durationMs := float64(end.Sub(start)) / float64(time.Millisecond)
	for _, p := range policies {
		switch {
		case p.KeepErrors && hasError:
			return "kept: trace with an error", true
		case p.MinDurationMs > 0 && durationMs >= float64(latencyThresholdMs(p)):
			return fmt.Sprintf("kept: slow trace (>= %d ms)", latencyThresholdMs(p)), true
		case p.SamplePercent > 0 && inTraceSample(spans[0].TraceID, p.SamplePercent):
			return fmt.Sprintf("kept: sampled (%g%%)", p.SamplePercent), true
		}
	}
	return "dropped by tail_sample", false
}

// latencyThresholdMs rounds up, because collectors only take whole milliseconds.
func latencyThresholdMs(r TraceProcessingRule) int64 {
	return int64(math.Ceil(r.MinDurationMs))
}

// spanCondition is the OTTL form of spanMatches. Empty when the rule covers every span.
func spanCondition(r TraceProcessingRule, prefix string) string {
	var parts []string
	if r.Service != "" {
		parts = append(parts, fmt.Sprintf(`resource.attributes["service.name"] == %q`, r.Service))
	}
	if r.NameMatch != "" {
		parts = append(parts, fmt.Sprintf(`IsMatch(%sname, %q)`, prefix, r.NameMatch))
	}
	if attribute := r.ottl(prefix); attribute != "" {
		parts = append(parts, attribute)
	}
	return strings.Join(parts, " and ")
}

// TraceRuleProcessors returns the collector processors that do what the rules say, in the
// order in which they must run.
func TraceRuleProcessors(rules []TraceProcessingRule) []NamedProcessor {
	before, hasTailSample := splitAtSample(rules)
	processors := spanRuleProcessors(rules[:before], "")
	if !hasTailSample {
		return processors
	}
	processors = append(processors, NamedProcessor{
		Name:   "tail_sampling",
		Config: map[string]any{"policies": tailSamplePolicies(rules)},
	})
	return append(processors, spanRuleProcessors(rules[before:], "_sampled")...)
}

func tailSamplePolicies(rules []TraceProcessingRule) []map[string]any {
	var policies []map[string]any
	for i, r := range rules {
		if r.Type != TraceRuleTailSample {
			continue
		}
		if r.KeepErrors {
			policies = append(policies, map[string]any{
				"name":        fmt.Sprintf("errors-%d", i+1),
				"type":        "status_code",
				"status_code": map[string]any{"status_codes": []string{"ERROR"}},
			})
		}
		if r.MinDurationMs > 0 {
			policies = append(policies, map[string]any{
				"name":    fmt.Sprintf("slow-%d", i+1),
				"type":    "latency",
				"latency": map[string]any{"threshold_ms": latencyThresholdMs(r)},
			})
		}
		if r.SamplePercent > 0 {
			policies = append(policies, map[string]any{
				"name":          fmt.Sprintf("sample-%d", i+1),
				"type":          "probabilistic",
				"probabilistic": map[string]any{"sampling_percentage": r.SamplePercent},
			})
		}
	}
	return policies
}

// spanRuleProcessors leaves out tail_sample rules.
func spanRuleProcessors(rules []TraceProcessingRule, suffix string) []NamedProcessor {
	var filterConds []string
	var statements []string

	edit := func(statement string, conditions ...string) {
		conditions = slices.DeleteFunc(conditions, func(c string) bool { return c == "" })
		if len(conditions) > 0 {
			statement += " where " + strings.Join(conditions, " and ")
		}
		statements = append(statements, EscapeCollectorDollar(statement))
	}
	for _, r := range rules {
		attribute := fmt.Sprintf("span.attributes[%q]", r.Key)
		scope := spanCondition(r, "span.")
		switch r.Type {
		case TraceRuleDropSpan, TraceRuleKeepSpan:
			expr := EscapeCollectorDollar(spanCondition(r, ""))
			if r.Type == TraceRuleKeepSpan {
				expr = "not (" + expr + ")"
			}
			filterConds = append(filterConds, expr)
		case TraceRuleSetAttribute:
			edit(fmt.Sprintf("set(%s, %q)", attribute, r.Value), scope)
		case TraceRuleRemoveAttribute:
			edit(fmt.Sprintf("delete_key(span.attributes, %q)", r.Key), scope)
		case TraceRuleRenameAttribute:
			if r.Key == r.Target {
				continue
			}
			edit(fmt.Sprintf("set(span.attributes[%q], %s)", r.Target, attribute), attribute+" != nil", scope)
			edit(fmt.Sprintf("delete_key(span.attributes, %q)", r.Key), scope)
		case TraceRuleRedactAttribute:
			edit(fmt.Sprintf("set(%s, %q)", attribute, "[REDACTED]"), attribute+" != nil", scope)
		}
	}

	return append(
		filterProcessor("filter/traces"+suffix, "traces", "span", filterConds),
		transformProcessor("transform/traces"+suffix, "trace_statements", statements)...,
	)
}

func cloneMetricSample(s MetricSample) MetricSample {
	cp := s
	if s.Labels != nil {
		cp.Labels = make(map[string]string, len(s.Labels))
		for k, v := range s.Labels {
			cp.Labels[k] = v
		}
	}
	return cp
}

func cloneTraceSpan(s TraceSampleSpan) TraceSampleSpan {
	cp := s
	if s.Attributes != nil {
		cp.Attributes = make(map[string]any, len(s.Attributes))
		for k, v := range s.Attributes {
			cp.Attributes[k] = v
		}
	}
	return cp
}

func metricSeriesKey(s MetricSample) string {
	if len(s.Labels) == 0 {
		return s.Name
	}
	keys := make([]string, 0, len(s.Labels))
	for k := range s.Labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(s.Name)
	for _, k := range keys {
		b.WriteByte(0)
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(s.Labels[k])
	}
	return b.String()
}

// inTraceSample decides like the probabilistic policy of the tail_sampling processor.
func inTraceSample(traceID string, percent float64) bool {
	id, err := hex.DecodeString(traceID)
	if err != nil {
		id = []byte(traceID)
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte("default-hash-seed"))
	_, _ = h.Write(id)
	threshold, _ := new(big.Float).Mul(new(big.Float).SetUint64(math.MaxUint64), big.NewFloat(percent/100)).Uint64()
	return h.Sum64() <= threshold
}
