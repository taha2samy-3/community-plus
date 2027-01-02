package collectorfleettypes

import (
	"fmt"
	"math"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
)

const (
	HealthHealthy = "healthy"
	HealthWarning = "warning"
	HealthError   = "error"
	HealthUnknown = "unknown"
)

// HealthOptions controls optional cluster health checks (Bindplane Component Health).
type HealthOptions struct {
	WarnDisconnectedPercent int  `json:"warnDisconnectedPercent,omitempty"`
	WarnRolloutPending      bool `json:"warnRolloutPending,omitempty"`
}

func ValidateHealthOptions(opts HealthOptions) (HealthOptions, error) {
	if opts.WarnDisconnectedPercent < 0 || opts.WarnDisconnectedPercent > 100 {
		return HealthOptions{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "warnDisconnectedPercent must be between 0 and 100")
	}
	return opts, nil
}

// HealthReason explains one contributor to a cluster's health state.
type HealthReason struct {
	Component string `json:"component"`
	State     string `json:"state"`
	Message   string `json:"message"`
}

// ClusterHealth is the computed health state of a cluster and its destination.
type ClusterHealth struct {
	State            string         `json:"state"`
	DestinationState string         `json:"destinationState"`
	DropRatePercent  float64        `json:"dropRatePercent,omitempty"`
	QueuePeakPercent float64        `json:"queuePeakPercent,omitempty"`
	Reasons          []HealthReason `json:"reasons"`
}

// HealthTelemetryInput summarizes last-hour exporter delivery for one cluster.
type HealthTelemetryInput struct {
	HasData          bool
	Sent             float64
	Failed           float64
	QueuePeakPercent float64
}

func healthSeverity(state string) int {
	switch state {
	case HealthError:
		return 3
	case HealthWarning:
		return 2
	case HealthHealthy:
		return 1
	default:
		return 0
	}
}

func raiseHealth(cur, candidate string) string {
	if healthSeverity(candidate) > healthSeverity(cur) {
		return candidate
	}
	return cur
}

// ComputeClusterHealth computes Healthy/Warning/Error/Unknown following Bindplane Component Health rules.
func ComputeClusterHealth(
	collectorCount int,
	connectedCount int,
	configState string,
	unappliedChanges bool,
	rollout *Rollout,
	incompatibleCount int,
	opts HealthOptions,
	telemetry *HealthTelemetryInput,
) ClusterHealth {
	out := ClusterHealth{
		State:            HealthHealthy,
		DestinationState: HealthUnknown,
		Reasons:          []HealthReason{},
	}

	if collectorCount == 0 {
		out.State = HealthUnknown
		out.Reasons = append(out.Reasons, HealthReason{
			Component: "collectors",
			State:     HealthUnknown,
			Message:   "No collectors are assigned to this cluster.",
		})
		return out
	}

	// Destination health (last hour). Evaluate queue saturation independently of sent/failed counts.
	if telemetry != nil && telemetry.HasData {
		total := telemetry.Sent + telemetry.Failed
		queuePct := math.Round(telemetry.QueuePeakPercent*10) / 10
		out.QueuePeakPercent = queuePct
		if total > 0 {
			dropPct := math.Round((telemetry.Failed/total)*1000) / 10
			out.DropRatePercent = dropPct
			switch {
			case dropPct >= 1.0 || queuePct >= 100.0:
				out.DestinationState = HealthError
				out.Reasons = append(out.Reasons, HealthReason{
					Component: "destination",
					State:     HealthError,
					Message:   fmt.Sprintf("SigNoz exporter dropped %.1f%% of data (queue peak %.0f%%).", dropPct, queuePct),
				})
			case dropPct > 0 || queuePct >= 90.0:
				out.DestinationState = HealthWarning
				out.Reasons = append(out.Reasons, HealthReason{
					Component: "destination",
					State:     HealthWarning,
					Message:   fmt.Sprintf("SigNoz exporter dropped %.1f%% of data (queue peak %.0f%%).", dropPct, queuePct),
				})
			default:
				out.DestinationState = HealthHealthy
				out.Reasons = append(out.Reasons, HealthReason{
					Component: "destination",
					State:     HealthHealthy,
					Message:   fmt.Sprintf("Delivering normally (queue peak %.0f%%).", queuePct),
				})
			}
			out.State = raiseHealth(out.State, out.DestinationState)
		} else {
			switch {
			case queuePct >= 100.0:
				out.DestinationState = HealthError
				out.Reasons = append(out.Reasons, HealthReason{
					Component: "destination",
					State:     HealthError,
					Message:   fmt.Sprintf("SigNoz exporter queue is full (queue peak %.0f%%) with no data delivered.", queuePct),
				})
				out.State = raiseHealth(out.State, out.DestinationState)
			case queuePct >= 90.0:
				out.DestinationState = HealthWarning
				out.Reasons = append(out.Reasons, HealthReason{
					Component: "destination",
					State:     HealthWarning,
					Message:   fmt.Sprintf("SigNoz exporter queue is saturated (queue peak %.0f%%) with no data delivered.", queuePct),
				})
				out.State = raiseHealth(out.State, out.DestinationState)
			default:
				out.Reasons = append(out.Reasons, HealthReason{
					Component: "destination",
					State:     HealthUnknown,
					Message:   "No exporter telemetry reported in the last hour.",
				})
			}
		}
	} else if telemetry != nil && !telemetry.HasData {
		out.Reasons = append(out.Reasons, HealthReason{
			Component: "destination",
			State:     HealthUnknown,
			Message:   "No exporter telemetry reported in the last hour.",
		})
	}

	// Rollout & collector errors.
	if rollout != nil {
		switch {
		case rollout.Aborted:
			out.State = raiseHealth(out.State, HealthWarning)
			out.Reasons = append(out.Reasons, HealthReason{
				Component: "rollout",
				State:     HealthWarning,
				Message:   "Latest rollout was aborted.",
			})
		case rollout.Paused:
			out.State = raiseHealth(out.State, HealthWarning)
			out.Reasons = append(out.Reasons, HealthReason{
				Component: "rollout",
				State:     HealthWarning,
				Message:   "Rollout is paused.",
			})
		case configState == VersionStateFailed || rollout.ExceededMaxErrors():
			out.State = raiseHealth(out.State, HealthError)
			out.Reasons = append(out.Reasons, HealthReason{
				Component: "rollout",
				State:     HealthError,
				Message:   fmt.Sprintf("%d collector(s) failed to apply the latest config.", rollout.Failed),
			})
		case rollout.Failed > 0:
			out.State = raiseHealth(out.State, HealthWarning)
			out.Reasons = append(out.Reasons, HealthReason{
				Component: "rollout",
				State:     HealthWarning,
				Message:   fmt.Sprintf("%d collector(s) errored within maxErrors limit (%d).", rollout.Failed, rollout.MaxErrors),
			})
		}
	}

	if incompatibleCount > 0 {
		out.State = raiseHealth(out.State, HealthWarning)
		out.Reasons = append(out.Reasons, HealthReason{
			Component: "compatibility",
			State:     HealthWarning,
			Message:   fmt.Sprintf("%d collector(s) lack required components for the latest config.", incompatibleCount),
		})
	}

	// Optional opt-in checks.
	if opts.WarnDisconnectedPercent > 0 && collectorCount > 0 {
		disconnected := collectorCount - connectedCount
		pct := float64(disconnected) / float64(collectorCount) * 100.0
		if pct >= float64(opts.WarnDisconnectedPercent) {
			out.State = raiseHealth(out.State, HealthWarning)
			out.Reasons = append(out.Reasons, HealthReason{
				Component: "collectors",
				State:     HealthWarning,
				Message:   fmt.Sprintf("%d of %d collectors disconnected (%.0f%% >= %d%% threshold).", disconnected, collectorCount, pct, opts.WarnDisconnectedPercent),
			})
		}
	}
	if opts.WarnRolloutPending && unappliedChanges {
		out.State = raiseHealth(out.State, HealthWarning)
		out.Reasons = append(out.Reasons, HealthReason{
			Component: "rollout",
			State:     HealthWarning,
			Message:   "Saved changes are waiting to be rolled out.",
		})
	}

	// Unknown destination alone keeps Healthy if nothing else is wrong; if zero connected and no error, Unknown.
	if connectedCount == 0 && out.State == HealthHealthy {
		out.State = HealthUnknown
		out.Reasons = append(out.Reasons, HealthReason{
			Component: "collectors",
			State:     HealthUnknown,
			Message:   "No collectors are currently connected.",
		})
	}

	// Provide a clean summary reason when Healthy and no telemetry message was added.
	if len(out.Reasons) == 0 {
		out.Reasons = append(out.Reasons, HealthReason{
			Component: "cluster",
			State:     HealthHealthy,
			Message:   fmt.Sprintf("%d/%d collectors connected and healthy.", connectedCount, collectorCount),
		})
	}
	_ = time.Second
	return out
}
