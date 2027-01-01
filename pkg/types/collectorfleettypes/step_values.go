package collectorfleettypes

import (
	"crypto/sha3"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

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

	// Text that can be a JSON object. Parsing anything else would only log errors.
	jsonObjectPattern = `^\s*\{`
	keyValuePattern   = `^\s*[^\s=]+=`

	maskText = "****"
)

var (
	jsonObjectRe = regexp.MustCompile(jsonObjectPattern)
	keyValueRe   = regexp.MustCompile(keyValuePattern)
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

type timeLayout struct {
	pattern   string
	statement string
	read      func(string) (time.Time, error)
	re        *regexp.Regexp
}

func newTimeLayout(pattern, statement string, read func(string) (time.Time, error)) timeLayout {
	return timeLayout{pattern: pattern, statement: statement, read: read, re: regexp.MustCompile(pattern)}
}

func unixTime(unit time.Duration) func(string) (time.Time, error) {
	return func(text string) (time.Time, error) {
		number, err := strconv.ParseFloat(text, 64)
		return time.Unix(0, int64(number*float64(unit))).UTC(), err
	}
}

// timeLayouts are tried in their order.
var timeLayouts = map[string][]timeLayout{
	"iso8601": {
		newTimeLayout(`^\d{4}-\d\d-\d\dT.*Z$`, `set({log}time, Time({in}, "%Y-%m-%dT%H:%M:%SZ", "UTC"))`, parseISOTime),
		newTimeLayout(`^\d{4}-\d\d-\d\dT.*[+-]\d\d:\d\d$`, `set({log}time, Time({in}, "%Y-%m-%dT%H:%M:%S%j"))`, parseISOTime),
	},
	"unix":    {newTimeLayout(`^\d+([.]\d+)?$`, `set({log}time_unix_nano, Int(Double({in}) * 1000000000.0))`, unixTime(time.Second))},
	"unix_ms": {newTimeLayout(`^\d+([.]\d+)?$`, `set({log}time_unix_nano, Int(Double({in}) * 1000000.0))`, unixTime(time.Millisecond))},
	"unix_ns": {newTimeLayout(`^\d+$`, `set({log}time_unix_nano, Int({in}))`, unixTime(time.Nanosecond))},
}

func parseISOTime(text string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339Nano, text)
	return parsed.UTC(), err
}
