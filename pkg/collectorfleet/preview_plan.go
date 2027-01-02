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
	olderSampleSteps = 3
	olderSampleLimit = 3
)

// Logs and spans that a running step drops can only be shown from before it ran. A longer
// range is only read when the one before it has none.
var olderSampleRanges = []time.Duration{24 * time.Hour, 7 * 24 * time.Hour}

// previewPlan is what a preview runs, and which drop steps the collectors run already.
type previewPlan struct {
	pipelines []collectorfleettypes.PreviewPipeline
	running   []runningDrop
}

type runningDrop struct {
	pipelineID string
	pipeline   string
	step       int
	filter     string
	clusterIDs []string
	// isEdited means that the preview has the pipeline without this step.
	isEdited bool
}

func (d runningDrop) note(what string, found int) string {
	note := fmt.Sprintf("Step %d of %q already runs and drops some %s, so no new ones arrive.", d.step, d.pipeline, what)
	if found > 0 {
		note += " Older ones are shown instead."
	}
	return note
}

// hasStep also compares the filter of the pipeline, which decides what a step does too.
func hasStep(spec collectorfleettypes.PipelineSpec, filter string, step collectorfleettypes.PipelineStep) bool {
	return spec.Filter == filter && slices.ContainsFunc(spec.Steps, func(other collectorfleettypes.PipelineStep) bool { return reflect.DeepEqual(other, step) })
}

// planPreview puts the edited pipeline between the saved ones, where it runs.
func (s *service) planPreview(ctx context.Context, orgID valuer.UUID, signal string, req *collectorfleettypes.PreviewRequest) (previewPlan, error) {
	if req.Pipeline == nil {
		return previewPlan{pipelines: []collectorfleettypes.PreviewPipeline{{Draft: true, Spec: req.PipelineSpec}}}, nil
	}
	saved, err := s.store.ListPipelines(ctx, orgID, signal)
	if err != nil {
		return previewPlan{}, err
	}
	clusters, err := s.store.ListClusters(ctx, orgID)
	if err != nil {
		return previewPlan{}, err
	}
	delivered, err := s.store.ListDeliveredClusters(ctx, orgID)
	if err != nil {
		return previewPlan{}, err
	}
	// Data keeps the name that its cluster had.
	ids := make(map[string][]string, len(clusters))
	names := make(map[string][]string, len(clusters))
	clusterByID := make(map[string]collectorfleettypes.CollectorCluster, len(clusters))
	for _, cluster := range clusters {
		clusterByID[cluster.ID.StringValue()] = cluster
	}
	for _, cluster := range slices.Concat(clusters, delivered) {
		if id := cluster.ID.StringValue(); !slices.Contains(ids[cluster.Name], id) {
			ids[cluster.Name] = append(ids[cluster.Name], id)
			names[id] = append(names[id], cluster.Name)
		}
	}

	// What each cluster runs, by cluster and pipeline. Saved steps can be newer.
	running := map[[2]string]collectorfleettypes.PipelineSpec{}
	var plan previewPlan
	for _, cluster := range clusters {
		rollout, err := s.pipelineRollout(ctx, cluster)
		if err != nil {
			return previewPlan{}, err
		}
		rollout.Pipelines = saved
		id := cluster.ID.StringValue()
		for _, pipeline := range rollout.RunningPipelines() {
			if pipeline.Signal != signal {
				continue
			}
			spec, err := pipeline.Spec()
			if err != nil {
				return previewPlan{}, err
			}
			running[[2]string{id, pipeline.ID}] = spec
			if signal == collectorfleettypes.PipelineSignalMetrics || len(req.ClusterIDs) > 0 && !slices.Contains(req.ClusterIDs, id) {
				continue
			}
			for i, step := range spec.Steps {
				filter, err := collectorfleettypes.DroppedFilter(signal, spec.Filter, step)
				if err != nil {
					return previewPlan{}, err
				}
				if filter != "" {
					plan.addRunning(runningDrop{
						pipelineID: pipeline.ID, pipeline: pipeline.Name, step: i + 1, filter: filter, clusterIDs: []string{id},
						isEdited: pipeline.ID == req.Pipeline.ID && !hasStep(req.PipelineSpec, spec.Filter, step),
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

	draft := collectorfleettypes.PreviewPipeline{PreviewTarget: *req.Pipeline, Draft: true, Spec: req.PipelineSpec}
	placed := false
	for _, pipeline := range saved {
		pipelineID := pipeline.ID.StringValue()
		spec, err := pipeline.Spec()
		if err != nil {
			return previewPlan{}, err
		}
		if pipelineID == req.Pipeline.ID {
			spec = req.PipelineSpec
		}
		done := func(cluster string, step collectorfleettypes.PipelineStep) bool {
			return slices.ContainsFunc(ids[cluster], func(id string) bool { return hasStep(running[[2]string{id, pipelineID}], spec.Filter, step) })
		}
		if pipelineID == req.Pipeline.ID {
			draft.Done = done
			plan.pipelines = append(plan.pipelines, draft)
			placed = true
			continue
		}
		if !pipeline.Enabled {
			continue
		}
		plan.pipelines = append(plan.pipelines, collectorfleettypes.PreviewPipeline{
			PreviewTarget: collectorfleettypes.PreviewTarget{ID: pipelineID, Name: pipeline.Name},
			Spec:          spec,
			RunsIn: func(cluster string) bool {
				if pipeline.AllClusters {
					return true
				}
				return slices.ContainsFunc(ids[cluster], func(id string) bool {
					if c, ok := clusterByID[id]; ok {
						return pipeline.RunsInCluster(c)
					}
					return slices.Contains(pipeline.ClusterIDs, id)
				})
			},
			Done: done,
		})
	}
	if !placed {
		plan.pipelines = append(plan.pipelines, draft)
	}
	return plan, nil
}

// addRunning joins the same step of several clusters.
func (p *previewPlan) addRunning(drop runningDrop) {
	for i, other := range p.running {
		if other.pipelineID == drop.pipelineID && other.step == drop.step && other.filter == drop.filter {
			p.running[i].clusterIDs = append(other.clusterIDs, drop.clusterIDs...)
			return
		}
	}
	p.running = append(p.running, drop)
}

// addOlderSamples looks for data that the running steps drop, when the preview has no newer
// data or changes the step.
func (s *service) addOlderSamples(ctx context.Context, query previewQuery, req *collectorfleettypes.PreviewRequest, plan previewPlan, resp *collectorfleettypes.PreviewResponse,
	simulate func(collectorfleettypes.PreviewData, string) (*collectorfleettypes.PreviewResponse, error)) error {
	base, err := req.FilterExpression(query.signal)
	if err != nil {
		return err
	}
	if base, _, err = s.inClusters(ctx, query.orgID, req.ClusterIDs, base); err != nil {
		return err
	}
	records, notes := olderSamples(plan, query.signal, resp.Arrived == 0, query.start, func(dropped string, from, to time.Time) ([]collectorfleettypes.Record, error) {
		past := query
		past.start, past.end = from, to
		if base != "" {
			dropped = base + " AND " + dropped
		}
		return past.newest(ctx, dropped, olderSampleLimit)
	})
	resp.Notes = append(resp.Notes, notes...)
	if len(records) == 0 {
		return nil
	}
	past, err := simulate(collectorfleettypes.PreviewData{Source: collectorfleettypes.SampleSourceLive, Records: records}, "")
	if err != nil {
		return err
	}
	for _, sample := range past.Samples {
		sample.Older = true
		resp.Samples = append(resp.Samples, sample)
	}
	return nil
}

func olderSamples[S any](plan previewPlan, what string, isEmpty bool, start time.Time, fetch func(filter string, from, to time.Time) ([]S, error)) ([]S, []string) {
	var samples []S
	var notes []string
	read := 0
	for _, drop := range plan.running {
		if !isEmpty && !drop.isEdited {
			continue
		}
		if read++; read > olderSampleSteps {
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
