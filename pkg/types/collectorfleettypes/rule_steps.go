package collectorfleettypes

import (
	"fmt"
	"slices"
	"strings"
)

// PreviewTarget is the pipeline that is edited. The saved pipelines before and after it run
// in the preview too. Without an ID it is a new one, which runs last.
type PreviewTarget struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// PreviewStep is something that a rule did to a sample. Rule counts from 1 in its pipeline. It
// is 0 for what collectors do after all rules.
type PreviewStep struct {
	PipelineID string `json:"pipelineId,omitempty"`
	Pipeline   string `json:"pipeline,omitempty"`
	Rule       int    `json:"rule"`
	Text       string `json:"text"`
	Dropped    bool   `json:"dropped,omitempty"`
}

// PreviewPipeline is one of the pipelines that a preview runs, first to run first.
type PreviewPipeline[R any] struct {
	PreviewTarget
	// Draft is the pipeline that is edited.
	Draft bool
	Rules []R
	// RunsIn tells whether the cluster with this name runs the pipeline. Nil for all of them.
	RunsIn func(cluster string) bool
	// Done tells whether the stored data of a cluster already went through the rule.
	Done func(cluster string, rule R) bool
}

// DraftPipeline previews rules without any other pipeline.
func DraftPipeline[R any](rules []R) []PreviewPipeline[R] {
	return []PreviewPipeline[R]{{Draft: true, Rules: rules}}
}

type plannedRule[C any] struct {
	compiled C
	origin   PreviewStep
	runsIn   func(cluster string) bool
	done     func(cluster string) bool
}

func (p plannedRule[C]) step(format string, args ...any) PreviewStep {
	step := p.origin
	step.Text = fmt.Sprintf(format, args...)
	return step
}

func (p plannedRule[C]) drop(format string, args ...any) PreviewStep {
	step := p.step(format, args...)
	step.Dropped = true
	return step
}

// planRules joins the rules of all pipelines. It also returns the rules that are edited.
func planRules[R, C any](pipelines []PreviewPipeline[R], compile func([]R) ([]C, error)) ([]plannedRule[C], []R, error) {
	var plan []plannedRule[C]
	var draft []R
	for _, pipeline := range pipelines {
		compiled, err := compile(pipeline.Rules)
		if err != nil {
			return nil, nil, err
		}
		if pipeline.Draft {
			draft = append(draft, pipeline.Rules...)
		}
		for i := range compiled {
			rule := plannedRule[C]{
				compiled: compiled[i],
				origin:   PreviewStep{PipelineID: pipeline.ID, Pipeline: pipeline.Name, Rule: i + 1},
				runsIn:   pipeline.RunsIn,
			}
			if pipeline.Done != nil {
				rule.done = func(cluster string) bool { return pipeline.Done(cluster, pipeline.Rules[i]) }
			}
			plan = append(plan, rule)
		}
	}
	return plan, draft, nil
}

// planIn leaves out the rules that the cluster does not run.
func planIn[C any](plan []plannedRule[C], cluster string) []plannedRule[C] {
	return slices.DeleteFunc(slices.Clone(plan), func(p plannedRule[C]) bool { return p.runsIn != nil && !p.runsIn(cluster) })
}

// inRuns splits rules where their kind changes. Each part becomes one processor, so that a
// collector runs the rules in their order with as few processors as possible.
func inRuns[R any](rules []R, kind func(R) string) [][]R {
	var runs [][]R
	for i, rule := range rules {
		if i == 0 || kind(rule) != kind(rules[i-1]) {
			runs = append(runs, nil)
		}
		runs[len(runs)-1] = append(runs[len(runs)-1], rule)
	}
	return runs
}

// numberProcessors tells apart the processors that have the same name.
func numberProcessors(processors []NamedProcessor) []NamedProcessor {
	used := map[string]int{}
	for i, processor := range processors {
		used[processor.Name]++
		if count := used[processor.Name]; count > 1 {
			processors[i].Name = fmt.Sprintf("%s_%d", processor.Name, count)
		}
	}
	return processors
}

// ruleStatement leaves out empty conditions.
func ruleStatement(statement string, conditions ...string) string {
	conditions = slices.DeleteFunc(conditions, func(c string) bool { return c == "" })
	if len(conditions) > 0 {
		statement += " where " + strings.Join(conditions, " and ")
	}
	return EscapeCollectorDollar(statement)
}
