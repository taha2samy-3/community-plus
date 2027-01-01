package collectorfleettypes

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/elastic/go-grok"
)

// traceLink is a part of what links a log to its span.
type traceLink struct {
	name string
	from FieldRef
	// statement sets it, and is only for text that re matches.
	statement string
	re        *regexp.Regexp
	set       func(*Record, string)
}

func compileLinks(signal string, step PipelineStep) ([]traceLink, error) {
	id := func(text string) string {
		if strings.Trim(text, "0") == "" {
			return ""
		}
		return strings.ToLower(text)
	}
	var out []traceLink
	for _, row := range []struct {
		from string
		traceLink
	}{
		{step.TraceIDFrom, traceLink{
			name: "trace_id", statement: "set({log}trace_id.string, String({in}))", re: regexp.MustCompile(`^[0-9a-fA-F]{32}$`),
			set: func(r *Record, text string) { r.TraceID = id(text) },
		}},
		{step.SpanIDFrom, traceLink{
			name: "span_id", statement: "set({log}span_id.string, String({in}))", re: regexp.MustCompile(`^[0-9a-fA-F]{16}$`),
			set: func(r *Record, text string) { r.SpanID = id(text) },
		}},
		{step.TraceFlagsFrom, traceLink{
			name: "trace_flags", statement: "set({log}flags, ParseInt(String({in}), 16))", re: regexp.MustCompile(`^[0-9a-fA-F]{2}$`),
			set: func(r *Record, text string) {
				flags, _ := strconv.ParseInt(text, 16, 32)
				r.TraceFlags = int(flags)
			},
		}},
	} {
		if row.from == "" {
			continue
		}
		link := row.traceLink
		var err error
		if link.from, err = ParseField(signal, row.from); err != nil {
			return nil, err
		}
		out = append(out, link)
	}
	if len(out) == 0 {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "choose the field that has the trace ID or the span ID")
	}
	return out, nil
}

// link reads every field before it changes one, because a step can move an ID to another place.
func (e *ottlEdit) link(step *compiledStep) {
	for _, link := range step.links {
		e.read(link.from, link.name)
	}
	for _, link := range step.links {
		in := e.cache(link.name)
		e.add(strings.NewReplacer("{log}", e.prefix, "{in}", in).Replace(link.statement), fmt.Sprintf("IsMatch(%s, %q)", in, link.re))
	}
}

func (s *compiledStep) link(r *Record) {
	before := r.clone()
	for _, link := range s.links {
		value, ok := before.get(link.from)
		if text := valueText(value); ok && link.re.MatchString(text) {
			link.set(r, text)
		}
	}
}

func compileGrok(pattern string) (*grok.Grok, error) {
	out, err := grok.NewComplete()
	if err != nil {
		return nil, errors.WrapInternalf(err, errors.CodeInternal, "failed to load the grok patterns")
	}
	if err := out.Compile(pattern, true); err != nil {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "invalid grok pattern: %v", err)
	}
	if !out.HasCaptureGroups() {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "name the parts to read, such as %%{IP:client}")
	}
	return out, nil
}
