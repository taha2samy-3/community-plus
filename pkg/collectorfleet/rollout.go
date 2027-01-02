package collectorfleet

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/open-telemetry/opamp-go/protobufs"
)

// offerTimeout is how long a round waits for a collector that got a version and says nothing.
const offerTimeout = 3 * time.Minute

type offer struct {
	hash string
	at   time.Time
}

// offerBook remembers the newest offer to each collector.
type offerBook struct {
	mu      sync.Mutex
	byAgent map[lostReportKey]offer
}

func (b *offerBook) set(key lostReportKey, hash string, at time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.byAgent == nil {
		b.byAgent = map[lostReportKey]offer{}
	}
	b.byAgent[key] = offer{hash: hash, at: at}
}

func (b *offerBook) remove(key lostReportKey) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.byAgent, key)
}

func (b *offerBook) get(key lostReportKey) offer {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.byAgent[key]
}

// takeTurn reserves a place in the current round of the newest version for a collector. It
// returns nil when the collector has to wait, or the version that runs when it has none.
func (s *service) takeTurn(ctx context.Context, clusterID valuer.UUID, uid string) (*collectorfleettypes.CollectorConfigVersion, collectorfleettypes.CollectorInstance, error) {
	s.rolloutMu.Lock()
	defer s.rolloutMu.Unlock()
	var self collectorfleettypes.CollectorInstance
	latest, err := s.store.GetLatestConfigVersion(ctx, clusterID)
	if err != nil {
		if errors.Ast(err, errors.TypeNotFound) {
			return nil, self, nil
		}
		return nil, self, err
	}
	instances, err := s.store.ListInstancesByCluster(ctx, clusterID)
	if err != nil {
		return nil, self, err
	}
	now := s.now()
	taken := 0
	for _, inst := range instances {
		if inst.InstanceUID == uid {
			self = inst
			continue
		}
		if inst.IsReadOnly() || collectorfleettypes.EffectiveInstanceState(inst.State, inst.LastSeenAt, now, s.staleAfter) == collectorfleettypes.StateDisconnected {
			continue
		}
		hash := latest.DeliveryHash(inst.RoleVariant())
		given := s.offers.get(lostReportKey{clusterID, inst.InstanceUID})
		inFlightDB := inst.OfferedConfigHash == hash && inst.OfferedConfigAt != nil && now.Sub(*inst.OfferedConfigAt) < offerTimeout
		if inst.ConfigHash == hash || inFlightDB || (given.hash == hash && now.Sub(given.at) < offerTimeout) {
			taken++
		}
	}
	cluster, err := s.store.GetClusterByID(ctx, clusterID)
	if err != nil && !errors.Ast(err, errors.TypeNotFound) {
		return nil, self, err
	}
	var opts collectorfleettypes.RolloutOptions
	if cluster != nil && cluster.RolloutOptions != nil {
		opts = *cluster.RolloutOptions
	}
	// Its report was not stored, so its role is not known.
	if self.InstanceUID == "" {
		return nil, self, nil
	}
	variant := self.RoleVariant()
	latestHash := latest.DeliveryHash(variant)
	required := collectorfleettypes.RequiredComponents(latest.Config(variant))
	if len(collectorfleettypes.MissingComponents(required, self.AvailableComponents)) > 0 {
		// Never push a config to a collector missing required OTel components.
		return nil, self, nil
	}
	inActiveStage := len(opts.Stages) == 0 || collectorfleettypes.StageIndexForInstance(opts.Stages, self) <= latest.CurrentStage
	rollout := latest.RolloutWithOptions(instances, now, s.staleAfter, opts)
	canRollout := !rollout.Paused && !rollout.Aborted && !rollout.ExceededMaxErrors() && inActiveStage
	if canRollout && taken < collectorfleettypes.RoundSize(rollout.Applied) {
		s.offers.set(lostReportKey{clusterID, uid}, latestHash, now)
		return latest, self, nil
	}
	if self.ConfigHash != "" {
		return nil, self, nil
	}
	// A new collector must not stay without settings while the others try a version.
	applied, err := s.store.GetLatestAppliedConfigVersion(ctx, clusterID)
	if err != nil {
		if errors.Ast(err, errors.TypeNotFound) {
			return nil, self, nil
		}
		return nil, self, err
	}
	return applied, self, nil
}

// offerConfig adds a version to the answer, when the collector needs one and it is its turn.
func (s *service) offerConfig(ctx context.Context, session *opampSession, uid string, resp *protobufs.ServerToAgent) error {
	clusterID := session.cluster.ID
	// Read again, because an administrator can apply a newer version at any time.
	latest, err := s.store.GetLatestConfigVersion(ctx, clusterID)
	if err != nil {
		if errors.Ast(err, errors.TypeNotFound) {
			return nil
		}
		return err
	}
	if session.hasConfig(latest.DeliveryHash(session.role())) {
		return nil
	}
	version, self, err := s.takeTurn(ctx, clusterID, uid)
	variant := self.RoleVariant()
	if err != nil || version == nil || session.hasConfig(version.DeliveryHash(variant)) {
		return err
	}
	if resp.RemoteConfig, err = buildAgentRemoteConfig(version, variant); err != nil {
		return err
	}
	offeredHash := version.DeliveryHash(variant)
	session.markOffered(offeredHash)
	now := s.now()
	if markErr := s.store.RecordInstanceOffer(ctx, clusterID, uid, offeredHash, now); markErr != nil {
		s.logger.Errorf(ctx, "failed to record offered config for collector %s: %v", uid, markErr)
	}
	return s.store.MarkConfigVersionSent(ctx, version.ID, now)
}

// continueRollout sends the newest version to the connected collectors whose turn it is, and
// tells whether one got it.
func (s *service) continueRollout(ctx context.Context, clusterID valuer.UUID) (bool, error) {
	s.mu.RLock()
	entries := make([]*liveOpAMPConn, 0, len(s.connections[clusterID.StringValue()]))
	for _, entry := range s.connections[clusterID.StringValue()] {
		entries = append(entries, entry)
	}
	s.mu.RUnlock()
	if len(entries) == 0 {
		return false, nil
	}
	slices.SortFunc(entries, func(a, b *liveOpAMPConn) int { return strings.Compare(a.instanceUID, b.instanceUID) })
	latest, err := s.store.GetLatestConfigVersion(ctx, clusterID)
	if err != nil {
		if errors.Ast(err, errors.TypeNotFound) {
			return false, nil
		}
		return false, err
	}
	sent := false
	for _, entry := range entries {
		if entry.session.hasConfig(latest.DeliveryHash(entry.session.role())) {
			continue
		}
		version, self, err := s.takeTurn(ctx, clusterID, entry.instanceUID)
		if err != nil {
			return sent, err
		}
		variant := self.RoleVariant()
		if self.IsReadOnly() || version == nil || entry.session.hasConfig(version.DeliveryHash(variant)) {
			continue
		}
		config, err := buildAgentRemoteConfig(version, variant)
		if err != nil {
			return sent, err
		}
		entry.sendMu.Lock()
		err = entry.conn.Send(ctx, &protobufs.ServerToAgent{InstanceUid: entry.rawInstanceUID, Capabilities: uint64(opampCapabilities), RemoteConfig: config})
		entry.sendMu.Unlock()
		if err != nil {
			s.offers.remove(lostReportKey{clusterID, entry.instanceUID})
			s.logger.Errorf(ctx, "failed to send the config to collector %s: %v", entry.instanceUID, err)
			continue
		}
		offeredHash := version.DeliveryHash(variant)
		entry.session.markOffered(offeredHash)
		now := s.now()
		if markErr := s.store.RecordInstanceOffer(ctx, clusterID, entry.instanceUID, offeredHash, now); markErr != nil {
			s.logger.Errorf(ctx, "failed to record offered config for collector %s: %v", entry.instanceUID, markErr)
		}
		if err := s.store.MarkConfigVersionSent(ctx, version.ID, now); err != nil {
			return sent, err
		}
		sent = sent || version.ID == latest.ID
	}
	return sent, nil
}
