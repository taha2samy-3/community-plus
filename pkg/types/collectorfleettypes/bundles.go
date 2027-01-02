package collectorfleettypes

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/uptrace/bun"
)

const (
	MaxBundleNameLength        = 128
	MaxBundleDescriptionLength = 512
	MaxBundleSteps             = 50
	MaxBundlesPerSignal        = 100
)

// CollectorBundle is a reusable, user-saved processor bundle that can be inserted into any pipeline of the same signal.
type CollectorBundle struct {
	bun.BaseModel `bun:"table:collector_bundle"`

	types.Identifiable
	types.TimeAuditable
	types.UserAuditable

	OrgID       valuer.UUID `bun:"org_id,type:text,notnull"`
	Signal      string      `bun:"signal,type:text,notnull"`
	Name        string      `bun:"name,type:text,notnull"`
	Description string      `bun:"description,type:text,notnull"`
	Steps       string      `bun:"steps,type:text,notnull"`
}

type BundleParams struct {
	Signal string `query:"signal" required:"false" enum:"logs,metrics,traces" description:"Optional signal filter."`
}

type PostableBundle struct {
	Signal      string         `json:"signal" required:"true" enum:"logs,metrics,traces"`
	Name        string         `json:"name" required:"true"`
	Description string         `json:"description,omitempty"`
	Steps       []PipelineStep `json:"steps" required:"true"`
}

type GettableBundle struct {
	ID          valuer.UUID    `json:"id"`
	Signal      string         `json:"signal" enum:"logs,metrics,traces"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Steps       []PipelineStep `json:"steps"`
	CreatedBy   string         `json:"createdBy"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
}

// ValidateBundle checks name, description, signal, and compiles all steps against the signal's OTTL/OTel validator.
func ValidateBundle(req PostableBundle) (name, description, stepsJSON string, err error) {
	if err = ValidatePipelineSignal(req.Signal); err != nil {
		return "", "", "", err
	}
	name = strings.TrimSpace(req.Name)
	if name == "" || len(name) > MaxBundleNameLength {
		return "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "bundle name must have 1 to %d characters", MaxBundleNameLength)
	}
	if containsExpansion(name) {
		return "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
	}
	description = strings.TrimSpace(req.Description)
	if len(description) > MaxBundleDescriptionLength {
		return "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "bundle description must be %d characters or fewer", MaxBundleDescriptionLength)
	}
	if len(req.Steps) == 0 {
		return "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "a bundle must contain at least 1 step")
	}
	if len(req.Steps) > MaxBundleSteps {
		return "", "", "", errors.NewInvalidInputf(errors.CodeInvalidInput, "a bundle can contain at most %d steps", MaxBundleSteps)
	}
	if _, err = compilePipeline(req.Signal, "bundle-validation", PipelineSpec{Steps: req.Steps}); err != nil {
		return "", "", "", err
	}
	raw, err := json.Marshal(req.Steps)
	if err != nil {
		return "", "", "", errors.WrapInternalf(err, errors.CodeInternal, "failed to encode bundle steps")
	}
	return name, description, string(raw), nil
}

func (b CollectorBundle) ToGettable() (GettableBundle, error) {
	var steps []PipelineStep
	if err := json.Unmarshal([]byte(b.Steps), &steps); err != nil {
		return GettableBundle{}, errors.WrapInternalf(err, errors.CodeInternal, "failed to decode steps for bundle %q", b.Name)
	}
	return GettableBundle{
		ID:          b.ID,
		Signal:      b.Signal,
		Name:        b.Name,
		Description: b.Description,
		Steps:       steps,
		CreatedBy:   b.CreatedBy,
		CreatedAt:   b.CreatedAt,
		UpdatedAt:   b.UpdatedAt,
	}, nil
}
