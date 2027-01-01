package collectorfleettypes

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
	v3 "github.com/SigNoz/signoz/pkg/query-service/model/v3"
	"github.com/SigNoz/signoz/pkg/types/pipelinetypes"
)

// MovablePipeline is a log pipeline of SigNoz itself, as a pipeline for collectors.
type MovablePipeline struct {
	Name        string `json:"name" required:"true"`
	Description string `json:"description,omitempty"`
	Enabled     bool   `json:"enabled" required:"true"`
	PipelineSpec
	// Problems are the parts that have no equal. They are left out of the steps.
	Problems []string `json:"problems" required:"true" nullable:"false"`
	// Notes tell what collectors do in another way.
	Notes []string `json:"notes" required:"true" nullable:"false"`
}

// ConvertLogPipelines keeps the order of the pipelines. It saves nothing.
func ConvertLogPipelines(req pipelinetypes.PostablePipelines) []MovablePipeline {
	out := make([]MovablePipeline, 0, len(req.Pipelines))
	for _, pipeline := range req.Pipelines {
		out = append(out, convertLogPipeline(pipeline))
	}
	return out
}

func convertLogPipeline(old pipelinetypes.PostablePipeline) MovablePipeline {
	out := MovablePipeline{Name: old.Name, Description: old.Description, Enabled: old.Enabled, Problems: []string{}, Notes: []string{}}
	out.Steps = []PipelineStep{}
	filter, err := convertFilter(old.Filter)
	if err == nil {
		_, err = ParseFilter(PipelineSignalLogs, filter)
	}
	if err != nil {
		// Without its filter the pipeline would change all logs.
		out.Problems = append(out.Problems, fmt.Sprintf("The filter: %v", err))
		return out
	}
	out.Filter = filter
	note := func(text string) {
		if !slices.Contains(out.Notes, text) {
			out.Notes = append(out.Notes, text)
		}
	}
	for i, op := range old.Config {
		steps, err := convertOperator(op, note)
		for j := 0; err == nil && j < len(steps); j++ {
			_, err = compilePipeline(PipelineSignalLogs, "", PipelineSpec{Filter: filter, Steps: steps[j : j+1]})
		}
		if err != nil {
			name := op.Name
			if name == "" {
				name = op.Type
			}
			out.Problems = append(out.Problems, fmt.Sprintf("Processor %d, %s: %v", i+1, name, err))
			continue
		}
		for _, step := range steps {
			step.Disabled = !op.Enabled
			out.Steps = appendStep(out.Steps, step)
		}
	}
	return out
}

// appendStep joins rows that do the same, because the old pipelines had a processor for each
// field. A value that is copied before its field is removed becomes a rename.
func appendStep(steps []PipelineStep, step PipelineStep) []PipelineStep {
	if len(steps) == 0 {
		return append(steps, step)
	}
	last := &steps[len(steps)-1]
	if last.Disabled != step.Disabled {
		return append(steps, step)
	}
	if last.Type == StepSet && step.Type == StepRemove && !step.OnlyListed {
		row := last.Fields[len(last.Fields)-1]
		from := step.Fields[0].From
		if row.From == from && row.To != from && !strings.HasPrefix(from, placeResource+".") {
			if last.Fields = last.Fields[:len(last.Fields)-1]; len(last.Fields) == 0 {
				steps = steps[:len(steps)-1]
			}
			return appendStep(steps, PipelineStep{Type: StepRename, Disabled: step.Disabled, Fields: []StepField{{From: from, To: row.To}}})
		}
	}
	if last.Type != step.Type || last.OnlyListed || step.OnlyListed || !slices.Contains([]string{StepSet, StepRename, StepRemove}, step.Type) {
		return append(steps, step)
	}
	// A step reads every field before it writes one, so a row cannot use what another one wrote.
	for _, row := range last.Fields {
		for _, next := range step.Fields {
			if next.From != "" && (next.From == row.To || next.From == row.From && step.Type == StepRename) ||
				next.To != "" && (next.To == row.To || next.To == row.From) {
				return append(steps, step)
			}
		}
	}
	last.Fields = append(slices.Clone(last.Fields), step.Fields...)
	return steps
}

var (
	pathStartRe = regexp.MustCompile(`^(attributes|resource|body)`)
	pathPartRe  = regexp.MustCompile(`^(?:\??\.([^\s.\[\]?"'()+*/%<>=!&|,]+)|\["([^"]+)"\]|\['([^']+)'\])`)
	valueExprRe = regexp.MustCompile(`^EXPR\((.*)\)$`)
	// In an expression, a.b-c outside of quotes is a subtraction.
	minusExprRe = regexp.MustCompile(`^[^"']*\.[^."'\[\]]*-`)
)

// convertPath reads attributes.a, attributes["a.b"] and the same for resource and body.
func convertPath(path string) (string, error) {
	path = strings.TrimSpace(path)
	start := pathStartRe.FindString(path)
	rest := path[len(start):]
	var parts []string
	for rest != "" && start != "" {
		match := pathPartRe.FindStringSubmatch(rest)
		if match == nil {
			break
		}
		parts = append(parts, match[1]+match[2]+match[3])
		rest = rest[len(match[0]):]
	}
	if start == "" || rest != "" || len(parts) == 0 && start != "body" {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "collectors cannot use %q as a field", path)
	}
	if len(parts) == 0 {
		return "body", nil
	}
	place := map[string]string{"attributes": placeAttribute, "resource": placeResource, "body": "body"}[start]
	return place + "." + strings.Join(parts, "."), nil
}

// convertParser returns where a parser reads, and what goes before the names it makes.
func convertParser(op pipelinetypes.PipelineOperator) (from, prefix string, err error) {
	if op.ParseFrom != "" {
		if from, err = convertPath(op.ParseFrom); err != nil {
			return "", "", err
		}
	}
	if from == "body" {
		from = ""
	}
	if op.ParseTo == "" || op.ParseTo == "attributes" {
		return from, "", nil
	}
	to, err := convertPath(op.ParseTo)
	prefix, isAttribute := strings.CutPrefix(to, placeAttribute+".")
	if err != nil || !isAttribute {
		return "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "fields can only be written to attributes, not to %s", op.ParseTo)
	}
	return from, prefix, nil
}

func convertOperator(op pipelinetypes.PipelineOperator, note func(string)) ([]PipelineStep, error) {
	unsupported := func(format string, args ...any) ([]PipelineStep, error) {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, format, args...)
	}
	switch op.Type {
	case "json_parser":
		return convertJSONParser(op, note)
	case "regex_parser", "grok_parser":
		step := PipelineStep{Type: StepParse, Format: ParseFormatRegex, Pattern: op.Regex}
		if op.Type == "grok_parser" {
			step.Format, step.Pattern = ParseFormatGrok, op.Pattern
		}
		var err error
		step.From, step.Prefix, err = convertParser(op)
		return []PipelineStep{step}, err
	case "severity_parser":
		from, err := convertPath(op.ParseFrom)
		if err != nil {
			return nil, err
		}
		if !op.OverwriteSeverityText {
			note("The severity text becomes the name of the severity, such as INFO, and not the text of the log.")
		}
		return []PipelineStep{{Type: StepSeverity, From: from, Values: convertSeverities(op.Mapping)}}, nil
	case "time_parser":
		from, err := convertPath(op.ParseFrom)
		if err != nil {
			return nil, err
		}
		format := op.Layout
		if op.LayoutType == "epoch" {
			format = map[string]string{"s": TimeFormatUnix, "ms": TimeFormatUnixMs, "us": TimeFormatUnixUs, "ns": TimeFormatUnixNs, "s.ms": TimeFormatUnix, "s.us": TimeFormatUnix, "s.ns": TimeFormatUnix}[op.Layout]
		} else if op.LayoutType != "strptime" {
			return unsupported("collectors cannot read a time of type %q", op.LayoutType)
		}
		return []PipelineStep{{Type: StepTime, From: from, Format: format}}, nil
	case "trace_parser":
		step := PipelineStep{Type: StepTrace}
		if op.TraceParser == nil {
			return unsupported("it reads no field")
		}
		for _, row := range []struct {
			from *pipelinetypes.ParseFrom
			to   *string
		}{{op.TraceId, &step.TraceIDFrom}, {op.SpanId, &step.SpanIDFrom}, {op.TraceFlags, &step.TraceFlagsFrom}} {
			if row.from == nil || row.from.ParseFrom == "" {
				continue
			}
			var err error
			if *row.to, err = convertPath(row.from.ParseFrom); err != nil {
				return nil, err
			}
		}
		return []PipelineStep{step}, nil
	case "add":
		to, err := convertPath(op.Field)
		if err != nil {
			return nil, err
		}
		row := StepField{To: to, Value: op.Value}
		if match := valueExprRe.FindStringSubmatch(op.Value); match != nil {
			row.Value = ""
			if row.From, err = convertPath(match[1]); err != nil || minusExprRe.MatchString(match[1]) {
				return unsupported("collectors cannot work out %s", op.Value)
			}
		} else if strings.Contains(op.Value, "{{") {
			note(fmt.Sprintf("%s gets the text %s as it is written, as before. To copy a field, choose it in the step.", to, op.Value))
		}
		return []PipelineStep{{Type: StepSet, Fields: []StepField{row}}}, nil
	case "copy", "move":
		from, err := convertPath(op.From)
		if err != nil {
			return nil, err
		}
		to, err := convertPath(op.To)
		if err != nil {
			return nil, err
		}
		if op.Type == "copy" {
			return []PipelineStep{{Type: StepSet, Fields: []StepField{{From: from, To: to}}}}, nil
		}
		return []PipelineStep{moveStep(from, to)}, nil
	case "remove":
		from, err := convertPath(op.Field)
		if err != nil {
			return nil, err
		}
		return []PipelineStep{{Type: StepRemove, Fields: []StepField{{From: from}}}}, nil
	case "retain":
		step := PipelineStep{Type: StepRemove, OnlyListed: true}
		for _, path := range op.Fields {
			from, err := convertPath(path)
			if err != nil {
				return nil, err
			}
			if !strings.HasPrefix(from, placeAttribute+".") {
				return unsupported("only attributes can be kept, and not %s", path)
			}
			step.Fields = append(step.Fields, StepField{From: from})
		}
		return []PipelineStep{step}, nil
	}
	return unsupported("collectors have no step like %q", op.Type)
}

func moveStep(from, to string) PipelineStep {
	if to == "body" {
		return PipelineStep{Type: StepMap, From: from, To: to, RemoveFrom: true}
	}
	return PipelineStep{Type: StepRename, Fields: []StepField{{From: from, To: to}}}
}

func convertJSONParser(op pipelinetypes.PipelineOperator, note func(string)) ([]PipelineStep, error) {
	from, prefix, err := convertParser(op)
	if err != nil {
		return nil, err
	}
	if op.EnableFlattening && op.EnablePaths && op.PathPrefix != "" {
		prefix = strings.TrimPrefix(prefix+"."+op.PathPrefix, ".")
	}
	if !op.EnableFlattening {
		note("Objects inside JSON become fields of their own, such as user.id.")
	}
	out := []PipelineStep{{Type: StepParse, Format: ParseFormatJSON, From: from, Prefix: prefix}}
	if prefix != "" {
		prefix = strings.TrimSuffix(prefix, ".") + "."
	}
	// The first name of a list wins, so it is written last.
	each := func(kind string, step func(from string) PipelineStep) {
		for _, name := range slices.Backward(op.Mapping[kind]) {
			out = append(out, step(placeAttribute+"."+prefix+name))
		}
	}
	each(pipelinetypes.Host, func(from string) PipelineStep { return moveStep(from, "resource.host.name") })
	each(pipelinetypes.Service, func(from string) PipelineStep { return moveStep(from, "resource.service.name") })
	each(pipelinetypes.TraceID, func(from string) PipelineStep { return PipelineStep{Type: StepTrace, TraceIDFrom: from} })
	each(pipelinetypes.SpanID, func(from string) PipelineStep { return PipelineStep{Type: StepTrace, SpanIDFrom: from} })
	each(pipelinetypes.TraceFlags, func(from string) PipelineStep { return PipelineStep{Type: StepTrace, TraceFlagsFrom: from} })
	each(pipelinetypes.Severity, func(from string) PipelineStep {
		return PipelineStep{Type: StepSeverity, From: from, Values: convertSeverities(pipelinetypes.DefaultSeverityMapping)}
	})
	each(pipelinetypes.Environment, func(from string) PipelineStep { return moveStep(from, "resource.deployment.environment.name") })
	each(pipelinetypes.Message, func(from string) PipelineStep { return moveStep(from, "body") })
	return out, nil
}

// convertSeverities adds the words that the old parser always knew.
func convertSeverities(mapping map[string][]string) []StepValue {
	known := map[string][]string{"WARN": {"warning"}, "ERROR": {"err"}}
	words := map[string][]string{}
	used := map[string]bool{}
	add := func(severity, word string) {
		if word = strings.ToLower(word); word != "" && !used[word] {
			used[word] = true
			words[severity] = append(words[severity], word)
		}
	}
	for _, severity := range severityNames {
		for name, values := range mapping {
			if !strings.EqualFold(name, severity) {
				continue
			}
			for _, value := range values {
				if group, ok := strings.CutSuffix(strings.ToLower(value), "xx"); ok && len(group) == 1 {
					for i := range 100 {
						add(severity, fmt.Sprintf("%s%02d", group, i))
					}
					continue
				}
				add(severity, value)
			}
		}
	}
	var out []StepValue
	for _, severity := range severityNames {
		add(severity, severity)
		for _, word := range known[severity] {
			add(severity, word)
		}
		if len(words[severity]) > 0 {
			out = append(out, StepValue{From: words[severity], To: severity})
		}
	}
	return out
}

func convertFilter(set *v3.FilterSet) (string, error) {
	if set == nil {
		return "", nil
	}
	operator := " " + opAnd + " "
	if strings.EqualFold(set.Operator, opOr) {
		operator = " " + opOr + " "
	}
	parts := make([]string, len(set.Items))
	for i, item := range set.Items {
		var err error
		if parts[i], err = convertCondition(item); err != nil {
			return "", err
		}
	}
	return strings.Join(parts, operator), nil
}

func convertCondition(item v3.FilterItem) (string, error) {
	field := item.Key.Key
	switch item.Key.Type {
	case v3.AttributeKeyTypeTag:
		field = placeAttribute + "." + field
	case v3.AttributeKeyTypeResource:
		field = placeResource + "." + field
	}
	quote := func(value any) string {
		switch value := value.(type) {
		case string:
			return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(value) + "'"
		default:
			return valueText(value)
		}
	}
	// The old filters leave out logs without the field, and a condition with NOT has them.
	present := func(condition string) string { return fmt.Sprintf("(%s EXISTS AND %s)", field, condition) }
	list := func() string {
		values, ok := item.Value.([]any)
		if !ok {
			values = []any{item.Value}
		}
		quoted := make([]string, len(values))
		for i, value := range values {
			quoted[i] = quote(value)
		}
		return "[" + strings.Join(quoted, ", ") + "]"
	}
	switch op := v3.FilterOperator(strings.ToLower(string(item.Operator))); op {
	case v3.FilterOperatorEqual, v3.FilterOperatorNotEqual, v3.FilterOperatorGreaterThan, v3.FilterOperatorGreaterThanOrEq, v3.FilterOperatorLessThan, v3.FilterOperatorLessThanOrEq:
		return fmt.Sprintf("%s %s %s", field, op, quote(item.Value)), nil
	case v3.FilterOperatorIn:
		return fmt.Sprintf("%s IN %s", field, list()), nil
	case v3.FilterOperatorNotIn:
		return present(fmt.Sprintf("%s NOT IN %s", field, list())), nil
	case v3.FilterOperatorContains:
		return fmt.Sprintf("%s CONTAINS %s", field, quote(item.Value)), nil
	case v3.FilterOperatorNotContains:
		return present(fmt.Sprintf("%s NOT CONTAINS %s", field, quote(item.Value))), nil
	case v3.FilterOperatorRegex:
		return fmt.Sprintf("%s REGEXP %s", field, quote(item.Value)), nil
	case v3.FilterOperatorNotRegex:
		return present(fmt.Sprintf("%s NOT REGEXP %s", field, quote(item.Value))), nil
	case v3.FilterOperatorExists:
		return field + " EXISTS", nil
	case v3.FilterOperatorNotExists:
		return field + " NOT EXISTS", nil
	}
	return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "collectors cannot check %q", item.Operator)
}
