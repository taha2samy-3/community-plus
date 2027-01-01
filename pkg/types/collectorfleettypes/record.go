package collectorfleettypes

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
)

const (
	placeAttribute = "attribute"
	placeResource  = "resource"
	placeBody      = "body"
	placeTop       = "top"
	// placeAny is a name without a place. It is read from the record, then from its resource.
	placeAny = ""

	clusterMarkerPrefix = "signoz.pipeline."
)

// Record is a log, a span or a data point of a metric.
type Record struct {
	Timestamp      time.Time         `json:"timestamp"`
	Body           string            `json:"body,omitempty"`
	SeverityText   string            `json:"severityText,omitempty"`
	SeverityNumber int               `json:"severityNumber,omitempty"`
	TraceID        string            `json:"traceId,omitempty"`
	SpanID         string            `json:"spanId,omitempty"`
	TraceFlags     int               `json:"traceFlags,omitempty"`
	Name           string            `json:"name,omitempty"`
	Kind           string            `json:"kind,omitempty"`
	StatusCode     string            `json:"statusCode,omitempty"`
	DurationMs     float64           `json:"durationMs,omitempty"`
	Value          *float64          `json:"value,omitempty"`
	Attributes     map[string]any    `json:"attributes,omitempty"`
	Resource       map[string]string `json:"resource,omitempty"`
}

func (r Record) clone() Record {
	r.Attributes, r.Resource = maps.Clone(r.Attributes), maps.Clone(r.Resource)
	if r.Attributes == nil {
		r.Attributes = map[string]any{}
	}
	if r.Resource == nil {
		r.Resource = map[string]string{}
	}
	return r
}

func (r Record) hasError() bool {
	return strings.EqualFold(r.StatusCode, "ERROR")
}

// FieldRef is the name of a field with its place, such as attribute.user.id.
type FieldRef struct {
	Place string
	Name  string
}

// The fields that a record has of its own, with the OTTL path of each.
var topFields = map[string]map[string]string{
	PipelineSignalLogs: {
		"body": "body", "severity_text": "severity_text", "severity_number": "severity_number",
		"trace_id": "trace_id.string", "span_id": "span_id.string",
	},
	PipelineSignalTraces: {
		"name": "name", "kind_string": "kind.string", "status_code_string": "status.code", "has_error": "status.code",
		"duration_nano": "", "duration_ms": "", TraceDurationField: "", "trace_id": "trace_id.string", "span_id": "span_id.string",
	},
	PipelineSignalMetrics: {"metric_name": ""},
}

// Explorer names for fields that SigNoz works out when it stores a span.
var storedSpanFields = []string{"http_method", "http_url", "http_host", "response_status_code", "external_http_url", "external_http_method", "db_name", "db_operation", "is_remote", "status_code", "status_message", "kind", "flags", "parent_span_id", "trace_state", "events", "links"}

// TraceDurationField is how long the whole trace took. Only sample rules know it.
const TraceDurationField = "trace_duration_ms"

var numberFields = []string{"severity_number", "duration_nano", "duration_ms", TraceDurationField}

// ParseField takes the names of the Explorer. Without a place it is placeAny.
func ParseField(signal, text string) (FieldRef, error) {
	text = strings.TrimSpace(text)
	invalid := func(format string, args ...any) (FieldRef, error) {
		return FieldRef{}, errors.NewInvalidInputf(errors.CodeInvalidInput, format, args...)
	}
	if text == "" {
		return invalid("enter the name of a field")
	}
	if containsExpansion(text) {
		return invalid("variable expansion syntax (${...}) is not allowed")
	}
	if len(text) > 256 || strings.ContainsFunc(text, func(c rune) bool { return c < ' ' }) {
		return invalid("%q is not the name of a field", text)
	}
	name := text
	for _, kind := range []string{":string", ":number", ":bool", ":int64", ":float64"} {
		name = strings.TrimSuffix(name, kind)
	}
	top := topFields[signal]
	if _, ok := top[name]; ok {
		return FieldRef{Place: placeTop, Name: name}, nil
	}
	place, rest, _ := strings.Cut(name, ".")
	if rest != "" {
		switch place {
		case "attribute", "attributes", "tag", "label":
			return FieldRef{Place: placeAttribute, Name: rest}, nil
		case "resource", "resources":
			return FieldRef{Place: placeResource, Name: rest}, nil
		case "log", "span", "metric":
			if _, ok := top[rest]; ok {
				return FieldRef{Place: placeTop, Name: rest}, nil
			}
		case "body":
			if signal == PipelineSignalLogs {
				return FieldRef{Place: placeBody, Name: rest}, nil
			}
		}
	}
	if signal == PipelineSignalTraces && slices.Contains(storedSpanFields, name) {
		return invalid("%s only exists in stored spans, so use the attribute of the span instead", name)
	}
	return FieldRef{Name: name}, nil
}

func (f FieldRef) String() string {
	switch f.Place {
	case placeAny, placeTop:
		return f.Name
	default:
		return f.Place + "." + f.Name
	}
}

// owned is for fields that are written. A name without a place belongs to the resource when
// OpenTelemetry says so, and is an attribute otherwise.
func (f FieldRef) owned() FieldRef {
	if f.Place == placeAny {
		f.Place = placeAttribute
		if hasResourceName(f.Name) {
			f.Place = placeResource
		}
	}
	return f
}

// onResource is for changes that only see the resource.
func (f FieldRef) onResource() FieldRef {
	if f.Place == placeAny {
		f.Place = placeResource
	}
	return f
}

func (f FieldRef) isMetricName() bool {
	return f == FieldRef{Place: placeTop, Name: "metric_name"}
}

func (f FieldRef) isNumber() bool {
	return f.Place == placeTop && slices.Contains(numberFields, f.Name)
}

// overlaps tells whether writing one field can change the other.
func (f FieldRef) overlaps(other FieldRef) bool {
	isBody := func(f FieldRef) bool { return f.Place == placeBody || f == FieldRef{Place: placeTop, Name: "body"} }
	if isBody(f) && isBody(other) {
		return true
	}
	isSeverity := func(f FieldRef) bool { return f.Place == placeTop && strings.HasPrefix(f.Name, "severity_") }
	if isSeverity(f) && isSeverity(other) {
		return true
	}
	if f.Place == placeTop || other.Place == placeTop || f.Place == placeBody || other.Place == placeBody {
		return f == other
	}
	return f.Name == other.Name && (f.Place == other.Place || f.Place == placeAny || other.Place == placeAny)
}

func (r Record) get(f FieldRef) (any, bool) {
	switch f.Place {
	case placeAttribute:
		value, ok := r.Attributes[f.Name]
		return value, ok
	case placeResource:
		value, ok := r.Resource[f.Name]
		return value, ok
	case placeBody:
		var object map[string]any
		if !jsonObjectRe.MatchString(r.Body) || json.Unmarshal([]byte(r.Body), &object) != nil {
			return nil, false
		}
		var value any = object
		for part := range strings.SplitSeq(f.Name, ".") {
			nested, ok := value.(map[string]any)
			if !ok {
				return nil, false
			}
			if value = nested[part]; value == nil {
				return nil, false
			}
		}
		return value, true
	case placeTop:
		text := func(value string) (any, bool) { return value, value != "" }
		switch f.Name {
		case "body":
			return text(r.Body)
		case "severity_text":
			return text(r.SeverityText)
		case "severity_number":
			return float64(r.SeverityNumber), r.SeverityNumber > 0
		case "trace_id":
			return text(r.TraceID)
		case "span_id":
			return text(r.SpanID)
		case "name", "metric_name":
			return text(r.Name)
		case "kind_string":
			return text(r.Kind)
		case "status_code_string":
			return text(r.StatusCode)
		case "has_error":
			return r.hasError(), true
		case "duration_nano":
			return r.DurationMs * 1e6, true
		case "duration_ms":
			return r.DurationMs, true
		}
		return nil, false
	default:
		if value, ok := r.Attributes[f.Name]; ok {
			return value, true
		}
		value, ok := r.Resource[f.Name]
		return value, ok
	}
}

// values are all places of a field, because a name without a place can be in two.
func (r Record) values(f FieldRef) []any {
	if f.Place == placeAny {
		var out []any
		if value, ok := r.Attributes[f.Name]; ok {
			out = append(out, value)
		}
		if value, ok := r.Resource[f.Name]; ok {
			out = append(out, value)
		}
		return out
	}
	if value, ok := r.get(f); ok {
		return []any{value}
	}
	return nil
}

func (r *Record) set(f FieldRef, value any) {
	switch f.Place {
	case placeResource:
		r.Resource[f.Name] = valueText(value)
	case placeTop:
		switch f.Name {
		case "body":
			r.Body = valueText(value)
		case "severity_text":
			r.SeverityText = valueText(value)
		case "name", "metric_name":
			r.Name = valueText(value)
		}
	default:
		r.Attributes[f.Name] = value
	}
}

func (r *Record) remove(f FieldRef) {
	if f.Place == placeResource {
		delete(r.Resource, f.Name)
		return
	}
	delete(r.Attributes, f.Name)
}

func valueText(value any) string {
	switch value := value.(type) {
	case string:
		return value
	case float64:
		return numberText(value)
	case map[string]any, []any:
		encoded, _ := json.Marshal(value)
		return string(encoded)
	default:
		return fmt.Sprint(value)
	}
}

func numberText(number float64) string {
	return strconv.FormatFloat(number, 'f', -1, 64)
}

// ottlPath is empty for a field that has no path of its own.
func (f FieldRef) ottlPath(signal, prefix string) string {
	switch f.Place {
	case placeResource:
		return fmt.Sprintf("resource.attributes[%q]", f.Name)
	case placeTop:
		if f.Name == "metric_name" {
			return "metric.name"
		}
		if path := topFields[signal][f.Name]; path != "" {
			return prefix + path
		}
		return ""
	case placeBody:
		path := prefix + bodyObject
		for part := range strings.SplitSeq(f.Name, ".") {
			path += fmt.Sprintf("[%q]", part)
		}
		return path
	default:
		return fmt.Sprintf("%sattributes[%q]", prefix, f.Name)
	}
}

// bodyObject is where bodyStatements put the fields of the body.
const bodyObject = `cache["body"]`

// bodyStatements must run before an OTTL condition or value reads a field of the body. A text
// that is not valid JSON fails to parse, which must not stop the statement with the condition.
func bodyStatements(prefix string) []string {
	return []string{
		fmt.Sprintf("set(%[1]s%[2]s, ParseJSON(%[1]sbody)) where IsString(%[1]sbody) and IsMatch(%[1]sbody, %[3]q)", prefix, bodyObject, jsonObjectPattern),
		fmt.Sprintf("set(%[1]s%[2]s, %[1]sbody) where IsMap(%[1]sbody)", prefix, bodyObject),
	}
}

// ottlParents are the conditions for reading a field of the body. Reading a field of a text
// or a number is an error.
func (f FieldRef) ottlParents(prefix string) []string {
	path := prefix + bodyObject
	parts := strings.Split(f.Name, ".")
	out := []string{fmt.Sprintf("IsMap(%s)", path)}
	for _, part := range parts[:len(parts)-1] {
		path += fmt.Sprintf("[%q]", part)
		out = append(out, fmt.Sprintf("IsMap(%s)", path))
	}
	return out
}

var resourceFieldPrefixes = []string{"service.", "k8s.", "host.", "container.", "cloud.", "os.", "process.", "telemetry.", "deployment."}

// isResource goes by the OpenTelemetry names when the field has no place.
func (f FieldRef) isResource() bool {
	return f.Place == placeResource || f.Place == placeAny && hasResourceName(f.Name)
}

func hasResourceName(name string) bool {
	return slices.ContainsFunc(resourceFieldPrefixes, func(prefix string) bool { return strings.HasPrefix(name, prefix) })
}
