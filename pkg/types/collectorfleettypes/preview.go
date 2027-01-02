package collectorfleettypes

import (
	"cmp"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"maps"
	"math"
	"math/big"
	"slices"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
)

const (
	DefaultPreviewSamples = 20
	MaxPreviewSamples     = 100

	SampleSourceLive     = "live"
	SampleSourceProvided = "provided"
	SampleSourceSnapshot = "snapshot"

	PreviewUnitLogs   = "logs"
	PreviewUnitSpans  = "spans"
	PreviewUnitSeries = "series"
)

// PreviewRequest runs a pipeline that is not saved on data of SigNoz, or on Samples/SnapshotID.
type PreviewRequest struct {
	// Pipeline adds the other saved pipelines to the preview. Without it only this one runs.
	Pipeline *PreviewTarget `json:"pipeline,omitempty"`
	PipelineSpec
	Window string `json:"window,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	// Search limits the samples, in the language of the Explorer. The pipeline does not have it.
	Search string `json:"search,omitempty"`
	// ClusterIDs limits the samples to these clusters. All when it is empty.
	ClusterIDs []string `json:"clusterIds,omitempty"`
	// SnapshotID runs the preview against a saved encrypted snapshot recording instead of live data.
	SnapshotID string   `json:"snapshotId,omitempty"`
	Samples    []Record `json:"samples,omitempty"`
}

// PreviewTarget is the pipeline that is edited. The saved pipelines before and after it run
// in the preview too. Without an ID it is a new one, which runs last.
type PreviewTarget struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

type PreviewResponse struct {
	SampleSource string `json:"sampleSource"`
	Unit         string `json:"unit" enum:"logs,spans,series"`
	// Total counts the data of the time range, Arrived what the pipeline gets of it, and
	// Stored what is left of Total after all pipelines.
	Total            float64 `json:"total"`
	Arrived          float64 `json:"arrived"`
	Stored           float64 `json:"stored"`
	ReductionPercent float64 `json:"reductionPercent"`
	// EstimatedFrom is how many samples stand for Total. 0 when everything was read.
	EstimatedFrom int                `json:"estimatedFrom,omitempty"`
	Steps         []PreviewStepCount `json:"steps"`
	Samples       []PreviewSample    `json:"samples"`
	GeneratedYAML string             `json:"generatedYaml,omitempty"`
	Notes         []string           `json:"notes,omitempty"`
	Error         string             `json:"error,omitempty"`
}

// PreviewStepCount is what a step of the edited pipeline does. Step counts from 1.
type PreviewStepCount struct {
	Step    int     `json:"step"`
	Arrived float64 `json:"arrived"`
	Changed float64 `json:"changed"`
	Dropped float64 `json:"dropped"`
	// Merged counts series that became equal to another one.
	Merged float64 `json:"merged,omitempty"`
	Left   float64 `json:"left"`
}

type PreviewSample struct {
	Before Record  `json:"before"`
	After  *Record `json:"after,omitempty"`
	// Dropped data has no After. Merged data is part of another sample.
	Dropped bool          `json:"dropped,omitempty"`
	Merged  bool          `json:"merged,omitempty"`
	Events  []PreviewStep `json:"events,omitempty"`
	// Older samples are from before the time range, because steps that already run drop new ones.
	Older bool `json:"older,omitempty"`
}

// PreviewStep is something that a step did to a sample. Step counts from 1 in its pipeline.
type PreviewStep struct {
	PipelineID string `json:"pipelineId,omitempty"`
	Pipeline   string `json:"pipeline,omitempty"`
	Step       int    `json:"step"`
	// Fields are those that the step changed.
	Fields  []string `json:"fields,omitempty"`
	Text    string   `json:"text,omitempty"`
	Dropped bool     `json:"dropped,omitempty"`
}

// PreviewPipeline is one of the pipelines that a preview runs, first to run first.
type PreviewPipeline struct {
	PreviewTarget
	// Draft is the pipeline that is edited.
	Draft bool
	Spec  PipelineSpec
	// RunsIn tells whether the cluster with this name runs the pipeline. Nil for all of them.
	RunsIn func(cluster string) bool
	// Done tells whether the stored data of a cluster already went through the step.
	Done func(cluster string, step PipelineStep) bool
}

// PreviewData is what a preview reads. Weights tell how much stored data each record stands for.
type PreviewData struct {
	Source  string
	Records []Record
	Weights []float64
	// Total is more than the sum of the weights when some data has no record.
	Total float64
}

func NormalizePreviewLimit(limit int) int {
	if limit <= 0 {
		return DefaultPreviewSamples
	}
	return min(limit, MaxPreviewSamples)
}

type previewState struct {
	PreviewSample
	cur     Record
	weight  float64
	cluster string
	chosen  bool
}

func (s *previewState) left() bool {
	return !s.Dropped && !s.Merged
}

type previewRun struct {
	signal string
	states []*previewState
	// unseen is data that is left, but that no sample stands for anymore. unseenOther is the
	// part that the filter of the pipeline does not choose.
	unseen, unseenOther float64
	notes               []string
}

func (r *previewRun) note(text string) {
	if !slices.Contains(r.notes, text) {
		r.notes = append(r.notes, text)
	}
}

// SimulatePreview runs the pipelines in their order, as collectors do.
func SimulatePreview(signal string, data PreviewData, pipelines []PreviewPipeline, limit int) (*PreviewResponse, error) {
	resp, _, err := simulate(signal, data, pipelines, limit)
	return resp, err
}

func simulate(signal string, data PreviewData, pipelines []PreviewPipeline, limit int) (*PreviewResponse, *previewRun, error) {
	resp := &PreviewResponse{
		SampleSource: data.Source,
		Unit:         map[string]string{PipelineSignalLogs: PreviewUnitLogs, PipelineSignalTraces: PreviewUnitSpans, PipelineSignalMetrics: PreviewUnitSeries}[signal],
		Steps:        []PreviewStepCount{},
		Samples:      []PreviewSample{},
	}
	run := &previewRun{signal: signal}
	for i, record := range data.Records {
		weight := 1.0
		if i < len(data.Weights) {
			weight = data.Weights[i]
		}
		run.states = append(run.states, &previewState{
			PreviewSample: PreviewSample{Before: record}, cur: record.clone(), weight: weight, cluster: record.Resource[clusterNameAttribute],
		})
	}
	all := run.count(func(*previewState) bool { return true })
	resp.Total = max(all, data.Total)
	var shown []*previewState
	for _, pipeline := range pipelines {
		compiled, err := compilePipeline(signal, pipeline.ID, pipeline.Spec)
		if err != nil {
			return nil, nil, err
		}
		for _, state := range run.states {
			state.chosen = state.left() && (pipeline.RunsIn == nil || pipeline.RunsIn(state.cluster)) && compiled.filter.Matches(state.cur)
		}
		if pipeline.Draft {
			for _, state := range run.states {
				if state.chosen {
					shown = append(shown, state)
				}
			}
			resp.Arrived = run.count(func(s *previewState) bool { return s.chosen })
			if resp.GeneratedYAML, err = processorsYAML(compiled.processors()); err != nil {
				return nil, nil, err
			}
		}
		for i := range compiled.steps {
			step := &compiled.steps[i]
			count := run.step(pipeline, step)
			if pipeline.Draft {
				resp.Steps = append(resp.Steps, count)
			}
		}
	}
	left := run.count((*previewState).left) + run.unseen + run.unseenOther
	resp.Stored = resp.Total - all + left
	resp.ReductionPercent = percentOf(resp.Total-resp.Stored, resp.Total)
	resp.Notes = run.notes
	for _, state := range pickSamples(shown, NormalizePreviewLimit(limit)) {
		sample := state.PreviewSample
		if state.left() {
			sample.After = &state.cur
		}
		resp.Samples = append(resp.Samples, sample)
	}
	return resp, run, nil
}

// pickSamples shows data that is dropped and data that is left, when there is both.
func pickSamples(states []*previewState, limit int) []*previewState {
	if len(states) <= limit {
		return states
	}
	var groups [2][]int
	for i, state := range states {
		group := 0
		if !state.left() {
			group = 1
		}
		groups[group] = append(groups[group], i)
	}
	gone := min(len(groups[1]), max(limit/2, limit-len(groups[0])))
	picked := slices.Concat(groups[0][:min(len(groups[0]), limit-gone)], groups[1][:gone])
	slices.Sort(picked)
	out := make([]*previewState, len(picked))
	for i, index := range picked {
		out[i] = states[index]
	}
	return out
}

// count adds up the weights. Series that are equal count once.
func (r *previewRun) count(accepts func(*previewState) bool) float64 {
	total := 0.0
	seen := map[string]bool{}
	for _, state := range r.states {
		if !accepts(state) {
			continue
		}
		if r.signal == PipelineSignalMetrics {
			key := state.cur.SeriesKey()
			if seen[key] {
				continue
			}
			seen[key] = true
		}
		total += state.weight
	}
	return total
}

// SeriesKey is the same for data points of one series.
func (r Record) SeriesKey() string {
	var b strings.Builder
	b.WriteString(r.Name)
	for _, key := range slices.Sorted(maps.Keys(r.Attributes)) {
		b.WriteString("\x00" + key + "=" + valueText(r.Attributes[key]))
	}
	for _, key := range slices.Sorted(maps.Keys(r.Resource)) {
		b.WriteString("\x00\x00" + key + "=" + r.Resource[key])
	}
	return b.String()
}

func (r *previewRun) step(pipeline PreviewPipeline, step *compiledStep) PreviewStepCount {
	chosen := func(s *previewState) bool { return s.chosen && s.left() }
	count := PreviewStepCount{Step: step.number, Arrived: r.count(chosen) + r.unseen}
	event := PreviewStep{PipelineID: pipeline.ID, Pipeline: pipeline.Name, Step: step.number}
	drop := func(state *previewState, text string) {
		count.Dropped += state.weight
		dropped := event
		dropped.Text, dropped.Dropped = text, true
		state.Dropped, state.Events = true, append(state.Events, dropped)
	}
	done := func(state *previewState) bool {
		return pipeline.Done != nil && pipeline.Done(state.cluster, step.PipelineStep)
	}
	if step.Type == StepSample {
		r.sample(step, event, &count, done)
		count.Left = count.Arrived - count.Dropped
		return count
	}
	if step.Type == StepDedup {
		r.dedup(step, event, &count, done)
		count.Left = count.Arrived - count.Dropped - count.Merged
		return count
	}
	if step.Type == StepCumulativeToDelta {
		r.note("Cumulative counters and histograms are converted to delta temporality across scrapes by the collector.")
		count.Left = count.Arrived
		return count
	}
	if step.Type == StepLogsToMetrics {
		r.countLogsToMetrics(step, event)
		count.Left = count.Arrived
		return count
	}
	resourceWhere := step.where.onResource()
	for _, state := range r.states {
		if !chosen(state) {
			continue
		}
		matches := step.where.Matches(state.cur)
		switch step.Type {
		case StepDrop:
			if matches {
				drop(state, "matches the condition")
			}
			continue
		case StepSeverityFilter:
			if step.dropWhere.Matches(state.cur) {
				drop(state, "below minimum severity "+step.MinSeverity)
			}
			continue
		case StepKeep:
			if !matches {
				drop(state, "does not match the condition")
			}
			continue
		case StepMask:
			// What replaces a value would be replaced again.
			if step.MaskWith == MaskWithHash && done(state) {
				r.note("Hashes that already run are not applied again, because the stored data has them.")
				continue
			}
		}
		before := state.cur.clone()
		if matches {
			step.edit(&state.cur, false)
		}
		if step.resourceOnly && resourceWhere.Matches(before) {
			step.edit(&state.cur, true)
		}
		if fields := changedFields(before, state.cur); len(fields) > 0 {
			count.Changed += state.weight
			changed := event
			changed.Fields = fields
			state.Events = append(state.Events, changed)
		}
	}
	if r.signal == PipelineSignalMetrics && step.Type != StepDrop && step.Type != StepKeep {
		r.merge(step, event)
		left := r.count(chosen)
		count.Merged = count.Arrived - count.Dropped - left
		count.Left = left
		return count
	}
	count.Left = count.Arrived - count.Dropped
	return count
}

// merge joins the series that became equal, or only tells about them when nothing joins them.
func (r *previewRun) merge(step *compiledStep, event PreviewStep) {
	groups := map[string][]*previewState{}
	for _, state := range r.states {
		if state.chosen && state.left() {
			key := state.cur.SeriesKey()
			groups[key] = append(groups[key], state)
		}
	}
	for _, group := range groups {
		if len(group) < 2 {
			continue
		}
		if step.Combine == "" {
			r.note("Some series now have the same labels, and collectors do not add their values together. Combine them in a remove step, or their charts can be wrong.")
			continue
		}
		var values []float64
		for _, state := range group {
			if state.cur.Value != nil {
				values = append(values, *state.cur.Value)
			}
		}
		if len(values) > 0 {
			combined := combineValues(step.Combine, values)
			group[0].cur.Value = &combined
		}
		joined := event
		joined.Text = fmt.Sprintf("the %s of %d series", step.Combine, len(group))
		for i, state := range group {
			state.Merged = i > 0
			state.Events = append(state.Events, joined)
		}
	}
}

func combineValues(how string, values []float64) float64 {
	switch how {
	case "max":
		return slices.Max(values)
	case "min":
		return slices.Min(values)
	}
	sum := 0.0
	for _, value := range values {
		sum += value
	}
	if how == "mean" {
		return sum / float64(len(values))
	}
	return sum
}

// sample keeps the same share in the numbers as in the samples, because few samples can be far
// from the percentage.
func (r *previewRun) sample(step *compiledStep, event PreviewStep, count *PreviewStepCount, done func(*previewState) bool) {
	groups := map[int][][]*previewState{}
	index := map[string]int{}
	var members [][]*previewState
	trace := func(state *previewState) string {
		if r.signal != PipelineSignalTraces || state.cur.TraceID == "" {
			return ""
		}
		return state.cluster + "/" + state.cur.TraceID
	}
	for _, state := range r.states {
		if !state.chosen || !state.left() {
			continue
		}
		if done(state) {
			r.note("Sampling that already runs is not applied again, because the stored data is what it kept.")
			continue
		}
		key := trace(state)
		if _, ok := index[key]; ok && key != "" {
			continue
		}
		index[key] = len(members)
		member := []*previewState{state}
		if key != "" {
			// The other spans of the trace are decided with it.
			member = slices.DeleteFunc(slices.Clone(r.states), func(other *previewState) bool { return !other.left() || trace(other) != key })
		}
		members = append(members, member)
	}
	for _, member := range members {
		rule := slices.IndexFunc(step.rules, func(rule compiledSample) bool { return r.sampleMatches(rule.where, member) })
		groups[rule] = append(groups[rule], member)
	}
	if r.signal == PipelineSignalTraces && len(members) > 0 {
		r.note("All spans of a trace must reach the same collector to be kept or dropped together.")
	}
	for _, rule := range slices.Sorted(maps.Keys(groups)) {
		percent, name := step.rest, "everything else"
		if rule >= 0 {
			percent, name = step.rules[rule].percent, fmt.Sprintf("rule %d", rule+1)
		}
		total, chosen, kept := 0.0, 0.0, 0.0
		var left []*previewState
		for i, member := range groups[rule] {
			keep := math.Floor(float64(i+1)*percent/100) > math.Floor(float64(i)*percent/100)
			if trace(member[0]) != "" {
				keep = percent == 100 || percent > 0 && inTraceSample(step.salt, member[0].cur.TraceID, percent)
			}
			for _, state := range member {
				total += state.weight
				if state.chosen {
					chosen += state.weight
				}
				result := event
				result.Text = fmt.Sprintf("%s keeps %g%%", name, percent)
				if !keep {
					result.Dropped, state.Dropped = true, true
				} else {
					kept += state.weight
					left = append(left, state)
				}
				if !keep || percent < 100 {
					state.Events = append(state.Events, result)
				}
			}
		}
		count.Dropped += chosen * (1 - percent/100)
		if kept == 0 {
			r.unseen += chosen * percent / 100
			r.unseenOther += (total - chosen) * percent / 100
			continue
		}
		for _, state := range left {
			state.weight *= total * percent / 100 / kept
		}
	}
}

// sampleMatches looks at all spans of a trace, where one is enough.
func (r *previewRun) sampleMatches(where *Filter, member []*previewState) bool {
	if r.signal != PipelineSignalTraces {
		return where.Matches(member[0].cur)
	}
	spans, minMs, err := splitTraceRule(where)
	if err != nil {
		return false
	}
	if spans != nil && !slices.ContainsFunc(member, func(s *previewState) bool { return spans.Matches(s.cur) }) {
		return false
	}
	return minMs == 0 || traceDurationMs(member) >= float64(minMs)
}

func traceDurationMs(member []*previewState) float64 {
	start, end := member[0].cur.Timestamp, member[0].cur.Timestamp
	for _, state := range member {
		span := state.cur
		if span.Timestamp.Before(start) {
			start = span.Timestamp
		}
		if spanEnd := span.Timestamp.Add(time.Duration(span.DurationMs * float64(time.Millisecond))); spanEnd.After(end) {
			end = spanEnd
		}
	}
	return float64(end.Sub(start)) / float64(time.Millisecond)
}

// edit does what the processors of the step do to a record, or to its resource.
func (s *compiledStep) edit(r *Record, resource bool) {
	switch s.Type {
	case StepMask:
		if resource {
			s.maskResource(r)
		} else {
			s.mask(r)
		}
		return
	case StepParse, StepSeverity, StepTime, StepTrace, StepRenameMetric:
		if !resource {
			s.editRecord(r)
		}
		return
	}
	if s.Type == StepDeleteEmpty {
		for _, field := range s.fields {
			if field.inResource != resource {
				continue
			}
			if resource {
				if val, ok := r.Resource[field.from.Name]; ok && val == "" {
					delete(r.Resource, field.from.Name)
				}
				continue
			}
			if val, ok := r.Attributes[field.from.Name]; ok && isEmptyAttributeValue(val) {
				delete(r.Attributes, field.from.Name)
			}
		}
		return
	}
	if s.OnlyListed || s.re != nil {
		s.editKeys(r, resource)
	}
	if s.OnlyListed {
		return
	}
	type write struct {
		field compiledField
		value any
	}
	var writes []write
	for _, field := range s.fields {
		if field.inResource != resource {
			continue
		}
		if field.to == (FieldRef{}) {
			r.remove(field.from)
			continue
		}
		value, ok := field.value, true
		if from := field.from; from != (FieldRef{}) {
			if resource {
				from = from.onResource()
			}
			if value, ok = r.get(from); ok && s.Type == StepMap {
				value, ok = s.choose(value)
			}
		}
		if ok {
			writes = append(writes, write{field, value})
		}
	}
	for _, write := range writes {
		if write.field.erase {
			r.remove(write.field.from)
		}
	}
	for _, write := range writes {
		_, exists := r.get(write.field.to)
		if write.field.IfExists == SetMissing && exists || write.field.IfExists == SetExists && !exists {
			continue
		}
		r.set(write.field.to, write.value)
	}
}

func (s *compiledStep) editRecord(r *Record) {
	if s.Type == StepRenameMetric {
		for _, field := range s.fields {
			if r.Name == field.From {
				r.Name = field.To
				return
			}
		}
		return
	}
	if s.Type == StepTrace {
		s.link(r)
		return
	}
	value, ok := r.get(s.from)
	if !ok {
		return
	}
	text := valueText(value)
	switch s.Type {
	case StepParse:
		_, isText := value.(string)
		if _, isMap := value.(map[string]any); !isText && !isMap {
			return
		}
		for key, read := range s.parse(text) {
			if _, exists := r.Attributes[key]; exists && s.KeepExisting {
				continue
			}
			// A null replaces the value with nothing.
			if read == nil {
				delete(r.Attributes, key)
			} else {
				r.Attributes[key] = read
			}
		}
	case StepSeverity:
		for _, row := range s.Values {
			if slices.ContainsFunc(row.From, func(from string) bool { return strings.EqualFold(from, text) }) {
				r.SeverityText, r.SeverityNumber = row.To, logSeverities[row.To]
				return
			}
		}
		if s.Else != nil {
			r.SeverityText, r.SeverityNumber = *s.Else, logSeverities[*s.Else]
		}
	case StepTime:
		for _, layout := range s.layouts {
			if layout.re.MatchString(text) {
				if read, err := layout.read(text); err == nil {
					r.Timestamp = read
				}
			}
		}
	}
}

// choose is false when the value is not listed and there is no value for all others.
func (s *compiledStep) choose(value any) (any, bool) {
	if len(s.Values) == 0 && s.Else == nil {
		return value, true
	}
	text := valueText(value)
	for _, row := range s.Values {
		if slices.Contains(row.From, text) {
			return row.To, true
		}
	}
	if s.Else != nil {
		return *s.Else, true
	}
	return nil, false
}

func (s *compiledStep) editKeys(r *Record, resource bool) {
	if resource && !s.IncludeResource {
		return
	}
	goes := func(key string) bool {
		if !s.OnlyListed {
			return s.re.MatchString(key) && (!resource || key != clusterNameAttribute)
		}
		return !s.kept[resource].MatchString(key)
	}
	if resource {
		maps.DeleteFunc(r.Resource, func(key, _ string) bool { return goes(key) })
		return
	}
	maps.DeleteFunc(r.Attributes, func(key string, _ any) bool { return goes(key) })
}

// changedFields names what is different, in the order in which a record is read.
func changedFields(a, b Record) []string {
	var out []string
	add := func(name string, changed bool) {
		if changed {
			out = append(out, name)
		}
	}
	add("timestamp", !a.Timestamp.Equal(b.Timestamp))
	add("severity_text", a.SeverityText != b.SeverityText || a.SeverityNumber != b.SeverityNumber)
	add("trace_id", a.TraceID != b.TraceID)
	add("span_id", a.SpanID != b.SpanID)
	add("trace_flags", a.TraceFlags != b.TraceFlags)
	add("name", a.Name != b.Name)
	add("body", a.Body != b.Body)
	var attributes, resource []string
	for key := range merged(a.Attributes, b.Attributes) {
		before, hadIt := a.Attributes[key]
		after, hasIt := b.Attributes[key]
		if hadIt != hasIt || !sameValue(before, after) {
			attributes = append(attributes, placeAttribute+"."+key)
		}
	}
	for key := range merged(a.Resource, b.Resource) {
		before, hadIt := a.Resource[key]
		after, hasIt := b.Resource[key]
		if hadIt != hasIt || before != after {
			resource = append(resource, placeResource+"."+key)
		}
	}
	slices.SortFunc(attributes, cmp.Compare)
	slices.SortFunc(resource, cmp.Compare)
	return slices.Concat(out, attributes, resource)
}

func merged[V any](a, b map[string]V) map[string]V {
	out := maps.Clone(a)
	if out == nil {
		return b
	}
	maps.Copy(out, b)
	return out
}

func sameValue(a, b any) bool {
	x, errX := json.Marshal(a)
	y, errY := json.Marshal(b)
	return errX == nil && errY == nil && string(x) == string(y)
}

// inTraceSample decides like the probabilistic policy of the tail_sampling processor.
func inTraceSample(salt, traceID string, percent float64) bool {
	id, err := hex.DecodeString(traceID)
	if err != nil {
		id = []byte(traceID)
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(salt))
	_, _ = h.Write(id)
	threshold, _ := new(big.Float).Mul(new(big.Float).SetUint64(math.MaxUint64), big.NewFloat(percent/100)).Uint64()
	return h.Sum64() <= threshold
}

// DroppedFilter finds at least the stored data that the drop steps of a pipeline drop. It is
// empty when the step does not drop, or when a query cannot find what it does.
func DroppedFilter(signal string, filter string, step PipelineStep) (string, error) {
	if (step.Type != StepDrop && step.Type != StepSeverityFilter) || step.Disabled {
		return "", nil
	}
	scope, err := ParseFilter(signal, filter)
	if err != nil {
		return "", err
	}
	if step.Type == StepSeverityFilter {
		compiled, err := compileStep(signal, step, scope)
		if err != nil {
			return "", err
		}
		return joinFilters(opAnd, scope, compiled.dropWhere).stored(signal), nil
	}
	where, err := ParseFilter(signal, step.Where)
	if err != nil {
		return "", err
	}
	return joinFilters(opAnd, scope, where).stored(signal), nil
}

func (r *previewRun) dedup(step *compiledStep, event PreviewStep, count *PreviewStepCount, done func(*previewState) bool) {
	type bucket struct {
		anchor time.Time
		states []*previewState
	}
	var keys []string
	buckets := map[string]*bucket{}
	for _, state := range r.states {
		if !state.chosen || !state.left() {
			continue
		}
		if !step.where.Matches(state.cur) {
			continue
		}
		if done(state) {
			r.note("Deduplication that already runs is not applied again to stored logs that already carry its count.")
			continue
		}
		sig := dedupSignature(state.cur, step.dedupExclude)
		b := buckets[sig]
		if b != nil && state.cur.Timestamp.Sub(b.anchor).Abs() <= step.dedupInterval {
			b.states = append(b.states, state)
			continue
		}
		fullKey := fmt.Sprintf("%s#%d", sig, len(keys))
		keys = append(keys, fullKey)
		buckets[fullKey] = &bucket{anchor: state.cur.Timestamp, states: []*previewState{state}}
		buckets[sig] = buckets[fullKey]
	}
	for _, key := range keys {
		b := buckets[key]
		first := b.states[0]
		before := first.cur.clone()
		stripDedupExcluded(&first.cur, step.dedupExclude)
		first.cur.Attributes[step.dedupCountAttr] = float64(len(b.states))
		if fields := changedFields(before, first.cur); len(fields) > 0 {
			count.Changed += first.weight
			changed := event
			changed.Fields = fields
			if len(b.states) > 1 {
				changed.Text = fmt.Sprintf("collapsed %d duplicate logs", len(b.states))
			}
			first.Events = append(first.Events, changed)
		}
		for _, dup := range b.states[1:] {
			count.Merged += dup.weight
			mergedEvent := event
			mergedEvent.Text = fmt.Sprintf("merged into %s=%d", step.dedupCountAttr, len(b.states))
			dup.Merged = true
			dup.Events = append(dup.Events, mergedEvent)
		}
	}
}

func dedupSignature(rec Record, exclude []FieldRef) string {
	copyRec := rec.clone()
	stripDedupExcluded(&copyRec, exclude)
	attrsJSON, _ := json.Marshal(copyRec.Attributes)
	resJSON, _ := json.Marshal(copyRec.Resource)
	return fmt.Sprintf("%d|%s|%s|%s|%s", copyRec.SeverityNumber, copyRec.SeverityText, copyRec.Body, string(resJSON), string(attrsJSON))
}

func stripDedupExcluded(rec *Record, exclude []FieldRef) {
	var bodyObj map[string]any
	bodyChanged := false
	for _, f := range exclude {
		if f.Place == placeBody {
			if bodyObj == nil && jsonObjectRe.MatchString(rec.Body) {
				_ = json.Unmarshal([]byte(rec.Body), &bodyObj)
			}
			if bodyObj != nil && deleteNestedMapKey(bodyObj, strings.Split(f.Name, ".")) {
				bodyChanged = true
			}
			continue
		}
		delete(rec.Attributes, f.Name)
	}
	if bodyChanged {
		if encoded, err := json.Marshal(bodyObj); err == nil {
			rec.Body = string(encoded)
		}
	}
}

func deleteNestedMapKey(m map[string]any, parts []string) bool {
	if len(parts) == 0 || m == nil {
		return false
	}
	if len(parts) == 1 {
		if _, exists := m[parts[0]]; exists {
			delete(m, parts[0])
			return true
		}
		return false
	}
	nested, ok := m[parts[0]].(map[string]any)
	if !ok {
		return false
	}
	return deleteNestedMapKey(nested, parts[1:])
}

func (r *previewRun) countLogsToMetrics(step *compiledStep, event PreviewStep) {
	matchedWeight := 0.0
	series := map[string]bool{}
	for _, state := range r.states {
		if !state.chosen || !state.left() || !step.where.Matches(state.cur) {
			continue
		}
		matchedWeight += state.weight
		var key strings.Builder
		for _, k := range slices.Sorted(maps.Keys(state.cur.Resource)) {
			key.WriteString(k + "=" + state.cur.Resource[k] + "\x00")
		}
		for _, k := range step.groupByFields {
			val, _ := state.cur.get(FieldRef{Name: k})
			key.WriteString("\x00" + k + "=" + valueText(val))
		}
		series[key.String()] = true
		counted := event
		counted.Text = "counted in " + step.MetricName
		state.Events = append(state.Events, counted)
	}
	if matchedWeight > 0 {
		r.note(fmt.Sprintf("Metric %s counts %g matching logs across %d series before later steps run.", step.MetricName, math.Round(matchedWeight*10)/10, len(series)))
	}
}

// FilterExpression chooses the stored data that the preview reads, at least all of what the
// filter of the pipeline does.
func (r PreviewRequest) FilterExpression(signal string) (string, error) {
	parsed, err := ParseFilter(signal, r.Filter)
	if err != nil {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "filter: %v", err)
	}
	stored := parsed.stored(signal)
	search := strings.TrimSpace(r.Search)
	if search == "" {
		return stored, nil
	}
	// Text that is not one whole condition could reach outside its parentheses.
	if _, err := ParseFilter(signal, search); err != nil {
		return "", errors.NewInvalidInputf(errors.CodeInvalidInput, "search: %v", err)
	}
	if stored == "" {
		return "(" + search + ")", nil
	}
	return "(" + search + ") AND " + stored, nil
}

// PromMatchers find at least the series that match all filters.
func PromMatchers(filters ...string) ([]string, error) {
	var out []string
	for _, filter := range filters {
		parsed, err := ParseFilter(PipelineSignalMetrics, filter)
		if err != nil {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "filter: %v", err)
		}
		out = append(out, parsed.promMatchers()...)
	}
	return out, nil
}

// SearchRecords leaves out the series that only match the PromMatchers of a search.
func SearchRecords(search string, records []Record) ([]Record, error) {
	parsed, err := ParseFilter(PipelineSignalMetrics, search)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(records, func(record Record) bool { return !parsed.Matches(record) }), nil
}

// SetLabel puts a label of a stored series where a collector has it, as far as its name tells.
func (r *Record) SetLabel(key, value string) {
	if hasResourceName(key) {
		r.Resource[key] = value
		return
	}
	r.Attributes[key] = value
}
