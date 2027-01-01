package collectorfleettypes

import (
	"strings"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClusterTokenRoundTrip(t *testing.T) {
	tok1, err := GenerateClusterToken()
	require.NoError(t, err)
	tok2, err := GenerateClusterToken()
	require.NoError(t, err)

	assert.True(t, strings.HasPrefix(tok1, TokenPrefix))
	assert.NotEqual(t, tok1, tok2)

	hash := HashClusterToken(tok1)
	assert.NotEqual(t, tok1, hash)
	assert.Len(t, hash, 64)
	assert.True(t, VerifyClusterTokenHash(tok1, hash))
	assert.False(t, VerifyClusterTokenHash(tok2, hash))
	assert.False(t, VerifyClusterTokenHash("", hash))
	assert.False(t, VerifyClusterTokenHash(tok1, ""))
}

func TestParseBearerToken(t *testing.T) {
	tok, ok := ParseBearerToken("Bearer sgz_col_abc")
	assert.True(t, ok)
	assert.Equal(t, "sgz_col_abc", tok)

	tok, ok = ParseBearerToken("bearer   sgz_col_xyz ")
	assert.True(t, ok)
	assert.Equal(t, "sgz_col_xyz", tok)

	for _, bad := range []string{"", "Basic abc", "Bearer", "Bearer   ", "sgz_col_abc"} {
		_, ok := ParseBearerToken(bad)
		assert.False(t, ok, "expected %q to be rejected", bad)
	}
}

func TestValidateClusterInput(t *testing.T) {
	name, endpoint, err := ValidateClusterInput(" prod-eu ", " https://ingest.example.com:4318 ")
	require.NoError(t, err)
	assert.Equal(t, "prod-eu", name)
	assert.Equal(t, "https://ingest.example.com:4318", endpoint)

	_, _, err = ValidateClusterInput("prod", "")
	require.NoError(t, err)

	for _, tc := range []struct{ name, endpoint string }{
		{"", "https://ingest.example.com"},
		{"${env:NAME}", "https://ingest.example.com"},
		{"prod", "${env:ENDPOINT}"},
		{"prod", "ftp://ingest.example.com"},
		{"prod", "not-a-url"},
	} {
		_, _, err := ValidateClusterInput(tc.name, tc.endpoint)
		assert.Error(t, err, "expected error for %+v", tc)
	}
}

func TestEffectiveInstanceState(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, StateConnected, EffectiveInstanceState(StateConnected, now.Add(-10*time.Second), now, DefaultStaleAfter))
	assert.Equal(t, StateError, EffectiveInstanceState(StateError, now.Add(-10*time.Second), now, DefaultStaleAfter))
	assert.Equal(t, StateDisconnected, EffectiveInstanceState(StateConnected, now.Add(-2*time.Minute), now, DefaultStaleAfter))
	assert.Equal(t, StateDisconnected, EffectiveInstanceState(StateDisconnected, now, now, DefaultStaleAfter))
}

func TestRolloutState_FollowsTheConnectedCollectors(t *testing.T) {
	now := time.Now()
	ver := CollectorConfigVersion{Hash: "content", State: VersionStateSent}
	ver.ID = valuer.GenerateUUID()
	instance := func(state, configState string, seen time.Time) CollectorInstance {
		return CollectorInstance{State: state, ConfigHash: ver.DeliveryHash(RoleStandalone), ConfigState: configState, LastSeenAt: seen}
	}
	applied := instance(StateConnected, VersionStateApplied, now)
	silent := CollectorInstance{State: StateConnected, LastSeenAt: now}
	crashing := instance(StateError, VersionStateApplied, now)
	crashing.LastError = "exit code=1"
	earlier := CollectorConfigVersion{Hash: "content"}
	earlier.ID = valuer.GenerateUUID()
	earlierFailure := CollectorInstance{State: StateConnected, ConfigHash: earlier.DeliveryHash(RoleStandalone), ConfigState: VersionStateFailed, LastSeenAt: now}

	for name, tc := range map[string]struct {
		instances []CollectorInstance
		want      string
	}{
		"nobody connected keeps the stored state": {nil, VersionStateSent},
		"all applied":                                    {[]CollectorInstance{applied}, VersionStateApplied},
		"a new collector has not answered":               {[]CollectorInstance{applied, silent}, VersionStateSent},
		"one failed":                                     {[]CollectorInstance{applied, instance(StateError, VersionStateFailed, now)}, VersionStateFailed},
		"applied but crashing":                           {[]CollectorInstance{applied, crashing}, VersionStateFailed},
		"applied but not healthy yet":                    {[]CollectorInstance{instance(StateError, VersionStateApplied, now)}, VersionStateSent},
		"the failed one is gone":                         {[]CollectorInstance{applied, instance(StateDisconnected, VersionStateFailed, now)}, VersionStateApplied},
		"the failed one is stale":                        {[]CollectorInstance{applied, instance(StateConnected, VersionStateFailed, now.Add(-time.Hour))}, VersionStateApplied},
		"a failure of an earlier version does not count": {[]CollectorInstance{earlierFailure}, VersionStateSent},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, ver.RolloutState(tc.instances, now, time.Minute))
		})
	}
}
