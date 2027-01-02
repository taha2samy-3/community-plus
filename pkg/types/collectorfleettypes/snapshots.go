package collectorfleettypes

import (
	"time"

	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/uptrace/bun"
)

const (
	MaxSnapshotNameLength = 128
	MaxSnapshotPayload    = 2 << 20
	MaxSnapshotsPerSignal = 50
)

// CollectorSnapshot stores an AES-256-GCM encrypted recording of sample telemetry for pipeline replay.
type CollectorSnapshot struct {
	bun.BaseModel `bun:"table:collector_snapshot"`

	types.Identifiable
	types.TimeAuditable
	types.UserAuditable

	OrgID       valuer.UUID `bun:"org_id,type:text,notnull"`
	Signal      string      `bun:"signal,type:text,notnull"`
	Name        string      `bun:"name,type:text,notnull"`
	SampleCount int         `bun:"sample_count,notnull"`
	Ciphertext  string      `bun:"ciphertext,type:text,notnull"`
}

type SnapshotParams struct {
	Signal string `query:"signal" required:"true" enum:"logs,metrics,traces" description:"Which signal's snapshot recordings to return."`
}

type PostableSnapshot struct {
	Signal  string   `json:"signal" required:"true" enum:"logs,metrics,traces"`
	Name    string   `json:"name" required:"true"`
	Samples []Record `json:"samples" required:"true"`
}

type GettableSnapshot struct {
	ID          valuer.UUID `json:"id"`
	Signal      string      `json:"signal" enum:"logs,metrics,traces"`
	Name        string      `json:"name"`
	SampleCount int         `json:"sampleCount"`
	CreatedBy   string      `json:"createdBy"`
	CreatedAt   time.Time   `json:"createdAt"`
}

type GettableSnapshotWithSamples struct {
	GettableSnapshot
	Samples []Record `json:"samples"`
}
