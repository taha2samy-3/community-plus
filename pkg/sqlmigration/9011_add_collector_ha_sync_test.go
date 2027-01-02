package sqlmigration

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/factory/factorytest"
	"github.com/SigNoz/signoz/pkg/sqlschema"
	"github.com/SigNoz/signoz/pkg/sqlschema/sqlitesqlschema"
	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/SigNoz/signoz/pkg/sqlstore/sqlitesqlstore"
	"github.com/stretchr/testify/require"
)

func TestAddCollectorHASync(t *testing.T) {
	ctx := t.Context()
	settings := factorytest.NewSettings()
	store, err := sqlitesqlstore.New(ctx, settings, sqlstore.Config{
		Provider:   "sqlite",
		Connection: sqlstore.ConnectionConfig{MaxOpenConns: 1},
		Sqlite: sqlstore.SqliteConfig{
			Path:            filepath.Join(t.TempDir(), "test.db"),
			Mode:            "wal",
			BusyTimeout:     5 * time.Second,
			TransactionMode: "deferred",
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.SQLDB().Close() })
	db := store.BunDB()
	_, err = db.ExecContext(ctx, `CREATE TABLE organizations (id TEXT PRIMARY KEY)`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO organizations (id) VALUES ('org-1')`)
	require.NoError(t, err)

	schema, err := sqlitesqlschema.New(ctx, settings, sqlschema.Config{}, store)
	require.NoError(t, err)

	fleet, err := NewAddCollectorFleetFactory(store, schema).New(ctx, settings, Config{})
	require.NoError(t, err)
	require.NoError(t, fleet.Up(ctx, db))

	controls, err := NewAddCollectorFleetControlsFactory(schema).New(ctx, settings, Config{})
	require.NoError(t, err)
	require.NoError(t, controls.Up(ctx, db))

	migration, err := NewAddCollectorHASyncFactory(schema).New(ctx, settings, Config{})
	require.NoError(t, err)
	require.NoError(t, migration.Up(ctx, db))
	require.NoError(t, migration.Up(ctx, db), "migration must be idempotent")

	_, err = db.ExecContext(ctx, `
		INSERT INTO collector_cluster (id, org_id, name, token_hash, data_endpoint, labels, created_at, updated_at)
		VALUES ('c-1', 'org-1', 'prod', 'h1', 'http://localhost:4318', '{}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx, `
		INSERT INTO collector_instance (id, cluster_id, instance_uid, version, state, last_seen_at, last_error, config_hash, config_state, config_error, restart_requested_at, restart_claimed_at, offered_config_hash, offered_config_at, ws_connected, created_at, updated_at)
		VALUES ('i-1', 'c-1', 'uid-1', '0.167.0', 'connected', CURRENT_TIMESTAMP, '', '', '', '', CURRENT_TIMESTAMP, NULL, 'hash-1', CURRENT_TIMESTAMP, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`)
	require.NoError(t, err)
}
