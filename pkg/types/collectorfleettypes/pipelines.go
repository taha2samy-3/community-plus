package collectorfleettypes

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/uptrace/bun"
)

const (
	PipelineSignalMetrics = "metrics"
	PipelineSignalTraces  = "traces"

	// PipelineStateNotApplied means that the cluster does not have the current rules yet.
	// The other states are the ones of a config version.
	PipelineStateNotApplied = "not_applied"
	// PipelineStateRemoving means that the cluster still has rules that were turned off,
	// or that were moved to other clusters.
	PipelineStateRemoving = "removing"

	maxPipelineNameLength = 128
	maxPipelineRules      = 100
)

// CollectorPipeline is a named, ordered list of rules for one signal.
type CollectorPipeline struct {
	bun.BaseModel `bun:"table:collector_pipeline"`

	types.Identifiable
	types.TimeAuditable
	types.UserAuditable

	OrgID       valuer.UUID `bun:"org_id,type:text,notnull"`
	Signal      string      `bun:"signal,type:text,notnull"`
	Name        string      `bun:"name,type:text,notnull"`
	Description string      `bun:"description,type:text,notnull"`
	Enabled     bool        `bun:"enabled,notnull"`
	Position    int         `bun:"position,notnull"`
	Rules       string      `bun:"rules,type:text,notnull"`
	AllClusters bool        `bun:"all_clusters,notnull"`
	ClusterIDs  []string    `bun:"cluster_ids,type:text,notnull"`
}

type PipelineParams struct {
	Signal string `query:"signal" required:"true" enum:"metrics,traces" description:"Which pipelines to return."`
}

type UpdatablePipeline struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Enabled     bool                   `json:"enabled"`
	MetricRules []MetricProcessingRule `json:"metricRules,omitempty"`
	TraceRules  []TraceProcessingRule  `json:"traceRules,omitempty"`
	AllClusters bool                   `json:"allClusters"`
	ClusterIDs  []string               `json:"clusterIds,omitempty"`
}

type PipelineSwitch struct {
	Enabled bool `json:"enabled"`
}

type PostablePipeline struct {
	Signal string `json:"signal"`
	UpdatablePipeline
}

// PipelineOrder holds every pipeline of the signal, first to run first.
type PipelineOrder struct {
	Signal string   `json:"signal"`
	IDs    []string `json:"ids"`
}

type PipelineClusterStatus struct {
	ClusterID   valuer.UUID `json:"clusterId"`
	ClusterName string      `json:"clusterName"`
	State       string      `json:"state"`
	Error       string      `json:"error,omitempty"`
}

type GettablePipeline struct {
	ID     valuer.UUID `json:"id"`
	Signal string      `json:"signal"`
	UpdatablePipeline
	Clusters  []PipelineClusterStatus `json:"clusters"`
	CreatedBy string                  `json:"createdBy"`
	UpdatedBy string                  `json:"updatedBy"`
	CreatedAt time.Time               `json:"createdAt"`
	UpdatedAt time.Time               `json:"updatedAt"`
}

func ValidatePipelineSignal(signal string) error {
	if signal != PipelineSignalMetrics && signal != PipelineSignalTraces {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "signal must be %q or %q", PipelineSignalMetrics, PipelineSignalTraces)
	}
	return nil
}

// Set replaces everything that a user can change. It rejects rules that a collector would not run.
func (p *CollectorPipeline) Set(req UpdatablePipeline) error {
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > maxPipelineNameLength {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "name must have 1 to %d characters", maxPipelineNameLength)
	}
	rules, other := any(req.MetricRules), len(req.TraceRules)
	count := len(req.MetricRules)
	var err error
	if p.Signal == PipelineSignalTraces {
		rules, other, count = req.TraceRules, len(req.MetricRules), len(req.TraceRules)
		_, err = compileTraceRules(req.TraceRules)
	} else {
		_, err = compileMetricRules(req.MetricRules)
	}
	if err != nil {
		return err
	}
	if other > 0 {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "a %s pipeline can only have rules for %s", p.Signal, p.Signal)
	}
	if count == 0 || count > maxPipelineRules {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "a pipeline must have 1 to %d rules", maxPipelineRules)
	}
	encoded, err := json.Marshal(rules)
	if err != nil {
		return errors.WrapInternalf(err, errors.CodeInternal, "failed to encode the rules")
	}
	p.Name = name
	p.Description = strings.TrimSpace(req.Description)
	p.Enabled = req.Enabled
	p.Rules = string(encoded)
	p.AllClusters = req.AllClusters
	p.ClusterIDs = []string{}
	if !req.AllClusters {
		p.ClusterIDs = append(p.ClusterIDs, req.ClusterIDs...)
	}
	return nil
}

func (p CollectorPipeline) RunsIn(clusterID valuer.UUID) bool {
	if !p.Enabled {
		return false
	}
	if p.AllClusters {
		return true
	}
	return slices.Contains(p.ClusterIDs, clusterID.StringValue())
}

func (p CollectorPipeline) addRules(rules *ClusterRules) error {
	var target any
	var metrics []MetricProcessingRule
	var traces []TraceProcessingRule
	if p.Signal == PipelineSignalTraces {
		target = &traces
	} else {
		target = &metrics
	}
	if err := json.Unmarshal([]byte(p.Rules), target); err != nil {
		return errors.WrapInternalf(err, errors.CodeInternal, "failed to decode the rules of pipeline %q", p.Name)
	}
	rules.Metrics = append(rules.Metrics, metrics...)
	rules.Traces = append(rules.Traces, traces...)
	return nil
}

// Revision changes with the rules, and not with the name or the position.
func (p CollectorPipeline) Revision() string {
	sum := sha256.Sum256([]byte(p.Rules))
	return hex.EncodeToString(sum[:8])
}

// PipelineRollout is what the collectors of a cluster were told to run, and what they run.
type PipelineRollout struct {
	Cluster CollectorCluster
	// Latest and Running are the same version once it is applied. Both can be nil.
	Latest  *CollectorConfigVersion
	Running *CollectorConfigVersion
	// State and Error are the ones of Latest.
	State string
	Error string
}

// StatusIn tells what became of the pipeline in a cluster. It is false when the pipeline
// has nothing to do with the cluster.
func (p CollectorPipeline) StatusIn(rollout PipelineRollout) (PipelineClusterStatus, bool) {
	status := PipelineClusterStatus{ClusterID: rollout.Cluster.ID, ClusterName: rollout.Cluster.Name}
	revision := func(version *CollectorConfigVersion) string {
		if version == nil {
			return ""
		}
		return version.Pipelines[p.ID.StringValue()]
	}
	running, latest := revision(rollout.Running), revision(rollout.Latest)
	if !p.RunsIn(rollout.Cluster.ID) {
		status.State = PipelineStateRemoving
		return status, running != "" || latest != "" && rollout.State != VersionStateFailed
	}
	switch p.Revision() {
	case latest:
		status.State, status.Error = rollout.State, rollout.Error
		if running == latest {
			// Another part of the settings can be the one that waits or failed.
			status.State, status.Error = VersionStateApplied, ""
		}
	default:
		status.State = PipelineStateNotApplied
	}
	return status, true
}

// RulesForCluster joins the rules of the pipelines that run in a cluster.
func RulesForCluster(pipelines []CollectorPipeline, clusterID valuer.UUID) (ClusterRules, error) {
	var rules ClusterRules
	for _, pipeline := range pipelines {
		if !pipeline.RunsIn(clusterID) {
			continue
		}
		if err := pipeline.addRules(&rules); err != nil {
			return ClusterRules{}, err
		}
	}
	return rules, nil
}

// ToGettable leaves out chosen clusters that do not exist anymore.
func (p CollectorPipeline) ToGettable(clusters []PipelineClusterStatus, known map[string]struct{}) (GettablePipeline, error) {
	clusterIDs := slices.DeleteFunc(slices.Clone(p.ClusterIDs), func(id string) bool {
		_, ok := known[id]
		return !ok
	})
	var rules ClusterRules
	if err := p.addRules(&rules); err != nil {
		return GettablePipeline{}, err
	}
	return GettablePipeline{
		ID:     p.ID,
		Signal: p.Signal,
		UpdatablePipeline: UpdatablePipeline{
			Name:        p.Name,
			Description: p.Description,
			Enabled:     p.Enabled,
			MetricRules: rules.Metrics,
			TraceRules:  rules.Traces,
			AllClusters: p.AllClusters,
			ClusterIDs:  clusterIDs,
		},
		Clusters:  clusters,
		CreatedBy: p.CreatedBy,
		UpdatedBy: p.UpdatedBy,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}, nil
}
