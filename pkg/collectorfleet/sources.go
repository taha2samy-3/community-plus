package collectorfleet

import (
	"context"
	"encoding/json"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/valuer"
)

const maxSampleMetrics = 25

func (s *service) ListSources(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.GettableSource, error) {
	sources, links, err := s.store.ListSources(ctx, orgID)
	if err != nil {
		return nil, err
	}
	secrets, err := s.store.ListSecrets(ctx, orgID)
	if err != nil {
		return nil, err
	}
	secretFiles := secretPaths(secrets)
	out := make([]collectorfleettypes.GettableSource, 0, len(sources))
	for _, src := range sources {
		view, err := s.buildSourceView(src, links[src.ID.StringValue()], secretFiles)
		if err != nil {
			return nil, err
		}
		out = append(out, view)
	}
	return out, nil
}

func (s *service) GetSource(ctx context.Context, orgID, id valuer.UUID) (*collectorfleettypes.GettableSource, error) {
	src, clusterIDs, err := s.store.GetSource(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	secretFiles, err := s.secretFileMap(ctx, orgID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(clusterIDs))
	for i, cid := range clusterIDs {
		ids[i] = cid.StringValue()
	}
	view, err := s.buildSourceView(*src, ids, secretFiles)
	if err != nil {
		return nil, err
	}
	return &view, nil
}

func (s *service) CreateSource(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PostableSource) (*collectorfleettypes.GettableSource, error) {
	name, spec, err := collectorfleettypes.ValidateAndNormalizeSource(req.Kind, req.Name, req.Spec)
	if err != nil {
		return nil, err
	}
	secretFilePath, err := s.resolveSourceSecret(ctx, orgID, spec)
	if err != nil {
		return nil, err
	}
	clusterIDs, err := s.validateClusterIDs(ctx, orgID, req.ClusterIDs)
	if err != nil {
		return nil, err
	}
	idStrings := make([]string, len(clusterIDs))
	for i, cid := range clusterIDs {
		idStrings[i] = cid.StringValue()
	}
	overrides, err := collectorfleettypes.ValidateSourceClusterOverrides(req.Kind, name, spec, req.ClusterOverrides, idStrings)
	if err != nil {
		return nil, err
	}
	specJSON, err := json.Marshal(spec)
	if err != nil {
		return nil, errors.WrapInternalf(err, errors.CodeInternal, "failed to encode source spec")
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	kind := collectorfleettypes.SourceKindOf(req.Kind)
	if enabled && kind == collectorfleettypes.SourceKindSyslog {
		if err := s.checkSyslogConflicts(ctx, orgID, valuer.UUID{}, name, spec, idStrings, overrides); err != nil {
			return nil, err
		}
	}
	now := s.now()
	src := &collectorfleettypes.CollectorSource{
		Identifiable:     types.Identifiable{ID: valuer.GenerateUUID()},
		TimeAuditable:    types.TimeAuditable{CreatedAt: now, UpdatedAt: now},
		OrgID:            orgID,
		Kind:             collectorfleettypes.SourceKindOf(req.Kind),
		Name:             name,
		Spec:             string(specJSON),
		Enabled:          enabled,
		ClusterOverrides: overrides,
	}
	if err := s.store.CreateSource(ctx, src, clusterIDs); err != nil {
		return nil, err
	}
	rendered, err := collectorfleettypes.BuildSourceYAML(collectorfleettypes.ClusterConfigSource{Kind: src.Kind, Name: name, Spec: spec}, secretFilePath)
	if err != nil {
		return nil, err
	}
	return &collectorfleettypes.GettableSource{
		ID:               src.ID,
		OrgID:            src.OrgID,
		Kind:             src.Kind,
		Name:             src.Name,
		Enabled:          src.Enabled,
		Spec:             spec,
		ClusterIDs:       idStrings,
		ClusterOverrides: overrides,
		YAML:             rendered,
		CreatedAt:        src.CreatedAt,
		UpdatedAt:        src.UpdatedAt,
	}, nil
}

func (s *service) UpdateSource(ctx context.Context, orgID, id valuer.UUID, req *collectorfleettypes.UpdatableSource) (*collectorfleettypes.GettableSource, error) {
	existing, _, err := s.store.GetSource(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	name, spec, err := collectorfleettypes.ValidateAndNormalizeSource(existing.Kind, req.Name, req.Spec)
	if err != nil {
		return nil, err
	}
	secretFilePath, err := s.resolveSourceSecret(ctx, orgID, spec)
	if err != nil {
		return nil, err
	}
	clusterIDs, err := s.validateClusterIDs(ctx, orgID, req.ClusterIDs)
	if err != nil {
		return nil, err
	}
	idStrings := make([]string, len(clusterIDs))
	for i, cid := range clusterIDs {
		idStrings[i] = cid.StringValue()
	}
	rawOverrides := req.ClusterOverrides
	if rawOverrides == nil && len(existing.ClusterOverrides) > 0 {
		// Preserve existing per-cluster overrides (pruned to remaining assigned clusters) when older clients omit clusterOverrides.
		preserved := make(map[string]collectorfleettypes.SourceClusterOverride, len(existing.ClusterOverrides))
		for cid, ov := range existing.ClusterOverrides {
			if slices.Contains(idStrings, cid) {
				preserved[cid] = ov
			}
		}
		rawOverrides = preserved
	}
	overrides, err := collectorfleettypes.ValidateSourceClusterOverrides(existing.Kind, name, spec, rawOverrides, idStrings)
	if err != nil {
		return nil, err
	}
	specJSON, err := json.Marshal(spec)
	if err != nil {
		return nil, errors.WrapInternalf(err, errors.CodeInternal, "failed to encode source spec")
	}
	existing.Name = name
	existing.Spec = string(specJSON)
	existing.ClusterOverrides = overrides
	if req.Enabled != nil {
		existing.Enabled = *req.Enabled
	}
	if existing.Enabled && existing.Kind == collectorfleettypes.SourceKindSyslog {
		if err := s.checkSyslogConflicts(ctx, orgID, existing.ID, name, spec, idStrings, overrides); err != nil {
			return nil, err
		}
	}
	existing.UpdatedAt = s.now()
	if err := s.store.UpdateSource(ctx, existing, clusterIDs); err != nil {
		return nil, err
	}
	rendered, err := collectorfleettypes.BuildSourceYAML(collectorfleettypes.ClusterConfigSource{Kind: existing.Kind, Name: name, Spec: spec}, secretFilePath)
	if err != nil {
		return nil, err
	}
	return &collectorfleettypes.GettableSource{
		ID:               existing.ID,
		OrgID:            existing.OrgID,
		Kind:             existing.Kind,
		Name:             existing.Name,
		Enabled:          existing.Enabled,
		Spec:             spec,
		ClusterIDs:       idStrings,
		ClusterOverrides: overrides,
		YAML:             rendered,
		CreatedAt:        existing.CreatedAt,
		UpdatedAt:        existing.UpdatedAt,
	}, nil
}

func (s *service) DeleteSource(ctx context.Context, orgID, id valuer.UUID) error {
	return s.store.DeleteSource(ctx, orgID, id)
}

func (s *service) PreviewSource(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PreviewSourceRequest) *collectorfleettypes.PreviewSourceResponse {
	name, spec, err := collectorfleettypes.ValidateAndNormalizeSource(req.Kind, req.Name, req.Spec)
	if err != nil {
		return &collectorfleettypes.PreviewSourceResponse{Valid: false, Errors: []string{err.Error()}}
	}
	secretPath := ""
	if spec.SecretName != "" {
		if sec, err := s.store.GetSecretByName(ctx, orgID, spec.SecretName); err == nil {
			secretPath = collectorfleettypes.FormatSecretFilePath(sec.FileName)
		} else {
			if fileName, ferr := collectorfleettypes.ValidateSecretFileName(spec.SecretName); ferr != nil {
				return &collectorfleettypes.PreviewSourceResponse{Valid: false, Errors: []string{ferr.Error()}}
			} else {
				secretPath = collectorfleettypes.FormatSecretFilePath(fileName)
			}
		}
	}
	rendered, err := collectorfleettypes.BuildSourceYAML(collectorfleettypes.ClusterConfigSource{Kind: req.Kind, Name: name, Spec: spec}, secretPath)
	if err != nil {
		return &collectorfleettypes.PreviewSourceResponse{Valid: false, Errors: []string{err.Error()}}
	}
	return &collectorfleettypes.PreviewSourceResponse{Valid: true, YAML: rendered}
}

func (s *service) GetSourceStatus(ctx context.Context, orgID, id valuer.UUID, rawWindow, rawCluster string) (*collectorfleettypes.SourceStatusResponse, error) {
	windowLabel, duration, err := collectorfleettypes.ParseStatusWindow(rawWindow)
	if err != nil {
		return nil, err
	}
	clusterFilter := strings.TrimSpace(rawCluster)
	if strings.Contains(clusterFilter, "${") {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
	}
	src, _, err := s.store.GetSource(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	now := s.now()
	resp := &collectorfleettypes.SourceStatusResponse{
		SourceID:      src.ID,
		JobName:       src.Name,
		Window:        windowLabel,
		CheckedAt:     now,
		Targets:       []collectorfleettypes.TargetScrapeStatus{},
		SampleMetrics: []collectorfleettypes.SampleMetricPoint{},
	}

	s.mu.RLock()
	q := s.querier
	s.mu.RUnlock()
	if q == nil {
		resp.Error = "metrics querier is not configured"
		return resp, nil
	}

	var spec collectorfleettypes.SourceSpec
	_ = json.Unmarshal([]byte(src.Spec), &spec)

	startMs := uint64(now.Add(-duration).UnixMilli())
	endMs := uint64(now.UnixMilli())
	selector := prometheusStatusSelector(src.Name, spec.Targets, clusterFilter)

	type targetKey struct {
		cluster  string
		instance string
	}
	targetsByKey := map[targetKey]*collectorfleettypes.TargetScrapeStatus{}
	ensureTarget := func(cluster, inst string) *collectorfleettypes.TargetScrapeStatus {
		if inst == "" {
			inst = "unknown"
		}
		k := targetKey{cluster: cluster, instance: inst}
		if t, ok := targetsByKey[k]; ok {
			return t
		}
		t := &collectorfleettypes.TargetScrapeStatus{Cluster: cluster, Instance: inst, State: collectorfleettypes.TargetStateNoData}
		targetsByKey[k] = t
		return t
	}
	clusterLabel := func(labels []*qbtypes.Label) string {
		if c := labelValue(labels, "k8s.cluster.name"); c != "" {
			return c
		}
		return labelValue(labels, "k8s_cluster_name")
	}
	targetLabel := func(labels []*qbtypes.Label) string {
		if inst := labelValue(labels, instanceLabel); inst != "" {
			return inst
		}
		return labelValue(labels, "instance")
	}

	var firstErr string
	if series, qerr := runPromQuery(ctx, q, orgID, startMs, endMs, "up{"+selector+"}"); qerr != nil {
		firstErr = qerr.Error()
	} else {
		for _, ts := range series {
			val, tsTime, ok := latestValidPoint(ts)
			if !ok {
				continue
			}
			t := ensureTarget(clusterLabel(ts.Labels), targetLabel(ts.Labels))
			isUp := val >= 1
			t.Up = &isUp
			if isUp {
				t.State = collectorfleettypes.TargetStateUp
			} else {
				t.State = collectorfleettypes.TargetStateDown
			}
			t.LastScrapeAt = maxTimePtr(t.LastScrapeAt, tsTime)
		}
	}

	if series, qerr := runPromQuery(ctx, q, orgID, startMs, endMs, "scrape_duration_seconds{"+selector+"}"); qerr == nil {
		for _, ts := range series {
			val, tsTime, ok := latestValidPoint(ts)
			if !ok {
				continue
			}
			t := ensureTarget(clusterLabel(ts.Labels), targetLabel(ts.Labels))
			v := val
			t.ScrapeDurationSeconds = &v
			t.LastScrapeAt = maxTimePtr(t.LastScrapeAt, tsTime)
		}
	}

	if series, qerr := runPromQuery(ctx, q, orgID, startMs, endMs, "scrape_samples_scraped{"+selector+"}"); qerr == nil {
		for _, ts := range series {
			val, tsTime, ok := latestValidPoint(ts)
			if !ok {
				continue
			}
			t := ensureTarget(clusterLabel(ts.Labels), targetLabel(ts.Labels))
			v := val
			t.SamplesScraped = &v
			t.LastScrapeAt = maxTimePtr(t.LastScrapeAt, tsTime)
		}
	}

	if series, qerr := runPromQuery(ctx, q, orgID, startMs, endMs, "{"+selector+"}"); qerr == nil {
		for _, ts := range series {
			name := labelValue(ts.Labels, "__name__")
			if name == "" || name == "up" || strings.HasPrefix(name, "scrape_") {
				continue
			}
			val, tsTime, ok := latestValidPoint(ts)
			if !ok {
				continue
			}
			c := clusterLabel(ts.Labels)
			labels := map[string]string{}
			for _, lbl := range ts.Labels {
				k := lbl.Key.Name
				if k == "__name__" || k == "job" {
					continue
				}
				if s, ok := lbl.Value.(string); ok {
					labels[k] = s
				}
			}
			if len(labels) == 0 {
				labels = nil
			}
			resp.SampleMetrics = append(resp.SampleMetrics, collectorfleettypes.SampleMetricPoint{
				Cluster:   c,
				Name:      name,
				Value:     val,
				Labels:    labels,
				Timestamp: tsTime,
			})
			if len(resp.SampleMetrics) >= maxSampleMetrics {
				break
			}
		}
	} else if firstErr == "" {
		firstErr = qerr.Error()
	}

	// Sort targets deterministically by cluster then instance.
	keys := make([]targetKey, 0, len(targetsByKey))
	for k := range targetsByKey {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].cluster != keys[j].cluster {
			return keys[i].cluster < keys[j].cluster
		}
		return keys[i].instance < keys[j].instance
	})
	for _, k := range keys {
		t := *targetsByKey[k]
		resp.Targets = append(resp.Targets, t)
		resp.TargetsTotal++
		if t.State == collectorfleettypes.TargetStateUp {
			resp.TargetsUp++
		}
	}
	resp.ReceivingData = resp.TargetsUp > 0 || len(resp.SampleMetrics) > 0
	if firstErr != "" && len(resp.Targets) == 0 && len(resp.SampleMetrics) == 0 {
		resp.Error = firstErr
	}
	return resp, nil
}

// prometheusStatusSelector matches Prometheus metrics stored through OpenTelemetry,
// where the collector turns instance into service.instance.id and job into service.name.
// Matching targets via service.instance.id stays accurate even when a pipeline rewrites service.name.
func prometheusStatusSelector(jobName string, targets []string, clusterFilter string) string {
	var clean []string
	for _, t := range targets {
		if t = strings.TrimSpace(t); t != "" && !slices.Contains(clean, t) {
			clean = append(clean, t)
		}
	}
	var selector string
	switch len(clean) {
	case 0:
		selector = strconv.Quote("service.name") + "=" + strconv.Quote(jobName)
	case 1:
		selector = strconv.Quote(instanceLabel) + "=" + strconv.Quote(clean[0])
	default:
		escaped := make([]string, len(clean))
		for i, t := range clean {
			escaped[i] = regexp.QuoteMeta(t)
		}
		selector = strconv.Quote(instanceLabel) + "=~" + strconv.Quote(strings.Join(escaped, "|"))
	}
	if clusterFilter != "" {
		selector += `,"k8s.cluster.name"=` + strconv.Quote(clusterFilter)
	}
	return selector
}

func runPromQuery(ctx context.Context, q interface {
	QueryRange(context.Context, valuer.UUID, *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error)
}, orgID valuer.UUID, startMs, endMs uint64, expr string) ([]*qbtypes.TimeSeries, error) {
	res, err := q.QueryRange(ctx, orgID, &qbtypes.QueryRangeRequest{
		SchemaVersion: "v1",
		Start:         startMs,
		End:           endMs,
		RequestType:   qbtypes.RequestTypeTimeSeries,
		NoCache:       true,
		CompositeQuery: qbtypes.CompositeQuery{
			Queries: []qbtypes.QueryEnvelope{{
				Type: qbtypes.QueryTypePromQL,
				Spec: qbtypes.PromQuery{
					Name:  "A",
					Query: expr,
					Step:  qbtypes.Step{Duration: 60 * time.Second},
				},
			}},
		},
	})
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, nil
	}
	var out []*qbtypes.TimeSeries
	for _, r := range res.Data.Results {
		tsData, ok := r.(*qbtypes.TimeSeriesData)
		if !ok {
			continue
		}
		for _, bucket := range tsData.Aggregations {
			out = append(out, bucket.Series...)
		}
	}
	return out, nil
}

func latestValidPoint(ts *qbtypes.TimeSeries) (float64, time.Time, bool) {
	if ts == nil {
		return 0, time.Time{}, false
	}
	for i := len(ts.Values) - 1; i >= 0; i-- {
		v := ts.Values[i]
		if v == nil || math.IsNaN(v.Value) || math.IsInf(v.Value, 0) {
			continue
		}
		return v.Value, time.UnixMilli(v.Timestamp).UTC(), true
	}
	return 0, time.Time{}, false
}

func labelValue(labels []*qbtypes.Label, key string) string {
	for _, lbl := range labels {
		if lbl != nil && lbl.Key.Name == key {
			if s, ok := lbl.Value.(string); ok {
				return s
			}
		}
	}
	return ""
}

func maxTimePtr(cur *time.Time, next time.Time) *time.Time {
	if cur == nil || next.After(*cur) {
		t := next
		return &t
	}
	return cur
}

// sourcesBySecretFile returns the names of the sources that read each secret file.
func sourcesBySecretFile(sources []collectorfleettypes.CollectorSource, secrets []collectorfleettypes.CollectorSecret) map[string][]string {
	paths := secretPaths(secrets)
	users := map[string][]string{}
	for _, src := range sources {
		var spec collectorfleettypes.SourceSpec
		if err := json.Unmarshal([]byte(src.Spec), &spec); err != nil {
			continue
		}
		for _, file := range collectorfleettypes.SourceSecretFiles(spec, paths) {
			users[file] = append(users[file], src.Name)
		}
	}
	return users
}

// deployedSecretFiles returns the secret files that the collectors of a cluster may need:
// those of the newest config, and of the last one that worked, which they go back to when
// they refuse the newest.
func (s *service) deployedSecretFiles(ctx context.Context, clusterID valuer.UUID) (map[string]struct{}, error) {
	files := map[string]struct{}{}
	for _, get := range []func(context.Context, valuer.UUID) (*collectorfleettypes.CollectorConfigVersion, error){
		s.store.GetLatestConfigVersion,
		s.store.GetLatestAppliedConfigVersion,
	} {
		ver, err := get(ctx, clusterID)
		if err != nil {
			if errors.Ast(err, errors.TypeNotFound) {
				continue
			}
			return nil, err
		}
		credentials, certificates, err := collectorfleettypes.ConfigSecretFiles(ver.Configs()...)
		if err != nil {
			return nil, err
		}
		for _, file := range append(credentials, certificates...) {
			files[file] = struct{}{}
		}
	}
	return files, nil
}

func (s *service) checkCredentialsExist(ctx context.Context, orgID valuer.UUID, ver *collectorfleettypes.CollectorConfigVersion) error {
	credentials, _, err := collectorfleettypes.ConfigSecretFiles(ver.Configs()...)
	if err != nil {
		return err
	}
	secrets, err := s.store.ListSecrets(ctx, orgID)
	if err != nil {
		return err
	}
	for _, file := range credentials {
		if !slices.ContainsFunc(secrets, func(sec collectorfleettypes.CollectorSecret) bool { return sec.FileName == file }) {
			return errors.NewInvalidInputf(errors.CodeInvalidInput, "version %d needs the secret file %q, which no longer exists", ver.Version, file)
		}
	}
	return nil
}

func secretPaths(secrets []collectorfleettypes.CollectorSecret) map[string]string {
	paths := make(map[string]string, len(secrets))
	for _, sec := range secrets {
		paths[sec.Name] = collectorfleettypes.FormatSecretFilePath(sec.FileName)
	}
	return paths
}

func clustersBySecretFile(clusters []collectorfleettypes.CollectorCluster, secrets []collectorfleettypes.CollectorSecret) map[string][]string {
	paths := secretPaths(secrets)
	out := map[string][]string{}
	for _, c := range clusters {
		for _, file := range collectorfleettypes.DeliverySecretFiles(c.DestinationConfig, c.ExtraDestinations, paths) {
			label := "cluster:" + c.Name
			if !slices.Contains(out[file], label) {
				out[file] = append(out[file], label)
			}
		}
	}
	for k := range out {
		sort.Strings(out[k])
	}
	return out
}

func (s *service) ListSecrets(ctx context.Context, orgID valuer.UUID) ([]collectorfleettypes.GettableSecret, error) {
	secrets, err := s.store.ListSecrets(ctx, orgID)
	if err != nil {
		return nil, err
	}
	sources, _, err := s.store.ListSources(ctx, orgID)
	if err != nil {
		return nil, err
	}
	clusters, err := s.store.ListClusters(ctx, orgID)
	if err != nil {
		return nil, err
	}
	usedBy := sourcesBySecretFile(sources, secrets)
	for file, labels := range clustersBySecretFile(clusters, secrets) {
		usedBy[file] = append(usedBy[file], labels...)
	}
	deployedBy := s.deployedClustersBySecretFile(ctx, orgID, secrets)
	out := make([]collectorfleettypes.GettableSecret, len(secrets))
	for i, sec := range secrets {
		refs := usedBy[sec.FileName]
		if refs == nil {
			refs = []string{}
		}
		out[i] = collectorfleettypes.GettableSecret{
			ID:         sec.ID,
			OrgID:      sec.OrgID,
			Name:       sec.Name,
			Kind:       sec.Kind,
			FileName:   sec.FileName,
			FilePath:   collectorfleettypes.FormatSecretFilePath(sec.FileName),
			HasValue:   sec.Ciphertext != "",
			UsedBy:     refs,
			DeployedBy: deployedBy[sec.FileName],
			CreatedAt:  sec.CreatedAt,
			UpdatedAt:  sec.UpdatedAt,
		}
	}
	return out, nil
}

func (s *service) deployedClustersBySecretFile(ctx context.Context, orgID valuer.UUID, secrets []collectorfleettypes.CollectorSecret) map[string][]string {
	if len(secrets) == 0 {
		return nil
	}
	clusters, err := s.store.ListClusters(ctx, orgID)
	if err != nil {
		return nil
	}
	out := make(map[string][]string, len(secrets))
	for _, cluster := range clusters {
		latest, err := s.store.GetLatestConfigVersion(ctx, cluster.ID)
		if err != nil || latest == nil {
			continue
		}
		configs := latest.Configs()
		for _, sec := range secrets {
			path := collectorfleettypes.FormatSecretFilePath(sec.FileName)
			for _, cfg := range configs {
				if strings.Contains(cfg, path) {
					out[sec.FileName] = append(out[sec.FileName], cluster.Name)
					break
				}
			}
		}
	}
	for k := range out {
		sort.Strings(out[k])
	}
	return out
}

func (s *service) CreateSecret(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.PostableSecret) (*collectorfleettypes.GettableSecret, error) {
	name, kind, fileName, err := collectorfleettypes.ValidateSecretInput(*req)
	if err != nil {
		return nil, err
	}
	ciphertext := ""
	if kind == collectorfleettypes.SecretKindUI {
		s.mu.RLock()
		c := s.cipher
		s.mu.RUnlock()
		ciphertext, err = c.Encrypt(req.Value)
		if err != nil {
			return nil, err
		}
	}
	now := s.now()
	sec := &collectorfleettypes.CollectorSecret{
		Identifiable:  types.Identifiable{ID: valuer.GenerateUUID()},
		TimeAuditable: types.TimeAuditable{CreatedAt: now, UpdatedAt: now},
		OrgID:         orgID,
		Name:          name,
		Kind:          kind,
		FileName:      fileName,
		Ciphertext:    ciphertext,
	}
	if err := s.store.CreateSecret(ctx, sec); err != nil {
		return nil, err
	}
	return &collectorfleettypes.GettableSecret{
		ID:        sec.ID,
		OrgID:     sec.OrgID,
		Name:      sec.Name,
		Kind:      sec.Kind,
		FileName:  sec.FileName,
		FilePath:  collectorfleettypes.FormatSecretFilePath(sec.FileName),
		HasValue:  sec.Ciphertext != "",
		UsedBy:    []string{},
		CreatedAt: sec.CreatedAt,
		UpdatedAt: sec.UpdatedAt,
	}, nil
}

func (s *service) ReplaceSecret(ctx context.Context, orgID, id valuer.UUID, req *collectorfleettypes.UpdatableSecret) (*collectorfleettypes.GettableSecret, error) {
	if req.Value == "" {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "secret value is required")
	}
	sec, err := s.store.GetSecret(ctx, orgID, id)
	if err != nil {
		return nil, err
	}
	if sec.Kind != collectorfleettypes.SecretKindUI {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "only ui secrets can have their value replaced")
	}
	s.mu.RLock()
	c := s.cipher
	s.mu.RUnlock()
	ciphertext, err := c.Encrypt(req.Value)
	if err != nil {
		return nil, err
	}
	updatedAt := s.now()
	if err := s.store.UpdateSecretCiphertext(ctx, orgID, id, ciphertext, updatedAt); err != nil {
		return nil, err
	}
	return &collectorfleettypes.GettableSecret{
		ID:        sec.ID,
		OrgID:     sec.OrgID,
		Name:      sec.Name,
		Kind:      sec.Kind,
		FileName:  sec.FileName,
		FilePath:  collectorfleettypes.FormatSecretFilePath(sec.FileName),
		HasValue:  true,
		UsedBy:    []string{},
		CreatedAt: sec.CreatedAt,
		UpdatedAt: updatedAt,
	}, nil
}

func (s *service) DeleteSecret(ctx context.Context, orgID, id valuer.UUID) error {
	sec, err := s.store.GetSecret(ctx, orgID, id)
	if err != nil {
		return err
	}
	sources, _, err := s.store.ListSources(ctx, orgID)
	if err != nil {
		return err
	}
	secrets, err := s.store.ListSecrets(ctx, orgID)
	if err != nil {
		return err
	}
	if users := sourcesBySecretFile(sources, secrets)[sec.FileName]; len(users) > 0 {
		return errors.Newf(errors.TypeAlreadyExists, errors.CodeAlreadyExists, "secret %q is used by source(s): %s", sec.Name, strings.Join(users, ", "))
	}
	clusters, err := s.store.ListClusters(ctx, orgID)
	if err != nil {
		return err
	}
	if destUsers := clustersBySecretFile(clusters, secrets)[sec.FileName]; len(destUsers) > 0 {
		return errors.Newf(errors.TypeAlreadyExists, errors.CodeAlreadyExists, "secret %q is used by destination settings in: %s", sec.Name, strings.Join(destUsers, ", "))
	}
	for _, cluster := range clusters {
		files, err := s.deployedSecretFiles(ctx, cluster.ID)
		if err != nil {
			return err
		}
		if _, ok := files[sec.FileName]; ok {
			return errors.Newf(errors.TypeAlreadyExists, errors.CodeAlreadyExists, "secret %q is used by the settings that cluster %q runs: apply its changes first", sec.Name, cluster.Name)
		}
	}
	return s.store.DeleteSecret(ctx, orgID, id)
}

// FetchClusterSecrets authenticates by cluster bearer token and returns only
// decrypted UI secrets that the config of that cluster reads.
func (s *service) FetchClusterSecrets(ctx context.Context, authHeader string) (*collectorfleettypes.ClusterSecretBundle, error) {
	cluster, err := s.AuthenticateBearerToken(ctx, authHeader)
	if err != nil {
		return nil, err
	}
	needed, err := s.deployedSecretFiles(ctx, cluster.ID)
	if err != nil {
		return nil, err
	}
	bundle := &collectorfleettypes.ClusterSecretBundle{Secrets: map[string]string{}}
	if len(needed) == 0 {
		return bundle, nil
	}
	orgSecrets, err := s.store.ListSecrets(ctx, cluster.OrgID)
	if err != nil {
		return nil, err
	}
	s.mu.RLock()
	c := s.cipher
	s.mu.RUnlock()
	for _, sec := range orgSecrets {
		if sec.Kind != collectorfleettypes.SecretKindUI || sec.Ciphertext == "" {
			continue
		}
		if _, ok := needed[sec.FileName]; !ok {
			continue
		}
		plaintext, err := c.Decrypt(sec.Ciphertext)
		if err != nil {
			return nil, err
		}
		bundle.Secrets[sec.FileName] = plaintext
	}
	return bundle, nil
}

func (s *service) buildSourceView(src collectorfleettypes.CollectorSource, clusterIDs []string, secretFiles map[string]string) (collectorfleettypes.GettableSource, error) {
	var spec collectorfleettypes.SourceSpec
	if err := json.Unmarshal([]byte(src.Spec), &spec); err != nil {
		return collectorfleettypes.GettableSource{}, errors.WrapInternalf(err, errors.CodeInternal, "failed to decode source spec for %q", src.Name)
	}
	secretPath := ""
	if spec.SecretName != "" {
		secretPath = secretFiles[spec.SecretName]
	}
	rendered, _ := collectorfleettypes.BuildSourceYAML(collectorfleettypes.ClusterConfigSource{Kind: src.Kind, Name: src.Name, Spec: spec}, secretPath)
	if clusterIDs == nil {
		clusterIDs = []string{}
	}
	var overrides map[string]collectorfleettypes.SourceClusterOverride
	if len(src.ClusterOverrides) > 0 {
		for cid, ov := range src.ClusterOverrides {
			if slices.Contains(clusterIDs, cid) && !ov.IsEmpty() {
				if overrides == nil {
					overrides = map[string]collectorfleettypes.SourceClusterOverride{}
				}
				overrides[cid] = ov
			}
		}
	}
	return collectorfleettypes.GettableSource{
		ID:               src.ID,
		OrgID:            src.OrgID,
		Kind:             src.Kind,
		Name:             src.Name,
		Enabled:          src.Enabled,
		Spec:             spec,
		ClusterIDs:       clusterIDs,
		ClusterOverrides: overrides,
		YAML:             rendered,
		CreatedAt:        src.CreatedAt,
		UpdatedAt:        src.UpdatedAt,
	}, nil
}

func (s *service) resolveSourceSecret(ctx context.Context, orgID valuer.UUID, spec collectorfleettypes.SourceSpec) (string, error) {
	if spec.SecretName == "" {
		return "", nil
	}
	sec, err := s.store.GetSecretByName(ctx, orgID, spec.SecretName)
	if err != nil {
		return "", err
	}
	return collectorfleettypes.FormatSecretFilePath(sec.FileName), nil
}

func (s *service) secretFileMap(ctx context.Context, orgID valuer.UUID) (map[string]string, error) {
	secrets, err := s.store.ListSecrets(ctx, orgID)
	if err != nil {
		return nil, err
	}
	return secretPaths(secrets), nil
}

func (s *service) validateClusterIDs(ctx context.Context, orgID valuer.UUID, rawIDs []string) ([]valuer.UUID, error) {
	seen := map[string]struct{}{}
	out := make([]valuer.UUID, 0, len(rawIDs))
	for _, raw := range rawIDs {
		id, err := valuer.NewUUID(strings.TrimSpace(raw))
		if err != nil {
			return nil, err
		}
		if _, dup := seen[id.StringValue()]; dup {
			continue
		}
		if _, err := s.store.GetCluster(ctx, orgID, id); err != nil {
			return nil, err
		}
		seen[id.StringValue()] = struct{}{}
		out = append(out, id)
	}
	return out, nil
}

func (s *service) checkSyslogConflicts(
	ctx context.Context,
	orgID, excludeID valuer.UUID,
	name string,
	spec collectorfleettypes.SourceSpec,
	clusterIDs []string,
	overrides map[string]collectorfleettypes.SourceClusterOverride,
) error {
	if err := collectorfleettypes.CheckSyslogBuiltInConflict(name, spec); err != nil {
		return err
	}
	sources, links, err := s.store.ListSources(ctx, orgID)
	if err != nil {
		return err
	}
	activeClusters := make(map[string]struct{}, len(clusterIDs))
	for _, cid := range clusterIDs {
		if ov, ok := overrides[cid]; ok && ov.Paused {
			continue
		}
		activeClusters[cid] = struct{}{}
	}
	for _, other := range sources {
		if !other.Enabled || other.Kind != collectorfleettypes.SourceKindSyslog || other.ID == excludeID {
			continue
		}
		sharesCluster := false
		for _, cid := range links[other.ID.StringValue()] {
			if ov, ok := other.ClusterOverrides[cid]; ok && ov.Paused {
				continue
			}
			if _, ok := activeClusters[cid]; ok {
				sharesCluster = true
				break
			}
		}
		if !sharesCluster {
			continue
		}
		var otherSpec collectorfleettypes.SourceSpec
		if err := json.Unmarshal([]byte(other.Spec), &otherSpec); err != nil {
			continue
		}
		if err := collectorfleettypes.CheckSyslogBindConflict(other.Name, otherSpec, name, spec); err != nil {
			return err
		}
	}
	return nil
}
