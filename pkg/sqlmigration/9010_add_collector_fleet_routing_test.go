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

func TestAddCollectorFleetRouting(t *testing.T) {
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

	pipelines, err := NewAddCollectorPipelineFactory(store, schema).New(ctx, settings, Config{})
	require.NoError(t, err)
	require.NoError(t, pipelines.Up(ctx, db))

	roles, err := NewAddCollectorRolesFactory(schema).New(ctx, settings, Config{})
	require.NoError(t, err)
	require.NoError(t, roles.Up(ctx, db))

	controls, err := NewAddCollectorFleetControlsFactory(schema).New(ctx, settings, Config{})
	require.NoError(t, err)
	require.NoError(t, controls.Up(ctx, db))

	migration, err := NewAddCollectorFleetRoutingFactory(schema).New(ctx, settings, Config{})
	require.NoError(t, err)
	require.NoError(t, migration.Up(ctx, db))
	require.NoError(t, migration.Up(ctx, db), "migration must be idempotent")

	_, err = db.ExecContext(ctx, `
		INSERT INTO collector_cluster (id, org_id, name, token_hash, data_endpoint, labels, destination_config, extra_destinations, routing_rules, created_at, updated_at)
		VALUES ('c-1', 'org-1', 'prod', 'h1', 'http://localhost:4318', '{}', '{}', '[]', '[]', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx, `
		INSERT INTO collector_pipeline (id, org_id, signal, name, description, enabled, position, rules, all_clusters, cluster_ids, label_selector, created_by, updated_by, created_at, updated_at)
		VALUES ('p-1', 'org-1', 'logs', 'prod-only', '', true, 0, '{}', false, '[]', '{"env":"prod"}', 'admin', 'admin', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx, `
		INSERT INTO collector_source (id, org_id, kind, name, spec, enabled, cluster_overrides, created_at, updated_at)
		VALUES ('s-1', 'org-1', 'prometheus', 'prom-1', '{}', true, '{"c-1":{"paused":true}}', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`)
	require.NoError(t, err)

	_, err = db.ExecContext(ctx, `
		INSERT INTO collector_bundle (id, org_id, signal, name, description, steps, created_by, updated_by, created_at, updated_at)
		VALUES ('b-1', 'org-1', 'logs', 'pii-redaction', 'Masks emails', '[]', 'admin', 'admin', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`)
	require.NoError(t, err)

	// Duplicate (org_id, signal, name) must fail unique constraint.
	_, err = db.ExecContext(ctx, `
		INSERT INTO collector_bundle (id, org_id, signal, name, description, steps, created_by, updated_by, created_at, updated_at)
		VALUES ('b-2', 'org-1', 'logs', 'pii-redaction', 'Dup', '[]', 'admin', 'admin', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`)
	require.Error(t, err)
}
