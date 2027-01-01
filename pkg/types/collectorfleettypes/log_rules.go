package collectorfleettypes

import (
	"fmt"
	"hash/fnv"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
)

const (
	LogRuleDrop            = "drop_log"
	LogRuleKeep            = "keep_log"
	LogRuleSample          = "sample_log"
	LogRuleHideData        = "hide_data"
	LogRuleRedactAttribute = "redact_attribute"

	LogDataEmail  = "email"
	LogDataCard   = "card"
	LogDataIPv4   = "ipv4"
	LogDataSecret = "secret"
	LogDataCustom = "custom"

	// The mask of the redaction processor.
	logDataMask = "****"

	logSampleID      = "signoz.sampling.id"
	logSampleSaved   = "signoz.sampling.saved."
	logSamplePercent = "signoz.sampling.percent"
)

// logSeverities are the first numbers of the OpenTelemetry severity ranges.
var logSeverities = map[string]int{"DEBUG": 5, "INFO": 9, "WARN": 13, "ERROR": 17}

// A value up to its closing quote, which JSON inside of a text escapes, or up to a separator.
const logSecretValue = `\\*["']?\s*[:=]\s*(?:"(?:[^"\\]|\\[\s\S])*"?|'(?:[^'\\]|\\[\s\S])*'?|\\+"[^"]*"?|(?:(?:basic|bearer|digest|token)\s+)?[^\s"',;&]+)`

var logDataPatterns = map[string][]string{
	LogDataEmail: {`[\w.+-]+@[\w-]+(?:\.[\w-]+)+`},
	LogDataCard: {
		`\b(?:4\d{3}|5[1-5]\d{2}|2[2-7]\d{2}|6011|65\d{2})[- ]?\d{4}[- ]?\d{4}[- ]?\d{4}\b`,
		`\b3[47]\d{2}[- ]?\d{6}[- ]?\d{5}\b`,
	},
	LogDataIPv4: {`\b(?:(?:25[0-5]|2[0-4]\d|1?\d?\d)\.){3}(?:25[0-5]|2[0-4]\d|1?\d?\d)\b`},
	LogDataSecret: {
		`\beyJ[\w-]+\.[\w-]+\.[\w-]*`,
		`(?i)\bbearer\s+[\w.~+/=-]+`,
		`(?i)["']?[\w.-]*(?:password|passwd|pwd|secret|token|authorization|(?:api|access|private)[_-]?key)` + logSecretValue,
	},
}

// In structured logs the name of a secret is a key, which the patterns for text do not see.
const logSecretKeyPattern = `(?i)(?:^|[._-])(?:[a-z]*(?:password|passwd|pwd|secret|token|(?:api|access|private|secret)[_-]?key)|(?:proxy-)?authorization|credentials?)$`

// The attributes that the sampler reads and writes.
var logSampleKeys = []string{logSampleID, logSamplePercent, "sampling.randomness", "sampling.threshold"}

type LogSample struct {
	Timestamp      time.Time         `json:"timestamp"`
	ServiceName    string            `json:"serviceName"`
	Severity       string            `json:"severity"`
	SeverityNumber int               `json:"severityNumber"`
	Body           string            `json:"body"`
	Attributes     map[string]any    `json:"attributes,omitempty"`
	Resource       map[string]string `json:"resource,omitempty"`
}

type LogProcessingRule struct {
	Type      string `json:"type"`
	Service   string `json:"service,omitempty"`
	BodyMatch string `json:"bodyMatch,omitempty"`
	// BelowSeverity matches logs that are less severe than DEBUG, INFO, WARN or ERROR.
	BelowSeverity string  `json:"belowSeverity,omitempty"`
	SamplePercent float64 `json:"samplePercent,omitempty"`
	Data          string  `json:"data,omitempty"`
	Pattern       string  `json:"pattern,omitempty"`
	Key           string  `json:"key,omitempty"`
	AttributeCondition
}

type LogPreviewRequest struct {
	Window  string `json:"window,omitempty"`
	Limit   int    `json:"limit,omitempty"`
	Service string `json:"service,omitempty"`
	Filter  string `json:"filter,omitempty"`
	// ClusterIDs limits the samples to these clusters. All when it is empty.
	ClusterIDs []string            `json:"clusterIds,omitempty"`
	Logs       []LogSample         `json:"logs,omitempty"`
	Rules      []LogProcessingRule `json:"rules"`
}

// FilterExpression chooses the stored logs that the preview reads.
func (r LogPreviewRequest) FilterExpression() string {
	return previewFilter(r.Service, r.Filter)
}

type LogSampleDiff struct {
	Before  LogSample  `json:"before"`
	After   *LogSample `json:"after,omitempty"`
	Dropped bool       `json:"dropped"`
	Reason  string     `json:"reason,omitempty"`
	Changes []string   `json:"changes,omitempty"`
}

// LogEffect counts all logs of the time range, not only the samples.
type LogEffect struct {
	Total            int64   `json:"total"`
	Dropped          int64   `json:"dropped"`
	ReductionPercent float64 `json:"reductionPercent"`
}

type LogPreviewResponse struct {
	SampleSource     string          `json:"sampleSource"`
	BeforeCount      int             `json:"beforeCount"`
	AfterCount       int             `json:"afterCount"`
	DroppedCount     int             `json:"droppedCount"`
	ReductionPercent float64         `json:"reductionPercent"`
	Effect           *LogEffect      `json:"effect,omitempty"`
	Diffs            []LogSampleDiff `json:"diffs"`
	GeneratedYAML    string          `json:"generatedYaml,omitempty"`
	Notes            []string        `json:"notes,omitempty"`
	Error            string          `json:"error,omitempty"`
}

type compiledLogRule struct {
	rule   LogProcessingRule
	bodyRe *regexp.Regexp
	dataRe []*regexp.Regexp
	keyRe  *regexp.Regexp
	attrRe *regexp.Regexp
}

func compileLogRules(rules []LogProcessingRule) ([]compiledLogRule, error) {
	if err := checkRuleCount(len(rules)); err != nil {
		return nil, err
	}
	out := make([]compiledLogRule, 0, len(rules))
	for i, r := range rules {
		invalid := func(format string, args ...any) error {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (%s): %s", i+1, r.Type, fmt.Sprintf(format, args...))
		}
		if slices.ContainsFunc([]string{r.Type, r.Service, r.BodyMatch, r.BelowSeverity, r.Data, r.Pattern, r.Key}, containsExpansion) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d: variable expansion syntax (${...}) is not allowed", i+1)
		}
		compiled := compiledLogRule{rule: r}
		if r.BodyMatch != "" {
			re, err := regexp.Compile(r.BodyMatch)
			if err != nil {
				return nil, invalid("invalid text regex: %v", err)
			}
			compiled.bodyRe = re
		}
		if _, ok := logSeverities[r.BelowSeverity]; r.BelowSeverity != "" && !ok {
			return nil, invalid("belowSeverity must be DEBUG, INFO, WARN or ERROR")
		}
		attrRe, err := r.compile()
		if err != nil {
			return nil, invalid("%v", err)
		}
		compiled.attrRe = attrRe
		switch r.Type {
		case LogRuleDrop:
			if r.Service == "" && r.BodyMatch == "" && r.BelowSeverity == "" && r.Attribute == "" {
				return nil, invalid("choose a service, a severity, a text or an attribute, because this would drop every log")
			}
		case LogRuleKeep:
			if r.BelowSeverity != "" {
				return nil, invalid("use a drop rule to choose by severity")
			}
			if r.Service == "" && r.BodyMatch == "" && r.Attribute == "" {
				return nil, invalid("choose a service, a text or an attribute")
			}
		case LogRuleSample:
			if r.SamplePercent <= 0 || r.SamplePercent >= 100 {
				return nil, invalid("samplePercent must be more than 0 and less than 100")
			}
		case LogRuleHideData:
			if r.Service != "" || r.BodyMatch != "" || r.BelowSeverity != "" || r.AttributeCondition != (AttributeCondition{}) {
				return nil, invalid("data is hidden in all logs")
			}
			patterns, ok := logDataPatterns[r.Data]
			if r.Data == LogDataCustom {
				patterns, ok = []string{r.Pattern}, r.Pattern != ""
			}
			if !ok {
				return nil, invalid("choose which data to hide")
			}
			for _, pattern := range patterns {
				re, err := regexp.Compile(pattern)
				if err != nil {
					return nil, invalid("invalid regex: %v", err)
				}
				if re.MatchString("") {
					return nil, invalid("the regex must not match an empty text")
				}
				compiled.dataRe = append(compiled.dataRe, re)
			}
			if r.Data == LogDataSecret {
				compiled.keyRe = regexp.MustCompile(logSecretKeyPattern)
			}
		case LogRuleRedactAttribute:
			if strings.TrimSpace(r.Key) == "" {
				return nil, invalid("key is required")
			}
		default:
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d: unsupported log rule type %q", i+1, r.Type)
		}
		out = append(out, compiled)
	}
	return out, nil
}

func (c compiledLogRule) matches(log LogSample) bool {
	r := c.rule
	if r.Service != "" && log.ServiceName != r.Service {
		return false
	}
	if c.bodyRe != nil && !c.bodyRe.MatchString(log.Body) {
		return false
	}
	if !r.AttributeCondition.matches(c.attrRe, log.Attributes, log.Resource) {
		return false
	}
	return r.BelowSeverity == "" || log.SeverityNumber > 0 && log.SeverityNumber < logSeverities[r.BelowSeverity]
}

// SimulateLogsPreview runs the rules in the order of LogRuleProcessors, which is not the order
// of the list: logs are dropped and sampled by their original content, then data is hidden.
func SimulateLogsPreview(logs []LogSample, rules []LogProcessingRule, sampleSource string) (*LogPreviewResponse, error) {
	compiled, err := compileLogRules(rules)
	if err != nil {
		return nil, err
	}
	if len(logs) > MaxPreviewSamples {
		logs = logs[:MaxPreviewSamples]
	}
	resp := &LogPreviewResponse{SampleSource: sampleSource, BeforeCount: len(logs), Diffs: make([]LogSampleDiff, 0, len(logs))}
	for i, log := range logs {
		diff := LogSampleDiff{Before: log}
		diff.Reason, diff.Dropped = dropLog(log, compiled, i)
		if diff.Dropped {
			resp.DroppedCount++
		} else {
			after, changes := hideLogData(log, compiled)
			diff.After, diff.Changes = &after, changes
		}
		resp.Diffs = append(resp.Diffs, diff)
	}
	resp.AfterCount = resp.BeforeCount - resp.DroppedCount
	resp.ReductionPercent = percentOf(int64(resp.DroppedCount), int64(resp.BeforeCount))
	if resp.GeneratedYAML, err = processorsYAML(LogRuleProcessors(rules)); err != nil {
		return nil, err
	}
	if slices.ContainsFunc(rules, func(r LogProcessingRule) bool { return r.Type == LogRuleSample }) {
		resp.Notes = append(resp.Notes, "A sample is random, so collectors keep other logs than the ones shown here. The first sample rule that matches a log decides.")
	}
	if slices.ContainsFunc(rules, func(r LogProcessingRule) bool { return r.BelowSeverity != "" }) {
		resp.Notes = append(resp.Notes, "Logs without a severity number are not chosen by severity.")
	}
	return resp, nil
}

func dropLog(log LogSample, rules []compiledLogRule, index int) (string, bool) {
	for _, c := range rules {
		switch {
		case c.rule.Type == LogRuleDrop && c.matches(log):
			return "matches a drop rule", true
		case c.rule.Type == LogRuleKeep && !c.matches(log):
			return "does not match a keep rule", true
		}
	}
	for _, c := range rules {
		if c.rule.Type != LogRuleSample || !c.matches(log) {
			continue
		}
		h := fnv.New64a()
		_, _ = fmt.Fprintf(h, "%d/%d/%s", index, log.Timestamp.UnixNano(), log.Body)
		if float64(h.Sum64()%10000)/100 >= c.rule.SamplePercent {
			return fmt.Sprintf("not in the sample of %g%%", c.rule.SamplePercent), true
		}
		return fmt.Sprintf("in the sample of %g%%", c.rule.SamplePercent), false
	}
	return "", false
}

func hideLogData(log LogSample, rules []compiledLogRule) (LogSample, []string) {
	var changes []string
	log.Attributes, log.Resource = maps.Clone(log.Attributes), maps.Clone(log.Resource)
	for _, c := range rules {
		if c.rule.Type != LogRuleRedactAttribute || !c.matches(log) {
			continue
		}
		if _, ok := log.Attributes[c.rule.Key]; ok {
			log.Attributes[c.rule.Key] = "[REDACTED]"
			changes = append(changes, "redacted "+c.rule.Key)
		}
	}
	for _, c := range rules {
		if c.rule.Type != LogRuleHideData {
			continue
		}
		hide := func(key, text string) string {
			if key != "" && c.keyRe != nil && c.keyRe.MatchString(key) {
				return logDataMask
			}
			for _, re := range c.dataRe {
				text = re.ReplaceAllLiteralString(text, logDataMask)
			}
			return text
		}
		if body := hide("", log.Body); body != log.Body {
			log.Body = body
			changes = append(changes, fmt.Sprintf("hid %s in the text", c.rule.Data))
		}
		for _, key := range slices.Sorted(maps.Keys(log.Attributes)) {
			value := attributeText(log.Attributes[key])
			if hidden := hide(key, value); hidden != value {
				log.Attributes[key] = hidden
				changes = append(changes, fmt.Sprintf("hid %s in %s", c.rule.Data, key))
			}
		}
		for _, key := range slices.Sorted(maps.Keys(log.Resource)) {
			if key == clusterNameAttribute {
				continue
			}
			value := log.Resource[key]
			if hidden := hide(key, value); hidden != value {
				log.Resource[key] = hidden
				changes = append(changes, fmt.Sprintf("hid %s in %s", c.rule.Data, key))
			}
		}
	}
	return log, changes
}

func percentOf(part, total int64) float64 {
	if total == 0 {
		return 0
	}
	return math.Round(float64(part)/float64(total)*1000) / 10
}

// logCondition is the OTTL form of compiledLogRule.matches. Empty when the rule covers every log.
func logCondition(r LogProcessingRule, prefix string) string {
	var parts []string
	if r.Service != "" {
		parts = append(parts, fmt.Sprintf(`resource.attributes["service.name"] == %q`, r.Service))
	}
	if r.BelowSeverity != "" {
		parts = append(parts, fmt.Sprintf("%[1]sseverity_number > 0 and %[1]sseverity_number < %[2]d", prefix, logSeverities[r.BelowSeverity]))
	}
	if r.BodyMatch != "" {
		parts = append(parts, fmt.Sprintf("IsMatch(%sbody, %q)", prefix, r.BodyMatch))
	}
	if attribute := r.ottl(prefix); attribute != "" {
		parts = append(parts, attribute)
	}
	return strings.Join(parts, " and ")
}

// LogRuleProcessors returns the collector processors that do what the rules say, in the order
// in which they must run.
func LogRuleProcessors(rules []LogProcessingRule) []NamedProcessor {
	var drops, samples, redactions, values, keys []string
	where := func(statement string, conditions ...string) string {
		conditions = slices.DeleteFunc(conditions, func(c string) bool { return c == "" })
		if len(conditions) > 0 {
			statement += " where " + strings.Join(conditions, " and ")
		}
		return EscapeCollectorDollar(statement)
	}
	for _, r := range rules {
		scope := logCondition(r, "log.")
		switch r.Type {
		case LogRuleDrop:
			drops = append(drops, EscapeCollectorDollar(logCondition(r, "")))
		case LogRuleKeep:
			drops = append(drops, EscapeCollectorDollar("not ("+logCondition(r, "")+")"))
		case LogRuleSample:
			percent := `log.cache["percent"]`
			samples = append(samples, where(fmt.Sprintf("set(%s, Double(%q))", percent, fmt.Sprint(r.SamplePercent)), percent+" == nil", scope))
		case LogRuleRedactAttribute:
			attribute := fmt.Sprintf("log.attributes[%q]", r.Key)
			redactions = append(redactions, where(fmt.Sprintf("set(%s, %q)", attribute, "[REDACTED]"), attribute+" != nil", scope))
		case LogRuleHideData:
			patterns := logDataPatterns[r.Data]
			if r.Data == LogDataCustom {
				patterns = []string{r.Pattern}
			}
			for _, pattern := range patterns {
				values = append(values, EscapeCollectorDollar(pattern))
			}
			if r.Data == LogDataSecret && len(keys) == 0 {
				keys = append(keys, EscapeCollectorDollar(logSecretKeyPattern))
			}
		}
	}

	processors := filterProcessor("filter/logs", "logs", "log_record", drops)
	if len(samples) > 0 {
		// The sampler can only read its percentage and its random number from attributes. Those
		// that a log already has are put aside, because they would change the decision.
		// The rules are decided before that, on the log as it came.
		mark := append([]string{`delete_key(log.cache, "percent")`}, samples...)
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
		mark = append(mark, fmt.Sprintf(`set(log.attributes[%q], log.cache["percent"]) where log.cache["percent"] != nil`, logSamplePercent))
		processors = append(processors, transformProcessor("transform/logs_sample", "log_statements", mark)...)
		processors = append(processors, NamedProcessor{Name: "probabilistic_sampler/logs", Config: map[string]any{
			"sampling_percentage": 100,
			"attribute_source":    "record",
			"from_attribute":      logSampleID,
			"sampling_priority":   logSamplePercent,
			"fail_closed":         false,
		}})
		redactions = append(unmark, redactions...)
	}
	processors = append(processors, transformProcessor("transform/logs", "log_statements", redactions)...)
	if len(values) > 0 {
		config := map[string]any{"allow_all_keys": true, "blocked_values": values, "redact_all_types": true, "summary": "silent"}
		if len(keys) > 0 {
			config["blocked_key_patterns"] = keys
		}
		processors = append(processors, NamedProcessor{Name: "redaction/logs", Config: config})
	}
	return processors
}

// LogKeptQuery counts some of the logs that are left: Percent of those that match Filter. A
// negative Percent takes away logs that another query counted.
type LogKeptQuery struct {
	Filter  string
	Percent float64
}

// LogKeptQueries expresses the drop and sample rules as queries on stored logs, whose results
// add up. Empty when no rule drops logs. No filter negates a rule, because a missing value
// makes a condition neither true nor false, and the query leaves such logs out.
func LogKeptQueries(rules []LogProcessingRule) []LogKeptQuery {
	var keeps, gone []string
	var samples []LogProcessingRule
	for _, r := range rules {
		switch r.Type {
		case LogRuleDrop:
			gone = append(gone, "("+logFilter(r)+")")
		case LogRuleKeep:
			keeps = append(keeps, "("+logFilter(r)+")")
		case LogRuleSample:
			samples = append(samples, r)
		}
	}
	if len(keeps)+len(gone)+len(samples) == 0 {
		return nil
	}
	var queries []LogKeptQuery
	count := func(filter string, percent float64) {
		parts := slices.Clone(keeps)
		if filter != "" {
			parts = append(parts, filter)
		}
		queries = append(queries, LogKeptQuery{Filter: strings.Join(parts, " AND "), Percent: percent})
		if len(gone) > 0 {
			parts = append(parts, "("+strings.Join(gone, " OR ")+")")
			queries = append(queries, LogKeptQuery{Filter: strings.Join(parts, " AND "), Percent: -percent})
		}
	}
	for _, r := range samples {
		filter := logFilter(r)
		if filter == "" {
			count("", r.SamplePercent)
			return queries
		}
		filter = "(" + filter + ")"
		count(filter, r.SamplePercent)
		gone = append(gone, filter)
	}
	count("", 100)
	return queries
}

func logFilter(r LogProcessingRule) string {
	var parts []string
	if r.Service != "" {
		parts = append(parts, "resource.service.name = "+QuoteFilterValue(r.Service))
	}
	if r.BelowSeverity != "" {
		parts = append(parts, fmt.Sprintf("log.severity_number > 0 AND log.severity_number < %d", logSeverities[r.BelowSeverity]))
	}
	if r.BodyMatch != "" {
		parts = append(parts, "log.body REGEXP "+quoteFilterRegex(r.BodyMatch))
	}
	if attribute := r.filter(); attribute != "" {
		parts = append(parts, attribute)
	}
	return strings.Join(parts, " AND ")
}

func QuoteFilterValue(value string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(value) + "'"
}

// NewLogEffect turns the counts of LogKeptQueries into the effect on all logs.
func NewLogEffect(total int64, kept float64) *LogEffect {
	dropped := max(total-int64(math.Round(kept)), 0)
	return &LogEffect{Total: total, Dropped: dropped, ReductionPercent: percentOf(dropped, total)}
}
