package querier

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/SigNoz/signoz/pkg/instrumentation/instrumentationtest"
	"github.com/SigNoz/signoz/pkg/telemetrystore"
	"github.com/SigNoz/signoz/pkg/telemetrystore/telemetrystoretest"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

// synctest fails when a goroutine is still blocked at the end.
func TestQueryRawStream_StopsWithTheClient(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := &querier{
			logger:               instrumentationtest.New().Logger(),
			telemetryStore:       telemetrystoretest.New(telemetrystore.Config{}, &queryMatcherAny{}),
			logStmtBuilder:       &windowRecordingLogStmtBuilder{},
			liveDataRefresh:      5 * time.Second,
			maxConcurrentQueries: 1,
		}
		client := &qbtypes.RawStream{Logs: make(chan *qbtypes.RawRow, 1), Done: make(chan *bool), Error: make(chan error)}

		go q.QueryRawStream(context.Background(), valuer.GenerateUUID(), &qbtypes.QueryRangeRequest{
			RequestType: qbtypes.RequestTypeRawStream,
			CompositeQuery: qbtypes.CompositeQuery{Queries: []qbtypes.QueryEnvelope{{
				Type: qbtypes.QueryTypeBuilder,
				Spec: qbtypes.QueryBuilderQuery[qbtypes.LogAggregation]{Name: "A", Signal: telemetrytypes.SignalLogs},
			}}},
		}, client)

		require.Error(t, <-client.Error)
	})
}
