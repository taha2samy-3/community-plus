package collectorfleet

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/SigNoz/signoz/pkg/http/render"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/types/coretypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/gorilla/mux"
)

const (
	supportBundleSchemaVersion = 1
	maxSupportBundleVersions   = 10
)

func (s *service) GetClusterSupportBundle(ctx context.Context, orgID, clusterID valuer.UUID) (*collectorfleettypes.SupportBundle, error) {
	cluster, err := s.GetCluster(ctx, orgID, clusterID)
	if err != nil {
		return nil, err
	}
	collectorfleettypes.RedactSupportBundleCluster(cluster)

	collectors := make([]collectorfleettypes.GettableCollectorInstance, len(cluster.Collectors))
	for i, inst := range cluster.Collectors {
		inst.EffectiveYAML = collectorfleettypes.RedactYAMLHeaders(inst.EffectiveYAML)
		collectors[i] = inst
	}
	clusterSummary := *cluster
	clusterSummary.Collectors = nil

	allSources, err := s.ListSources(ctx, orgID)
	if err != nil {
		return nil, err
	}
	clusterIDStr := clusterID.StringValue()
	sources := make([]collectorfleettypes.GettableSource, 0)
	for _, src := range allSources {
		if slices.Contains(src.ClusterIDs, clusterIDStr) {
			sources = append(sources, src)
		}
	}

	pipelines := make([]collectorfleettypes.GettablePipeline, 0)
	for _, sig := range []string{
		collectorfleettypes.PipelineSignalLogs,
		collectorfleettypes.PipelineSignalMetrics,
		collectorfleettypes.PipelineSignalTraces,
	} {
		sigPipelines, sigErr := s.ListPipelines(ctx, orgID, sig)
		if sigErr != nil {
			return nil, sigErr
		}
		for _, p := range sigPipelines {
			if p.AllClusters ||
				slices.Contains(p.ClusterIDs, clusterIDStr) ||
				supportBundleLabelSelectorMatches(p.LabelSelector, cluster.Labels) {
				pipelines = append(pipelines, p)
			}
		}
	}

	rawVersions, err := s.store.ListConfigVersions(ctx, clusterID)
	if err != nil {
		return nil, err
	}
	limit := min(len(rawVersions), maxSupportBundleVersions)
	versions := make([]collectorfleettypes.SupportBundleVersion, 0, limit)
	for idx := 0; idx < limit; idx++ {
		v := rawVersions[idx]
		entry := collectorfleettypes.SupportBundleVersion{
			Version:   v.Version,
			Hash:      v.Hash,
			State:     v.State,
			CreatedBy: v.CreatedBy,
			CreatedAt: v.CreatedAt,
		}
		if idx == 0 {
			fullLatest, latestErr := s.store.GetLatestConfigVersion(ctx, clusterID)
			if latestErr == nil && fullLatest != nil && fullLatest.Version == v.Version {
				v = *fullLatest
			}
			entry.YAML = collectorfleettypes.RedactYAMLHeaders(v.YAML)
			if len(v.RoleYAML) > 0 {
				entry.RoleYAML = make(map[string]string, len(v.RoleYAML))
				for role, roleYAML := range v.RoleYAML {
					entry.RoleYAML[role] = collectorfleettypes.RedactYAMLHeaders(roleYAML)
				}
			}
		}
		versions = append(versions, entry)
	}

	allSecrets, err := s.ListSecrets(ctx, orgID)
	if err != nil {
		return nil, err
	}
	sourceNames := make(map[string]struct{}, len(sources))
	for _, src := range sources {
		sourceNames[src.Name] = struct{}{}
	}
	clusterSecretLabel := "cluster:" + cluster.Name
	secrets := make([]collectorfleettypes.SupportBundleSecret, 0)
	for _, sec := range allSecrets {
		relevant := slices.Contains(sec.DeployedBy, cluster.Name) || slices.Contains(sec.UsedBy, clusterSecretLabel)
		if !relevant {
			for _, u := range sec.UsedBy {
				if _, ok := sourceNames[u]; ok {
					relevant = true
					break
				}
			}
		}
		if !relevant {
			continue
		}
		secrets = append(secrets, collectorfleettypes.SupportBundleSecret{
			Name:       sec.Name,
			Kind:       sec.Kind,
			FileName:   sec.FileName,
			FilePath:   sec.FilePath,
			HasValue:   sec.HasValue,
			UsedBy:     sec.UsedBy,
			DeployedBy: sec.DeployedBy,
		})
	}

	return &collectorfleettypes.SupportBundle{
		SchemaVersion: supportBundleSchemaVersion,
		GeneratedAt:   s.now(),
		Cluster:       clusterSummary,
		Collectors:    collectors,
		Sources:       sources,
		Pipelines:     pipelines,
		Versions:      versions,
		Secrets:       secrets,
	}, nil
}

func (h *handler) GetClusterSupportBundle(rw http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	orgID, clusterID, err := orgAndClusterID(ctx, r)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbRead, coretypes.ActionCategoryDataAccess, resourceCollectorCluster, mux.Vars(r)["id"], err)
		return
	}
	bundle, err := h.service.GetClusterSupportBundle(ctx, orgID, clusterID)
	if err != nil {
		h.renderErrorAndAudit(rw, r, coretypes.VerbRead, coretypes.ActionCategoryDataAccess, resourceCollectorCluster, clusterID.StringValue(), err)
		return
	}
	h.auditHTTP(r, http.StatusOK, coretypes.VerbRead, coretypes.ActionCategoryDataAccess, resourceCollectorCluster, clusterID.StringValue(), nil)
	rw.Header().Set("Cache-Control", "no-store")
	render.Success(rw, http.StatusOK, bundle)
}

func supportBundleLabelSelectorMatches(selector, labels map[string]string) bool {
	if len(selector) == 0 {
		return false
	}
	for k, v := range selector {
		if labels[k] != v {
			return false
		}
	}
	return true
}
