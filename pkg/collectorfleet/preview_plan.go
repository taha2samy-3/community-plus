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
	// Logs and spans that a running rule drops can only be shown from before it ran.
	olderSampleRange = 7 * 24 * time.Hour
	olderSampleRules = 3
	olderSampleLimit = 3
)

// previewPlan is what a preview runs, and which drop rules the collectors run already.
type previewPlan[R any] struct {
	pipelines []collectorfleettypes.PreviewPipeline[R]
	running   []runningDrop
}

type runningDrop struct {
	pipeline string
	rule     int
	filter   string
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
	saved      func(collectorfleettypes.GettablePipeline) []R
	dropped    func(R) string
}

// planPreview puts the edited pipeline between the saved ones, where it runs.
func planPreview[R any](ctx context.Context, s *service, orgID valuer.UUID, req previewRequest[R]) (previewPlan[R], error) {
	if req.target == nil {
		return previewPlan[R]{pipelines: collectorfleettypes.DraftPipeline(req.draft)}, nil
	}
	views, err := s.ListPipelines(ctx, orgID, req.signal)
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
	for _, cluster := range slices.Concat(clusters, delivered) {
		ids[cluster.Name] = append(ids[cluster.Name], cluster.ID.StringValue())
	}

	draft := collectorfleettypes.PreviewPipeline[R]{PreviewTarget: *req.target, Draft: true, Rules: req.draft}
	placed := false
	var plan previewPlan[R]
	for _, view := range views {
		rules := req.saved(view)
		appliedIn := func(cluster string) bool {
			return slices.ContainsFunc(view.Clusters, func(c collectorfleettypes.PipelineClusterStatus) bool {
				return c.ClusterName == cluster && c.State == collectorfleettypes.VersionStateApplied
			})
		}
		done := func(cluster string, rule R) bool {
			return appliedIn(cluster) && slices.ContainsFunc(rules, func(saved R) bool { return reflect.DeepEqual(saved, rule) })
		}
		if slices.ContainsFunc(view.Clusters, func(c collectorfleettypes.PipelineClusterStatus) bool {
			return c.State == collectorfleettypes.VersionStateApplied && (len(req.clusterIDs) == 0 || slices.Contains(req.clusterIDs, c.ClusterID.StringValue()))
		}) {
			for i, rule := range rules {
				if filter := req.dropped(rule); filter != "" {
					plan.running = append(plan.running, runningDrop{pipeline: view.Name, rule: i + 1, filter: filter})
				}
			}
		}
		if view.ID.StringValue() == req.target.ID {
			draft.Done = done
			plan.pipelines = append(plan.pipelines, draft)
			placed = true
			continue
		}
		if !view.Enabled {
			continue
		}
		plan.pipelines = append(plan.pipelines, collectorfleettypes.PreviewPipeline[R]{
			PreviewTarget: collectorfleettypes.PreviewTarget{ID: view.ID.StringValue(), Name: view.Name},
			Rules:         rules,
			RunsIn: func(cluster string) bool {
				return view.AllClusters || slices.ContainsFunc(ids[cluster], func(id string) bool { return slices.Contains(view.ClusterIDs, id) })
			},
			Done: done,
		})
	}
	if !placed {
		plan.pipelines = append(plan.pipelines, draft)
	}
	return plan, nil
}

// olderSamples looks for data that the running rules drop. fetch gets the filter of a rule.
func olderSamples[R, S any](plan previewPlan[R], what string, isEmpty bool, fetch func(filter string) ([]S, error)) ([]S, []string) {
	var samples []S
	var notes []string
	for _, drop := range plan.running[:min(len(plan.running), olderSampleRules)] {
		found, err := fetch(drop.filter)
		if err != nil {
			notes = append(notes, "Older samples could not be read: "+err.Error())
			continue
		}
		if len(found) > 0 || isEmpty {
			notes = append(notes, drop.note(what, len(found)))
		}
		samples = append(samples, found...)
	}
	return samples, notes
}
