package collectorfleet

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"time"

	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

const (
	olderSampleRules = 3
	olderSampleLimit = 3
)

// Logs and spans that a running rule drops can only be shown from before it ran. A longer
// range is only read when the one before it has none.
var olderSampleRanges = []time.Duration{24 * time.Hour, 7 * 24 * time.Hour}

// previewPlan is what a preview runs, and which drop rules the collectors run already.
type previewPlan[R any] struct {
	pipelines []collectorfleettypes.PreviewPipeline[R]
	running   []runningDrop
}

type runningDrop struct {
	pipelineID string
	pipeline   string
	rule       int
	filter     string
	clusterIDs []string
	// isEdited means that the preview has the pipeline without this rule.
	isEdited bool
}

func (d runningDrop) note(what string, found int) string {
	note := fmt.Sprintf("Rule %d of %q already runs and drops some %s, so no new ones arrive.", d.rule, d.pipeline, what)
	if found > 0 {
		note += " Older ones are shown instead."
	}
	return note
}

// previewRequest is the part that the previews of all signals share.
type previewRequest[R any] struct {
	signal     string
	target     *collectorfleettypes.PreviewTarget
	clusterIDs []string
	draft      []R
	saved      func(collectorfleettypes.ClusterRules) []R
	dropped    func(R) string
}

// planPreview puts the edited pipeline between the saved ones, where it runs.
func planPreview[R any](ctx context.Context, s *service, orgID valuer.UUID, req previewRequest[R]) (previewPlan[R], error) {
	if req.target == nil {
		return previewPlan[R]{pipelines: collectorfleettypes.DraftPipeline(req.draft)}, nil
	}
	saved, err := s.store.ListPipelines(ctx, orgID, req.signal)
	if err != nil {
		return previewPlan[R]{}, err
	}
	clusters, err := s.store.ListClusters(ctx, orgID)
	if err != nil {
		return previewPlan[R]{}, err
	}
	delivered, err := s.store.ListDeliveredClusters(ctx, orgID)
	if err != nil {
		return previewPlan[R]{}, err
	}
	// Data keeps the name that its cluster had.
	ids := make(map[string][]string, len(clusters))
	names := make(map[string][]string, len(clusters))
	for _, cluster := range slices.Concat(clusters, delivered) {
		if id := cluster.ID.StringValue(); !slices.Contains(ids[cluster.Name], id) {
			ids[cluster.Name] = append(ids[cluster.Name], id)
			names[id] = append(names[id], cluster.Name)
		}
	}
	rulesOf := func(p collectorfleettypes.VersionPipeline) ([]R, error) {
		rules, err := p.ClusterRules()
		return req.saved(rules), err
	}

	// What each cluster runs, by cluster and pipeline. Saved rules can be newer.
	running := map[[2]string][]R{}
	var plan previewPlan[R]
	for _, cluster := range clusters {
		rollout, err := s.pipelineRollout(ctx, cluster)
		if err != nil {
			return previewPlan[R]{}, err
		}
		rollout.Pipelines = saved
		id := cluster.ID.StringValue()
		for _, pipeline := range rollout.RunningPipelines() {
			if pipeline.Signal != req.signal {
				continue
			}
			rules, err := rulesOf(pipeline)
			if err != nil {
				return previewPlan[R]{}, err
			}
			running[[2]string{id, pipeline.ID}] = rules
			if len(req.clusterIDs) > 0 && !slices.Contains(req.clusterIDs, id) {
				continue
			}
			for i, rule := range rules {
				if filter := req.dropped(rule); filter != "" {
					plan.addRunning(runningDrop{
						pipelineID: pipeline.ID, pipeline: pipeline.Name, rule: i + 1, filter: filter, clusterIDs: []string{id},
						isEdited: pipeline.ID == req.target.ID && !hasRule(req.draft, rule),
					})
				}
			}
		}
	}
	for i, drop := range plan.running {
		var used []string
		for _, id := range drop.clusterIDs {
			used = append(used, names[id]...)
		}
		slices.Sort(used)
		plan.running[i].filter = drop.filter + " AND " + clusterFilter(slices.Compact(used))
	}

	draft := collectorfleettypes.PreviewPipeline[R]{PreviewTarget: *req.target, Draft: true, Rules: req.draft}
	placed := false
	for _, pipeline := range saved {
		pipelineID := pipeline.ID.StringValue()
		done := func(cluster string, rule R) bool {
			return slices.ContainsFunc(ids[cluster], func(id string) bool { return hasRule(running[[2]string{id, pipelineID}], rule) })
		}
		if pipelineID == req.target.ID {
			draft.Done = done
			plan.pipelines = append(plan.pipelines, draft)
			placed = true
			continue
		}
		if !pipeline.Enabled {
			continue
		}
		rules, err := rulesOf(collectorfleettypes.VersionPipeline{Signal: pipeline.Signal, Name: pipeline.Name, Rules: pipeline.Rules})
		if err != nil {
			return previewPlan[R]{}, err
		}
		plan.pipelines = append(plan.pipelines, collectorfleettypes.PreviewPipeline[R]{
			PreviewTarget: collectorfleettypes.PreviewTarget{ID: pipelineID, Name: pipeline.Name},
			Rules:         rules,
			RunsIn: func(cluster string) bool {
				return pipeline.AllClusters || slices.ContainsFunc(ids[cluster], func(id string) bool { return slices.Contains(pipeline.ClusterIDs, id) })
			},
			Done: done,
		})
	}
	if !placed {
		plan.pipelines = append(plan.pipelines, draft)
	}
	return plan, nil
}

func hasRule[R any](rules []R, rule R) bool {
	return slices.ContainsFunc(rules, func(other R) bool { return reflect.DeepEqual(other, rule) })
}

// addRunning joins the same rule of several clusters.
func (p *previewPlan[R]) addRunning(drop runningDrop) {
	for i, other := range p.running {
		if other.pipelineID == drop.pipelineID && other.rule == drop.rule && other.filter == drop.filter {
			p.running[i].clusterIDs = append(other.clusterIDs, drop.clusterIDs...)
			return
		}
	}
	p.running = append(p.running, drop)
}

// olderSamples looks for data that the running rules drop, when the preview has no newer data
// or changes the rule. fetch gets the filter of a rule.
func olderSamples[R, S any](plan previewPlan[R], what string, isEmpty bool, start time.Time, fetch func(filter string, from, to time.Time) ([]S, error)) ([]S, []string) {
	var samples []S
	var notes []string
	read := 0
	for _, drop := range plan.running {
		if !isEmpty && !drop.isEdited {
			continue
		}
		if read++; read > olderSampleRules {
			break
		}
		var found []S
		var err error
		to := start
		for _, length := range olderSampleRanges {
			from := start.Add(-length)
			if found, err = fetch(drop.filter, from, to); err != nil || len(found) > 0 {
				break
			}
			to = from
		}
		if err != nil {
			notes = append(notes, "Older samples could not be read: "+err.Error())
			continue
		}
		notes = append(notes, drop.note(what, len(found)))
		samples = append(samples, found...)
	}
	return samples, notes
}
