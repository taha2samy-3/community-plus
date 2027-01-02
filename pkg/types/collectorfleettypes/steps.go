package collectorfleettypes

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/elastic/go-grok"
)

const (
	StepParse             = "parse"
	StepSeverity          = "severity"
	StepSeverityFilter    = "severity_filter"
	StepTime              = "time"
	StepTrace             = "trace"
	StepSet               = "set"
	StepMap               = "map"
	StepRename            = "rename"
	StepRemove            = "remove"
	StepDeleteEmpty       = "delete_empty"
	StepMask              = "mask"
	StepDedup             = "dedup"
	StepDrop              = "drop"
	StepKeep              = "keep"
	StepSample            = "sample"
	StepRenameMetric      = "rename_metric"
	StepCumulativeToDelta = "cumulative_to_delta"
	StepLogsToMetrics     = "logs_to_metrics"

	ParseFormatJSON     = "json"
	ParseFormatRegex    = "regex"
	ParseFormatKeyValue = "key_value"
	ParseFormatGrok     = "grok"
	ParseFormatCSV      = "csv"
	ParseFormatXML      = "xml"

	defaultDedupInterval  = "30s"
	defaultDedupCountAttr = "dedup_count"
	minDedupInterval      = time.Second
	maxDedupInterval      = 10 * time.Minute

	// What happens to a field that already has a value, or has none.
	SetAlways  = "replace"
	SetMissing = "keep"
	SetExists  = "only"

	MaskWithText = "text"
	MaskWithHash = "hash"

	maxStepRows = 100
)

var metricNamePattern = regexp.MustCompile(`^[a-zA-Z_:][a-zA-Z0-9_.:]{0,127}$`)

var stepSignals = map[string][]string{
	StepParse:             {PipelineSignalLogs},
	StepSeverity:          {PipelineSignalLogs},
	StepSeverityFilter:    {PipelineSignalLogs},
	StepTime:              {PipelineSignalLogs},
	StepTrace:             {PipelineSignalLogs},
	StepSet:               {PipelineSignalLogs, PipelineSignalTraces, PipelineSignalMetrics},
	StepMap:               {PipelineSignalLogs, PipelineSignalTraces, PipelineSignalMetrics},
	StepRename:            {PipelineSignalLogs, PipelineSignalTraces, PipelineSignalMetrics},
	StepRemove:            {PipelineSignalLogs, PipelineSignalTraces, PipelineSignalMetrics},
	StepDeleteEmpty:       {PipelineSignalLogs, PipelineSignalTraces, PipelineSignalMetrics},
	StepMask:              {PipelineSignalLogs, PipelineSignalTraces},
	StepDedup:             {PipelineSignalLogs},
	StepDrop:              {PipelineSignalLogs, PipelineSignalTraces, PipelineSignalMetrics},
	StepKeep:              {PipelineSignalLogs, PipelineSignalTraces, PipelineSignalMetrics},
	StepSample:            {PipelineSignalLogs, PipelineSignalTraces},
	StepRenameMetric:      {PipelineSignalMetrics},
	StepCumulativeToDelta: {PipelineSignalMetrics},
	StepLogsToMetrics:     {PipelineSignalLogs},
}

var combineFunctions = []string{"sum", "mean", "max", "min"}

// PipelineStep is one action of a pipeline. Type tells which of the other fields it uses.
type PipelineStep struct {
	Type     string `json:"type" required:"true" enum:"parse,severity,severity_filter,time,trace,set,map,rename,remove,delete_empty,mask,dedup,drop,keep,sample,rename_metric,cumulative_to_delta,logs_to_metrics"`
	Note     string `json:"note,omitempty"`
	Disabled bool   `json:"disabled,omitempty"`
	// Where is a condition in the language of the Explorer. For drop and keep it chooses the
	// data, and for the others it limits the step.
	Where string `json:"where,omitempty"`

	// Format of a parse step: json, regex, grok, key_value, csv or xml. Of a time step: auto,
	// iso8601, unix, unix_ms, unix_us, unix_ns or a layout with the directives of strptime.
	Format string `json:"format,omitempty"`
	// From is the field that parse, severity, time and map read. Parse reads the body without it.
	From string `json:"from,omitempty"`
	// Pattern is the regex or grok pattern of a parse step, or the names of more fields of a
	// remove step.
	Pattern string `json:"pattern,omitempty"`
	// Prefix goes before the names of the attributes that parse creates.
	Prefix string `json:"prefix,omitempty"`
	// KeepExisting makes parse leave attributes alone that already have a value.
	KeepExisting bool `json:"keepExisting,omitempty"`
	// CSVHeaders names the columns of a csv parse step, separated by CSVDelimiter ("," when empty).
	CSVHeaders   []string `json:"csvHeaders,omitempty"`
	CSVDelimiter string   `json:"csvDelimiter,omitempty"`

	// SeverityFilter drops logs below MinSeverity unless KeepWhere matches.
	MinSeverity string `json:"minSeverity,omitempty" enum:"DEBUG,INFO,WARN,ERROR,FATAL"`
	KeepWhere   string `json:"keepWhere,omitempty"`

	// Timezone is for times that do not have one, such as Africa/Cairo. UTC when it is empty.
	Timezone string `json:"timezone,omitempty"`

	// The fields that a trace step reads, in hexadecimal, to link the log to its span.
	TraceIDFrom    string `json:"traceIdFrom,omitempty"`
	SpanIDFrom     string `json:"spanIdFrom,omitempty"`
	TraceFlagsFrom string `json:"traceFlagsFrom,omitempty"`

	Fields []StepField `json:"fields,omitempty"`

	// Map: To gets the value of From, changed by Values. Else is for values that are not listed:
	// without it, To stays as it is, or gets the value of From when Values is empty.
	To         string      `json:"to,omitempty"`
	Values     []StepValue `json:"values,omitempty"`
	Else       *string     `json:"else,omitempty"`
	RemoveFrom bool        `json:"removeFrom,omitempty"`

	// OnlyListed makes remove keep the fields, and those that Pattern matches, and remove all
	// other attributes. IncludeResource makes it remove fields of the resource too.
	OnlyListed      bool `json:"onlyListed,omitempty"`
	IncludeResource bool `json:"includeResource,omitempty"`
	// Combine is how remove joins the series that become equal: sum, mean, max or min.
	Combine string `json:"combine,omitempty" enum:"sum,mean,max,min"`

	// Mask: which data to hide, and what goes in its place.
	Data       []string `json:"data,omitempty"`
	Patterns   []string `json:"patterns,omitempty"`
	SkipFields []string `json:"skipFields,omitempty"`
	MaskWith   string   `json:"maskWith,omitempty" enum:"text,hash"`

	// Dedup collapses identical logs within Interval and writes the count to LogCountAttribute.
	Interval          string   `json:"interval,omitempty"`
	LogCountAttribute string   `json:"logCountAttribute,omitempty"`
	ExcludeFields     []string `json:"excludeFields,omitempty"`

	// CumulativeToDelta converts cumulative counters and histograms to delta temporality.
	IncludeMetrics []string `json:"includeMetrics,omitempty"`
	ExcludeMetrics []string `json:"excludeMetrics,omitempty"`
	MaxStaleness   string   `json:"maxStaleness,omitempty"`

	// LogsToMetrics extracts a counter metric via the count connector before later steps run.
	MetricName  string   `json:"metricName,omitempty"`
	Description string   `json:"description,omitempty"`
	GroupBy     []string `json:"groupBy,omitempty"`

	// Sample: the first rule that matches decides, and Percent is for everything else.
	Rules   []SampleRule `json:"rules,omitempty"`
	Percent *float64     `json:"percent,omitempty"`
	// MaxSpansPerSecond limits each rule in each collector. 0 is no limit.
	MaxSpansPerSecond int64 `json:"maxSpansPerSecond,omitempty"`
	// CountRequests measures the spans before they are sampled, as metrics.
	CountRequests bool `json:"countRequests,omitempty"`
}

// StepField is a row of set (To gets Value or From), rename (From becomes To) or remove (From).
type StepField struct {
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
	// Value is a fixed value of type ValueType: string, number or bool. String when it is empty.
	Value     string `json:"value,omitempty"`
	ValueType string `json:"valueType,omitempty" enum:"string,number,bool"`
	// IfExists is replace, keep or only. Replace when it is empty.
	IfExists string `json:"ifExists,omitempty" enum:"replace,keep,only"`
}

type StepValue struct {
	From []string `json:"from"`
	To   string   `json:"to"`
}

type SampleRule struct {
	Where   string  `json:"where"`
	Percent float64 `json:"percent"`
}

// PipelineSpec is what a pipeline does: steps for the data that the filter chooses.
type PipelineSpec struct {
	Filter string         `json:"filter,omitempty"`
	Steps  []PipelineStep `json:"steps"`
}

type compiledPipeline struct {
	id     string
	signal string
	filter *Filter
	steps  []compiledStep
	// marked tells that the result of the filter is put on the data before the first step,
	// because a step can change what the filter reads.
	marked bool
}

type compiledStep struct {
	PipelineStep
	// number counts from 1, with the steps that are turned off.
	number int
	// salt differs between steps. With the same one, all samplers would keep the same traces.
	salt  string
	where *Filter

	from             FieldRef
	layouts          []timeLayout
	links            []traceLink
	grok             *grok.Grok
	csvDelim         rune
	dropWhere        *Filter
	dedupInterval    time.Duration
	dedupCountAttr   string
	dedupExclude     []FieldRef
	dedupOTelExclude []string
	groupByFields    []string
	fields           []compiledField
	re               *regexp.Regexp
	maskRe           []*regexp.Regexp
	keyRe            *regexp.Regexp
	rules            []compiledSample
	rest             float64
	// kept are the names that remove leaves, in the record and in the resource.
	kept map[bool]*regexp.Regexp
	// resourceOnly means that the filter and the condition only read the resource.
	resourceOnly bool
}

// compiledField is a change: what from has, or value, goes to to. Each part can be missing.
type compiledField struct {
	StepField
	from, to FieldRef
	value    any
	erase    bool
	// inResource changes the resource itself. Without it, a new value for the resource moves
	// the record to another one.
	inResource bool
}

func (f compiledField) moves() bool {
	return f.to.Place == placeResource && !f.inResource
}

type compiledSample struct {
	where   *Filter
	percent float64
}

// compilePipeline refuses what a collector could not run.
func compilePipeline(signal, id string, spec PipelineSpec) (*compiledPipeline, error) {
	if len(spec.Steps) > maxPipelineSteps {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "a pipeline can have at most %d steps", maxPipelineSteps)
	}
	filter, err := ParseFilter(signal, spec.Filter)
	if err != nil {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "filter: %v", err)
	}
	if err := refuseTraceDuration(filter); err != nil {
		return nil, err
	}
	// Only a transform can read the fields of the body, so its result is needed for all steps.
	out := &compiledPipeline{id: id, signal: signal, filter: filter, marked: filter.readsBody()}
	var written []FieldRef
	for i, step := range spec.Steps {
		compiled, err := compileStep(signal, step, filter)
		if err != nil {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "step %d: %v", i+1, err)
		}
		if step.Disabled {
			continue
		}
		compiled.number = i + 1
		compiled.salt = fmt.Sprintf("%s_%d", out.shortID(), compiled.number)
		if (step.Type == StepRenameMetric || step.Type == StepCumulativeToDelta) && filter.reads(written) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "step %d: an earlier step changes what the filter of the pipeline reads, so place %s before it", i+1, step.Type)
		}
		if filter.reads(written) || compiled.writesAnything() && len(filter.fields()) > 0 && i < len(spec.Steps)-1 {
			out.marked = true
		}
		written = append(written, compiled.writes()...)
		out.steps = append(out.steps, *compiled)
	}
	return out, nil
}

func refuseTraceDuration(f *Filter) error {
	if f.readsOnly(func(field FieldRef) bool { return field.Name != TraceDurationField }) {
		return nil
	}
	return errors.NewInvalidInputf(errors.CodeInvalidInput, "only the rules of a sample step can use %s", TraceDurationField)
}

func compileStep(signal string, step PipelineStep, filter *Filter) (*compiledStep, error) {
	invalid := func(format string, args ...any) error {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, format, args...)
	}
	signals, ok := stepSignals[step.Type]
	if !ok {
		return nil, invalid("there is no step of type %q", step.Type)
	}
	if !slices.Contains(signals, signal) {
		return nil, invalid("a %s step does not work on %s", step.Type, signal)
	}
	texts := []string{
		step.Pattern, step.Prefix, step.Format, step.Timezone, step.Combine,
		step.CSVDelimiter, step.MinSeverity, step.KeepWhere, step.Interval,
		step.LogCountAttribute, step.MaxStaleness, step.MetricName, step.Description,
	}
	texts = slices.Concat(texts, step.Patterns, step.SkipFields, step.CSVHeaders, step.ExcludeFields, step.IncludeMetrics, step.ExcludeMetrics, step.GroupBy)
	for _, field := range step.Fields {
		texts = append(texts, field.Value)
	}
	for _, value := range step.Values {
		texts = append(append(texts, value.To), value.From...)
	}
	if step.Else != nil {
		texts = append(texts, *step.Else)
	}
	if slices.ContainsFunc(texts, containsExpansion) {
		return nil, invalid("variable expansion syntax (${...}) is not allowed")
	}
	if len(step.Fields) > maxStepRows || len(step.Values) > maxStepRows || len(step.Rules) > maxStepRows || len(step.Patterns) > maxStepRows ||
		len(step.CSVHeaders) > maxStepRows || len(step.ExcludeFields) > maxStepRows || len(step.IncludeMetrics) > maxStepRows ||
		len(step.ExcludeMetrics) > maxStepRows || len(step.GroupBy) > maxStepRows {
		return nil, invalid("a step can have at most %d rows", maxStepRows)
	}
	out := &compiledStep{PipelineStep: step}
	var err error
	if out.where, err = ParseFilter(signal, step.Where); err != nil {
		return nil, err
	}
	if err := refuseTraceDuration(out.where); err != nil {
		return nil, err
	}
	out.resourceOnly = joinFilters(opAnd, filter, out.where).readsOnly(FieldRef.isResource)
	write := func(text string) (FieldRef, error) {
		field, err := ParseField(signal, text)
		if err != nil {
			return field, err
		}
		field = field.owned()
		if field.Place == placeTop && signal == PipelineSignalLogs && slices.Contains([]string{"trace_id", "span_id"}, field.Name) {
			return field, invalid("use a trace step to change %s", field)
		}
		if field.Place == placeBody || field.Place == placeTop && !slices.Contains([]string{"body", "severity_text", "name"}, field.Name) {
			return field, invalid("%s cannot be changed", field)
		}
		if field.Name == clusterNameAttribute && field.Place == placeResource {
			return field, invalid("%s is set from the name of the cluster", field)
		}
		return field, nil
	}
	erase := func(text string) (FieldRef, error) {
		field, err := write(text)
		if err != nil {
			return field, err
		}
		if field.Place == placeTop {
			return field, invalid("%s cannot be removed", field)
		}
		if field.Place == placeResource && !out.resourceOnly {
			return field, invalid("%s belongs to all data of its resource, so it can only be removed when the filter and the condition of this step use fields of the resource", field)
		}
		return field, nil
	}
	add := func(field compiledField) {
		target := field.to
		if target == (FieldRef{}) {
			target = field.from
		}
		field.inResource = target.Place == placeResource && out.resourceOnly && (field.from == (FieldRef{}) || field.from.isResource())
		out.fields = append(out.fields, field)
	}
	if step.From != "" {
		if out.from, err = ParseField(signal, step.From); err != nil {
			return nil, err
		}
	}
	switch step.Type {
	case StepParse:
		if out.from == (FieldRef{}) {
			out.from = FieldRef{Place: placeTop, Name: "body"}
		}
		if out.from.isNumber() || out.from.Place == placeBody {
			return nil, invalid("parse cannot read %s", out.from)
		}
		switch step.Format {
		case ParseFormatJSON, ParseFormatKeyValue, ParseFormatXML:
		case ParseFormatCSV:
			out.csvDelim = ','
			if step.CSVDelimiter != "" {
				if utf8.RuneCountInString(step.CSVDelimiter) != 1 {
					return nil, invalid("csvDelimiter must be a single character")
				}
				r, _ := utf8.DecodeRuneInString(step.CSVDelimiter)
				if r == '\r' || r == '\n' || r == '"' {
					return nil, invalid("csvDelimiter cannot be a quote or newline")
				}
				out.csvDelim = r
			}
			if len(step.CSVHeaders) == 0 {
				return nil, invalid("enter the CSV column names")
			}
			headers := make([]string, 0, len(step.CSVHeaders))
			for _, h := range step.CSVHeaders {
				h = strings.TrimSpace(h)
				if h == "" {
					return nil, invalid("CSV column names cannot be empty")
				}
				if strings.ContainsRune(h, out.csvDelim) {
					return nil, invalid("CSV column name %q cannot contain the delimiter", h)
				}
				if slices.Contains(headers, h) {
					return nil, invalid("duplicate CSV column name %q", h)
				}
				headers = append(headers, h)
			}
			out.CSVHeaders = headers
		case ParseFormatRegex:
			if out.re, err = regexp.Compile(step.Pattern); err != nil {
				return nil, invalid("invalid regex: %v", err)
			}
			if !slices.ContainsFunc(out.re.SubexpNames(), func(name string) bool { return name != "" }) {
				return nil, invalid("name the parts to read, such as (?P<status>[0-9]+)")
			}
		case ParseFormatGrok:
			if out.grok, err = compileGrok(step.Pattern); err != nil {
				return nil, err
			}
		default:
			return nil, invalid("the format must be json, regex, grok, key_value, csv or xml")
		}
	case StepSeverity:
		if step.From == "" {
			return nil, invalid("choose the field that has the severity")
		}
		if len(step.Values) == 0 {
			return nil, invalid("choose which values belong to a severity")
		}
		for _, value := range step.Values {
			if _, ok := logSeverities[value.To]; !ok {
				return nil, invalid("severity %q must be TRACE, DEBUG, INFO, WARN, ERROR or FATAL", value.To)
			}
		}
		if step.Else != nil {
			if _, ok := logSeverities[*step.Else]; !ok {
				return nil, invalid("severity %q must be TRACE, DEBUG, INFO, WARN, ERROR or FATAL", *step.Else)
			}
		}
	case StepTime:
		if step.From == "" {
			return nil, invalid("choose the field that has the time")
		}
		if out.layouts, err = timeLayouts(step.Format, step.Timezone); err != nil {
			return nil, err
		}
	case StepTrace:
		if out.links, err = compileLinks(signal, step); err != nil {
			return nil, err
		}
	case StepMap:
		if step.From == "" || step.To == "" {
			return nil, invalid("choose the field to read and the one to write")
		}
		field := compiledField{from: out.from, erase: step.RemoveFrom}
		if field.to, err = write(step.To); err != nil {
			return nil, err
		}
		if step.RemoveFrom {
			if field.from, err = erase(step.From); err != nil {
				return nil, err
			}
		}
		add(field)
	case StepSet:
		for _, row := range step.Fields {
			field := compiledField{StepField: row}
			if field.to, err = write(row.To); err != nil {
				return nil, err
			}
			if row.From != "" && row.Value != "" {
				return nil, invalid("%s gets a fixed value or the one of a field, not both", field.to)
			}
			if row.From != "" {
				if field.from, err = ParseField(signal, row.From); err != nil {
					return nil, err
				}
			} else if field.value, err = typedValue(row); err != nil {
				return nil, err
			}
			if !slices.Contains([]string{"", SetAlways, SetMissing, SetExists}, row.IfExists) {
				return nil, invalid("ifExists must be replace, keep or only")
			}
			add(field)
		}
	case StepRename:
		for _, row := range step.Fields {
			field := compiledField{StepField: row, erase: true}
			if field.from, err = erase(row.From); err != nil {
				return nil, err
			}
			if field.to, err = write(row.To); err != nil {
				return nil, err
			}
			if field.to.Place == placeTop {
				return nil, invalid("use map for %s, because it cannot be renamed", field.to)
			}
			if field.from != field.to {
				add(field)
			}
		}
		if len(out.fields) == 0 {
			return nil, invalid("enter the old and the new name")
		}
	case StepRemove:
		for _, row := range step.Fields {
			check := erase
			if step.OnlyListed {
				check = func(text string) (FieldRef, error) { return ParseField(signal, text) }
			}
			field := compiledField{StepField: row, erase: true}
			if field.from, err = check(row.From); err != nil {
				return nil, err
			}
			add(field)
		}
		if step.Pattern != "" {
			if out.re, err = regexp.Compile(step.Pattern); err != nil {
				return nil, invalid("invalid regex: %v", err)
			}
		}
		if step.OnlyListed {
			out.kept = map[bool]*regexp.Regexp{}
			for _, inResource := range []bool{false, true} {
				if out.kept[inResource], err = regexp.Compile(out.keptPattern(inResource)); err != nil {
					return nil, invalid("invalid regex: %v", err)
				}
			}
		}
		if len(out.fields) == 0 && out.re == nil {
			return nil, invalid("add a field")
		}
		if step.IncludeResource && !out.resourceOnly {
			return nil, invalid("fields of the resource can only be removed when the filter and the condition of this step use fields of the resource")
		}
		if step.Combine != "" {
			if signal != PipelineSignalMetrics || !slices.Contains(combineFunctions, step.Combine) {
				return nil, invalid("series can be combined with sum, mean, max or min")
			}
			if step.IncludeResource || !step.OnlyListed && slices.ContainsFunc(out.fields, func(f compiledField) bool { return f.from.Place == placeResource }) {
				return nil, invalid("labels of the resource, such as k8s.pod.name, cannot be combined, because their series arrive apart")
			}
		}
	case StepRenameMetric:
		if !joinFilters(opAnd, filter, out.where).readsOnly(func(f FieldRef) bool { return f.isResource() || f.isMetricName() }) {
			return nil, invalid("a metric has one name for all its series, so the filter and the condition of this step can only use metric_name and fields of the resource")
		}
		for _, row := range step.Fields {
			if strings.TrimSpace(row.From) == "" || strings.TrimSpace(row.To) == "" {
				return nil, invalid("enter the old and the new name")
			}
			if containsExpansion(row.From) || containsExpansion(row.To) {
				return nil, invalid("variable expansion syntax (${...}) is not allowed")
			}
			out.fields = append(out.fields, compiledField{StepField: row})
		}
	case StepMask:
		if err := out.compileMask(signal); err != nil {
			return nil, err
		}
	case StepDrop:
		if out.where == nil && filter == nil {
			return nil, invalid("choose what to drop, because this would drop everything")
		}
	case StepKeep:
		if out.where == nil {
			return nil, invalid("choose what to keep")
		}
	case StepSample:
		if err := out.compileSample(signal); err != nil {
			return nil, err
		}
	case StepSeverityFilter:
		minNum, ok := logSeverities[step.MinSeverity]
		if !ok || minNum <= logSeverities["TRACE"] {
			return nil, invalid("minSeverity must be DEBUG, INFO, WARN, ERROR or FATAL")
		}
		var lower []string
		for _, name := range severityNames {
			if logSeverities[name] < minNum {
				lower = append(lower, name)
			}
		}
		belowExpr := fmt.Sprintf("severity_number < %d OR (NOT severity_number >= 1 AND (NOT severity_text EXISTS OR severity_text REGEXP '(?i)^(%s)$'))", minNum, strings.Join(lower, "|"))
		belowFilter, parseErr := ParseFilter(signal, belowExpr)
		if parseErr != nil {
			return nil, parseErr
		}
		keepFilter, parseErr := ParseFilter(signal, step.KeepWhere)
		if parseErr != nil {
			return nil, invalid("keepWhere: %v", parseErr)
		}
		if err := refuseTraceDuration(keepFilter); err != nil {
			return nil, err
		}
		if keepFilter != nil {
			belowFilter = joinFilters(opAnd, belowFilter, notFilter(keepFilter))
		}
		out.dropWhere = joinFilters(opAnd, out.where, belowFilter)
	case StepDeleteEmpty:
		if step.OnlyListed {
			return nil, invalid("onlyListed is not supported for delete_empty")
		}
		if step.Pattern != "" {
			return nil, invalid("pattern is not supported for delete_empty")
		}
		if step.Combine != "" {
			return nil, invalid("combine is not supported for delete_empty")
		}
		for _, row := range step.Fields {
			field := compiledField{StepField: row, erase: true}
			if field.from, err = erase(row.From); err != nil {
				return nil, err
			}
			add(field)
		}
		if len(out.fields) == 0 {
			return nil, invalid("add a field")
		}
	case StepDedup:
		intervalText := strings.TrimSpace(step.Interval)
		if intervalText == "" {
			intervalText = defaultDedupInterval
		}
		dur, durErr := time.ParseDuration(intervalText)
		if durErr != nil || dur < minDedupInterval || dur > maxDedupInterval {
			return nil, invalid("interval must be a duration between 1s and 10m, such as 30s")
		}
		out.Interval = intervalText
		out.dedupInterval = dur

		countAttr := strings.TrimSpace(step.LogCountAttribute)
		if countAttr == "" {
			countAttr = defaultDedupCountAttr
		}
		countField, fieldErr := write("attribute." + countAttr)
		if fieldErr != nil || countField.Place != placeAttribute {
			return nil, invalid("logCountAttribute must be a valid attribute name")
		}
		out.dedupCountAttr = countField.Name
		out.LogCountAttribute = countField.Name

		if tz := strings.TrimSpace(step.Timezone); tz != "" {
			if _, tzErr := time.LoadLocation(tz); tzErr != nil {
				return nil, invalid("invalid timezone %q", tz)
			}
			out.Timezone = tz
		}
		for _, raw := range step.ExcludeFields {
			f, fErr := ParseField(signal, raw)
			if fErr != nil {
				return nil, fErr
			}
			if f.Place == placeTop || f.Place == placeResource {
				return nil, invalid("%s cannot be excluded from deduplication; only attributes and body fields can", f)
			}
			var otelKey string
			if f.Place == placeBody {
				otelKey = "body." + f.Name
			} else {
				f.Place = placeAttribute
				otelKey = "attributes." + strings.ReplaceAll(f.Name, ".", `\.`)
			}
			if slices.Contains(out.dedupOTelExclude, otelKey) {
				continue
			}
			out.dedupExclude = append(out.dedupExclude, f)
			out.dedupOTelExclude = append(out.dedupOTelExclude, otelKey)
		}
	case StepCumulativeToDelta:
		if filter != nil || out.where != nil {
			return nil, invalid("cumulative_to_delta applies to whole metrics by name; use includeMetrics or excludeMetrics instead of a filter or condition")
		}
		if staleness := strings.TrimSpace(step.MaxStaleness); staleness != "" {
			dur, durErr := time.ParseDuration(staleness)
			if durErr != nil || dur < 0 {
				return nil, invalid("maxStaleness must be a valid duration such as 1h")
			}
			out.MaxStaleness = staleness
		}
		cleanMetrics := func(names []string) ([]string, error) {
			var cleaned []string
			for _, raw := range names {
				name := strings.TrimSpace(raw)
				if name == "" {
					return nil, invalid("metric names cannot be empty")
				}
				if !slices.Contains(cleaned, name) {
					cleaned = append(cleaned, name)
				}
			}
			return cleaned, nil
		}
		if out.IncludeMetrics, err = cleanMetrics(step.IncludeMetrics); err != nil {
			return nil, err
		}
		if out.ExcludeMetrics, err = cleanMetrics(step.ExcludeMetrics); err != nil {
			return nil, err
		}
	case StepLogsToMetrics:
		metricName := strings.TrimSpace(step.MetricName)
		if !metricNamePattern.MatchString(metricName) {
			return nil, invalid("enter a valid metric name such as log.error.count")
		}
		out.MetricName = metricName
		out.Description = strings.TrimSpace(step.Description)
		for _, raw := range step.GroupBy {
			f, fErr := ParseField(signal, raw)
			if fErr != nil {
				return nil, fErr
			}
			if f.Place == placeTop || f.Place == placeBody {
				return nil, invalid("%s cannot be used in groupBy; parse or copy it into an attribute first", f)
			}
			if !slices.Contains(out.groupByFields, f.Name) {
				out.groupByFields = append(out.groupByFields, f.Name)
			}
		}
	}
	if slices.Contains([]string{StepSet, StepRename, StepRenameMetric}, step.Type) && len(out.fields) == 0 {
		return nil, invalid("add a field")
	}
	return out, nil
}

func typedValue(row StepField) (any, error) {
	switch row.ValueType {
	case "", "string":
		return row.Value, nil
	case "number":
		number, err := strconv.ParseFloat(row.Value, 64)
		if err != nil || !numberRe.MatchString(row.Value) || math.Abs(number) > maxExactNumber {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "%q is not a number", row.Value)
		}
		return number, nil
	case "bool":
		if row.Value != "true" && row.Value != "false" {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "%q must be true or false", row.Value)
		}
		return row.Value == "true", nil
	}
	return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "valueType must be string, number or bool")
}

// Larger whole numbers are not exact.
const maxExactNumber = 1 << 53

func (s *compiledStep) compileSample(signal string) error {
	invalid := func(format string, args ...any) error {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, format, args...)
	}
	s.rest = 100
	if s.Percent != nil {
		s.rest = *s.Percent
	}
	percents := []float64{s.rest}
	split := 0
	for _, rule := range s.Rules {
		where, err := ParseFilter(signal, rule.Where)
		if err != nil {
			return err
		}
		if where == nil {
			return invalid("every sample rule needs a condition")
		}
		if signal == PipelineSignalTraces {
			spans, minMs, err := splitTraceRule(where)
			if err != nil {
				return err
			}
			if spans != nil && minMs > 0 {
				split++
			}
		}
		s.rules = append(s.rules, compiledSample{where: where, percent: rule.Percent})
		percents = append(percents, rule.Percent)
	}
	if slices.ContainsFunc(percents, func(p float64) bool { return !(p >= 0 && p <= 100) }) {
		return invalid("a percentage must be between 0 and 100")
	}
	if !slices.ContainsFunc(percents, func(p float64) bool { return p < 100 }) && s.MaxSpansPerSecond == 0 {
		return invalid("this keeps everything, so choose a percentage below 100")
	}
	if s.where != nil {
		return invalid("use the rules of the step instead of a condition")
	}
	if signal != PipelineSignalTraces && (s.MaxSpansPerSecond != 0 || s.CountRequests) {
		return invalid("only traces have a limit of spans and a count of requests")
	}
	if split > maxSplitTraceRules || split > 0 && s.MaxSpansPerSecond > 0 {
		return invalid("at most %d rules can join %s with another condition, and none when there is a limit of spans", maxSplitTraceRules, TraceDurationField)
	}
	if s.MaxSpansPerSecond < 0 {
		return invalid("maxSpansPerSecond cannot be negative")
	}
	return nil
}

// readsBody tells whether the OTTL of the step needs bodyStatements.
func (s *compiledStep) readsBody() bool {
	return s.where.readsBody() || s.dropWhere.readsBody() || s.from.Place == placeBody ||
		slices.ContainsFunc(s.links, func(link traceLink) bool { return link.from.Place == placeBody }) ||
		slices.ContainsFunc(s.fields, func(field compiledField) bool { return field.from.Place == placeBody }) ||
		slices.ContainsFunc(s.rules, func(rule compiledSample) bool { return rule.where.readsBody() })
}

// writes are the fields that the step can change, besides those that it only knows when it runs.
func (s *compiledStep) writes() []FieldRef {
	switch s.Type {
	case StepSeverity:
		return []FieldRef{{Place: placeTop, Name: "severity_text"}}
	case StepRenameMetric:
		return []FieldRef{{Place: placeTop, Name: "metric_name"}}
	case StepDedup:
		out := []FieldRef{{Place: placeAttribute, Name: s.dedupCountAttr}}
		for _, f := range s.dedupExclude {
			out = append(out, f)
		}
		return out
	}
	var out []FieldRef
	for _, link := range s.links {
		out = append(out, FieldRef{Place: placeTop, Name: link.name})
	}
	for _, field := range s.fields {
		if field.erase && !s.OnlyListed {
			out = append(out, field.from)
		}
		if field.to != (FieldRef{}) {
			out = append(out, field.to)
		}
	}
	return out
}

func (s *compiledStep) writesAnything() bool {
	return s.Type == StepParse || s.Type == StepMask || s.Type == StepRemove && s.re != nil || s.OnlyListed
}

func (p *compiledPipeline) marker() string {
	return clusterMarkerPrefix + p.shortID()
}

func (p *compiledPipeline) shortID() string {
	if len(p.id) <= 12 {
		if p.id == "" {
			return "draft"
		}
		return p.id
	}
	return p.id[len(p.id)-12:]
}

func percentOf(part, total float64) float64 {
	if total == 0 {
		return 0
	}
	return math.Round(part/total*1000) / 10
}

func joinOTTL(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(part string) bool { return part == "" }), " and ")
}

func ruleStatement(statement string, conditions ...string) string {
	if where := joinOTTL(conditions...); where != "" {
		statement += " where " + where
	}
	return statement
}

func notOTTL(condition string) string {
	return fmt.Sprintf("not (%s)", condition)
}
