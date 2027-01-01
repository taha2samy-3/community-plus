package collectorfleettypes

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/SigNoz/signoz/pkg/errors"
)

// AttributeCondition limits a rule to data with an attribute, on the record itself or on its
// resource. An empty AttributeMatch accepts every value.
type AttributeCondition struct {
	Attribute      string `json:"attribute,omitempty"`
	AttributeMatch string `json:"attributeMatch,omitempty"`
}

// The names that a SigNoz filter can hold without quotes.
var attributeNameRe = regexp.MustCompile(`^[a-zA-Z_][\w/-]*(\.[\w/-]+)*$`)

func (c AttributeCondition) compile() (*regexp.Regexp, error) {
	if c.Attribute == "" {
		if c.AttributeMatch != "" {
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
	re, err := regexp.Compile(c.AttributeMatch)
	if err != nil {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "invalid regex for the attribute value: %v", err)
	}
	return re, nil
}

// matches takes the result of compile.
func (c AttributeCondition) matches(re *regexp.Regexp, attributes map[string]any, resource map[string]string) bool {
	if c.Attribute == "" {
		return true
	}
	if value, ok := attributes[c.Attribute]; ok && re.MatchString(attributeText(value)) {
		return true
	}
	value, ok := resource[c.Attribute]
	return ok && re.MatchString(value)
}

func attributeText(value any) string {
	if number, ok := value.(float64); ok {
		return strconv.FormatFloat(number, 'f', -1, 64)
	}
	return fmt.Sprint(value)
}

// ottl is the collector form of matches, with the path prefix of its context. Empty without
// an attribute.
func (c AttributeCondition) ottl(prefix string) string {
	if c.Attribute == "" {
		return ""
	}
	record := fmt.Sprintf("%sattributes[%q]", prefix, c.Attribute)
	resource := fmt.Sprintf("resource.attributes[%q]", c.Attribute)
	if c.AttributeMatch == "" {
		return fmt.Sprintf("(%s != nil or %s != nil)", record, resource)
	}
	return fmt.Sprintf("(IsMatch(%[1]s, %[3]q) or IsMatch(%[2]s, %[3]q))", record, resource, c.AttributeMatch)
}

// filter is the form of matches for queries on stored data. Empty without an attribute.
func (c AttributeCondition) filter() string {
	if c.Attribute == "" {
		return ""
	}
	if c.AttributeMatch == "" {
		return c.Attribute + " EXISTS"
	}
	return c.Attribute + " REGEXP " + QuoteFilterValue(c.AttributeMatch)
}
