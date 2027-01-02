package collectorfleet

import (
	"bytes"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPRB_DeployedSecretsEffectiveYAMLAndRemoveInstance(t *testing.T) {
	svc, _, orgA, _ := newTestFleet(t)
	ctx := t.Context()
	cipher, err := NewSecretCipher(bytes.Repeat([]byte{0x11}, 32))
	require.NoError(t, err)
	svc.SetSecretCipher(cipher)

	cluster, err := svc.CreateCluster(ctx, orgA, &collectorfleettypes.PostableCluster{
		Name:         "prod-eu",
		DataEndpoint: "https://ingest.example.com:4318",
	})
	require.NoError(t, err)

	sec, err := svc.CreateSecret(ctx, orgA, &collectorfleettypes.PostableSecret{
		Name:  "prom-token",
		Kind:  collectorfleettypes.SecretKindUI,
		Value: "tok-val",
	})
	require.NoError(t, err)

	src, err := svc.CreateSource(ctx, orgA, &collectorfleettypes.PostableSource{
		Kind:       collectorfleettypes.SourceKindPrometheus,
		Name:       "api",
		ClusterIDs: []string{cluster.ID.StringValue()},
		Spec: collectorfleettypes.SourceSpec{
			Targets:    []string{"api:9090"},
			AuthKind:   collectorfleettypes.AuthKindBearer,
			SecretName: sec.Name,
		},
	})
	require.NoError(t, err)

	ver, err := svc.ApplyClusterConfig(ctx, orgA, "admin@example.com", cluster.ID)
	require.NoError(t, err)

	// Delete source without applying: secret is no longer in UsedBy, but still DeployedBy prod-eu.
	require.NoError(t, svc.DeleteSource(ctx, orgA, src.ID))
	secrets, err := svc.ListSecrets(ctx, orgA)
	require.NoError(t, err)
	require.Len(t, secrets, 1)
	assert.Empty(t, secrets[0].UsedBy)
	assert.Equal(t, []string{"prod-eu"}, secrets[0].DeployedBy)

	// Record a connected collector running ver, verify EffectiveYAML is populated.
	impl := svc.(*service)
	latest, err := impl.store.GetLatestConfigVersion(ctx, cluster.ID)
	require.NoError(t, err)
	require.NoError(t, impl.store.UpsertInstance(ctx, InstanceHeartbeat{
		ClusterID:   cluster.ID,
		InstanceUID: "uid-connected",
		Version:     "0.167.0",
		HasVersion:  true,
		State:       collectorfleettypes.StateConnected,
		ConfigHash:  latest.DeliveryHash(collectorfleettypes.RoleStandalone),
		ConfigState: collectorfleettypes.VersionStateApplied,
		Details:     &collectorfleettypes.CollectorDetails{Role: collectorfleettypes.RoleStandalone},
		SeenAt:      time.Now().UTC(),
	}))

	got, err := svc.GetCluster(ctx, orgA, cluster.ID)
	require.NoError(t, err)
	require.Len(t, got.Collectors, 1)
	assert.Equal(t, ver.Version, got.Collectors[0].ConfigVersion)
	assert.Contains(t, got.Collectors[0].EffectiveYAML, "send_batch_max_size: 10000")

	// Connected collector cannot be removed.
	err = svc.DeleteCollectorInstance(ctx, orgA, cluster.ID, "uid-connected")
	require.Error(t, err)

	// Once disconnected, it can be removed before the 7-day cleanup window.
	require.NoError(t, impl.store.MarkInstanceDisconnected(ctx, cluster.ID, "uid-connected", time.Now().UTC()))
	require.NoError(t, svc.DeleteCollectorInstance(ctx, orgA, cluster.ID, "uid-connected"))

	got, err = svc.GetCluster(ctx, orgA, cluster.ID)
	require.NoError(t, err)
	assert.Empty(t, got.Collectors)
}
