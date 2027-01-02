package collectorfleet

import (
	"context"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/open-telemetry/opamp-go/protobufs"
)

const (
	defaultHASyncInterval = 3 * time.Second
	restartClaimTTL       = 30 * time.Second
	maxPerClusterSyncTime = 2 * time.Second
)

// Start runs the HA OpAMP DB synchronization loop so multiple SigNoz replicas keep
// rollout delivery, remote restart commands, and token revocation consistent across
// locally held WebSocket connections.
func (s *service) Start(ctx context.Context) error {
	s.started.Store(true)
	s.healthyOnce.Do(func() { close(s.healthyC) })
	defer s.stoppedOnce.Do(func() { close(s.stoppedC) })
	select {
	case <-ctx.Done():
		return nil
	case <-s.stopC:
		return nil
	default:
	}
	interval := s.haSyncInterval
	if interval <= 0 {
		interval = defaultHASyncInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-s.stopC:
			return nil
		case <-ticker.C:
			syncCtx, cancel := context.WithTimeout(ctx, interval)
			if err := s.SyncConnectedClustersOnce(syncCtx); err != nil {
				s.logger.Errorf(syncCtx, "collector fleet HA sync failed: %v", err)
			}
			cancel()
		}
	}
}

func (s *service) Healthy() <-chan struct{} {
	return s.healthyC
}

func (s *service) Stop(ctx context.Context) error {
	s.stopOnce.Do(func() { close(s.stopC) })
	if !s.started.Load() {
		return nil
	}
	select {
	case <-s.stoppedC:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SyncConnectedClustersOnce reconciles all clusters that currently hold live local
// WebSocket connections against shared DB state (token rotation, deleted clusters,
// cross-replica remote restarts, and pending/resumed/stage-advanced rollouts).
func (s *service) SyncConnectedClustersOnce(ctx context.Context) error {
	clusterIDs := s.connectedClusterIDs()
	if len(clusterIDs) == 0 {
		return nil
	}
	for idx, clusterID := range clusterIDs {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		clusterCtx, cancel := perClusterContext(ctx, len(clusterIDs)-idx)
		s.syncClusterOnce(clusterCtx, clusterID)
		cancel()
	}
	return nil
}

func perClusterContext(parent context.Context, remainingClusters int) (context.Context, context.CancelFunc) {
	budget := maxPerClusterSyncTime
	if deadline, ok := parent.Deadline(); ok && remainingClusters > 0 {
		if share := time.Until(deadline) / time.Duration(remainingClusters); share > 0 && share < budget {
			budget = share
		}
	}
	return context.WithTimeout(parent, budget)
}

func (s *service) syncClusterOnce(ctx context.Context, clusterID valuer.UUID) {
	// Snapshot live sessions BEFORE reading DB token state so a collector authenticating
	// with a newly-rotated token after the DB read can never be falsely evicted.
	snapshot := s.snapshotConnections(clusterID)
	if len(snapshot) == 0 {
		return
	}

	now := s.now()
	cluster, err := s.store.GetClusterByID(ctx, clusterID)
	if err != nil {
		if errors.Ast(err, errors.TypeNotFound) {
			s.disconnectSnapshot(clusterID, snapshot, false)
			return
		}
		s.logger.Errorf(ctx, "HA sync failed reading cluster %s: %v", clusterID.StringValue(), err)
		return
	}

	activePrevHash := ""
	if cluster.PrevTokenHash != "" && cluster.PrevTokenExpiresAt != nil && now.Before(*cluster.PrevTokenExpiresAt) {
		activePrevHash = cluster.PrevTokenHash
	}
	surviving := s.disconnectDisallowedSnapshot(clusterID, snapshot, cluster.TokenHash, activePrevHash)
	if len(surviving) == 0 {
		return
	}

	// Deliver any pending cross-replica restart requests using an expiring claim so failed sends retry cleanly.
	instances, err := s.store.ListInstancesByCluster(ctx, clusterID)
	if err != nil {
		s.logger.Errorf(ctx, "HA sync failed reading instances for cluster %s: %v", clusterID.StringValue(), err)
	} else {
		localByUID := make(map[string]*liveOpAMPConn, len(surviving))
		for _, entry := range surviving {
			localByUID[entry.instanceUID] = entry
		}
		for _, inst := range instances {
			if inst.RestartRequestedAt == nil {
				continue
			}
			target := localByUID[inst.InstanceUID]
			if target == nil {
				continue
			}
			claimAt := s.now()
			reqAt, claimed, claimErr := s.store.ClaimInstanceRestart(ctx, clusterID, inst.InstanceUID, claimAt, restartClaimTTL)
			if claimErr != nil {
				s.logger.Errorf(ctx, "HA sync failed claiming restart for %s: %v", inst.InstanceUID, claimErr)
				continue
			}
			if !claimed || reqAt == nil {
				continue
			}
			if sendErr := sendRestartCommand(ctx, target); sendErr != nil {
				s.logger.Errorf(ctx, "HA sync failed sending restart to %s: %v", inst.InstanceUID, sendErr)
				_ = s.store.ReleaseInstanceRestartClaim(ctx, clusterID, inst.InstanceUID, claimAt)
				continue
			}
			if doneErr := s.store.CompleteInstanceRestart(ctx, clusterID, inst.InstanceUID, *reqAt); doneErr != nil {
				s.logger.Errorf(ctx, "HA sync failed completing restart for %s: %v", inst.InstanceUID, doneErr)
			}
		}
	}

	// Skip rollout claims completely when every locally connected collector already has the latest version.
	latest, err := s.store.GetLatestConfigVersion(ctx, clusterID)
	if err != nil {
		if !errors.Ast(err, errors.TypeNotFound) {
			s.logger.Errorf(ctx, "HA sync failed reading latest version for cluster %s: %v", clusterID.StringValue(), err)
		}
		return
	}
	needsRollout := false
	for _, entry := range surviving {
		if !entry.session.hasConfig(latest.DeliveryHash(entry.session.role())) {
			needsRollout = true
			break
		}
	}
	if !needsRollout {
		return
	}
	if _, err := s.continueRollout(ctx, clusterID); err != nil {
		s.logger.Errorf(ctx, "HA sync failed continuing rollout for cluster %s: %v", clusterID.StringValue(), err)
	}
}

func (s *service) connectedClusterIDs() []valuer.UUID {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.connections) == 0 {
		return nil
	}
	out := make([]valuer.UUID, 0, len(s.connections))
	for rawID, bucket := range s.connections {
		if len(bucket) == 0 {
			continue
		}
		if id, err := valuer.NewUUID(rawID); err == nil {
			out = append(out, id)
		}
	}
	return out
}

func (s *service) snapshotConnections(clusterID valuer.UUID) []*liveOpAMPConn {
	s.mu.RLock()
	defer s.mu.RUnlock()
	bucket := s.connections[clusterID.StringValue()]
	if len(bucket) == 0 {
		return nil
	}
	out := make([]*liveOpAMPConn, 0, len(bucket))
	for _, entry := range bucket {
		out = append(out, entry)
	}
	return out
}

func (s *service) disconnectSnapshot(clusterID valuer.UUID, snapshot []*liveOpAMPConn, markDisconnected bool) {
	targets := make(map[*liveOpAMPConn]struct{}, len(snapshot))
	for _, e := range snapshot {
		targets[e] = struct{}{}
	}
	if !markDisconnected {
		key := clusterID.StringValue()
		var toClose []*liveOpAMPConn
		s.mu.Lock()
		bucket := s.connections[key]
		for conn, entry := range bucket {
			if _, ok := targets[entry]; ok {
				delete(bucket, conn)
				toClose = append(toClose, entry)
			}
		}
		if len(bucket) == 0 {
			delete(s.connections, key)
		}
		s.mu.Unlock()
		for _, entry := range toClose {
			_ = entry.conn.Disconnect()
		}
		return
	}
	s.disconnectMatchingSessions(clusterID, func(entry *liveOpAMPConn) bool {
		_, ok := targets[entry]
		return ok
	})
}

func (s *service) disconnectDisallowedSnapshot(clusterID valuer.UUID, snapshot []*liveOpAMPConn, currentHash, prevHash string) []*liveOpAMPConn {
	disallowed := make(map[*liveOpAMPConn]struct{})
	surviving := make([]*liveOpAMPConn, 0, len(snapshot))
	for _, entry := range snapshot {
		isAllowed := entry.session != nil && (entry.session.tokenHash == currentHash || (prevHash != "" && entry.session.tokenHash == prevHash))
		if isAllowed {
			surviving = append(surviving, entry)
		} else {
			disallowed[entry] = struct{}{}
		}
	}
	if len(disallowed) > 0 {
		s.disconnectMatchingSessions(clusterID, func(entry *liveOpAMPConn) bool {
			_, ok := disallowed[entry]
			return ok
		})
	}
	return surviving
}

func (s *service) localConnForInstance(clusterID valuer.UUID, instanceUID string) *liveOpAMPConn {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, entry := range s.connections[clusterID.StringValue()] {
		if entry.instanceUID == instanceUID {
			return entry
		}
	}
	return nil
}

func sendRestartCommand(ctx context.Context, target *liveOpAMPConn) error {
	target.sendMu.Lock()
	defer target.sendMu.Unlock()
	return target.conn.Send(ctx, &protobufs.ServerToAgent{
		InstanceUid:  target.rawInstanceUID,
		Capabilities: uint64(opampCapabilities),
		Command: &protobufs.ServerToAgentCommand{
			Type: protobufs.CommandType_CommandType_Restart,
		},
	})
}
