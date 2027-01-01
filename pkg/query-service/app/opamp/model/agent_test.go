package model

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/factory/factorytest"
	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/SigNoz/signoz/pkg/sqlstore/sqlitesqlstore"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/types/opamptypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKeepOnlyLast50Agents(t *testing.T) {
	ctx := t.Context()
	store, err := sqlitesqlstore.New(ctx, factorytest.NewSettings(), sqlstore.Config{
		Provider:   "sqlite",
		Connection: sqlstore.ConnectionConfig{MaxOpenConns: 1},
		Sqlite: sqlstore.SqliteConfig{
			Path:            filepath.Join(t.TempDir(), "opamp.db"),
			Mode:            "wal",
			BusyTimeout:     5 * time.Second,
			TransactionMode: "deferred",
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.SQLDB().Close() })

	_, err = store.BunDB().ExecContext(ctx, `
		CREATE TABLE agent (
			id TEXT PRIMARY KEY,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL,
			agent_id TEXT NOT NULL UNIQUE,
			org_id TEXT NOT NULL,
			terminated_at TIMESTAMP,
			status TEXT NOT NULL,
			config TEXT NOT NULL
		)
	`)
	require.NoError(t, err)

	orgA := valuer.GenerateUUID()
	orgB := valuer.GenerateUUID()
	base := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

	for i := range 55 {
		ts := base.Add(time.Duration(i) * time.Minute)
		row := &opamptypes.StorableAgent{
			Identifiable:  types.Identifiable{ID: valuer.GenerateUUID()},
			TimeAuditable: types.TimeAuditable{CreatedAt: ts, UpdatedAt: ts},
			AgentID:       fmt.Sprintf("agent-%02d", i),
			OrgID:         orgA,
			Status:        opamptypes.AgentStatusConnected,
			Config:        "{}",
		}
		_, err = store.BunDB().NewInsert().Model(row).Exec(ctx)
		require.NoError(t, err)
	}
	otherRow := &opamptypes.StorableAgent{
		Identifiable:  types.Identifiable{ID: valuer.GenerateUUID()},
		TimeAuditable: types.TimeAuditable{CreatedAt: base, UpdatedAt: base},
		AgentID:       "other-org-agent",
		OrgID:         orgB,
		Status:        opamptypes.AgentStatusConnected,
		Config:        "{}",
	}
	_, err = store.BunDB().NewInsert().Model(otherRow).Exec(ctx)
	require.NoError(t, err)

	agent := New(store, slog.Default(), orgA, "agent-54", nil)
	agent.KeepOnlyLast50Agents(ctx)

	var remaining []opamptypes.StorableAgent
	require.NoError(t, store.BunDB().NewSelect().Model(&remaining).Where("org_id = ?", orgA).OrderExpr("created_at ASC").Scan(ctx))
	require.Len(t, remaining, 50)
	assert.Equal(t, "agent-05", remaining[0].AgentID)
	assert.Equal(t, "agent-54", remaining[49].AgentID)

	countOther, err := store.BunDB().NewSelect().Model((*opamptypes.StorableAgent)(nil)).Where("org_id = ?", orgB).Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, countOther)
}
