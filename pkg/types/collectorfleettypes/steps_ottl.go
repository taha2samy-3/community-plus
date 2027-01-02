package collectorfleettypes

import (
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
	"gopkg.in/yaml.v3"
)

// NamedProcessor is one entry of the processors section of a collector config.
type NamedProcessor struct {
	Name   string
	Config map[string]any
	// Labels are extra resource attributes added to data from this receiver.
	Labels map[string]string
	// RemovesLabels tells that the labels of the cluster can be missing after this processor.
	RemovesLabels bool
	// CountBefore asks for a count of the spans that reach this processor.
	CountBefore bool
	// IsConnector tells that Name and Config belong to the connectors section and split logs to metrics.
	IsConnector bool
}

// Data that a step cannot handle must still arrive.
const stepErrorMode = "ignore"

const (
	dropMarker     = clusterMarkerPrefix + "drop"
	dedupMarker    = clusterMarkerPrefix + "dedup"
	countMarker    = clusterMarkerPrefix + "count"
	maskStash      = "signoz.unmasked"
	maskCluster    = "signoz.unmasked.cluster"
	combineStash   = "signoz.labels"
	ownStash       = "signoz.own."
	tailSampleWait = "30s"
)

type ottlTarget struct {
	signal, context, prefix, key string
}

var ottlTargets = map[string]ottlTarget{
	PipelineSignalLogs:    {signal: PipelineSignalLogs, context: "log", prefix: "log.", key: "log_statements"},
	PipelineSignalTraces:  {signal: PipelineSignalTraces, context: "span", prefix: "span.", key: "trace_statements"},
	PipelineSignalMetrics: {signal: PipelineSignalMetrics, context: "datapoint", prefix: "datapoint.", key: "metric_statements"},
}

type statementGroup struct {
	context    string
	statements []string
}

func (t ottlTarget) transform(name string, groups ...statementGroup) []NamedProcessor {
	var parts []any
	for _, group := range groups {
		if len(group.statements) == 0 {
			continue
		}
		escaped := make([]string, len(group.statements))
		for i, statement := range group.statements {
			escaped[i] = EscapeCollectorDollar(statement)
		}
		parts = append(parts, map[string]any{"context": group.context, "statements": escaped})
	}
	if len(parts) == 0 {
		return nil
	}
	return []NamedProcessor{{Name: "transform/" + name, Config: map[string]any{"error_mode": stepErrorMode, t.key: parts}}}
}

func (t ottlTarget) filter(name, condition string) []NamedProcessor {
	context := map[string]string{PipelineSignalLogs: "log_record", PipelineSignalTraces: "span", PipelineSignalMetrics: "datapoint"}[t.signal]
	return []NamedProcessor{{Name: "filter/" + name, Config: map[string]any{
		"error_mode": stepErrorMode,
		t.signal:     map[string]any{context: []string{EscapeCollectorDollar(condition)}},
	}}}
}

// processors run the steps in their order. Each step has its own, so that the numbers that a
// collector reports about a processor belong to one step.
func (p *compiledPipeline) processors() []NamedProcessor {
	if len(p.steps) == 0 {
		return nil
	}
	target := ottlTargets[p.signal]
	var out []NamedProcessor
	if p.marked {
		var statements []string
		if p.filter.readsBody() {
			statements = bodyStatements(target.prefix)
		}
		mark := []statementGroup{{target.context, append(statements,
			ruleStatement(fmt.Sprintf("set(%sattributes[%q], true)", target.prefix, p.marker()), p.filter.ottl(p.signal, target.prefix)),
		)}}
		if p.filter.readsOnly(FieldRef.isResource) {
			mark = append(mark, statementGroup{"resource", []string{
				ruleStatement(fmt.Sprintf("set(resource.attributes[%q], true)", p.marker()), p.filter.onResource().ottl(p.signal, "resource.")),
			}})
		}
		out = append(out, target.transform(p.shortID()+"_start", mark...)...)
	}
	for i := range p.steps {
		step := &p.steps[i]
		out = append(out, p.stepProcessors(step, target, fmt.Sprintf("%s_%d", p.shortID(), step.number))...)
	}
	if p.marked {
		unmark := []statementGroup{{target.context, []string{fmt.Sprintf("delete_key(%sattributes, %q)", target.prefix, p.marker())}}}
		if p.filter.readsOnly(FieldRef.isResource) {
			unmark = append(unmark, statementGroup{"resource", []string{fmt.Sprintf("delete_key(resource.attributes, %q)", p.marker())}})
		}
		out = append(out, target.transform(p.shortID()+"_end", unmark...)...)
	}
	return out
}

// chosen is the condition for the data of the pipeline. Empty when it is all data.
func (p *compiledPipeline) chosen(prefix string) string {
	if p.marked {
		return fmt.Sprintf("%sattributes[%q] == true", prefix, p.marker())
	}
	return p.filter.ottl(p.signal, prefix)
}

// condition is for a whole step.
func (p *compiledPipeline) condition(step *compiledStep, prefix string) string {
	return joinOTTL(p.chosen(prefix), step.where.ottl(p.signal, prefix))
}

// resourceCondition is only for a step with resourceOnly.
func (p *compiledPipeline) resourceCondition(step *compiledStep) string {
	chosen := p.filter.onResource().ottl(p.signal, "resource.")
	if p.marked {
		chosen = fmt.Sprintf("resource.attributes[%q] == true", p.marker())
	}
	return joinOTTL(chosen, step.where.onResource().ottl(p.signal, "resource."))
}

func (p *compiledPipeline) stepProcessors(step *compiledStep, target ottlTarget, name string) []NamedProcessor {
	switch step.Type {
	case StepDrop, StepKeep, StepSeverityFilter:
		filterExpr := step.where
		if step.Type == StepSeverityFilter {
			filterExpr = step.dropWhere
		}
		if step.readsBody() {
			where := filterExpr.ottl(p.signal, target.prefix)
			if step.Type == StepKeep {
				where = notOTTL(where)
			}
			mark := ruleStatement(fmt.Sprintf("set(%sattributes[%q], true)", target.prefix, dropMarker), p.chosen(target.prefix), where)
			return slices.Concat(
				target.transform(name+"_find", statementGroup{target.context, append(bodyStatements(target.prefix), mark)}),
				target.filter(name, fmt.Sprintf("attributes[%q] == true", dropMarker)),
			)
		}
		// The filter processor names fields without the prefix of their context.
		where := filterExpr.ottl(p.signal, "")
		if step.Type == StepKeep {
			where = notOTTL(where)
		}
		return target.filter(name, joinOTTL(p.chosen(""), where))
	case StepMask:
		return p.maskProcessors(step, target, name)
	case StepDedup:
		return p.dedupProcessors(step, target, name)
	case StepSample:
		if p.signal == PipelineSignalTraces {
			return p.traceSampler(step, name)
		}
		return p.logSampler(step, target, name)
	case StepRenameMetric:
		where := joinOTTL(p.filter.onResource().ottl(p.signal, "metric."), step.where.onResource().ottl(p.signal, "metric."))
		statements := []string{ruleStatement(`set(metric.cache["name"], metric.name)`, where)}
		for _, field := range step.fields {
			statements = append(statements, fmt.Sprintf(`set(metric.name, %q) where metric.cache["name"] == %q`, field.To, field.From))
		}
		return target.transform(name, statementGroup{"metric", statements})
	case StepCumulativeToDelta:
		cfg := map[string]any{}
		if step.MaxStaleness != "" {
			cfg["max_staleness"] = step.MaxStaleness
		}
		if len(step.IncludeMetrics) > 0 {
			cfg["include"] = map[string]any{"match_type": "strict", "metrics": escapeSlice(step.IncludeMetrics)}
		}
		if len(step.ExcludeMetrics) > 0 {
			cfg["exclude"] = map[string]any{"match_type": "strict", "metrics": escapeSlice(step.ExcludeMetrics)}
		}
		return []NamedProcessor{{Name: "cumulative_to_delta/" + name, Config: cfg}}
	case StepLogsToMetrics:
		return p.logsToMetricsProcessors(step, target, name)
	case StepRemove:
		if step.Combine != "" {
			return p.combineSeries(step, target, name)
		}
	}
	return p.edits(step, target, name)
}

// edits changes records, then the resource, and then moves records to another resource.
func (p *compiledPipeline) edits(step *compiledStep, target ottlTarget, name string) []NamedProcessor {
	record := ottlEdit{ottlTarget: target}
	resource := ottlEdit{ottlTarget: ottlTarget{signal: p.signal, context: "resource", prefix: "resource.", key: target.key}}
	if step.readsBody() {
		record.statements = bodyStatements(target.prefix)
	}
	record.begin(p.condition(step, target.prefix))
	if step.resourceOnly {
		resource.begin(p.resourceCondition(step))
	}
	var moved []string
	switch step.Type {
	case StepParse, StepSeverity, StepTime, StepTrace:
		record.run(step)
	default:
		var own, shared []compiledField
		for _, field := range step.fields {
			if field.inResource {
				shared = append(shared, field)
				continue
			}
			own = append(own, field)
			if field.erase && field.from.Place == placeResource {
				shared = append(shared, compiledField{from: field.from, erase: true})
			}
			if field.moves() && !slices.Contains(moved, field.to.Name) {
				moved = append(moved, field.to.Name)
			}
		}
		if step.OnlyListed || step.re != nil {
			record.keepOrRemove(step, p.marker())
			if step.IncludeResource {
				resource.keepOrRemove(step, p.marker())
			}
		}
		if !step.OnlyListed {
			if step.Type == StepDeleteEmpty {
				record.deleteEmpty(own)
				resource.deleteEmpty(shared)
			} else {
				record.change(step, own, moved)
				resource.change(step, shared, nil)
			}
		}
	}
	groups := []statementGroup{}
	for _, edit := range []ottlEdit{record, resource} {
		if edit.changes {
			groups = append(groups, statementGroup{edit.context, edit.statements})
		}
	}
	out := target.transform(name, groups...)
	for i := range out {
		out[i].RemovesLabels = step.OnlyListed && step.IncludeResource
	}
	if len(moved) == 0 {
		return out
	}
	var restore []string
	for _, key := range moved {
		restore = append(restore,
			fmt.Sprintf("set(%[1]sattributes[%[2]q], %[1]sattributes[%[3]q]) where %[1]sattributes[%[3]q] != nil", target.prefix, key, ownStash+key),
			fmt.Sprintf("delete_key(%sattributes, %q)", target.prefix, ownStash+key))
	}
	return slices.Concat(out,
		[]NamedProcessor{{Name: "groupbyattrs/" + name, Config: map[string]any{"keys": moved}}},
		target.transform(name+"_end", statementGroup{target.context, restore}))
}

type ottlEdit struct {
	ottlTarget
	where      string
	statements []string
	// changes tells that there is more than the condition.
	changes bool
}

// begin decides the condition once, because the first change can make it read something else.
func (e *ottlEdit) begin(where string) {
	if where == "" {
		return
	}
	e.statements = append(e.statements, ruleStatement(fmt.Sprintf("set(%s, true)", e.cache("on")), where))
	e.where = e.cache("on") + " == true"
}

func (e *ottlEdit) add(statement string, conditions ...string) {
	e.changes = true
	e.statements = append(e.statements, ruleStatement(statement, conditions...))
}

func (e *ottlEdit) cache(key string) string {
	return fmt.Sprintf("%scache[%q]", e.prefix, key)
}

// read copies the value of a field to the cache.
func (e *ottlEdit) read(field FieldRef, key string) {
	cache := e.cache(key)
	if e.context == "resource" {
		field = field.onResource()
	}
	from := func(path string, conditions ...string) {
		e.add(fmt.Sprintf("set(%s, %s)", cache, path), append(conditions, e.where)...)
	}
	switch field.Place {
	case placeAny:
		attribute, resource := field, field
		attribute.Place, resource.Place = placeAttribute, placeResource
		path := attribute.ottlPath(e.signal, e.prefix)
		from(path, path+" != nil")
		path = resource.ottlPath(e.signal, e.prefix)
		from(path, cache+" == nil", path+" != nil")
	case placeBody:
		from(field.ottlPath(e.signal, e.prefix), field.ottlParents(e.prefix)...)
	case placeTop:
		switch field.Name {
		case "has_error", "status_code_string":
			for name, code := range spanStatuses {
				value := strconv.Quote(statusText(name))
				if field.Name == "has_error" {
					value = strconv.FormatBool(name == "ERROR")
				}
				from(value, fmt.Sprintf("%sstatus.code == %s", e.prefix, code))
			}
			slices.Sort(e.statements[len(e.statements)-len(spanStatuses):])
		case "duration_nano":
			from(fmt.Sprintf("%[1]send_time_unix_nano - %[1]sstart_time_unix_nano", e.prefix))
		case "duration_ms":
			from(fmt.Sprintf("(%[1]send_time_unix_nano - %[1]sstart_time_unix_nano) / 1000000.0", e.prefix))
		case "severity_number":
			path := field.ottlPath(e.signal, e.prefix)
			from(path, path+" > 0")
		default:
			path := field.ottlPath(e.signal, e.prefix)
			from(path, path+" != nil", fmt.Sprintf(`String(%s) != ""`, path))
		}
	default:
		path := field.ottlPath(e.signal, e.prefix)
		from(path, path+" != nil")
	}
}

// present tells whether a field that can be written has a value.
func (e *ottlEdit) present(field FieldRef, want bool) string {
	path := field.ottlPath(e.signal, e.prefix)
	if field.Place != placeTop {
		return path + map[bool]string{true: " != nil", false: " == nil"}[want]
	}
	if field.Name == "body" {
		condition := fmt.Sprintf(`(%[1]s != nil and String(%[1]s) != "")`, path)
		if !want {
			condition = notOTTL(condition)
		}
		return condition
	}
	return path + map[bool]string{true: ` != ""`, false: ` == ""`}[want]
}

func (e *ottlEdit) write(field FieldRef, value string, conditions ...string) {
	path := field.ottlPath(e.signal, e.prefix)
	if field.Place == placeResource && e.context != "resource" {
		path = fmt.Sprintf("%sattributes[%q]", e.prefix, field.Name)
	}
	if field.Place == placeTop && field.Name != "body" && strings.Contains(value, "cache[") {
		value = "String(" + value + ")"
	}
	e.add(fmt.Sprintf("set(%s, %s)", path, value), conditions...)
}

func (e *ottlEdit) remove(field FieldRef, conditions ...string) {
	e.add(fmt.Sprintf("delete_key(%sattributes, %q)", e.prefix, field.Name), conditions...)
}

func (e *ottlEdit) deleteEmpty(fields []compiledField) {
	for _, field := range fields {
		path := fmt.Sprintf("%sattributes[%q]", e.prefix, field.from.Name)
		isEmpty := fmt.Sprintf("(%[1]s != nil and (IsString(%[1]s) or IsList(%[1]s) or IsMap(%[1]s)) and Len(%[1]s) == 0)", path)
		e.remove(field.from, isEmpty, e.where)
	}
}

// change reads all values before it writes one, so that two fields can swap.
func (e *ottlEdit) change(step *compiledStep, fields []compiledField, moved []string) {
	key := func(i int) string { return fmt.Sprintf("value%d", i) }
	for i, field := range fields {
		if field.from != (FieldRef{}) && field.to != (FieldRef{}) {
			e.read(field.from, key(i))
		}
	}
	if step.Type == StepMap && len(fields) > 0 && (len(step.Values) > 0 || step.Else != nil) {
		in, out := e.cache(key(0)), e.cache("mapped")
		e.choose(step, in, out, "s")
		e.add(fmt.Sprintf("delete_key(%scache, %q)", e.prefix, key(0)))
		e.add(fmt.Sprintf("set(%s, %s)", in, out), out+" != nil")
	}
	for i, field := range fields {
		switch {
		case !field.erase, field.from.Place == placeResource && e.context != "resource":
		case field.to == (FieldRef{}):
			e.remove(field.from, e.where)
		default:
			e.remove(field.from, e.cache(key(i))+" != nil")
		}
	}
	for _, name := range moved {
		own := fmt.Sprintf("%sattributes[%q]", e.prefix, name)
		e.add(fmt.Sprintf("set(%sattributes[%q], %s)", e.prefix, ownStash+name, own), own+" != nil")
		e.add(fmt.Sprintf("delete_key(%sattributes, %q)", e.prefix, name))
	}
	for i, field := range fields {
		if field.to == (FieldRef{}) {
			continue
		}
		condition := ""
		switch field.IfExists {
		case SetMissing:
			condition = e.present(field.to, false)
		case SetExists:
			condition = e.present(field.to, true)
		}
		if field.from == (FieldRef{}) {
			e.write(field.to, ottlLiteral(field.value), condition, e.where)
			continue
		}
		e.write(field.to, e.cache(key(i)), e.cache(key(i))+" != nil", condition)
	}
}

// choose puts the first value that matches in out.
func (e *ottlEdit) choose(step *compiledStep, in, out, flags string) {
	for _, value := range step.Values {
		e.add(fmt.Sprintf("set(%s, %q)", out, value.To), out+" == nil", fmt.Sprintf("IsMatch(%s, %q)", in, oneOfPattern(value.From, flags)))
	}
	if step.Else != nil {
		e.add(fmt.Sprintf("set(%s, %q)", out, *step.Else), out+" == nil", in+" != nil")
	}
}

func (e *ottlEdit) keepOrRemove(step *compiledStep, marker string) {
	if step.OnlyListed {
		e.add(fmt.Sprintf("keep_matching_keys(%sattributes, %q)", e.prefix, step.keptPattern(e.context == "resource")), e.where)
		return
	}
	needed := []string{marker}
	if e.context == "resource" {
		needed = append(needed, clusterNameAttribute)
	}
	for _, key := range needed {
		e.add(fmt.Sprintf("set(%s, %sattributes[%q])", e.cache(key), e.prefix, key), e.where)
	}
	e.add(fmt.Sprintf("delete_matching_keys(%sattributes, %q)", e.prefix, step.re.String()), e.where)
	for _, key := range needed {
		e.add(fmt.Sprintf("set(%sattributes[%q], %s)", e.prefix, key, e.cache(key)), e.cache(key)+" != nil")
	}
}

// keptPattern always keeps what collectors need themselves.
func (s *compiledStep) keptPattern(inResource bool) string {
	names := []string{regexp.QuoteMeta(clusterMarkerPrefix) + ".*"}
	if inResource {
		names = append(names, regexp.QuoteMeta(clusterNameAttribute))
	}
	for _, field := range s.fields {
		if field.from.Place == placeAny || inResource == (field.from.Place == placeResource) {
			names = append(names, regexp.QuoteMeta(field.from.Name))
		}
	}
	pattern := "^(?:" + strings.Join(names, "|") + ")$"
	if s.re != nil {
		pattern += "|(?:" + s.re.String() + ")"
	}
	return pattern
}

func ottlLiteral(value any) string {
	switch value := value.(type) {
	case float64:
		return numberText(value)
	case bool:
		return strconv.FormatBool(value)
	default:
		return strconv.Quote(fmt.Sprint(value))
	}
}

func oneOfPattern(values []string, flags string) string {
	quoted := make([]string, len(values))
	for i, value := range values {
		quoted[i] = regexp.QuoteMeta(value)
	}
	return "(?" + flags + ")^(?:" + strings.Join(quoted, "|") + ")$"
}

func (e *ottlEdit) run(step *compiledStep) {
	if step.Type == StepParse {
		e.parse(step)
		return
	}
	if step.Type == StepTrace {
		e.link(step)
		return
	}
	e.read(step.from, "in")
	in, out := e.cache("in"), e.cache("severity")
	if step.Type == StepTime {
		for _, layout := range step.layouts {
			e.add(strings.ReplaceAll(strings.ReplaceAll(layout.statement, "{log}", e.prefix), "{in}", in), fmt.Sprintf("IsMatch(%s, %q)", in, layout.pattern))
		}
		return
	}
	e.choose(step, in, out, "is")
	for _, name := range severityNames {
		e.add(fmt.Sprintf("set(%sseverity_number, %d)", e.prefix, logSeverities[name]), fmt.Sprintf("%s == %q", out, name))
		e.add(fmt.Sprintf("set(%sseverity_text, %q)", e.prefix, name), fmt.Sprintf("%s == %q", out, name))
	}
}

func (e *ottlEdit) parse(step *compiledStep) {
	e.read(step.from, "in")
	in := e.cache("in")
	var text, pattern string
	switch step.Format {
	case ParseFormatJSON:
		text, pattern = fmt.Sprintf("ParseJSON(%s)", in), jsonObjectPattern
	case ParseFormatKeyValue:
		text, pattern = fmt.Sprintf("ParseKeyValue(%s)", in), keyValuePattern
	case ParseFormatGrok:
		// Text that does not match gives no fields, and no error.
		text, pattern = fmt.Sprintf("ExtractGrokPatterns(%s, %q, true)", in, step.Pattern), "."
	case ParseFormatCSV:
		delim := string(step.csvDelim)
		headers := strings.Join(step.CSVHeaders, delim)
		if delim == "," {
			text = fmt.Sprintf("ParseCSV(%s, %q)", in, headers)
		} else {
			text = fmt.Sprintf("ParseCSV(%s, %q, delimiter=%q)", in, headers, delim)
		}
		pattern = "."
	case ParseFormatXML:
		text, pattern = fmt.Sprintf("ParseSimplifiedXML(%s)", in), xmlElementPattern
	default:
		text, pattern = fmt.Sprintf("ExtractPatterns(%s, %q)", in, step.Pattern), step.Pattern
	}
	// flatten works on a whole map, so what was read gets one of its own.
	parsed := e.cache("parsed")
	if step.Format == ParseFormatJSON {
		e.add(fmt.Sprintf("set(%s, %s)", parsed, in), fmt.Sprintf("IsMap(%s)", in))
	} else {
		e.add(fmt.Sprintf("set(%[1]s, String(%[1]s))", in), fmt.Sprintf("IsMap(%s)", in))
	}
	e.add(fmt.Sprintf("set(%s, %s)", parsed, text), fmt.Sprintf("IsString(%s)", in), fmt.Sprintf("IsMatch(%s, %q)", in, pattern))
	isMap := fmt.Sprintf("IsMap(%s)", parsed)
	if step.Prefix != "" {
		e.add(fmt.Sprintf("flatten(%s, %q)", parsed, strings.TrimSuffix(step.Prefix, ".")), isMap)
	} else {
		e.add(fmt.Sprintf("flatten(%s)", parsed), isMap)
	}
	mode := "upsert"
	if step.KeepExisting {
		mode = "insert"
	}
	e.add(fmt.Sprintf("merge_maps(%sattributes, %s, %q)", e.prefix, parsed, mode), isMap)
}

// combineSeries puts the labels that are left in one label, because the collector can only
// name those that stay. Data points with equal labels and time become one. That changes whole
// metrics, so the other ones are left out when the condition allows it.
func (p *compiledPipeline) combineSeries(step *compiledStep, target ottlTarget, name string) []NamedProcessor {
	edit := ottlEdit{ottlTarget: target}
	edit.begin(p.condition(step, target.prefix))
	if step.OnlyListed || step.re != nil {
		edit.keepOrRemove(step, p.marker())
	}
	if !step.OnlyListed {
		edit.change(step, step.fields, nil)
	}
	inPoint, inMetric := "", ""
	byMetric := func(f FieldRef) bool { return f.isResource() || f.isMetricName() }
	if !p.marked && p.filter.readsOnly(byMetric) && step.where.readsOnly(byMetric) {
		scope := joinFilters(opAnd, p.filter.onResource(), step.where.onResource())
		inPoint, inMetric = scope.ottl(p.signal, target.prefix), scope.ottl(p.signal, "metric.")
	}
	edit.add(`set(datapoint.cache["labels"], datapoint.attributes)`, inPoint)
	edit.add(`delete_matching_keys(datapoint.attributes, ".*")`, inPoint)
	edit.add(fmt.Sprintf(`set(datapoint.attributes[%q], datapoint.cache["labels"])`, combineStash), inPoint)
	isHistogram := "(metric.type == METRIC_DATA_TYPE_HISTOGRAM or metric.type == METRIC_DATA_TYPE_EXPONENTIAL_HISTOGRAM)"
	isNumber := "(metric.type == METRIC_DATA_TYPE_GAUGE or metric.type == METRIC_DATA_TYPE_SUM)"
	return target.transform(name,
		statementGroup{target.context, edit.statements},
		statementGroup{"metric", []string{
			ruleStatement(fmt.Sprintf("aggregate_on_attributes(%q, [%q])", step.Combine, combineStash), isNumber, inMetric),
			ruleStatement(fmt.Sprintf(`aggregate_on_attributes("sum", [%q])`, combineStash), isHistogram, inMetric),
		}},
		statementGroup{target.context, []string{
			fmt.Sprintf(`merge_maps(datapoint.attributes, datapoint.attributes[%q], "upsert") where datapoint.attributes[%[1]q] != nil`, combineStash),
			fmt.Sprintf("delete_key(datapoint.attributes, %q)", combineStash),
		}},
	)
}

// maskProcessors put data aside that the step does not choose, because the redaction processor
// has no condition.
func (p *compiledPipeline) maskProcessors(step *compiledStep, target ottlTarget, name string) []NamedProcessor {
	var values []string
	for _, re := range step.maskRe {
		values = append(values, EscapeCollectorDollar(re.String()))
	}
	ignored := append([]string{maskStash, maskCluster, p.marker()}, step.SkipFields...)
	config := map[string]any{
		"allow_all_keys": true, "redact_all_types": true, "summary": "silent", "blocked_values": values, "ignored_keys": ignored,
	}
	if step.keyRe != nil {
		config["blocked_key_patterns"] = []string{EscapeCollectorDollar(step.keyRe.String())}
	}
	if step.MaskWith == MaskWithHash {
		config["hash_function"] = "sha3"
	}
	redaction := NamedProcessor{Name: "redaction/" + name, Config: config}
	// The name of the cluster stays, but a record can have an attribute with the same name.
	saveCluster := fmt.Sprintf(`set(resource.attributes[%q], resource.attributes[%q]) where resource.attributes[%[2]q] != nil`, maskCluster, clusterNameAttribute)
	restoreCluster := []string{
		fmt.Sprintf(`set(resource.attributes[%q], resource.attributes[%q]) where resource.attributes[%[2]q] != nil`, clusterNameAttribute, maskCluster),
		fmt.Sprintf(`delete_key(resource.attributes, %q)`, maskCluster),
	}
	where := p.condition(step, target.prefix)
	if where == "" {
		hide := []statementGroup{{"resource", []string{saveCluster}}}
		if p.signal == PipelineSignalTraces {
			hide = append(hide, statementGroup{target.context, step.maskTexts("")})
		}
		return slices.Concat(
			target.transform(name+"_hide", hide...),
			[]NamedProcessor{redaction},
			target.transform(name+"_show", statementGroup{"resource", restoreCluster}),
		)
	}
	attributes, cache := target.prefix+"attributes", target.prefix+"cache"
	var hide []string
	if step.readsBody() {
		hide = bodyStatements(target.prefix)
	}
	hide = append(hide,
		ruleStatement(fmt.Sprintf(`set(%s["skip"], true)`, cache), notOTTL(where)))
	if p.signal == PipelineSignalTraces {
		hide = append(hide, step.maskTexts(cache+`["skip"] == nil`)...)
	}
	hide = append(hide,
		fmt.Sprintf(`set(%[2]s["all"], %[1]s) where %[2]s["skip"] == true`, attributes, cache),
		fmt.Sprintf(`delete_matching_keys(%s, ".*") where %s["skip"] == true`, attributes, cache),
		fmt.Sprintf(`set(%s[%q], %s["all"]) where %[3]s["skip"] == true`, attributes, maskStash, cache),
	)
	show := []string{
		fmt.Sprintf(`set(%s["all"], %s[%q])`, cache, attributes, maskStash),
		fmt.Sprintf(`merge_maps(%s, %s["all"], "upsert") where IsMap(%[2]s["all"])`, attributes, cache),
		fmt.Sprintf(`delete_key(%s, %q)`, attributes, maskStash),
	}
	if p.signal == PipelineSignalLogs {
		// An empty text has nothing to hide.
		hide = append(hide,
			fmt.Sprintf(`set(log.attributes[%q], log.body) where log.cache["skip"] == true and log.body != nil`, maskStash+".body"),
			`set(log.body, "") where log.cache["skip"] == true and log.body != nil`)
		show = append(show,
			fmt.Sprintf(`set(log.body, log.attributes[%q]) where log.attributes[%[1]q] != nil`, maskStash+".body"),
			fmt.Sprintf(`delete_key(log.attributes, %q)`, maskStash+".body"))
		config["ignored_keys"] = append(ignored, maskStash+".body")
	}
	// Records share their resource, so it is only changed when the condition is about it.
	hideResource := `set(resource.cache["skip"], true)`
	if step.resourceOnly {
		hideResource = ruleStatement(hideResource, notOTTL(p.resourceCondition(step)))
	}
	before := target.transform(name+"_hide",
		statementGroup{"resource", []string{
			hideResource,
			`set(resource.cache["all"], resource.attributes) where resource.cache["skip"] == true`,
			fmt.Sprintf(`delete_matching_keys(resource.attributes, %q) where resource.cache["skip"] == true`, ".*"),
			fmt.Sprintf(`set(resource.attributes[%q], resource.cache["all"]) where resource.cache["skip"] == true`, maskStash),
			saveCluster,
		}},
	)
	after := target.transform(name+"_show",
		statementGroup{"resource", append([]string{
			fmt.Sprintf(`set(resource.cache["all"], resource.attributes[%q])`, maskStash),
			`merge_maps(resource.attributes, resource.cache["all"], "upsert") where IsMap(resource.cache["all"])`,
			fmt.Sprintf(`delete_key(resource.attributes, %q)`, maskStash),
		}, restoreCluster...)},
		statementGroup{target.context, show},
	)
	// The condition of a record can read its resource, so the record goes first.
	records := target.transform(name+"_keep", statementGroup{target.context, hide})
	return slices.Concat(records, before, []NamedProcessor{redaction}, after)
}

// maskTexts hides data in the texts of a span that the redaction processor does not read.
func (s *compiledStep) maskTexts(where string) []string {
	var out []string
	for _, path := range []string{"span.name", "span.status.message"} {
		for _, re := range s.maskRe {
			out = append(out, ruleStatement(fmt.Sprintf("replace_pattern(%s, %q, %q)", path, re.String(), maskText), where))
		}
	}
	return out
}

const (
	logSampleID      = "signoz.sampling.id"
	logSampleSaved   = "signoz.sampling.saved."
	logSamplePercent = "signoz.sampling.percent"
)

// The attributes that the sampler reads and writes.
var logSampleKeys = []string{logSampleID, logSamplePercent, "sampling.randomness", "sampling.threshold"}

// logSampler gives the sampler its percentage and its random number as attributes, which is all
// that it can read. Those that a log already has are put aside, because they would change the
// decision.
func (p *compiledPipeline) logSampler(step *compiledStep, target ottlTarget, name string) []NamedProcessor {
	percent := `log.cache["percent"]`
	var mark []string
	if step.readsBody() {
		mark = bodyStatements(target.prefix)
	}
	for _, rule := range step.rules {
		mark = append(mark, ruleStatement(fmt.Sprintf("set(%s, Double(%q))", percent, numberText(rule.percent)), percent+" == nil", p.chosen("log."), rule.where.ottl(p.signal, "log.")))
	}
	mark = append(mark, ruleStatement(fmt.Sprintf("set(%s, Double(%q))", percent, numberText(step.rest)), percent+" == nil", p.chosen("log.")))
	var unmark []string
	for _, key := range logSampleKeys {
		attribute := fmt.Sprintf("log.attributes[%q]", key)
		saved := fmt.Sprintf("log.attributes[%q]", logSampleSaved+key)
		remove := fmt.Sprintf("delete_key(log.attributes, %q)", key)
		mark = append(mark, fmt.Sprintf("set(%s, %s) where %[2]s != nil", saved, attribute), remove)
		unmark = append(unmark, remove,
			fmt.Sprintf("set(%s, %s) where %[2]s != nil", attribute, saved),
			fmt.Sprintf("delete_key(log.attributes, %q)", logSampleSaved+key))
	}
	mark = append(mark, fmt.Sprintf("set(log.attributes[%q], UUID())", logSampleID))
	mark = append(mark, fmt.Sprintf("set(log.attributes[%q], %s) where %[2]s != nil", logSamplePercent, percent))
	// A percentage of 0 means no percentage to the sampler.
	var none []NamedProcessor
	if step.rest == 0 || slices.ContainsFunc(step.rules, func(rule compiledSample) bool { return rule.percent == 0 }) {
		none = target.filter(name, fmt.Sprintf("attributes[%q] == 0", logSamplePercent))
	}
	sampler := NamedProcessor{Name: "probabilistic_sampler/" + name, Config: map[string]any{
		"sampling_percentage": 100,
		"attribute_source":    "record",
		"from_attribute":      logSampleID,
		"sampling_priority":   logSamplePercent,
		"fail_closed":         false,
	}}
	return slices.Concat(
		target.transform(name+"_mark", statementGroup{target.context, mark}),
		none,
		[]NamedProcessor{sampler},
		target.transform(name+"_unmark", statementGroup{target.context, unmark}),
	)
}

// splitTraceRule takes the duration of the trace out of a rule, because the collector checks it
// on its own. The rest must match a single span of the trace.
func splitTraceRule(where *Filter) (*Filter, int64, error) {
	parts := []*Filter{where}
	if where.op == opAnd {
		parts = where.children
	}
	var spans []*Filter
	var minMs int64
	for _, part := range parts {
		if part.readsOnly(func(field FieldRef) bool { return field.Name != TraceDurationField }) {
			spans = append(spans, part)
			continue
		}
		if len(part.children) > 0 || part.op != ">" && part.op != ">=" {
			return nil, 0, errors.NewInvalidInputf(errors.CodeInvalidInput, "%s only works as %[1]s > 500, alone or joined with AND", TraceDurationField)
		}
		limit := int64(math.Ceil(part.number))
		if part.op == ">" {
			limit = int64(math.Floor(part.number)) + 1
		}
		minMs = max(minMs, limit)
	}
	return joinFilters(opAnd, spans...), minMs, nil
}

type tracePolicy = map[string]any

// A rule with a duration and another condition needs two policies for each rule after it.
const maxSplitTraceRules = 4

// tracePolicies keep a trace when one of them matches. Each has what the rules before it do not
// match, so that the first rule that matches decides.
func (p *compiledPipeline) tracePolicies(step *compiledStep) []tracePolicy {
	spans := func(condition string) tracePolicy {
		return tracePolicy{"type": "ottl_condition", "ottl_condition": map[string]any{"error_mode": stepErrorMode, "span": []string{EscapeCollectorDollar(condition)}}}
	}
	not := func(policy tracePolicy) tracePolicy {
		return tracePolicy{"type": "not", "not": map[string]any{"not_sub_policy": policy}}
	}
	var out []tracePolicy
	add := func(name string, percent float64, conditions ...tracePolicy) {
		conditions = slices.Clone(conditions)
		if percent < 100 {
			conditions = append(conditions, tracePolicy{"type": "probabilistic", "probabilistic": map[string]any{"sampling_percentage": percent, "hash_salt": step.salt}})
		}
		if step.MaxSpansPerSecond > 0 {
			conditions = append(conditions, tracePolicy{"type": "rate_limiting", "rate_limiting": map[string]any{"spans_per_second": step.MaxSpansPerSecond}})
		}
		if len(conditions) == 0 {
			conditions = []tracePolicy{{"type": "always_sample"}}
		}
		parts := make([]tracePolicy, len(conditions))
		for i, condition := range conditions {
			parts[i] = maps.Clone(condition)
			parts[i]["name"] = fmt.Sprintf("%s-%d", name, i+1)
			if inner, ok := condition["not"].(map[string]any); ok {
				policy := maps.Clone(inner["not_sub_policy"].(tracePolicy))
				policy["name"] = parts[i]["name"]
				parts[i]["not"] = map[string]any{"not_sub_policy": policy}
			}
		}
		out = append(out, tracePolicy{"name": name, "type": "and", "and": map[string]any{"and_sub_policy": parts}})
	}
	// Each element is a way in which no earlier rule matches.
	before := [][]tracePolicy{nil}
	if chosen := p.chosen("span."); chosen != "" {
		out = append(out, tracePolicy{"name": "others", "type": "not", "not": map[string]any{"not_sub_policy": tracePolicy(maps.Clone(spans(chosen)))}})
		out[0]["not"].(map[string]any)["not_sub_policy"].(tracePolicy)["name"] = "others-1"
		before = [][]tracePolicy{{spans(chosen)}}
	}
	for i, rule := range step.rules {
		where, minMs, _ := splitTraceRule(rule.where)
		var own []tracePolicy
		if where != nil {
			own = append(own, spans(where.ottl(p.signal, "span.")))
		}
		if minMs > 0 {
			// The policy wants more than its threshold, in whole milliseconds.
			own = append(own, tracePolicy{"type": "latency", "latency": map[string]any{"threshold_ms": minMs - 1}})
		}
		var after [][]tracePolicy
		for j, earlier := range before {
			if rule.percent > 0 {
				name := fmt.Sprintf("rule-%d", i+1)
				if len(before) > 1 {
					name += fmt.Sprintf("-%d", j+1)
				}
				add(name, rule.percent, slices.Concat(earlier, own)...)
			}
			for k := range own {
				after = append(after, slices.Concat(earlier, own[:k], []tracePolicy{not(own[k])}))
			}
		}
		before = after
	}
	for j, earlier := range before {
		if step.rest > 0 {
			add(fmt.Sprintf("rest-%d", j+1), step.rest, earlier...)
		}
	}
	if len(out) == 0 {
		// Without a policy the collector does not start.
		out = append(out, tracePolicy{"name": "none", "type": "not", "not": map[string]any{"not_sub_policy": tracePolicy{"name": "none-1", "type": "always_sample"}}})
	}
	return out
}

func (p *compiledPipeline) traceSampler(step *compiledStep, name string) []NamedProcessor {
	return []NamedProcessor{{
		Name:        "tail_sampling/" + name,
		CountBefore: step.CountRequests,
		Config:      map[string]any{"decision_wait": tailSampleWait, "policies": p.tracePolicies(step)},
	}}
}

func (p *compiledPipeline) dedupProcessors(step *compiledStep, target ottlTarget, name string) []NamedProcessor {
	cfg := map[string]any{
		"interval":            step.Interval,
		"log_count_attribute": EscapeCollectorDollar(step.dedupCountAttr),
		"timestamp_mode":      "preserved",
	}
	if step.Timezone != "" {
		cfg["timezone"] = step.Timezone
	}
	excludes := slices.Clone(step.dedupOTelExclude)
	var before, after []NamedProcessor
	if step.readsBody() {
		marker := dedupMarker + "." + name
		mark := ruleStatement(fmt.Sprintf("set(log.attributes[%q], true)", marker), p.condition(step, "log."))
		before = target.transform(name+"_mark", statementGroup{target.context, append(bodyStatements(target.prefix), mark)})
		after = target.transform(name+"_unmark", statementGroup{target.context, []string{fmt.Sprintf("delete_key(log.attributes, %q)", marker)}})
		cfg["conditions"] = []string{fmt.Sprintf("log.attributes[%q] == true", marker)}
		excludes = append(excludes, "attributes."+strings.ReplaceAll(marker, ".", `\.`))
	} else if cond := p.condition(step, "log."); cond != "" {
		cfg["conditions"] = []string{EscapeCollectorDollar(cond)}
	}
	if len(excludes) > 0 {
		cfg["exclude_fields"] = escapeSlice(excludes)
	}
	return slices.Concat(before, []NamedProcessor{{Name: "log_dedup/" + name, Config: cfg}}, after)
}

func (p *compiledPipeline) logsToMetricsProcessors(step *compiledStep, target ottlTarget, name string) []NamedProcessor {
	metricCfg := map[string]any{}
	if step.Description != "" {
		metricCfg["description"] = EscapeCollectorDollar(step.Description)
	}
	if len(step.groupByFields) > 0 {
		attrs := make([]any, len(step.groupByFields))
		for i, key := range step.groupByFields {
			attrs[i] = map[string]any{"key": EscapeCollectorDollar(key)}
		}
		metricCfg["attributes"] = attrs
	}
	var before, after []NamedProcessor
	if step.readsBody() {
		marker := countMarker + "." + name
		mark := ruleStatement(fmt.Sprintf("set(log.attributes[%q], true)", marker), p.condition(step, "log."))
		before = target.transform(name+"_mark", statementGroup{target.context, append(bodyStatements(target.prefix), mark)})
		after = target.transform(name+"_unmark", statementGroup{target.context, []string{fmt.Sprintf("delete_key(log.attributes, %q)", marker)}})
		metricCfg["conditions"] = []string{fmt.Sprintf("log.attributes[%q] == true", marker)}
	} else if cond := p.condition(step, "log."); cond != "" {
		metricCfg["conditions"] = []string{EscapeCollectorDollar(cond)}
	}
	connector := NamedProcessor{
		Name:        "count/" + name,
		IsConnector: true,
		Config: map[string]any{
			"logs": map[string]any{
				EscapeCollectorDollar(step.MetricName): metricCfg,
			},
		},
	}
	return slices.Concat(before, []NamedProcessor{connector}, after)
}

func processorsYAML(processors []NamedProcessor) (string, error) {
	byName := make(map[string]any, len(processors))
	byConnector := map[string]any{}
	order := make([]string, len(processors))
	for i, p := range processors {
		if p.IsConnector {
			byConnector[p.Name] = p.Config
		} else {
			byName[p.Name] = p.Config
		}
		order[i] = p.Name
	}
	if len(processors) == 0 {
		return "", nil
	}
	doc := map[string]any{"order": order}
	if len(byName) > 0 {
		doc["processors"] = byName
	}
	if len(byConnector) > 0 {
		doc["connectors"] = byConnector
	}
	b, err := yaml.Marshal(doc)
	if err != nil {
		return "", errors.WrapInternalf(err, errors.CodeInternal, "failed to marshal the processors")
	}
	return string(b), nil
}
