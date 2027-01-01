package collectorfleettypes

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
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
	LogRuleParseJSON       = "parse_json"
	LogRuleParseRegex      = "parse_regex"
	LogRuleSetAttribute    = "set_attribute"
	LogRuleRenameAttribute = "rename_attribute"
	LogRuleRemoveAttribute = "remove_attribute"

	LogDataEmail  = "email"
	LogDataCard   = "card"
	LogDataIPv4   = "ipv4"
	LogDataSecret = "secret"
	LogDataCustom = "custom"

	// Text that can be a JSON object. Parsing anything else would only log errors.
	logJSONPattern = `^\s*\{`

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
	// Key is the attribute that changes. Parse rules read it, or the body when it is empty.
	Key    string `json:"key,omitempty"`
	Target string `json:"target,omitempty"`
	Value  string `json:"value,omitempty"`
	AttributeCondition
}

type LogPreviewRequest struct {
	// Pipeline adds the other saved pipelines to the preview. Without it only Rules run.
	Pipeline *PreviewTarget `json:"pipeline,omitempty"`
	Window   string         `json:"window,omitempty"`
	Limit    int            `json:"limit,omitempty"`
	Service  string         `json:"service,omitempty"`
	Filter   string         `json:"filter,omitempty"`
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
	Before  LogSample     `json:"before"`
	After   *LogSample    `json:"after,omitempty"`
	Dropped bool          `json:"dropped"`
	Steps   []PreviewStep `json:"steps,omitempty"`
	// Older samples are from before the time range, because rules that already run drop new ones.
	Older bool `json:"older,omitempty"`
}

// LogEffect counts all logs of the time range, not only the samples.
type LogEffect struct {
	Total            int64   `json:"total"`
	Dropped          int64   `json:"dropped"`
	ReductionPercent float64 `json:"reductionPercent"`
	// Estimated from this many of the newest logs. 0 when all logs were counted.
	EstimatedFrom int `json:"estimatedFrom,omitempty"`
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
		if slices.ContainsFunc([]string{r.Type, r.Service, r.BodyMatch, r.BelowSeverity, r.Data, r.Pattern, r.Key, r.Target, r.Value}, containsExpansion) {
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
		case LogRuleRedactAttribute, LogRuleSetAttribute, LogRuleRemoveAttribute:
			if strings.TrimSpace(r.Key) == "" {
				return nil, invalid("key is required")
			}
		case LogRuleRenameAttribute:
			if strings.TrimSpace(r.Key) == "" || strings.TrimSpace(r.Target) == "" {
				return nil, invalid("key and target are required")
			}
		case LogRuleParseJSON:
		case LogRuleParseRegex:
			re, err := regexp.Compile(r.Pattern)
			if err != nil {
				return nil, invalid("invalid regex: %v", err)
			}
			if !slices.ContainsFunc(re.SubexpNames(), func(name string) bool { return name != "" }) {
				return nil, invalid("name the parts to read, such as (?P<status>[0-9]+)")
			}
			compiled.dataRe = []*regexp.Regexp{re}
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

// SimulateLogsPreview runs the rules of the pipelines in their order, as collectors do.
func SimulateLogsPreview(logs []LogSample, pipelines []PreviewPipeline[LogProcessingRule], sampleSource string) (*LogPreviewResponse, error) {
	plan, rules, err := planRules(pipelines, compileLogRules)
	if err != nil {
		return nil, err
	}
	resp := &LogPreviewResponse{SampleSource: sampleSource, BeforeCount: len(logs), Diffs: make([]LogSampleDiff, 0, len(logs))}
	skipped := false
	for i, log := range logs {
		diff, sampledBefore := runLogRules(log, planIn(plan, log.Resource[clusterNameAttribute]), i)
		skipped = skipped || sampledBefore
		if diff.Dropped {
			resp.DroppedCount++
		}
		resp.Diffs = append(resp.Diffs, diff)
	}
	resp.AfterCount = resp.BeforeCount - resp.DroppedCount
	resp.ReductionPercent = percentOf(int64(resp.DroppedCount), int64(resp.BeforeCount))
	if resp.GeneratedYAML, err = processorsYAML(LogRuleProcessors(rules)); err != nil {
		return nil, err
	}
	if slices.ContainsFunc(rules, func(r LogProcessingRule) bool { return r.Type == LogRuleSample }) {
		resp.Notes = append(resp.Notes, "A sample is random, so collectors keep other logs than the ones shown here. When sample rules follow each other, the first one that matches a log decides.")
	}
	if skipped {
		resp.Notes = append(resp.Notes, "Sample rules that already run are not applied again, because the stored logs are what they kept.")
	}
	if slices.ContainsFunc(rules, func(r LogProcessingRule) bool { return r.BelowSeverity != "" }) {
		resp.Notes = append(resp.Notes, "Logs without a severity number are not chosen by severity.")
	}
	return resp, nil
}

// runLogRules also tells whether it left out a sample rule whose result is what is stored.
func runLogRules(log LogSample, plan []plannedRule[compiledLogRule], index int) (LogSampleDiff, bool) {
	diff := LogSampleDiff{Before: log}
	log.Attributes, log.Resource = maps.Clone(log.Attributes), maps.Clone(log.Resource)
	if log.Attributes == nil {
		log.Attributes = map[string]any{}
	}
	cluster := log.Resource[clusterNameAttribute]
	sampled, skipped := false, false
	for position, p := range plan {
		c := p.compiled
		if c.rule.Type != LogRuleSample {
			sampled = false
		}
		matches := c.matches(log)
		switch c.rule.Type {
		case LogRuleDrop:
			if matches {
				diff.Steps, diff.Dropped = append(diff.Steps, p.drop("matches the drop rule")), true
			}
		case LogRuleKeep:
			if !matches {
				diff.Steps, diff.Dropped = append(diff.Steps, p.drop("does not match the keep rule")), true
			}
		case LogRuleSample:
			if sampled || !matches {
				continue
			}
			sampled = true
			if p.done != nil && p.done(cluster) {
				skipped = true
				continue
			}
			h := fnv.New64a()
			_, _ = fmt.Fprintf(h, "%d/%d/%d/%s", position, index, log.Timestamp.UnixNano(), log.Body)
			if float64(h.Sum64()%10000)/100 >= c.rule.SamplePercent {
				diff.Steps, diff.Dropped = append(diff.Steps, p.drop("not in the sample of %g%%", c.rule.SamplePercent)), true
			} else {
				diff.Steps = append(diff.Steps, p.step("in the sample of %g%%", c.rule.SamplePercent))
			}
		default:
			if matches {
				for _, change := range c.edit(&log) {
					diff.Steps = append(diff.Steps, p.step("%s", change))
				}
			}
		}
		if diff.Dropped {
			return diff, skipped
		}
	}
	diff.After = &log
	return diff, skipped
}

// edit changes the log as the processor of the rule does, and returns what it changed.
func (c compiledLogRule) edit(log *LogSample) []string {
	r := c.rule
	value, exists := log.Attributes[r.Key]
	switch r.Type {
	case LogRuleHideData:
		return c.hide(log)
	case LogRuleRedactAttribute:
		if exists {
			log.Attributes[r.Key] = "[REDACTED]"
			return []string{"redacted " + r.Key}
		}
	case LogRuleSetAttribute:
		log.Attributes[r.Key] = r.Value
		return []string{fmt.Sprintf("set %s=%q", r.Key, r.Value)}
	case LogRuleRemoveAttribute:
		if exists {
			delete(log.Attributes, r.Key)
			return []string{"removed " + r.Key}
		}
	case LogRuleRenameAttribute:
		if exists && r.Key != r.Target {
			delete(log.Attributes, r.Key)
			log.Attributes[r.Target] = value
			return []string{fmt.Sprintf("renamed %s -> %s", r.Key, r.Target)}
		}
	case LogRuleParseJSON, LogRuleParseRegex:
		text := log.Body
		if r.Key != "" {
			var ok bool
			if text, ok = value.(string); !ok {
				return nil
			}
		}
		read := c.parse(text)
		if len(read) == 0 {
			return nil
		}
		maps.Copy(log.Attributes, read)
		return []string{"read " + strings.Join(slices.Sorted(maps.Keys(read)), ", ")}
	}
	return nil
}

var logJSONRe = regexp.MustCompile(logJSONPattern)

func (c compiledLogRule) parse(text string) map[string]any {
	read := map[string]any{}
	if c.rule.Type == LogRuleParseJSON {
		var object map[string]any
		if logJSONRe.MatchString(text) && json.Unmarshal([]byte(text), &object) == nil {
			flattenInto(read, "", object)
		}
		return read
	}
	re := c.dataRe[0]
	match := re.FindStringSubmatch(text)
	if match == nil {
		return read
	}
	for i, name := range re.SubexpNames() {
		if name != "" {
			read[name] = match[i]
		}
	}
	return read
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
			flattenInto(out, join(strconv.Itoa(i)), child)
		}
	case nil:
	default:
		out[prefix] = value
	}
}

func (c compiledLogRule) hide(log *LogSample) []string {
	var changes []string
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
			if key == "service.name" {
				log.ServiceName = hidden
			}
			changes = append(changes, fmt.Sprintf("hid %s in %s", c.rule.Data, key))
		}
	}
	return changes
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

// logRuleKind groups the rules that one processor can run.
func logRuleKind(r LogProcessingRule) string {
	switch r.Type {
	case LogRuleDrop, LogRuleKeep:
		return LogRuleDrop
	case LogRuleSample, LogRuleHideData:
		return r.Type
	default:
		return "edit"
	}
}

// LogRuleProcessors returns the collector processors that run the rules in their order.
func LogRuleProcessors(rules []LogProcessingRule) []NamedProcessor {
	var processors []NamedProcessor
	var statements []string
	flush := func() {
		processors = append(processors, transformProcessor("transform/logs", "log_statements", statements)...)
		statements = nil
	}
	for _, run := range inRuns(rules, logRuleKind) {
		switch logRuleKind(run[0]) {
		case LogRuleDrop:
			flush()
			conditions := make([]string, len(run))
			for i, r := range run {
				conditions[i] = EscapeCollectorDollar(logCondition(r, ""))
				if r.Type == LogRuleKeep {
					conditions[i] = "not (" + conditions[i] + ")"
				}
			}
			processors = append(processors, filterProcessor("filter/logs", "logs", "log_record", conditions)...)
		case LogRuleSample:
			flush()
			var sampler []NamedProcessor
			sampler, statements = logSampler(run)
			processors = append(processors, sampler...)
		case LogRuleHideData:
			flush()
			processors = append(processors, logRedaction(run))
		default:
			for _, r := range run {
				statements = append(statements, logEdits(r)...)
			}
		}
	}
	flush()
	return numberProcessors(processors)
}

func logEdits(r LogProcessingRule) []string {
	scope := logCondition(r, "log.")
	attribute := fmt.Sprintf("log.attributes[%q]", r.Key)
	exists := attribute + " != nil"
	remove := fmt.Sprintf("delete_key(log.attributes, %q)", r.Key)
	source := attribute
	if r.Key == "" {
		source = "log.body"
	}
	// The condition is part of the first statement only, because what was read can change it.
	read := func(text, pattern string) []string {
		return []string{
			`delete_matching_keys(log.cache, ".*")`,
			ruleStatement(fmt.Sprintf(`merge_maps(log.cache, %s, "upsert")`, text),
				fmt.Sprintf("IsString(%s)", source), fmt.Sprintf("IsMatch(%s, %q)", source, pattern), scope),
			"flatten(log.cache)",
			`merge_maps(log.attributes, log.cache, "upsert")`,
		}
	}
	switch r.Type {
	case LogRuleRedactAttribute:
		return []string{ruleStatement(fmt.Sprintf("set(%s, %q)", attribute, "[REDACTED]"), exists, scope)}
	case LogRuleSetAttribute:
		return []string{ruleStatement(fmt.Sprintf("set(%s, %q)", attribute, r.Value), scope)}
	case LogRuleRemoveAttribute:
		return []string{ruleStatement(remove, scope)}
	case LogRuleRenameAttribute:
		if r.Key == r.Target {
			return nil
		}
		// The cache carries the value, because the condition can be on the attribute itself.
		return []string{
			`delete_matching_keys(log.cache, ".*")`,
			ruleStatement(fmt.Sprintf(`set(log.cache["value"], %s)`, attribute), exists, scope),
			ruleStatement(remove, `log.cache["value"] != nil`),
			ruleStatement(fmt.Sprintf(`set(log.attributes[%q], log.cache["value"])`, r.Target), `log.cache["value"] != nil`),
		}
	case LogRuleParseJSON:
		return read(fmt.Sprintf("ParseJSON(%s)", source), logJSONPattern)
	case LogRuleParseRegex:
		return read(fmt.Sprintf("ExtractPatterns(%s, %q)", source, r.Pattern), r.Pattern)
	}
	return nil
}

// logSampler also returns the statements that must run after it. The sampler can only read its
// percentage and its random number from attributes. Those that a log already has are put aside,
// because they would change the decision.
func logSampler(rules []LogProcessingRule) ([]NamedProcessor, []string) {
	// The rules are decided before that, on the log as it came.
	percent := `log.cache["percent"]`
	mark := []string{`delete_key(log.cache, "percent")`}
	for _, r := range rules {
		mark = append(mark, ruleStatement(fmt.Sprintf("set(%s, Double(%q))", percent, fmt.Sprint(r.SamplePercent)), percent+" == nil", logCondition(r, "log.")))
	}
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
	return append(transformProcessor("transform/logs_sample", "log_statements", mark), NamedProcessor{Name: "probabilistic_sampler/logs", Config: map[string]any{
		"sampling_percentage": 100,
		"attribute_source":    "record",
		"from_attribute":      logSampleID,
		"sampling_priority":   logSamplePercent,
		"fail_closed":         false,
	}}), unmark
}

func logRedaction(rules []LogProcessingRule) NamedProcessor {
	var values []string
	config := map[string]any{"allow_all_keys": true, "redact_all_types": true, "summary": "silent"}
	for _, r := range rules {
		patterns := logDataPatterns[r.Data]
		if r.Data == LogDataCustom {
			patterns = []string{r.Pattern}
		}
		for _, pattern := range patterns {
			values = append(values, EscapeCollectorDollar(pattern))
		}
		if r.Data == LogDataSecret {
			config["blocked_key_patterns"] = []string{EscapeCollectorDollar(logSecretKeyPattern)}
		}
	}
	config["blocked_values"] = values
	return NamedProcessor{Name: "redaction/logs", Config: config}
}

// LogRulesCountable tells whether queries on stored logs can count what the rules drop. They
// cannot when a rule looks at what an earlier one changed, or when logs are sampled twice.
func LogRulesCountable(rules []LogProcessingRule) bool {
	hidden, parsed, samples := false, false, 0
	changed := map[string]bool{}
	for _, run := range inRuns(rules, logRuleKind) {
		for _, r := range run {
			switch r.Type {
			case LogRuleDrop, LogRuleKeep, LogRuleSample:
				if hidden && (r.Service != "" || r.BodyMatch != "" || r.Attribute != "") ||
					r.Attribute != "" && (parsed || changed[r.Attribute]) {
					return false
				}
			case LogRuleHideData:
				hidden = true
			case LogRuleParseJSON, LogRuleParseRegex:
				parsed = true
			default:
				changed[r.Key], changed[r.Target] = true, true
			}
		}
		if run[0].Type == LogRuleSample {
			samples++
		}
	}
	return samples <= 1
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

// DroppedFilter finds stored logs that a drop rule would drop. Empty for other rules.
func (r LogProcessingRule) DroppedFilter() string {
	if r.Type != LogRuleDrop {
		return ""
	}
	return logFilter(r)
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
