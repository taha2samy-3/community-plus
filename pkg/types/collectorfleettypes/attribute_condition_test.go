package collectorfleettypes

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAttributeCondition(t *testing.T) {
	attributes := map[string]any{"http.status_code": 200.0, "cached": true, "size": "12.5", "name": "inf"}
	resource := map[string]string{"k8s.namespace.name": "test"}
	for name, tc := range map[string]struct {
		condition      AttributeCondition
		valid, matches bool
	}{
		"none":              {AttributeCondition{}, true, true},
		"number":            {AttributeCondition{Attribute: "http.status_code", AttributeMatch: "^200$"}, true, true},
		"boolean":           {AttributeCondition{Attribute: "cached", AttributeMatch: "true"}, true, true},
		"resource":          {AttributeCondition{Attribute: "k8s.namespace.name", AttributeMatch: "^test$"}, true, true},
		"other value":       {AttributeCondition{Attribute: "k8s.namespace.name", AttributeMatch: "^prod$"}, true, false},
		"exists":            {AttributeCondition{Attribute: "cached", AttributeMatch: ""}, true, true},
		"missing":           {AttributeCondition{Attribute: "user.id", AttributeMatch: ""}, true, false},
		"value only":        {AttributeCondition{Attribute: "", AttributeMatch: "x"}, false, false},
		"broken regex":      {AttributeCondition{Attribute: "a", AttributeMatch: "("}, false, false},
		"not a name":        {AttributeCondition{Attribute: "a = 'b' OR c", AttributeMatch: ""}, false, false},
		"name with a quote": {AttributeCondition{Attribute: `a"]`, AttributeMatch: ""}, false, false},
		"at least":          {AttributeCondition{Attribute: "http.status_code", AttributeMin: new(200.0)}, true, true},
		"above":             {AttributeCondition{Attribute: "http.status_code", AttributeMin: new(201.0)}, true, false},
		"between":           {AttributeCondition{Attribute: "size", AttributeMin: new(12.0), AttributeMax: new(13.0)}, true, true},
		"below":             {AttributeCondition{Attribute: "size", AttributeMax: new(12.0)}, true, false},
		"not a number":      {AttributeCondition{Attribute: "name", AttributeMin: new(0.0)}, true, false},
		"range of nothing":  {AttributeCondition{AttributeMin: new(0.0)}, false, false},
		"reversed range":    {AttributeCondition{Attribute: "a", AttributeMin: new(2.0), AttributeMax: new(1.0)}, false, false},
		"too large":         {AttributeCondition{Attribute: "a", AttributeMin: new(1e300)}, false, false},
		"expansion":         {AttributeCondition{Attribute: "a", AttributeMatch: "${env:HOME}"}, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			re, err := tc.condition.compile()
			require.Equal(t, tc.valid, err == nil)
			if tc.valid {
				assert.Equal(t, tc.matches, tc.condition.matches(re, attributes, resource))
			}
		})
	}
	condition := AttributeCondition{Attribute: "k8s.namespace.name", AttributeMatch: "^test$"}
	assert.Equal(t, `(IsMatch(log.attributes["k8s.namespace.name"], "^test$") or IsMatch(resource.attributes["k8s.namespace.name"], "^test$"))`, condition.ottl("log."))
	assert.Equal(t, `((attribute.k8s.namespace.name:string REGEXP '(?-is)^test$') OR (attribute.k8s.namespace.name:number REGEXP '(?-is)^test$') OR (attribute.k8s.namespace.name:bool REGEXP '(?-is)^test$') OR (resource.k8s.namespace.name REGEXP '(?-is)^test$'))`, condition.filter())

	size := AttributeCondition{Attribute: "size", AttributeMin: new(0.5)}
	assert.Equal(t, fmt.Sprintf(`(IsMatch(attributes["size"], %[1]q) and Double(attributes["size"]) >= 0.5 or IsMatch(resource.attributes["size"], %[1]q) and Double(resource.attributes["size"]) >= 0.5)`, numberPattern), size.ottl(""))
	assert.Equal(t, fmt.Sprintf(`((attribute.size:string REGEXP '%[1]s' AND attribute.size:string >= 0.5) OR (attribute.size:number >= 0.5) OR (resource.size REGEXP '%[1]s' AND resource.size >= 0.5))`, numberPattern), size.filter())
}
