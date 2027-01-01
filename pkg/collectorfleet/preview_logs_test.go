package collectorfleet

import (
	"context"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/querier/queriertest"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPreviewLogsRules_LiveSamplesAndEffect(t *testing.T) {
	svc, _, org, _ := newTestFleet(t)
	var countErr error
	svc.SetQuerier(&queriertest.MockQuerier{
		QueryRangeFunc: func(_ context.Context, _ valuer.UUID, req *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
			spec := func(i int) qbtypes.QueryBuilderQuery[qbtypes.LogAggregation] {
				return req.CompositeQuery.Queries[i].Spec.(qbtypes.QueryBuilderQuery[qbtypes.LogAggregation])
			}
			assert.Equal(t, `service.name = 'pay'`, spec(0).Filter.Expression)
			if req.RequestType == qbtypes.RequestTypeRaw {
				return &qbtypes.QueryRangeResponse{Data: qbtypes.QueryData{Results: []any{&qbtypes.RawData{Rows: []*qbtypes.RawRow{{
					Timestamp: time.Unix(1, 0),
					Data: map[string]any{
						"body": "debug", "severity_text": "DEBUG", "severity_number": uint8(5),
						"resources_string":  map[string]string{"service.name": "pay"},
						"attributes_string": map[string]string{"a": "b"},
						"attributes_number": map[string]float64{"n": 1},
					},
				}}}}}}, nil
			}
			if countErr != nil {
				return nil, countErr
			}
			require.Len(t, req.CompositeQuery.Queries, 5)
			assert.Equal(t, `service.name = 'pay' AND (log.body REGEXP '(?-is)x')`, spec(1).Filter.Expression)
			column := func(query string) *qbtypes.ColumnDescriptor { return &qbtypes.ColumnDescriptor{QueryName: query} }
			return &qbtypes.QueryRangeResponse{Data: qbtypes.QueryData{Results: []any{&qbtypes.ScalarData{
				Columns: []*qbtypes.ColumnDescriptor{column("total"), column("kept0"), column("kept1"), column("kept2"), column("kept3")},
				Data:    [][]any{{uint64(1000), uint64(250), uint64(50), uint64(1000), float64(700)}},
			}}}}, nil
		},
	})
	preview := func() *collectorfleettypes.LogPreviewResponse {
		resp, err := svc.PreviewLogsRules(t.Context(), org, &collectorfleettypes.LogPreviewRequest{Service: "pay", Rules: []collectorfleettypes.LogProcessingRule{
			{Type: collectorfleettypes.LogRuleDrop, BelowSeverity: "INFO"},
			{Type: collectorfleettypes.LogRuleSample, BodyMatch: "x", SamplePercent: 50},
		}})
		require.NoError(t, err)
		return resp
	}

	resp := preview()
	assert.Equal(t, collectorfleettypes.LogSample{
		Timestamp: time.Unix(1, 0).UTC(), ServiceName: "pay", Severity: "DEBUG", SeverityNumber: 5, Body: "debug",
		Attributes: map[string]any{"a": "b", "n": 1.0}, Resource: map[string]string{"service.name": "pay"},
	}, resp.Diffs[0].Before)
	assert.Equal(t, &collectorfleettypes.LogEffect{Total: 1000, Dropped: 600, ReductionPercent: 60}, resp.Effect)

	countErr = errors.NewInternalf(errors.CodeInternal, "too slow")
	resp = preview()
	assert.Nil(t, resp.Effect)
	assert.Len(t, resp.Diffs, 1, "the samples must still be shown")
}
