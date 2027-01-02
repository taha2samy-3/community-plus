package collectorfleettypes

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

type TelemetryParams struct {
	Window    string `query:"window" default:"15m" enum:"15m,1h,6h" description:"How far back to look."`
	Cluster   string `query:"cluster" description:"ID of a cluster. All clusters when empty."`
	Collector string `query:"collector" description:"UID of a collector. All collectors when empty."`
}

// CollectorTelemetry is what the collectors tell about their own work in the time range.
type CollectorTelemetry struct {
	Window     string           `json:"window"`
	CheckedAt  time.Time        `json:"checkedAt"`
	Signals    []SignalVolume   `json:"signals"`
	Sources    []SourceVolume   `json:"sources"`
	Pipelines  []PipelineVolume `json:"pipelines"`
	Collectors []CollectorUsage `json:"collectors"`
	Error      string           `json:"error,omitempty"`
}

type SignalVolume struct {
	Signal   string  `json:"signal"`
	Received float64 `json:"received"`
	// Refused data was sent again or lost by the app, because the collector was too busy.
	Refused float64 `json:"refused"`
	Sent    float64 `json:"sent"`
	Failed  float64 `json:"failed"`
}

// SourceVolume has no SourceID for data that apps send over OTLP, and for Prometheus
// endpoints, which have a status of their own.
type SourceVolume struct {
	SourceID string  `json:"sourceId,omitempty"`
	Name     string  `json:"name"`
	Kind     string  `json:"kind"`
	Signal   string  `json:"signal"`
	Received float64 `json:"received"`
	Refused  float64 `json:"refused"`
	// Errors are values that could not be read, such as for a missing permission.
	Errors float64 `json:"errors"`
}

type PipelineVolume struct {
	ID string `json:"id"`
	// Dropped is the data that the steps removed.
	Dropped float64      `json:"dropped"`
	Steps   []StepVolume `json:"steps"`
}

// StepVolume counts steps from 1, as in the version that runs.
type StepVolume struct {
	Step    int     `json:"step"`
	Dropped float64 `json:"dropped"`
}

type CollectorUsage struct {
	InstanceUID string `json:"instanceUid"`
	ClusterID   string `json:"clusterId,omitempty"`
	// CPU is in cores.
	CPU           float64      `json:"cpu"`
	MemoryBytes   float64      `json:"memoryBytes"`
	QueueBytes    float64      `json:"queueBytes"`
	QueueCapacity float64      `json:"queueCapacity"`
	Received      float64      `json:"received"`
	Sent          float64      `json:"sent"`
	Failed        float64      `json:"failed"`
	CPUPoints     []UsagePoint `json:"cpuPoints,omitempty"`
	MemoryPoints  []UsagePoint `json:"memoryPoints,omitempty"`
}

type UsagePoint struct {
	At    time.Time `json:"at"`
	Value float64   `json:"value"`
}

const (
	SourceKindApps = "otlp"

	// BalancedReceiver gets spans that another copy of the gateway already counted.
	BalancedReceiver = traceReceiver
)

var stepProcessorPattern = regexp.MustCompile(`^[a-z_]+/([0-9a-f]{12})_([0-9]+)`)

// StepOfProcessor returns the end of the ID of the pipeline and the number of the step that
// a processor belongs to.
func StepOfProcessor(name string) (string, int, bool) {
	match := stepProcessorPattern.FindStringSubmatch(name)
	if match == nil {
		return "", 0, false
	}
	step, err := strconv.Atoi(match[2])
	return match[1], step, err == nil
}

// ReceiverNames are the receivers that a source has in the config of a collector.
func (s ClusterConfigSource) ReceiverNames() []string {
	if SourceKindOf(s.Kind) == SourceKindPrometheus {
		return nil
	}
	// The name does not depend on the platform or the secret.
	receivers, err := s.receivers(SecretBaseDir+"x", platformOf(s.Kind))
	if err != nil {
		return nil
	}
	names := make([]string, len(receivers))
	for i, receiver := range receivers {
		names[i] = receiver.Name
	}
	return names
}

// KindOfReceiver tells what a receiver without a source of its own is.
func KindOfReceiver(name string) (kind, title string) {
	switch base, _, _ := strings.Cut(name, "/"); base {
	case "prometheus":
		return SourceKindPrometheus, "Prometheus endpoints"
	case "otlp":
		return SourceKindApps, "Apps"
	default:
		return base, name
	}
}
