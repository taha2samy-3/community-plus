package collectorfleettypes

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/parser/filterquery"
	grammar "github.com/SigNoz/signoz/pkg/parser/filterquery/grammar"
)

// numberPattern is what ClickHouse, Go and the collector all read as a number.
const numberPattern = `^[+-]?([0-9]+[.]?[0-9]*|[.][0-9]+)([eE][+-]?[0-9]+)?$`

var numberRe = regexp.MustCompile(numberPattern)

const (
	maxFilterLength = 4096

	opAnd    = "AND"
	opOr     = "OR"
	opNot    = "NOT"
	opIn     = "IN"
	opExists = "EXISTS"
	opRegex  = "REGEXP"
)

// Filter is a condition in the language of the Explorer. Nil matches everything.
type Filter struct {
	op       string
	children []*Filter

	field  FieldRef
	values []string
	re     *regexp.Regexp
	number float64
}

// ParseFilter returns nil for an empty text.
func ParseFilter(signal, text string) (*Filter, error) {
	if strings.TrimSpace(text) == "" {
		return nil, nil
	}
	if len(text) > maxFilterLength {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "a condition can have at most %d characters", maxFilterLength)
	}
	if containsExpansion(text) {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
	}
	tree, _, syntax := filterquery.Parse(text)
	if len(syntax.Errors) > 0 {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "the condition cannot be read: %s", syntax.Errors[0])
	}
	query, ok := tree.(*grammar.QueryContext)
	if !ok || query.Expression() == nil {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "the condition cannot be read")
	}
	return filterParser{signal: signal}.or(query.Expression().OrExpression())
}

type filterParser struct{ signal string }

func (p filterParser) or(ctx grammar.IOrExpressionContext) (*Filter, error) {
	var parts []*Filter
	for _, child := range ctx.AllAndExpression() {
		part, err := p.and(child)
		if err != nil {
			return nil, err
		}
		parts = append(parts, part)
	}
	return joinFilters(opOr, parts...), nil
}

func (p filterParser) and(ctx grammar.IAndExpressionContext) (*Filter, error) {
	var parts []*Filter
	for _, child := range ctx.AllUnaryExpression() {
		part, err := p.primary(child.Primary())
		if err != nil {
			return nil, err
		}
		if child.NOT() != nil {
			part = notFilter(part)
		}
		parts = append(parts, part)
	}
	return joinFilters(opAnd, parts...), nil
}

// joinFilters leaves out nil, which matches everything, so it is only for opOr when no part is.
func joinFilters(op string, parts ...*Filter) *Filter {
	parts = slices.DeleteFunc(parts, func(f *Filter) bool { return f == nil })
	switch len(parts) {
	case 0:
		return nil
	case 1:
		return parts[0]
	}
	return &Filter{op: op, children: parts}
}

func notFilter(f *Filter) *Filter {
	return &Filter{op: opNot, children: []*Filter{f}}
}

func (p filterParser) primary(ctx grammar.IPrimaryContext) (*Filter, error) {
	switch {
	case ctx == nil:
	case ctx.OrExpression() != nil:
		return p.or(ctx.OrExpression())
	case ctx.Comparison() != nil:
		return p.comparison(ctx.Comparison())
	case ctx.FullText() != nil, ctx.Key() != nil, ctx.Value() != nil:
		if p.signal == PipelineSignalLogs {
			return regexFilter(FieldRef{Place: placeTop, Name: "body"}, "(?i)"+regexp.QuoteMeta(unquoteFilter(ctx.GetText())))
		}
	}
	text := ""
	if ctx != nil {
		text = ctx.GetText()
	}
	return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "collectors cannot check %q, so use a field, an operator and a value", text)
}

func (p filterParser) comparison(ctx grammar.IComparisonContext) (*Filter, error) {
	field, err := ParseField(p.signal, ctx.Key().GetText())
	if err != nil {
		return nil, err
	}
	// other has the values that are written differently in the data, such as 200 for 200.0.
	var values, other []string
	add := func(list ...grammar.IValueContext) {
		for _, value := range list {
			text := unquoteFilter(value.GetText())
			values = append(values, text)
			if value.BOOL() != nil {
				other = append(other, strings.ToLower(text))
			} else if number, err := strconv.ParseFloat(text, 64); value.NUMBER() != nil && err == nil && math.Abs(number) <= maxExactNumber {
				other = append(other, numberText(number))
			}
		}
	}
	add(ctx.AllValue()...)
	isIn := false
	isNot := ctx.NOT() != nil
	inValues := func(list grammar.IValueListContext, single grammar.IValueContext) {
		isIn = true
		if list != nil {
			add(list.AllValue()...)
		} else if single != nil {
			add(single)
		}
	}
	if in := ctx.InClause(); in != nil {
		inValues(in.ValueList(), in.Value())
	}
	if in := ctx.NotInClause(); in != nil {
		isNot = true
		inValues(in.ValueList(), in.Value())
	}
	compare := func(op, value string) (*Filter, error) {
		number, err := strconv.ParseFloat(value, 64)
		if err != nil || !numberRe.MatchString(value) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "%s %s needs a number, not %q", field, op, value)
		}
		if err := field.checkNumber(number); err != nil {
			return nil, err
		}
		return &Filter{op: op, field: field, number: number}, nil
	}

	var out *Filter
	switch {
	case isIn:
		out = &Filter{op: opIn, field: field, values: values}
	case ctx.EQUALS() != nil:
		out = &Filter{op: opIn, field: field, values: values}
	case ctx.NOT_EQUALS() != nil, ctx.NEQ() != nil:
		out, isNot = &Filter{op: opIn, field: field, values: values}, true
	case ctx.EXISTS() != nil:
		out = &Filter{op: opExists, field: field}
	case ctx.LT() != nil:
		out, err = compare("<", values[0])
	case ctx.LE() != nil:
		out, err = compare("<=", values[0])
	case ctx.GT() != nil:
		out, err = compare(">", values[0])
	case ctx.GE() != nil:
		out, err = compare(">=", values[0])
	case ctx.BETWEEN() != nil:
		var low, high *Filter
		if low, err = compare(">=", values[0]); err == nil {
			high, err = compare("<=", values[1])
		}
		out = joinFilters(opAnd, low, high)
	case ctx.LIKE() != nil:
		out, err = regexFilter(field, likePattern(values[0]))
	case ctx.ILIKE() != nil:
		out, err = regexFilter(field, "(?i)"+likePattern(values[0]))
	case ctx.CONTAINS() != nil:
		out, err = regexFilter(field, "(?i)"+regexp.QuoteMeta(values[0]))
	case ctx.REGEXP() != nil:
		out, err = regexFilter(field, values[0])
	}
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "collectors cannot check %q", ctx.GetText())
	}
	if out.op == opIn {
		if field.Name == "has_error" && field.Place == placeTop {
			for i, value := range values {
				values[i] = strings.ToLower(value)
			}
		}
		for _, value := range other {
			if !slices.Contains(out.values, value) {
				out.values = append(out.values, value)
			}
		}
	}
	if field.isNumber() && (out.op == opIn || out.op == opRegex) {
		if out.op == opRegex || slices.ContainsFunc(values, func(v string) bool { return !numberRe.MatchString(v) }) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "%s needs a number", field)
		}
		for _, value := range values {
			number, err := strconv.ParseFloat(value, 64)
			if err != nil {
				number = math.Inf(1)
			}
			if err := field.checkNumber(number); err != nil {
				return nil, err
			}
		}
	}
	if field.Name == "has_error" && field.Place == placeTop && (out.op != opIn || slices.ContainsFunc(values, func(v string) bool { return v != "true" && v != "false" })) {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "has_error must be true or false")
	}
	if isNot {
		out = notFilter(out)
	}
	return out, nil
}

// checkNumber refuses whole numbers that do not fit in 64 bits, which collectors cannot read.
func (f FieldRef) checkNumber(number float64) error {
	largest := float64(1 << 62)
	if f.Place == placeTop && f.Name == "duration_ms" {
		largest /= 1e6
	}
	if math.Abs(number) > largest {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "the number for %s is too large", f)
	}
	return nil
}

func regexFilter(field FieldRef, pattern string) (*Filter, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "invalid regex for %s: %v", field, err)
	}
	return &Filter{op: opRegex, field: field, re: re}, nil
}

func likePattern(like string) string {
	var out strings.Builder
	out.WriteString("(?s)^")
	escaped := false
	for _, c := range like {
		switch {
		case escaped:
			out.WriteString(regexp.QuoteMeta(string(c)))
			escaped = false
		case c == '\\':
			escaped = true
		case c == '%':
			out.WriteString(".*")
		case c == '_':
			out.WriteString(".")
		default:
			out.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	return out.String() + "$"
}

func unquoteFilter(text string) string {
	if len(text) < 2 || text[0] != '\'' && text[0] != '"' {
		return text
	}
	quote := text[:1]
	return strings.NewReplacer(`\\`, `\`, `\`+quote, quote).Replace(text[1 : len(text)-1])
}

// fields are all those that the filter reads.
func (f *Filter) fields() []FieldRef {
	if f == nil {
		return nil
	}
	if len(f.children) == 0 {
		return []FieldRef{f.field}
	}
	var out []FieldRef
	for _, child := range f.children {
		out = append(out, child.fields()...)
	}
	return out
}

func (f *Filter) readsBody() bool {
	return slices.ContainsFunc(f.fields(), func(field FieldRef) bool { return field.Place == placeBody })
}

func (f *Filter) readsOnly(accepts func(FieldRef) bool) bool {
	return !slices.ContainsFunc(f.fields(), func(field FieldRef) bool { return !accepts(field) })
}

// onResource reads names without a place from the resource.
func (f *Filter) onResource() *Filter {
	if f == nil {
		return nil
	}
	out := *f
	out.field = f.field.onResource()
	out.children = make([]*Filter, len(f.children))
	for i, child := range f.children {
		out.children[i] = child.onResource()
	}
	return &out
}

// reads tells whether writing one of the fields can change what the filter matches.
func (f *Filter) reads(written []FieldRef) bool {
	return !f.readsOnly(func(field FieldRef) bool { return !slices.ContainsFunc(written, field.overlaps) })
}

func (f *Filter) Matches(r Record) bool {
	if f == nil {
		return true
	}
	switch f.op {
	case opAnd:
		return !slices.ContainsFunc(f.children, func(child *Filter) bool { return !child.Matches(r) })
	case opOr:
		return slices.ContainsFunc(f.children, func(child *Filter) bool { return child.Matches(r) })
	case opNot:
		return !f.children[0].Matches(r)
	}
	return slices.ContainsFunc(r.values(f.field), f.accepts)
}

func (f *Filter) accepts(value any) bool {
	text := valueText(value)
	switch f.op {
	case opExists:
		return true
	case opIn:
		if f.field.isNumber() {
			return slices.ContainsFunc(f.values, func(want string) bool { return sameNumber(want, text) })
		}
		return slices.Contains(f.values, text)
	case opRegex:
		return f.re.MatchString(text)
	}
	if !numberRe.MatchString(text) {
		return false
	}
	number, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return false
	}
	switch f.op {
	case "<":
		return number < f.number
	case "<=":
		return number <= f.number
	case ">":
		return number > f.number
	default:
		return number >= f.number
	}
}

func sameNumber(a, b string) bool {
	x, errX := strconv.ParseFloat(a, 64)
	y, errY := strconv.ParseFloat(b, 64)
	return errX == nil && errY == nil && x == y
}

// ottl is the collector form of Matches, with the path prefix of its context. It is empty for
// nil. A missing field makes every part false, so that NOT means the same as in Matches.
func (f *Filter) ottl(signal, prefix string) string {
	if f == nil {
		return ""
	}
	switch f.op {
	case opAnd, opOr:
		parts := make([]string, len(f.children))
		for i, child := range f.children {
			parts[i] = child.ottl(signal, prefix)
		}
		return "(" + strings.Join(parts, " "+strings.ToLower(f.op)+" ") + ")"
	case opNot:
		return "not (" + f.children[0].ottl(signal, prefix) + ")"
	}
	switch f.field.Place {
	case placeAny:
		attribute, resource := f.field, f.field
		attribute.Place, resource.Place = placeAttribute, placeResource
		return "(" + f.ottlAt(attribute.ottlPath(signal, prefix)) + " or " + f.ottlAt(resource.ottlPath(signal, prefix)) + ")"
	case placeBody:
		return "(" + joinOTTL(append(f.field.ottlParents(prefix), f.ottlAt(f.field.ottlPath(signal, prefix)))...) + ")"
	case placeTop:
		return f.ottlTop(signal, prefix)
	}
	return f.ottlAt(f.field.ottlPath(signal, prefix))
}

func (f *Filter) ottlAt(path string) string {
	switch f.op {
	case opExists:
		return path + " != nil"
	case opIn:
		parts := make([]string, len(f.values))
		for i, value := range f.values {
			parts[i] = fmt.Sprintf("String(%s) == %q", path, value)
		}
		return orOTTL(parts)
	case opRegex:
		return fmt.Sprintf("IsMatch(%s, %q)", path, f.re.String())
	default:
		return fmt.Sprintf("(IsMatch(%[1]s, %[2]q) and Double(%[1]s) %[3]s %[4]s)", path, numberPattern, f.op, numberText(f.number))
	}
}

func orOTTL(parts []string) string {
	if len(parts) == 1 {
		return parts[0]
	}
	return "(" + strings.Join(parts, " or ") + ")"
}

var spanStatuses = map[string]string{"UNSET": "STATUS_CODE_UNSET", "OK": "STATUS_CODE_OK", "ERROR": "STATUS_CODE_ERROR"}

func (f *Filter) ottlTop(signal, prefix string) string {
	path := f.field.ottlPath(signal, prefix)
	switch f.field.Name {
	case "has_error":
		isError := path + " == STATUS_CODE_ERROR"
		switch {
		case slices.Contains(f.values, "true") && slices.Contains(f.values, "false"):
			return "true"
		case slices.Contains(f.values, "true"):
			return isError
		}
		return "not (" + isError + ")"
	case "status_code_string":
		var parts []string
		for _, name := range []string{"UNSET", "OK", "ERROR"} {
			if f.accepts(statusText(name)) {
				parts = append(parts, path+" == "+spanStatuses[name])
			}
		}
		if len(parts) == 0 {
			return "false"
		}
		return orOTTL(parts)
	case "kind_string":
		var parts []string
		for _, name := range []string{"Unspecified", "Internal", "Server", "Client", "Producer", "Consumer"} {
			if f.accepts(name) {
				parts = append(parts, fmt.Sprintf("%s == %q", path, name))
			}
		}
		if len(parts) == 0 {
			return "false"
		}
		return orOTTL(parts)
	case "duration_nano", "duration_ms":
		factor := 1.0
		if f.field.Name == "duration_ms" {
			factor = 1e6
		}
		path = fmt.Sprintf("(%[1]send_time_unix_nano - %[1]sstart_time_unix_nano)", prefix)
		return f.ottlNumber(path, factor)
	case "severity_number":
		return "(" + path + " > 0 and " + f.ottlNumber(path, 1) + ")"
	}
	// The other ones are text, and empty when they are missing. IDs are zeros then.
	if strings.HasSuffix(f.field.Name, "_id") {
		return fmt.Sprintf("(not (IsMatch(%s, \"^0*$\")) and %s)", path, f.ottlAt(path))
	}
	switch f.op {
	case opExists:
		if f.field.Name == "body" {
			return fmt.Sprintf("(%[1]s != nil and String(%[1]s) != \"\")", path)
		}
		return path + ` != ""`
	case opRegex:
		if f.field.Name == "body" {
			return fmt.Sprintf("IsMatch(%s, %q)", path, f.re.String())
		}
		return fmt.Sprintf("(%[1]s != \"\" and IsMatch(%[1]s, %[2]q))", path, f.re.String())
	}
	return f.ottlAt(path)
}

func statusText(name string) string {
	return name[:1] + strings.ToLower(name[1:])
}

// ottlNumber compares whole numbers, which is what the path has.
func (f *Filter) ottlNumber(path string, factor float64) string {
	compare := func(op string, number float64) string {
		return fmt.Sprintf("%s %s %s", path, op, strconv.FormatFloat(number*factor, 'f', 0, 64))
	}
	switch f.op {
	case opExists:
		return "true"
	case opIn:
		parts := make([]string, len(f.values))
		for i, value := range f.values {
			number, _ := strconv.ParseFloat(value, 64)
			parts[i] = compare("==", number)
		}
		return orOTTL(parts)
	}
	return compare(f.op, f.number)
}

// stored is a filter for queries on stored data that finds at least what Matches does. It is
// empty when it cannot leave anything out. Missing values and the names of fields that steps
// create are read differently there, so those parts are left to Matches.
func (f *Filter) stored(signal string) string {
	if f == nil {
		return ""
	}
	switch f.op {
	case opNot:
		return ""
	case opAnd:
		var parts []string
		for _, child := range f.children {
			if part := child.stored(signal); part != "" {
				parts = append(parts, part)
			}
		}
		return strings.Join(parts, " AND ")
	case opOr:
		parts := make([]string, len(f.children))
		for i, child := range f.children {
			if parts[i] = child.stored(signal); parts[i] == "" {
				return ""
			}
		}
		return "(" + strings.Join(parts, " OR ") + ")"
	}
	return f.storedLeaf(signal)
}

func (f *Filter) storedLeaf(signal string) string {
	at := func(key string, isText bool) string {
		switch f.op {
		case opExists:
			return key + " EXISTS"
		case opIn:
			var values []string
			for _, value := range f.values {
				switch {
				case isText:
					values = append(values, QuoteFilterValue(value))
				case numberRe.MatchString(value), value == "true", value == "false":
					values = append(values, value)
				}
			}
			if len(values) == 0 {
				return ""
			}
			return key + " IN (" + strings.Join(values, ", ") + ")"
		case opRegex:
			if !isText {
				return ""
			}
			return key + " REGEXP " + quoteFilterRegex(f.re.String())
		default:
			if isText {
				return "(" + key + " REGEXP " + QuoteFilterValue(numberPattern) + " AND " + key + " " + f.op + " " + numberText(f.number) + ")"
			}
			return key + " " + f.op + " " + numberText(f.number)
		}
	}
	join := func(parts ...string) string {
		parts = slices.DeleteFunc(parts, func(part string) bool { return part == "" })
		if len(parts) == 1 {
			return parts[0]
		}
		return "(" + strings.Join(parts, " OR ") + ")"
	}
	attribute := func() []string {
		name := "attribute." + f.field.Name
		if !fieldNameRe.MatchString(f.field.Name) {
			return nil
		}
		// A regex also reads numbers as text, which a stored number cannot.
		if f.op == opRegex {
			return []string{at(name+":string", true), name + ":number EXISTS", name + ":bool EXISTS"}
		}
		parts := []string{at(name+":string", true)}
		numbers, bools := !slices.ContainsFunc(f.values, func(v string) bool { return !numberRe.MatchString(v) }), false
		if f.op == opExists {
			bools = true
		}
		if f.op == opIn {
			bools = slices.ContainsFunc(f.values, func(v string) bool { return v == "true" || v == "false" })
			if !numbers && slices.ContainsFunc(f.values, func(v string) bool { return numberRe.MatchString(v) }) {
				return []string{name + ":string EXISTS", name + ":number EXISTS", name + ":bool EXISTS"}
			}
		}
		if numbers {
			parts = append(parts, at(name+":number", false))
		}
		if bools {
			parts = append(parts, name+":bool EXISTS")
		}
		return parts
	}
	switch f.field.Place {
	case placeBody:
		return ""
	case placeAttribute:
		return join(attribute()...)
	case placeResource:
		if !fieldNameRe.MatchString(f.field.Name) {
			return ""
		}
		return at("resource."+f.field.Name, true)
	case placeTop:
		return f.storedTop(signal, at)
	}
	if !fieldNameRe.MatchString(f.field.Name) {
		return ""
	}
	// Queries on the resource are much faster, and OpenTelemetry has these names only there.
	if hasResourceName(f.field.Name) {
		return at("resource."+f.field.Name, true)
	}
	return join(append(attribute(), at("resource."+f.field.Name, true))...)
}

func (f *Filter) storedTop(signal string, at func(string, bool) string) string {
	prefix := "log."
	if signal == PipelineSignalTraces {
		prefix = "span."
	}
	switch f.field.Name {
	case TraceDurationField, "metric_name":
		return ""
	case "duration_ms":
		nano := *f
		nano.field.Name = "duration_nano"
		nano.number *= 1e6
		nano.values = nil
		for _, value := range f.values {
			number, _ := strconv.ParseFloat(value, 64)
			nano.values = append(nano.values, numberText(number*1e6))
		}
		return nano.storedLeaf(signal)
	case "severity_number":
		if f.op == "<" || f.op == "<=" {
			return prefix + "severity_number > 0 AND " + at(prefix+"severity_number", false)
		}
		return at(prefix+f.field.Name, false)
	case "duration_nano", "has_error":
		if f.op == opExists {
			return ""
		}
		return at(prefix+f.field.Name, false)
	}
	if f.op == opExists && f.field.Name != "body" {
		return prefix + f.field.Name + ` != ''`
	}
	return at(prefix+f.field.Name, true)
}

// The names that a SigNoz filter can hold without quotes.
var fieldNameRe = regexp.MustCompile(`^[a-zA-Z_][\w/-]*(\.[\w/-]+)*$`)

func QuoteFilterValue(value string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(value) + "'"
}

// quoteFilterRegex turns off what ClickHouse and the filter do differently from the collector:
// a dot that matches line breaks, and ignoring case in the body.
func quoteFilterRegex(pattern string) string {
	return QuoteFilterValue("(?-is)" + pattern)
}

const histogramSuffixes = `[.](?:bucket|count|sum|min|max|quantile)`

// promMatchers are PromQL matchers that find at least the series that Matches does.
func (f *Filter) promMatchers() []string {
	if f == nil {
		return nil
	}
	if f.op == opAnd {
		var out []string
		for _, child := range f.children {
			out = append(out, child.promMatchers()...)
		}
		return out
	}
	negate, leaf := false, f
	if f.op == opNot && len(f.children[0].children) == 0 {
		negate, leaf = true, f.children[0]
	}
	if len(leaf.children) > 0 {
		return nil
	}
	label := strconv.Quote(leaf.field.Name)
	if leaf.field.isMetricName() {
		label = "__name__"
	}
	operators := map[bool]string{false: "=~", true: "!~"}
	switch leaf.op {
	case opExists:
		return []string{label + map[bool]string{false: "!=", true: "="}[negate] + `""`}
	case opIn:
		quoted := make([]string, len(leaf.values))
		for i, value := range leaf.values {
			quoted[i] = regexp.QuoteMeta(value)
		}
		pattern := strings.Join(quoted, "|")
		if label == "__name__" {
			if negate {
				return nil
			}
			pattern = "(?:" + pattern + ")(?:" + histogramSuffixes + ")?"
		}
		return []string{label + operators[negate] + strconv.Quote(pattern)}
	case opRegex:
		pattern := leaf.re.String()
		if label == "__name__" {
			// The name of a histogram has more in SigNoz than in a collector.
			start, isWhole := strings.CutSuffix(pattern, "$")
			if negate || strings.Contains(start, "$") || strings.Contains(start, `\z`) {
				return nil
			}
			if isWhole {
				pattern = start + "(?:" + histogramSuffixes + ")?$"
			}
		}
		// PromQL matches the whole value.
		return []string{label + operators[negate] + strconv.Quote("(?s:.*)(?:"+pattern+")(?s:.*)")}
	}
	if negate {
		return nil
	}
	return []string{label + `!=""`}
}
