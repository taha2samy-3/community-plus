package collectorfleet

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/open-telemetry/opamp-go/protobufs"
)

// offerTimeout is how long a round waits for a collector that got a version and says nothing.
const offerTimeout = 3 * time.Minute

// offerConfig atomically claims a rollout slot for one collector and attaches the config to the response.
func (s *service) offerConfig(ctx context.Context, session *opampSession, uid string, resp *protobufs.ServerToAgent) error {
	clusterID := session.cluster.ID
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
	s.rolloutMu.Lock()
	claims, err := s.store.ClaimRolloutOffers(ctx, clusterID, []string{uid}, s.now(), s.staleAfter, offerTimeout)
	s.rolloutMu.Unlock()
	if err != nil || len(claims) == 0 {
		return err
	}
	claim := claims[0]
	offeredHash := claim.Version.DeliveryHash(claim.Variant)
	if session.hasConfig(offeredHash) {
		if claim.IsLatest {
			_ = s.store.ReleaseInstanceOffer(ctx, clusterID, uid, offeredHash)
		}
		return nil
	}
	if resp.RemoteConfig, err = buildAgentRemoteConfig(claim.Version, claim.Variant); err != nil {
		if claim.IsLatest {
			_ = s.store.ReleaseInstanceOffer(ctx, clusterID, uid, offeredHash)
		}
		return err
	}
	session.markOffered(offeredHash)
	return s.store.MarkConfigVersionSent(ctx, claim.Version.ID, s.now())
}

// continueRollout atomically claims rollout slots for all eligible locally connected collectors
// in one batched cluster transaction and sends their configs.
func (s *service) continueRollout(ctx context.Context, clusterID valuer.UUID) (bool, error) {
	entries := s.snapshotConnections(clusterID)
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

	byUID := make(map[string]*liveOpAMPConn, len(entries))
	candidates := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.session.hasConfig(latest.DeliveryHash(entry.session.role())) {
			continue
		}
		if _, dup := byUID[entry.instanceUID]; dup {
			continue
		}
		byUID[entry.instanceUID] = entry
		candidates = append(candidates, entry.instanceUID)
	}
	if len(candidates) == 0 {
		return false, nil
	}

	s.rolloutMu.Lock()
	claims, err := s.store.ClaimRolloutOffers(ctx, clusterID, candidates, s.now(), s.staleAfter, offerTimeout)
	s.rolloutMu.Unlock()
	if err != nil || len(claims) == 0 {
		return false, err
	}

	sent := false
	for _, claim := range claims {
		entry := byUID[claim.InstanceUID]
		if entry == nil {
			continue
		}
		offeredHash := claim.Version.DeliveryHash(claim.Variant)
		if entry.session.hasConfig(offeredHash) {
			if claim.IsLatest {
				_ = s.store.ReleaseInstanceOffer(ctx, clusterID, claim.InstanceUID, offeredHash)
			}
			continue
		}
		config, err := buildAgentRemoteConfig(claim.Version, claim.Variant)
		if err != nil {
			if claim.IsLatest {
				_ = s.store.ReleaseInstanceOffer(ctx, clusterID, claim.InstanceUID, offeredHash)
			}
			return sent, err
		}
		entry.sendMu.Lock()
		err = entry.conn.Send(ctx, &protobufs.ServerToAgent{
			InstanceUid:  entry.rawInstanceUID,
			Capabilities: uint64(opampCapabilities),
			RemoteConfig: config,
		})
		entry.sendMu.Unlock()
		if err != nil {
			if claim.IsLatest {
				_ = s.store.ReleaseInstanceOffer(ctx, clusterID, claim.InstanceUID, offeredHash)
			}
			s.logger.Errorf(ctx, "failed to send the config to collector %s: %v", entry.instanceUID, err)
			continue
		}
		entry.session.markOffered(offeredHash)
		if err := s.store.MarkConfigVersionSent(ctx, claim.Version.ID, s.now()); err != nil {
			return sent, err
		}
		sent = sent || claim.IsLatest
	}
	return sent, nil
}
