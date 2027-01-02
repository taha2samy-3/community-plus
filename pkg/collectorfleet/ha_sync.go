package collectorfleet

import (
	"context"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/open-telemetry/opamp-go/protobufs"
)

const defaultHASyncInterval = 3 * time.Second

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
	now := s.now()
	for _, clusterID := range clusterIDs {
		cluster, err := s.store.GetClusterByID(ctx, clusterID)
		if err != nil {
			if errors.Ast(err, errors.TypeNotFound) {
				s.disconnectCluster(clusterID, false)
				continue
			}
			s.logger.Errorf(ctx, "HA sync failed reading cluster %s: %v", clusterID.StringValue(), err)
			continue
		}

		// Revalidate idle WebSocket sessions against token rotation / grace expiry performed on any replica.
		activePrevHash := ""
		if cluster.PrevTokenHash != "" && cluster.PrevTokenExpiresAt != nil && now.Before(*cluster.PrevTokenExpiresAt) {
			activePrevHash = cluster.PrevTokenHash
		}
		s.disconnectDisallowedSessions(clusterID, cluster.TokenHash, activePrevHash)

		// Deliver any pending cross-replica restart requests for collectors held locally.
		instances, err := s.store.ListInstancesByCluster(ctx, clusterID)
		if err != nil {
			s.logger.Errorf(ctx, "HA sync failed reading instances for cluster %s: %v", clusterID.StringValue(), err)
		} else {
			for _, inst := range instances {
				if inst.RestartRequestedAt == nil {
					continue
				}
				target := s.localConnForInstance(clusterID, inst.InstanceUID)
				if target == nil {
					continue
				}
				cleared, clearErr := s.store.ClearInstanceRestart(ctx, clusterID, inst.InstanceUID)
				if clearErr != nil {
					s.logger.Errorf(ctx, "HA sync failed clearing restart for %s: %v", inst.InstanceUID, clearErr)
					continue
				}
				if !cleared {
					continue
				}
				if sendErr := sendRestartCommand(ctx, target); sendErr != nil {
					s.logger.Errorf(ctx, "HA sync failed sending restart to %s: %v", inst.InstanceUID, sendErr)
				}
			}
		}

		// Advance rollouts (new versions, resumed rollouts, or stage advances) created on other replicas.
		if _, err := s.continueRollout(ctx, clusterID); err != nil {
			s.logger.Errorf(ctx, "HA sync failed continuing rollout for cluster %s: %v", clusterID.StringValue(), err)
		}
	}
	return nil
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
