package querier

import (
	"testing"

	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/stretchr/testify/assert"
)

func TestJoinLabels_ValueWithNullBytes_IsAnotherGroup(t *testing.T) {
	label := func(name string) *qbtypes.Label {
		return &qbtypes.Label{Key: telemetrytypes.TelemetryFieldKey{Name: name}}
	}

	one := joinLabels([]*qbtypes.Label{label("a")}, []string{"x\x00b\x00y"})
	two := joinLabels([]*qbtypes.Label{label("a"), label("b")}, []string{"x", "y"})

	assert.NotEqual(t, one, two)
}
