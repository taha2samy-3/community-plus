package collectorfleet

import (
	"context"
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/open-telemetry/opamp-go/protobufs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeAgent is a collector with a connection. It answers only when a test tells it to.
type fakeAgent struct {
	opampConnection
	fleet   *service
	session *opampSession
	uid     []byte
	config  *protobufs.AgentRemoteConfig
}

func (a *fakeAgent) Send(_ context.Context, msg *protobufs.ServerToAgent) error {
	a.config = msg.GetRemoteConfig()
	return nil
}

func (a *fakeAgent) send(ctx context.Context, msg *protobufs.AgentToServer) {
	msg.InstanceUid = a.uid
	msg.Health = &protobufs.ComponentHealth{Healthy: true}
	if answer := a.fleet.onMessage(ctx, a.session, a, msg); answer.GetRemoteConfig() != nil {
		a.config = answer.GetRemoteConfig()
	}
}

func (a *fakeAgent) connect(ctx context.Context, role, os string, capabilities protobufs.AgentCapabilities) {
	text := func(key, value string) *protobufs.KeyValue {
		return &protobufs.KeyValue{Key: key, Value: &protobufs.AnyValue{Value: &protobufs.AnyValue_StringValue{StringValue: value}}}
	}
	a.send(ctx, &protobufs.AgentToServer{
		Capabilities: uint64(capabilities),
		AgentDescription: &protobufs.AgentDescription{NonIdentifyingAttributes: []*protobufs.KeyValue{
			text("signoz.collector.role", role), text("os.type", os), text("host.name", "host-of-"+role),
		}},
	})
}

func (a *fakeAgent) answer(ctx context.Context, status protobufs.RemoteConfigStatuses) {
	a.send(ctx, &protobufs.AgentToServer{RemoteConfigStatus: &protobufs.RemoteConfigStatus{LastRemoteConfigHash: a.config.GetConfigHash(), Status: status}})
}

func TestRollout_GoesInRounds(t *testing.T) {
	ctx := t.Context()
	svc, _, org, _ := newTestFleet(t)
	fleet := svc.(*service)
	now := time.Now().UTC()
	fleet.now = func() time.Time { return now }
	created, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "prod", DataEndpoint: "http://ingest:4318"})
	require.NoError(t, err)
	cluster, err := fleet.AuthenticateBearerToken(ctx, "Bearer "+created.Token)
	require.NoError(t, err)
	const accepts = protobufs.AgentCapabilities_AgentCapabilities_AcceptsRemoteConfig | protobufs.AgentCapabilities_AgentCapabilities_ReportsStatus
	newAgent := func(i int) *fakeAgent {
		uid, err := valuer.MustNewUUID(fmt.Sprintf("01900000-0000-7000-8000-%012d", i)).MarshalBinary()
		require.NoError(t, err)
		return &fakeAgent{fleet: fleet, session: &opampSession{cluster: cluster}, uid: uid}
	}
	agents := make([]*fakeAgent, 9)
	for i := range agents {
		agents[i] = newAgent(i)
		agents[i].connect(ctx, roleOf(i), "linux", accepts)
	}
	own := newAgent(100)
	own.connect(ctx, "", "linux", protobufs.AgentCapabilities_AgentCapabilities_ReportsStatus)

	apply := func() *collectorfleettypes.CollectorConfigVersion {
		_, err := svc.ApplyClusterConfig(ctx, org, "u", created.ID)
		require.NoError(t, err)
		latest, err := fleet.store.GetLatestConfigVersion(ctx, created.ID)
		require.NoError(t, err)
		return latest
	}
	has := func(version *collectorfleettypes.CollectorConfigVersion) int {
		count := 0
		for i, agent := range agents {
			if hex.EncodeToString(agent.config.GetConfigHash()) == version.DeliveryHash(roleOf(i)) {
				count++
			}
		}
		return count
	}
	rollout := func() collectorfleettypes.Rollout {
		view, err := svc.GetCluster(ctx, org, created.ID)
		require.NoError(t, err)
		return *view.Rollout
	}
	rename := func(name string) {
		_, err := svc.UpdateCluster(ctx, org, created.ID, &collectorfleettypes.UpdatableCluster{Name: name, DataEndpoint: "http://ingest:4318"})
		require.NoError(t, err)
	}

	first := apply()
	require.Equal(t, 1, has(first))
	agents[0].answer(ctx, protobufs.RemoteConfigStatuses_RemoteConfigStatuses_APPLYING)
	require.Equal(t, 1, has(first), "the first one did not finish yet")
	agents[0].answer(ctx, protobufs.RemoteConfigStatuses_RemoteConfigStatuses_APPLIED)
	require.Equal(t, 6, has(first))
	assert.Equal(t, collectorfleettypes.Rollout{Total: 9, Applied: 1, Waiting: 8}, rollout())
	for _, agent := range agents[1:5] {
		agent.answer(ctx, protobufs.RemoteConfigStatuses_RemoteConfigStatuses_APPLIED)
	}
	require.Equal(t, 6, has(first))
	agents[5].answer(ctx, protobufs.RemoteConfigStatuses_RemoteConfigStatuses_APPLIED)
	require.Equal(t, 9, has(first))
	for _, agent := range agents[6:] {
		agent.answer(ctx, protobufs.RemoteConfigStatuses_RemoteConfigStatuses_APPLIED)
	}
	assert.Equal(t, collectorfleettypes.Rollout{Total: 9, Applied: 9}, rollout())
	assert.Nil(t, own.config, "a collector with settings of its own gets none")
	assert.Contains(t, string(agents[0].config.GetConfig().GetConfigMap()[opampConfigFileName].GetBody()), "${env:SIGNOZ_OTLP_HOST:-0.0.0.0}:")
	assert.Contains(t, string(agents[1].config.GetConfig().GetConfigMap()[opampConfigFileName].GetBody()), "endpoint: 127.0.0.1:", "a node has another config")

	rename("bad")
	second := apply()
	require.Equal(t, 1, has(second))
	agents[0].answer(ctx, protobufs.RemoteConfigStatuses_RemoteConfigStatuses_FAILED)
	for _, agent := range agents {
		agent.send(ctx, &protobufs.AgentToServer{})
	}
	assert.Equal(t, 1, has(second), "the others keep the version that works")
	assert.Equal(t, collectorfleettypes.Rollout{Total: 9, Failed: 1, Waiting: 8, Stopped: true}, rollout())
	late := newAgent(50)
	late.connect(ctx, "", "linux", accepts)
	assert.Equal(t, first.DeliveryHash(""), hex.EncodeToString(late.config.GetConfigHash()), "a new collector gets the version that works")
	id := formatInstanceUID(agents[0].uid)
	require.NoError(t, fleet.store.MarkInstanceDisconnected(ctx, created.ID, id, now))
	for _, agent := range agents[1:] {
		agent.send(ctx, &protobufs.AgentToServer{})
	}
	assert.Equal(t, 1, has(second), "the failed collector is gone, and the version still does not go on")
	assert.Equal(t, collectorfleettypes.Rollout{Total: 10, Failed: 1, Waiting: 9, Stopped: true}, rollout())
	agents[0].send(ctx, &protobufs.AgentToServer{})

	rename("good")
	third := apply()
	require.Equal(t, 1, has(third))
	now = now.Add(offerTimeout / 3)
	for _, agent := range agents {
		agent.send(ctx, &protobufs.AgentToServer{})
	}
	require.Equal(t, 1, has(third))
	for range 4 {
		now = now.Add(offerTimeout / 4)
		for _, agent := range agents {
			agent.send(ctx, &protobufs.AgentToServer{})
		}
	}
	assert.Equal(t, 2, has(third), "a collector that says nothing does not stop the others for good")

	view, err := svc.GetCluster(ctx, org, created.ID)
	require.NoError(t, err)
	hosts := map[string]bool{}
	for _, collector := range view.Collectors {
		hosts[collector.Details.Host] = true
	}
	assert.True(t, hosts["host-of-node"])
}

func TestRollout_NewRoleGetsItsSettings(t *testing.T) {
	ctx := t.Context()
	svc, _, org, _ := newTestFleet(t)
	fleet := svc.(*service)
	created, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "prod", DataEndpoint: "http://ingest:4318"})
	require.NoError(t, err)
	_, err = svc.ApplyClusterConfig(ctx, org, "u", created.ID)
	require.NoError(t, err)
	cluster, err := fleet.AuthenticateBearerToken(ctx, "Bearer "+created.Token)
	require.NoError(t, err)
	uid, err := valuer.GenerateUUID().MarshalBinary()
	require.NoError(t, err)
	const accepts = protobufs.AgentCapabilities_AgentCapabilities_AcceptsRemoteConfig
	agent := &fakeAgent{fleet: fleet, session: &opampSession{cluster: cluster}, uid: uid}
	agent.connect(ctx, collectorfleettypes.RoleStandalone, "linux", accepts)
	require.NotNil(t, agent.config)
	agent.answer(ctx, protobufs.RemoteConfigStatuses_RemoteConfigStatuses_APPLIED)
	before := agent.config

	again := &fakeAgent{fleet: fleet, session: &opampSession{cluster: cluster}, uid: uid}
	again.connect(ctx, collectorfleettypes.RoleNode, "linux", accepts)
	require.NotNil(t, again.config, "the same collector with another role")
	assert.NotEqual(t, before.GetConfigHash(), again.config.GetConfigHash())
	again.answer(ctx, protobufs.RemoteConfigStatuses_RemoteConfigStatuses_APPLIED)
	view, err := svc.GetCluster(ctx, org, created.ID)
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.Rollout{Total: 1, Applied: 1}, *view.Rollout)
	assert.Equal(t, view.ConfigVersion, view.Collectors[0].ConfigVersion)
}

// roleOf makes every other collector a node.
func roleOf(i int) string {
	if i%2 == 1 {
		return collectorfleettypes.RoleNode
	}
	return collectorfleettypes.RoleStandalone
}

func TestGetClusterChanges(t *testing.T) {
	svc, _, org, other := newTestFleet(t)
	ctx := t.Context()
	cluster, err := svc.CreateCluster(ctx, org, &collectorfleettypes.PostableCluster{Name: "prod", DataEndpoint: "http://ingest:4318"})
	require.NoError(t, err)
	_, err = svc.ApplyClusterConfig(ctx, org, "me", cluster.ID)
	require.NoError(t, err)
	_, err = svc.CreateSource(ctx, org, &collectorfleettypes.PostableSource{Kind: "host_metrics", Name: "host", ClusterIDs: []string{cluster.ID.StringValue()}})
	require.NoError(t, err)

	changes, err := svc.GetClusterChanges(ctx, org, cluster.ID, 0)
	require.NoError(t, err)
	require.Equal(t, 1, changes.FromVersion)
	require.Zero(t, changes.ToVersion)
	require.Equal(t, []collectorfleettypes.VersionChange{{Kind: "source", Action: "added", Name: "host"}}, changes.Changes)
	require.NotContains(t, changes.FromYAML, "host_metrics/host")
	require.Contains(t, changes.ToYAML, "host_metrics/host")

	_, err = svc.CreateSource(ctx, org, &collectorfleettypes.PostableSource{Kind: "kubernetes_logs", Name: "pods", ClusterIDs: []string{cluster.ID.StringValue()}})
	require.NoError(t, err)
	_, err = svc.ApplyReviewedConfig(ctx, org, "me", cluster.ID, changes.Revision)
	require.True(t, errors.Ast(err, errors.TypeAlreadyExists), err)
	changes, err = svc.GetClusterChanges(ctx, org, cluster.ID, 0)
	require.NoError(t, err)
	_, err = svc.ApplyReviewedConfig(ctx, org, "me", cluster.ID, changes.Revision)
	require.NoError(t, err)
	changes, err = svc.GetClusterChanges(ctx, org, cluster.ID, 1)
	require.NoError(t, err)
	require.Equal(t, 2, changes.FromVersion)
	require.Equal(t, 1, changes.ToVersion)
	require.Equal(t, "removed", changes.Changes[0].Action)

	_, err = svc.GetClusterChanges(ctx, other, cluster.ID, 0)
	require.Error(t, err)
}
