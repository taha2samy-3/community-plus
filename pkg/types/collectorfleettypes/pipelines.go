package collectorfleettypes

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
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

	maxPipelineNameLength  = 128
	maxPipelineSteps       = 100
	maxPipelineLabelFilter = 16
)

// CollectorPipeline is a named, ordered list of steps for one signal.
type CollectorPipeline struct {
	bun.BaseModel `bun:"table:collector_pipeline"`

	types.Identifiable
	types.TimeAuditable
	types.UserAuditable

	OrgID         valuer.UUID       `bun:"org_id,type:text,notnull"`
	Signal        string            `bun:"signal,type:text,notnull"`
	Name          string            `bun:"name,type:text,notnull"`
	Description   string            `bun:"description,type:text,notnull"`
	Enabled       bool              `bun:"enabled,notnull"`
	Position      int               `bun:"position,notnull"`
	Rules         string            `bun:"rules,type:text,notnull"`
	AllClusters   bool              `bun:"all_clusters,notnull"`
	ClusterIDs    []string          `bun:"cluster_ids,type:text,notnull"`
	LabelSelector map[string]string `bun:"label_selector,type:text"`
}

type PipelineParams struct {
	Signal string `query:"signal" required:"true" enum:"logs,metrics,traces" description:"Which pipelines to return."`
}

type UpdatablePipeline struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Enabled     bool   `json:"enabled"`
	PipelineSpec
	AllClusters   bool              `json:"allClusters"`
	ClusterIDs    []string          `json:"clusterIds,omitempty"`
	LabelSelector map[string]string `json:"labelSelector,omitempty"`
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

// ValidatePipelineLabelSelector validates key=value pairs used to dynamically target clusters by label.
func ValidatePipelineLabelSelector(raw map[string]string) (map[string]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	if len(raw) > maxPipelineLabelFilter {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "a label selector can have at most %d labels", maxPipelineLabelFilter)
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		key := strings.TrimSpace(k)
		val := strings.TrimSpace(v)
		if !clusterLabelKeyPattern.MatchString(key) || containsExpansion(key) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "label name %q must match %s", k, clusterLabelKeyPattern.String())
		}
		if key == clusterNameAttribute {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "select a cluster directly instead of matching %q", clusterNameAttribute)
		}
		if val == "" || len(val) > 256 || containsExpansion(val) {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "the value of label %q must have 1 to 256 characters without ${...}", key)
		}
		out[key] = val
	}
	return out, nil
}

// Set replaces everything that a user can change. It rejects steps that a collector would not run.
func (p *CollectorPipeline) Set(req UpdatablePipeline) error {
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > maxPipelineNameLength {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "name must have 1 to %d characters", maxPipelineNameLength)
	}
	if len(req.Steps) == 0 {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "a pipeline must have a step")
	}
	selector, err := ValidatePipelineLabelSelector(req.LabelSelector)
	if err != nil {
		return err
	}
	if !req.AllClusters && len(req.ClusterIDs) > 0 && len(selector) > 0 {
		return errors.NewInvalidInputf(errors.CodeInvalidInput, "choose either specific clusters or a label selector, not both")
	}
	if _, err := compilePipeline(p.Signal, p.ID.StringValue(), req.PipelineSpec); err != nil {
		return err
	}
	encoded, err := json.Marshal(req.PipelineSpec)
	if err != nil {
		return errors.WrapInternalf(err, errors.CodeInternal, "failed to encode the steps")
	}
	p.Name = name
	p.Description = strings.TrimSpace(req.Description)
	p.Enabled = req.Enabled
	p.Rules = string(encoded)
	p.AllClusters = req.AllClusters
	p.ClusterIDs = []string{}
	p.LabelSelector = nil
	if !req.AllClusters {
		if len(selector) > 0 {
			p.LabelSelector = selector
		} else {
			p.ClusterIDs = append(p.ClusterIDs, req.ClusterIDs...)
		}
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
	if len(p.LabelSelector) > 0 {
		return false
	}
	return slices.Contains(p.ClusterIDs, clusterID.StringValue())
}

// RunsInCluster tells whether the enabled pipeline targets this cluster (all, by label selector, or explicit cluster ID).
func (p CollectorPipeline) RunsInCluster(cluster CollectorCluster) bool {
	if !p.Enabled {
		return false
	}
	if p.AllClusters {
		return true
	}
	if len(p.LabelSelector) > 0 {
		for k, want := range p.LabelSelector {
			if cluster.Labels[k] != want {
				return false
			}
		}
		return true
	}
	return slices.Contains(p.ClusterIDs, cluster.ID.StringValue())
}

// Spec has the rules of older pipelines as steps.
func (p CollectorPipeline) Spec() (PipelineSpec, error) {
	return VersionPipeline{Signal: p.Signal, Name: p.Name, Rules: p.Rules}.Spec()
}

// Revision changes with the rules, and not with the name or the position.
func (p CollectorPipeline) Revision() string {
	sum := sha256.Sum256([]byte(p.Rules))
	return hex.EncodeToString(sum[:8])
}

// SnapshotPipelines is stored with a config version. It maps the ID of each pipeline that
// runs in the cluster to "<rank>:<revision>", with a rank among those of the same signal.
func SnapshotPipelines(pipelines []CollectorPipeline, clusterID valuer.UUID) map[string]string {
	return SnapshotPipelinesForCluster(pipelines, CollectorCluster{Identifiable: types.Identifiable{ID: clusterID}})
}

func SnapshotPipelinesForCluster(pipelines []CollectorPipeline, cluster CollectorCluster) map[string]string {
	snapshot := make(map[string]string, len(pipelines))
	ranks := map[string]int{}
	for _, pipeline := range pipelines {
		if pipeline.RunsInCluster(cluster) {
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
	return NewVersionPipelinesForCluster(pipelines, CollectorCluster{Identifiable: types.Identifiable{ID: clusterID}})
}

func NewVersionPipelinesForCluster(pipelines []CollectorPipeline, cluster CollectorCluster) []VersionPipeline {
	out := []VersionPipeline{}
	for _, p := range pipelines {
		if p.RunsInCluster(cluster) {
			out = append(out, VersionPipeline{ID: p.ID.StringValue(), Signal: p.Signal, Name: p.Name, Rules: p.Rules})
		}
	}
	return out
}

func (p VersionPipeline) Spec() (PipelineSpec, error) {
	spec, err := decodeSpec(p.Signal, p.Rules)
	if err != nil {
		return PipelineSpec{}, errors.WrapInternalf(err, errors.CodeInternal, "failed to decode the steps of pipeline %q", p.Name)
	}
	return spec, nil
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
		if other.Signal != p.Signal || !other.RunsInCluster(r.Cluster) {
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
	if !p.RunsInCluster(rollout.Cluster) {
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

// ClusterProcessors are the processors of all pipelines of a cluster, in order, by signal.
type ClusterProcessors map[string][]NamedProcessor

// ProcessorsForCluster joins the steps of the pipelines that run in a cluster.
func ProcessorsForCluster(pipelines []CollectorPipeline, clusterID valuer.UUID) (ClusterProcessors, error) {
	return ProcessorsForClusterTarget(pipelines, CollectorCluster{Identifiable: types.Identifiable{ID: clusterID}})
}

func ProcessorsForClusterTarget(pipelines []CollectorPipeline, cluster CollectorCluster) (ClusterProcessors, error) {
	out := ClusterProcessors{}
	for _, pipeline := range pipelines {
		if !pipeline.RunsInCluster(cluster) {
			continue
		}
		spec, err := pipeline.Spec()
		if err != nil {
			return nil, err
		}
		compiled, err := compilePipeline(pipeline.Signal, pipeline.ID.StringValue(), spec)
		if err != nil {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "pipeline %q: %v", pipeline.Name, err)
		}
		out[pipeline.Signal] = append(out[pipeline.Signal], compiled.processors()...)
	}
	return out, nil
}

// ToGettable leaves out chosen clusters that do not exist anymore.
func (p CollectorPipeline) ToGettable(clusters []PipelineClusterStatus, known map[string]struct{}) (GettablePipeline, error) {
	clusterIDs := slices.DeleteFunc(slices.Clone(p.ClusterIDs), func(id string) bool {
		_, ok := known[id]
		return !ok
	})
	spec, err := p.Spec()
	if err != nil {
		return GettablePipeline{}, err
	}
	return GettablePipeline{
		ID:     p.ID,
		Signal: p.Signal,
		UpdatablePipeline: UpdatablePipeline{
			Name:          p.Name,
			Description:   p.Description,
			Enabled:       p.Enabled,
			PipelineSpec:  spec,
			AllClusters:   p.AllClusters,
			ClusterIDs:    clusterIDs,
			LabelSelector: maps.Clone(p.LabelSelector),
		},
		Clusters:  clusters,
		CreatedBy: p.CreatedBy,
		UpdatedBy: p.UpdatedBy,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}, nil
}
