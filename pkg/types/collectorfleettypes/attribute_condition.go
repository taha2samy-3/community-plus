package collectorfleettypes

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
)

// AttributeCondition limits a rule to data with an attribute, on the record itself or on its
// resource. Every set part must hold for the same value. With only a name, any value does.
type AttributeCondition struct {
	Attribute      string `json:"attribute,omitempty"`
	AttributeMatch string `json:"attributeMatch,omitempty"`
	// AttributeMin and AttributeMax are inclusive, and only numbers are within them.
	AttributeMin *float64 `json:"attributeMin,omitempty"`
	AttributeMax *float64 `json:"attributeMax,omitempty"`
}

// The names that a SigNoz filter can hold without quotes.
var attributeNameRe = regexp.MustCompile(`^[a-zA-Z_][\w/-]*(\.[\w/-]+)*$`)

// numberPattern is what ClickHouse, Go and the collector all read as a number.
const numberPattern = `^[+-]?([0-9]+[.]?[0-9]*|[.][0-9]+)([eE][+-]?[0-9]+)?$`

var numberRe = regexp.MustCompile(numberPattern)

// Larger whole numbers are not exact.
const maxAttributeNumber = 1 << 53

func (c AttributeCondition) compile() (*regexp.Regexp, error) {
	if c.Attribute == "" {
		if c.AttributeMatch != "" || c.hasRange() {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "enter the name of the attribute")
		}
		return nil, nil
	}
	if containsExpansion(c.Attribute) || containsExpansion(c.AttributeMatch) {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
	}
	if !attributeNameRe.MatchString(c.Attribute) {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "%q is not an attribute name", c.Attribute)
	}
	for _, limit := range []*float64{c.AttributeMin, c.AttributeMax} {
		if limit != nil && !(math.Abs(*limit) <= maxAttributeNumber) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "the number for the attribute value is too large")
		}
	}
	if c.AttributeMin != nil && c.AttributeMax != nil && *c.AttributeMin > *c.AttributeMax {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "the lowest attribute value is above the highest")
	}
	re, err := regexp.Compile(c.AttributeMatch)
	if err != nil {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "invalid regex for the attribute value: %v", err)
	}
	return re, nil
}

func (c AttributeCondition) hasRange() bool {
	return c.AttributeMin != nil || c.AttributeMax != nil
}

// matches takes the result of compile.
func (c AttributeCondition) matches(re *regexp.Regexp, attributes map[string]any, resource map[string]string) bool {
	if c.Attribute == "" {
		return true
	}
	if value, ok := attributes[c.Attribute]; ok && c.accepts(re, attributeText(value)) {
		return true
	}
	value, ok := resource[c.Attribute]
	return ok && c.accepts(re, value)
}

func (c AttributeCondition) accepts(re *regexp.Regexp, text string) bool {
	if !re.MatchString(text) {
		return false
	}
	if !c.hasRange() {
		return true
	}
	number, err := strconv.ParseFloat(text, 64)
	return err == nil && numberRe.MatchString(text) &&
		(c.AttributeMin == nil || number >= *c.AttributeMin) &&
		(c.AttributeMax == nil || number <= *c.AttributeMax)
}

func attributeText(value any) string {
	if number, ok := value.(float64); ok {
		return numberText(number)
	}
	return fmt.Sprint(value)
}

func numberText(number float64) string {
	return strconv.FormatFloat(number, 'f', -1, 64)
}

// ottl is the collector form of matches, with the path prefix of its context. Empty without
// an attribute.
func (c AttributeCondition) ottl(prefix string) string {
	if c.Attribute == "" {
		return ""
	}
	accepts := func(path string) string {
		var parts []string
		if c.AttributeMatch != "" {
			parts = append(parts, fmt.Sprintf("IsMatch(%s, %q)", path, c.AttributeMatch))
		}
		if c.hasRange() {
			parts = append(parts, fmt.Sprintf("IsMatch(%s, %q)", path, numberPattern))
		}
		if c.AttributeMin != nil {
			parts = append(parts, fmt.Sprintf("Double(%s) >= %s", path, numberText(*c.AttributeMin)))
		}
		if c.AttributeMax != nil {
			parts = append(parts, fmt.Sprintf("Double(%s) <= %s", path, numberText(*c.AttributeMax)))
		}
		if len(parts) == 0 {
			return path + " != nil"
		}
		return strings.Join(parts, " and ")
	}
	return fmt.Sprintf("(%s or %s)",
		accepts(fmt.Sprintf("%sattributes[%q]", prefix, c.Attribute)),
		accepts(fmt.Sprintf("resource.attributes[%q]", c.Attribute)))
}

// filter is the form of matches for queries on stored data. Empty without an attribute. It
// names every place and type, because a filter on a bare name reads only the known ones. Not
// for use under NOT, where a missing value is not false.
func (c AttributeCondition) filter() string {
	if c.Attribute == "" {
		return ""
	}
	accepts := func(key string, isText bool) string {
		var parts []string
		if c.AttributeMatch != "" {
			parts = append(parts, key+" REGEXP "+quoteFilterRegex(c.AttributeMatch))
		}
		if c.hasRange() && isText {
			parts = append(parts, key+" REGEXP "+QuoteFilterValue(numberPattern))
		}
		if c.AttributeMin != nil {
			parts = append(parts, key+" >= "+numberText(*c.AttributeMin))
		}
		if c.AttributeMax != nil {
			parts = append(parts, key+" <= "+numberText(*c.AttributeMax))
		}
		if len(parts) == 0 {
			return key + " EXISTS"
		}
		return "(" + strings.Join(parts, " AND ") + ")"
	}
	places := []string{
		accepts("attribute."+c.Attribute+":string", true),
		accepts("attribute."+c.Attribute+":number", false),
	}
	if !c.hasRange() {
		places = append(places, accepts("attribute."+c.Attribute+":bool", false))
	}
	places = append(places, accepts("resource."+c.Attribute, true))
	return "(" + strings.Join(places, " OR ") + ")"
}

// quoteFilterRegex turns off what ClickHouse and the filter do differently from the collector:
// a dot that matches line breaks, and ignoring case in the body.
func quoteFilterRegex(pattern string) string {
	return QuoteFilterValue("(?-is)" + pattern)
}
