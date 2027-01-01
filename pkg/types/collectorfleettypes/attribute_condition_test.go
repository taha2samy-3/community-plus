package collectorfleettypes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAttributeCondition(t *testing.T) {
	attributes := map[string]any{"http.status_code": 200.0, "cached": true}
	resource := map[string]string{"k8s.namespace.name": "test"}
	for name, tc := range map[string]struct {
		condition      AttributeCondition
		valid, matches bool
	}{
		"none":              {AttributeCondition{}, true, true},
		"number":            {AttributeCondition{"http.status_code", "^200$"}, true, true},
		"boolean":           {AttributeCondition{"cached", "true"}, true, true},
		"resource":          {AttributeCondition{"k8s.namespace.name", "^test$"}, true, true},
		"other value":       {AttributeCondition{"k8s.namespace.name", "^prod$"}, true, false},
		"exists":            {AttributeCondition{"cached", ""}, true, true},
		"missing":           {AttributeCondition{"user.id", ""}, true, false},
		"value only":        {AttributeCondition{"", "x"}, false, false},
		"broken regex":      {AttributeCondition{"a", "("}, false, false},
		"not a name":        {AttributeCondition{"a = 'b' OR c", ""}, false, false},
		"name with a quote": {AttributeCondition{`a"]`, ""}, false, false},
		"expansion":         {AttributeCondition{"a", "${env:HOME}"}, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			re, err := tc.condition.compile()
			require.Equal(t, tc.valid, err == nil)
			if tc.valid {
				assert.Equal(t, tc.matches, tc.condition.matches(re, attributes, resource))
			}
		})
	}
	condition := AttributeCondition{"k8s.namespace.name", "^test$"}
	assert.Equal(t, `(IsMatch(log.attributes["k8s.namespace.name"], "^test$") or IsMatch(resource.attributes["k8s.namespace.name"], "^test$"))`, condition.ottl("log."))
	assert.Equal(t, `k8s.namespace.name REGEXP '^test$'`, condition.filter())
}
