package collectorfleettypes

import (
	"crypto/sha3"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
)

const (
	LogDataEmail  = "email"
	LogDataCard   = "card"
	LogDataIPv4   = "ipv4"
	LogDataIPv6   = "ipv6"
	LogDataPhone  = "phone"
	LogDataIBAN   = "iban"
	LogDataSecret = "secret"

	// Text that can be a JSON object or XML element. Parsing anything else would only log errors.
	jsonObjectPattern = `^\s*\{`
	keyValuePattern   = `^\s*[^\s=]+=`
	xmlElementPattern = `^\s*<`

	maskText = "****"
)

var (
	jsonObjectRe = regexp.MustCompile(jsonObjectPattern)
	keyValueRe   = regexp.MustCompile(keyValuePattern)
	xmlElementRe = regexp.MustCompile(xmlElementPattern)
)

// logSeverities are the first numbers of the OpenTelemetry severity ranges.
var logSeverities = map[string]int{"TRACE": 1, "DEBUG": 5, "INFO": 9, "WARN": 13, "ERROR": 17, "FATAL": 21}

var severityNames = []string{"TRACE", "DEBUG", "INFO", "WARN", "ERROR", "FATAL"}

// A value up to its closing quote, which JSON inside of a text escapes, or up to a separator.
const secretValuePattern = `\\*["']?\s*(?:=>|[:=])\s*(?:\[[^\]]*\]?|\{[^}]*\}?|"(?:[^"\\]|\\[\s\S])*"?|'(?:[^'\\]|\\[\s\S])*'?|\\+"[^"]*"?|(?:(?:basic|bearer|digest|token)\s+)?[^\s"',;&]+)`

var maskPatterns = map[string][]string{
	LogDataEmail: {`[\w.+-]+@[\w-]+(?:\.[\w-]+)+`},
	LogDataCard: {
		`\b(?:4\d{3}|5[1-5]\d{2}|2[2-7]\d{2}|6011|65\d{2})[- ]?\d{4}[- ]?\d{4}[- ]?\d{4}\b`,
		`\b3[47]\d{2}[- ]?\d{6}[- ]?\d{5}\b`,
	},
	LogDataIPv4:  {`\b(?:(?:25[0-5]|2[0-4]\d|1?\d?\d)\.){3}(?:25[0-5]|2[0-4]\d|1?\d?\d)\b`},
	LogDataIPv6:  {`\b(?:[0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}\b`, `\b(?:[0-9a-fA-F]{1,4}:){1,6}(?::[0-9a-fA-F]{1,4}){1,6}\b`},
	LogDataPhone: {`\+\d{1,3}[ .-]?(?:\(\d{1,4}\)[ .-]?)?\d{2,4}(?:[ .-]?\d{2,4}){2,3}\b`},
	LogDataIBAN:  {`\b[A-Z]{2}\d{2}(?: ?[A-Z0-9]{4}){2,7}(?: ?[A-Z0-9]{1,3})?\b`},
	LogDataSecret: {
		`\beyJ[\w-]+\.[\w-]+\.[\w-]*`,
		`(?i)\bbearer\s+[\w.~+/=-]+`,
		`(?i)["']?[\w.-]*(?:password|passwd|pwd|secret|token|authorization|(?:api|access|private)[_-]?key)` + secretValuePattern,
		`(?i)\b(?:set-)?cookie\\*["']?\s*[:=]\s*\\*["']?[^\s=;,"']+=[^\s;"']*(?:;\s*[^\s=;"']+(?:=[^\s;"']*)?)*`,
		// The login of an address.
		`://[^\s:/?#@]*:[^\s/?#@]+@`,
	},
}

// In structured data the name of a secret is a key, which the patterns for text do not see.
const secretKeyPattern = `(?i)(?:^|[._-])(?:[a-z]*(?:password|passwd|pwd|secret|token|(?:api|access|private|secret)[_-]?key)|(?:proxy-)?authorization|credentials?|(?:set-)?cookie)(?:[.]\d+)*$`

func (s *compiledStep) compileMask(signal string) error {
	for _, data := range s.Data {
		patterns, ok := maskPatterns[data]
		if !ok {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "there is no data of type %q to hide", data)
		}
		for _, pattern := range patterns {
			s.maskRe = append(s.maskRe, regexp.MustCompile(pattern))
		}
		if data == LogDataSecret {
			s.keyRe = regexp.MustCompile(secretKeyPattern)
		}
	}
	for _, pattern := range s.Patterns {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "invalid regex: %v", err)
		}
		if re.MatchString("") {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "the regex %q must not match an empty text", pattern)
		}
		s.maskRe = append(s.maskRe, re)
	}
	if len(s.maskRe) == 0 {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "choose which data to hide")
	}
	if !slices.Contains([]string{"", MaskWithText, MaskWithHash}, s.MaskWith) {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "maskWith must be text or hash")
	}
	s.SkipFields = slices.Clone(s.SkipFields)
	for i, name := range s.SkipFields {
		field, err := ParseField(signal, name)
		if err != nil {
			return err
		}
		if field.Place == placeTop || field.Place == placeBody {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "%s cannot be skipped, only attributes can", field)
		}
		s.SkipFields[i] = field.Name
	}
	return nil
}

func (s *compiledStep) hide(key, text string) string {
	replace := func(text string) string {
		if s.MaskWith == MaskWithHash {
			sum := sha3.Sum256([]byte(text))
			return hex.EncodeToString(sum[:])
		}
		return maskText
	}
	if key != "" {
		if slices.Contains(s.SkipFields, key) {
			return text
		}
		if s.keyRe != nil && s.keyRe.MatchString(key) {
			return replace(text)
		}
	}
	for _, re := range s.maskRe {
		text = re.ReplaceAllStringFunc(text, replace)
	}
	return text
}

func (s *compiledStep) mask(r *Record) {
	r.Body = s.hide("", r.Body)
	// The name of a span cannot be a hash in collectors.
	for _, re := range s.maskRe {
		r.Name = re.ReplaceAllString(r.Name, maskText)
	}
	for key, text := range r.Attributes {
		value := valueText(text)
		if hidden := s.hide(key, value); hidden != value {
			r.Attributes[key] = hidden
		}
	}
}

func (s *compiledStep) maskResource(r *Record) {
	for key, value := range r.Resource {
		if key != clusterNameAttribute {
			r.Resource[key] = s.hide(key, value)
		}
	}
}

func (s *compiledStep) parse(text string) map[string]any {
	read := map[string]any{}
	prefix := strings.TrimSuffix(s.Prefix, ".")
	switch s.Format {
	case ParseFormatJSON:
		var object map[string]any
		if jsonObjectRe.MatchString(text) && json.Unmarshal([]byte(text), &object) == nil {
			flattenInto(read, prefix, object)
		}
	case ParseFormatKeyValue:
		if keyValueRe.MatchString(text) {
			flattenInto(read, prefix, parseKeyValues(text))
		}
	case ParseFormatGrok:
		if named, err := s.grok.ParseTypedString(text); err == nil {
			for name, value := range named {
				if number, ok := value.(int); ok {
					named[name] = float64(number)
				}
			}
			flattenInto(read, prefix, named)
		}
	case ParseFormatCSV:
		if named := parseCSVRowValues(text, s.CSVHeaders, s.csvDelim); len(named) > 0 {
			flattenInto(read, prefix, named)
		}
	case ParseFormatXML:
		if xmlElementRe.MatchString(text) {
			if named, err := parseSimplifiedXMLMap(text); err == nil && len(named) > 0 {
				flattenInto(read, prefix, named)
			}
		}
	default:
		match := s.re.FindStringSubmatch(text)
		if match == nil {
			return read
		}
		named := map[string]any{}
		for i, name := range s.re.SubexpNames() {
			if name != "" {
				named[name] = match[i]
			}
		}
		flattenInto(read, prefix, named)
	}
	return read
}

// parseKeyValues is empty when a part has no value, as the function of collectors is.
func parseKeyValues(text string) map[string]any {
	out := map[string]any{}
	var part strings.Builder
	var quote rune
	add := func() bool {
		pair := strings.TrimSpace(part.String())
		part.Reset()
		if pair == "" {
			return true
		}
		key, value, ok := strings.Cut(pair, "=")
		if !ok {
			return false
		}
		out[strings.Trim(strings.TrimSpace(key), `"'`)] = strings.Trim(strings.TrimSpace(value), `"'`)
		return true
	}
	for _, c := range text {
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == ' ':
			if !add() {
				return nil
			}
			continue
		}
		part.WriteRune(c)
	}
	if quote != 0 || !add() {
		return nil
	}
	return out
}

// flattenInto names nested values as the flatten function of collectors does.
func flattenInto(out map[string]any, prefix string, value any) {
	join := func(key string) string {
		if prefix == "" {
			return key
		}
		return prefix + "." + key
	}
	switch value := value.(type) {
	case map[string]any:
		for key, child := range value {
			flattenInto(out, join(key), child)
		}
	case []any:
		for i, child := range value {
			name := join(strconv.Itoa(i))
			// The items of a list in a list have both numbers without a dot.
			if nested, ok := child.([]any); ok {
				for j, item := range nested {
					flattenInto(out, name+strconv.Itoa(j), item)
				}
				continue
			}
			flattenInto(out, name, child)
		}
	default:
		out[prefix] = value
	}
}

func isEmptyAttributeValue(value any) bool {
	switch v := value.(type) {
	case nil:
		return true
	case string:
		return len(v) == 0
	case []any:
		return len(v) == 0
	case map[string]any:
		return len(v) == 0
	default:
		return false
	}
}

func parseCSVRowValues(text string, headers []string, delim rune) map[string]any {
	trimmed := strings.Trim(text, "\r\n")
	if trimmed == "" || len(headers) == 0 {
		return nil
	}
	reader := csv.NewReader(strings.NewReader(trimmed))
	reader.Comma = delim
	reader.FieldsPerRecord = len(headers)
	fields, err := reader.Read()
	if err != nil || len(fields) != len(headers) {
		return nil
	}
	if _, extraErr := reader.Read(); extraErr != io.EOF {
		return nil
	}
	out := make(map[string]any, len(headers))
	for i, h := range headers {
		out[h] = fields[i]
	}
	return out
}

type xmlNode struct {
	name     string
	text     strings.Builder
	children []*xmlNode
}

func parseSimplifiedXMLMap(raw string) (map[string]any, error) {
	dec := xml.NewDecoder(strings.NewReader(raw))
	root := &xmlNode{}
	stack := []*xmlNode{root}
	const maxDepth = 32
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if len(stack) > maxDepth {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "exceeded maximum XML nesting depth")
			}
			node := &xmlNode{name: t.Name.Local}
			parent := stack[len(stack)-1]
			parent.children = append(parent.children, node)
			stack = append(stack, node)
		case xml.EndElement:
			if len(stack) <= 1 {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "unexpected closing XML tag")
			}
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) > 1 {
				stack[len(stack)-1].text.Write(t)
			}
		}
	}
	if len(stack) != 1 || len(root.children) == 0 {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "invalid XML document")
	}
	return xmlChildrenToMap(root), nil
}

func xmlChildrenToMap(parent *xmlNode) map[string]any {
	counts := make(map[string]int, len(parent.children))
	for _, child := range parent.children {
		counts[child.name]++
	}
	out := make(map[string]any, len(counts))
	for _, child := range parent.children {
		if len(child.children) == 0 {
			val := child.text.String()
			if val == "" {
				continue
			}
			if counts[child.name] > 1 {
				existing, _ := out[child.name].([]any)
				out[child.name] = append(existing, val)
			} else {
				out[child.name] = val
			}
			continue
		}
		nested := xmlChildrenToMap(child)
		if len(nested) == 0 {
			continue
		}
		if counts[child.name] > 1 {
			existing, _ := out[child.name].([]any)
			out[child.name] = append(existing, nested)
		} else {
			out[child.name] = nested
		}
	}
	return out
}
