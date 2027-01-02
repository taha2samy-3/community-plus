package collectorfleet

import (
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPRD_ComponentHealthRules(t *testing.T) {
	// Unknown with zero collectors
	h := collectorfleettypes.ComputeClusterHealth(0, 0, "", false, nil, 0, collectorfleettypes.HealthOptions{}, nil)
	assert.Equal(t, collectorfleettypes.HealthUnknown, h.State)

	// Healthy with telemetry
	h = collectorfleettypes.ComputeClusterHealth(2, 2, collectorfleettypes.VersionStateApplied, false, &collectorfleettypes.Rollout{Total: 2, Applied: 2}, 0, collectorfleettypes.HealthOptions{}, &collectorfleettypes.HealthTelemetryInput{HasData: true, Sent: 1000, Failed: 0, QueuePeakPercent: 20})
	assert.Equal(t, collectorfleettypes.HealthHealthy, h.State)
	assert.Equal(t, collectorfleettypes.HealthHealthy, h.DestinationState)

	// Warning on >0% dropped and <1%, or queue >= 90%
	h = collectorfleettypes.ComputeClusterHealth(2, 2, collectorfleettypes.VersionStateApplied, false, nil, 0, collectorfleettypes.HealthOptions{}, &collectorfleettypes.HealthTelemetryInput{HasData: true, Sent: 995, Failed: 5, QueuePeakPercent: 10})
	assert.Equal(t, collectorfleettypes.HealthWarning, h.State)
	assert.Equal(t, collectorfleettypes.HealthWarning, h.DestinationState)

	h = collectorfleettypes.ComputeClusterHealth(2, 2, collectorfleettypes.VersionStateApplied, false, nil, 0, collectorfleettypes.HealthOptions{}, &collectorfleettypes.HealthTelemetryInput{HasData: true, Sent: 1000, Failed: 0, QueuePeakPercent: 92})
	assert.Equal(t, collectorfleettypes.HealthWarning, h.State)

	// Error on >=1% dropped or queue 100%
	h = collectorfleettypes.ComputeClusterHealth(2, 2, collectorfleettypes.VersionStateApplied, false, nil, 0, collectorfleettypes.HealthOptions{}, &collectorfleettypes.HealthTelemetryInput{HasData: true, Sent: 980, Failed: 20, QueuePeakPercent: 10})
	assert.Equal(t, collectorfleettypes.HealthError, h.State)
	assert.Equal(t, collectorfleettypes.HealthError, h.DestinationState)

	// Warning on opt-in disconnected % and rollout pending
	h = collectorfleettypes.ComputeClusterHealth(4, 3, collectorfleettypes.VersionStateApplied, true, nil, 0, collectorfleettypes.HealthOptions{WarnDisconnectedPercent: 25, WarnRolloutPending: true}, nil)
	assert.Equal(t, collectorfleettypes.HealthWarning, h.State)
	assert.Len(t, h.Reasons, 2)

	// Warning on incompatible collector or failed within maxErrors
	h = collectorfleettypes.ComputeClusterHealth(3, 3, collectorfleettypes.VersionStateSent, false, &collectorfleettypes.Rollout{Total: 3, Applied: 1, Failed: 1, MaxErrors: 1}, 1, collectorfleettypes.HealthOptions{}, nil)
	assert.Equal(t, collectorfleettypes.HealthWarning, h.State)

	// Error when failed > maxErrors
	h = collectorfleettypes.ComputeClusterHealth(3, 3, collectorfleettypes.VersionStateFailed, false, &collectorfleettypes.Rollout{Total: 3, Applied: 1, Failed: 2, MaxErrors: 1}, 0, collectorfleettypes.HealthOptions{}, nil)
	assert.Equal(t, collectorfleettypes.HealthError, h.State)
}

func TestPRD_TokenRotationGracePeriod(t *testing.T) {
	ctx := t.Context()
	svc, _, org, _ := newTestFleet(t)
	created, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "grace-cluster"})
	require.NoError(t, err)
	oldToken := created.Token

	// Rotate with 24h grace period -> both old and new tokens authenticate!
	rotated, err := svc.RotateClusterTokenWithGrace(ctx, org, created.ID, 24)
	require.NoError(t, err)
	require.NotEqual(t, oldToken, rotated.Token)
	require.NotNil(t, rotated.PrevTokenExpiresAt)

	_, err = svc.AuthenticateBearerToken(ctx, "Bearer "+oldToken)
	require.NoError(t, err, "old token should still work inside grace period")
	_, err = svc.AuthenticateBearerToken(ctx, "Bearer "+rotated.Token)
	require.NoError(t, err, "new token should work immediately")

	// Advance clock past 24h -> old token rejected!
	raw := svc.(*service)
	baseNow := raw.now()
	raw.now = func() time.Time { return baseNow.Add(25 * time.Hour) }
	_, err = svc.AuthenticateBearerToken(ctx, "Bearer "+oldToken)
	require.Error(t, err, "old token must expire after grace period")
	_, err = svc.AuthenticateBearerToken(ctx, "Bearer "+rotated.Token)
	require.NoError(t, err)

	// Rotate with 0h -> immediate revoke!
	_, err = svc.RotateClusterTokenWithGrace(ctx, org, created.ID, 0)
	require.NoError(t, err)
	_, err = svc.AuthenticateBearerToken(ctx, "Bearer "+rotated.Token)
	require.Error(t, err, "immediate rotation must invalidate previous token")
}

func TestPRD_EphemeralAutoPurgeAndCompatibilityAndRolloutControls(t *testing.T) {
	ctx := t.Context()
	svc, _, org, _ := newTestFleet(t)
	raw := svc.(*service)
	store := raw.store
	base := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	raw.now = func() time.Time { return base }

	cluster, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "ctrl-cluster"})
	require.NoError(t, err)

	// Insert an ephemeral disconnected collector older than 15m, plus a regular disconnected collector older than 15m.
	require.NoError(t, store.UpsertInstance(ctx, InstanceHeartbeat{
		ClusterID:   cluster.ID,
		InstanceUID: "eph-old",
		Version:     "0.167.0",
		HasVersion:  true,
		State:       collectorfleettypes.StateDisconnected,
		Labels:      map[string]string{"ephemeral": "true", "env": "canary"},
		SeenAt:      base.Add(-20 * time.Minute),
	}))
	require.NoError(t, store.UpsertInstance(ctx, InstanceHeartbeat{
		ClusterID:   cluster.ID,
		InstanceUID: "reg-old",
		Version:     "0.167.0",
		HasVersion:  true,
		State:       collectorfleettypes.StateDisconnected,
		Labels:      map[string]string{"env": "prod"},
		SeenAt:      base.Add(-20 * time.Minute),
	}))
	// New instance triggers cleanup.
	require.NoError(t, store.UpsertInstance(ctx, InstanceHeartbeat{
		ClusterID:           cluster.ID,
		InstanceUID:         "live-canary",
		Version:             "0.167.0",
		HasVersion:          true,
		State:               collectorfleettypes.StateConnected,
		Labels:              map[string]string{"env": "canary"},
		AvailableComponents: []string{"receivers:otlp", "processors:batch", "processors:memory_limiter", "exporters:otlp_http"},
		SeenAt:              base,
	}))

	instances, err := store.ListInstancesByCluster(ctx, cluster.ID)
	require.NoError(t, err)
	uids := make([]string, len(instances))
	for i, inst := range instances {
		uids[i] = inst.InstanceUID
	}
	assert.NotContains(t, uids, "eph-old", "ephemeral disconnected collector older than 15m must be purged")
	assert.Contains(t, uids, "reg-old", "regular collector must be kept for 7 days")
	assert.Contains(t, uids, "live-canary")

	// Update health & progressive rollout options.
	updated, err := svc.UpdateClusterOptions(ctx, org, cluster.ID, &collectorfleettypes.ClusterOptionsPayload{
		HealthOptions:  collectorfleettypes.HealthOptions{WarnDisconnectedPercent: 25, WarnRolloutPending: true},
		RolloutOptions: collectorfleettypes.RolloutOptions{MaxErrors: 1, Stages: []collectorfleettypes.RolloutStage{{Name: "Canary", Labels: map[string]string{"env": "canary"}}}},
	})
	require.NoError(t, err)
	assert.Equal(t, 1, updated.RolloutOptions.MaxErrors)
	assert.Len(t, updated.RolloutOptions.Stages, 1)
	assert.Equal(t, collectorfleettypes.HealthWarning, updated.Health.State)

	// Apply v1 and verify pause / resume / continue / abort lifecycle.
	ver, err := svc.ApplyClusterConfig(ctx, org, "admin@example.com", cluster.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, ver.Version)

	paused, err := svc.PauseRollout(ctx, org, cluster.ID)
	require.NoError(t, err)
	require.NotNil(t, paused.Rollout)
	assert.True(t, paused.Rollout.Paused)
	assert.True(t, paused.Rollout.Stopped)

	resumed, err := svc.ResumeRollout(ctx, org, cluster.ID)
	require.NoError(t, err)
	assert.False(t, resumed.Rollout.Paused)

	advanced, err := svc.ContinueRolloutStage(ctx, org, cluster.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, advanced.Rollout.CurrentStage)

	aborted, err := svc.AbortRollout(ctx, org, cluster.ID)
	require.NoError(t, err)
	assert.True(t, aborted.Rollout.Aborted)

	// Restore preflight returns ok=true when no secrets are missing.
	pf, err := svc.CheckRestorePreflight(ctx, org, cluster.ID, 1)
	require.NoError(t, err)
	assert.True(t, pf.OK)
	assert.Empty(t, pf.MissingSecrets)

	// Disconnected collector cannot be restarted remotely.
	err = svc.RestartCollector(ctx, org, cluster.ID, "reg-old")
	require.Error(t, err)
}

func TestPRD_AvailableComponentsMissingBlocksIncompatible(t *testing.T) {
	yaml := `
receivers:
  otlp: {}
processors:
  log_dedup/abc_1: {}
  batch: {}
exporters:
  otlp_http: {}
`
	req := collectorfleettypes.RequiredComponents(yaml)
	assert.Contains(t, req, "processors:log_dedup")

	missing := collectorfleettypes.MissingComponents(req, []string{
		"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/otlpreceiver",
		"github.com/open-telemetry/opentelemetry-collector-contrib/processor/batchprocessor",
		"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/otlphttpexporter",
	})
	assert.Equal(t, []string{"processors/log_dedup"}, missing)

	// When logdedupprocessor IS present, compatibility passes.
	ok := collectorfleettypes.MissingComponents(req, []string{
		"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/otlpreceiver",
		"github.com/open-telemetry/opentelemetry-collector-contrib/processor/batchprocessor",
		"github.com/open-telemetry/opentelemetry-collector-contrib/processor/logdedupprocessor",
		"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/otlphttpexporter",
	})
	assert.Empty(t, ok)

	// Section-scoping: extension/health_check must NOT satisfy receivers/health_check.
	crossSection := collectorfleettypes.MissingComponents(
		[]string{"receivers:health_check"},
		[]string{"github.com/open-telemetry/opentelemetry-collector-contrib/extension/healthcheckextension"},
	)
	assert.Equal(t, []string{"receivers/health_check"}, crossSection)
}

func TestPRD_RestorePreflightDetectsMissingSecret(t *testing.T) {
	ctx := t.Context()
	svc, _, org, _ := newTestFleet(t)
	cluster, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "pf-cluster"})
	require.NoError(t, err)
	raw := svc.(*service)
	raw.SetSecretCipher(testCipher(t))

	sec, err := svc.CreateSecret(ctx, org, &collectorfleettypes.PostableSecret{
		Name:  "prom-tok",
		Kind:  collectorfleettypes.SecretKindUI,
		Value: "secret-123",
	})
	require.NoError(t, err)
	enabled := true
	src, err := svc.CreateSource(ctx, org, &collectorfleettypes.PostableSource{
		Kind:       "prometheus",
		Name:       "svc-metrics",
		Enabled:    &enabled,
		ClusterIDs: []string{cluster.ID.StringValue()},
		Spec: collectorfleettypes.SourceSpec{
			Targets:    []string{"svc:9090"},
			AuthKind:   "bearer",
			SecretName: sec.Name,
		},
	})
	require.NoError(t, err)
	_, err = svc.ApplyClusterConfig(ctx, org, "admin@example.com", cluster.ID)
	require.NoError(t, err)

	// Remove source, apply v2, then delete secret -> v1 preflight must report missing secret!
	require.NoError(t, svc.DeleteSource(ctx, org, src.ID))
	_, err = svc.ApplyClusterConfig(ctx, org, "admin@example.com", cluster.ID)
	require.NoError(t, err)
	require.NoError(t, svc.DeleteSecret(ctx, org, sec.ID))

	pf, err := svc.CheckRestorePreflight(ctx, org, cluster.ID, 1)
	require.NoError(t, err)
	assert.False(t, pf.OK)
	assert.NotEmpty(t, pf.MissingSecrets)
}
