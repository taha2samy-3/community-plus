package collectorfleettypes

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/uptrace/bun"
)

const (
	PipelineSignalLogs    = "logs"
	PipelineSignalMetrics = "metrics"
	PipelineSignalTraces  = "traces"

	// PipelineStateNotApplied means that the cluster does not have the current rules yet.
	// The other states are the ones of a config version.
	PipelineStateNotApplied = "not_applied"
	// PipelineStateRemoving means that the cluster still has rules that were turned off,
	// or that were moved to other clusters.
	PipelineStateRemoving = "removing"
	// PipelineStateRemovalFailed means that the collectors refused the settings without the
	// rules, and went back to the ones that have them.
	PipelineStateRemovalFailed = "removal_failed"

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
	Signal string `query:"signal" required:"true" enum:"logs,metrics,traces" description:"Which pipelines to return."`
}

type UpdatablePipeline struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Enabled     bool                   `json:"enabled"`
	LogRules    []LogProcessingRule    `json:"logRules,omitempty"`
	MetricRules []MetricProcessingRule `json:"metricRules,omitempty"`
	TraceRules  []TraceProcessingRule  `json:"traceRules,omitempty"`
	AllClusters bool                   `json:"allClusters"`
	ClusterIDs  []string               `json:"clusterIds,omitempty"`
}

type PipelineSwitch struct {
	Enabled *bool `json:"enabled" required:"true" nullable:"false"`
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
	if !slices.Contains([]string{PipelineSignalLogs, PipelineSignalMetrics, PipelineSignalTraces}, signal) {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "signal must be logs, metrics or traces")
	}
	return nil
}

// Set replaces everything that a user can change. It rejects rules that a collector would not run.
func (p *CollectorPipeline) Set(req UpdatablePipeline) error {
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > maxPipelineNameLength {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "name must have 1 to %d characters", maxPipelineNameLength)
	}
	var rules any
	var count int
	var err error
	switch p.Signal {
	case PipelineSignalLogs:
		rules, count = req.LogRules, len(req.LogRules)
		_, err = compileLogRules(req.LogRules)
	case PipelineSignalTraces:
		rules, count = req.TraceRules, len(req.TraceRules)
		_, err = compileTraceRules(req.TraceRules)
	default:
		rules, count = req.MetricRules, len(req.MetricRules)
		_, err = compileMetricRules(req.MetricRules)
	}
	if err != nil {
		return err
	}
	if len(req.LogRules)+len(req.MetricRules)+len(req.TraceRules) > count {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "a %s pipeline can only have rules for %s", p.Signal, p.Signal)
	}
	if count == 0 {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "a pipeline must have a rule")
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

func checkRuleCount(count int) error {
	if count > maxPipelineRules {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "a pipeline can have at most %d rules", maxPipelineRules)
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
	var own ClusterRules
	target := any(&own.Metrics)
	switch p.Signal {
	case PipelineSignalLogs:
		target = &own.Logs
	case PipelineSignalTraces:
		target = &own.Traces
	}
	if err := json.Unmarshal([]byte(p.Rules), target); err != nil {
		return errors.WrapInternalf(err, errors.CodeInternal, "failed to decode the rules of pipeline %q", p.Name)
	}
	rules.Logs = append(rules.Logs, own.Logs...)
	rules.Metrics = append(rules.Metrics, own.Metrics...)
	rules.Traces = append(rules.Traces, own.Traces...)
	return nil
}

// Revision changes with the rules, and not with the name or the position.
func (p CollectorPipeline) Revision() string {
	sum := sha256.Sum256([]byte(p.Rules))
	return hex.EncodeToString(sum[:8])
}

// SnapshotPipelines is stored with a config version. It maps the ID of each pipeline that
// runs in the cluster to "<rank>:<revision>", with a rank among those of the same signal.
func SnapshotPipelines(pipelines []CollectorPipeline, clusterID valuer.UUID) map[string]string {
	snapshot := make(map[string]string, len(pipelines))
	ranks := map[string]int{}
	for _, pipeline := range pipelines {
		if pipeline.RunsIn(clusterID) {
			snapshot[pipeline.ID.StringValue()] = strconv.Itoa(ranks[pipeline.Signal]) + ":" + pipeline.Revision()
			ranks[pipeline.Signal]++
		}
	}
	return snapshot
}

// VersionPipeline is a pipeline as a config version has it.
type VersionPipeline struct {
	ID     string `json:"id"`
	Signal string `json:"signal"`
	Name   string `json:"name"`
	Rules  string `json:"rules"`
}

func NewVersionPipelines(pipelines []CollectorPipeline, clusterID valuer.UUID) []VersionPipeline {
	out := []VersionPipeline{}
	for _, p := range pipelines {
		if p.RunsIn(clusterID) {
			out = append(out, VersionPipeline{ID: p.ID.StringValue(), Signal: p.Signal, Name: p.Name, Rules: p.Rules})
		}
	}
	return out
}

func (p VersionPipeline) ClusterRules() (ClusterRules, error) {
	var rules ClusterRules
	err := CollectorPipeline{Signal: p.Signal, Name: p.Name, Rules: p.Rules}.addRules(&rules)
	return rules, err
}

// RunningPipelines are the pipelines of the version that the collectors run. Versions from
// before the rules were stored only have those that did not change since.
func (r PipelineRollout) RunningPipelines() []VersionPipeline {
	if r.Running == nil {
		return nil
	}
	if r.Running.PipelineRules != nil {
		return r.Running.PipelineRules
	}
	var out []VersionPipeline
	for _, p := range r.Pipelines {
		if _, revision, ok := snapshotEntry(r.Running, p.ID); ok && revision == p.Revision() {
			out = append(out, VersionPipeline{ID: p.ID.StringValue(), Signal: p.Signal, Name: p.Name, Rules: p.Rules})
		}
	}
	return out
}

func snapshotEntry(version *CollectorConfigVersion, id valuer.UUID) (int, string, bool) {
	if version == nil {
		return 0, "", false
	}
	position, revision, ok := strings.Cut(version.Pipelines[id.StringValue()], ":")
	if !ok {
		return 0, "", false
	}
	index, err := strconv.Atoi(position)
	return index, revision, err == nil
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
	// Pipelines are the saved ones in their order.
	Pipelines []CollectorPipeline
}

// matches tells whether version has the rules of p, on the same side of the other pipelines
// of its signal as they are saved now.
func (r PipelineRollout) matches(version *CollectorConfigVersion, p CollectorPipeline) bool {
	own, revision, ok := snapshotEntry(version, p.ID)
	if !ok || revision != p.Revision() {
		return false
	}
	before := true
	for _, other := range r.Pipelines {
		if other.ID == p.ID {
			before = false
			continue
		}
		if other.Signal != p.Signal || !other.RunsIn(r.Cluster.ID) {
			continue
		}
		if position, _, ok := snapshotEntry(version, other.ID); ok && (position < own) != before {
			return false
		}
	}
	return true
}

// StatusIn tells what became of the pipeline in a cluster. It is false when the pipeline
// has nothing to do with the cluster.
func (p CollectorPipeline) StatusIn(rollout PipelineRollout) (PipelineClusterStatus, bool) {
	status := PipelineClusterStatus{ClusterID: rollout.Cluster.ID, ClusterName: rollout.Cluster.Name}
	if !p.RunsIn(rollout.Cluster.ID) {
		_, _, running := snapshotEntry(rollout.Running, p.ID)
		_, _, latest := snapshotEntry(rollout.Latest, p.ID)
		status.State = PipelineStateRemoving
		if running && !latest && rollout.State == VersionStateFailed {
			status.State, status.Error = PipelineStateRemovalFailed, rollout.Error
		}
		return status, running || latest && rollout.State != VersionStateFailed
	}
	switch {
	case !rollout.matches(rollout.Latest, p):
		status.State = PipelineStateNotApplied
	case rollout.matches(rollout.Running, p):
		// Another part of the settings can be the one that waits or failed.
		status.State = VersionStateApplied
	default:
		status.State, status.Error = rollout.State, rollout.Error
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
			LogRules:    rules.Logs,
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
