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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAddCollectorVersionCluster(t *testing.T) {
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
	db := store.BunDB()
	_, err = db.ExecContext(ctx, `CREATE TABLE collector_config_version (id TEXT PRIMARY KEY, yaml TEXT NOT NULL)`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO collector_config_version VALUES ('read', ?), ('broken', '{')`, `
processors:
  batch: {}
  resource/cluster:
    attributes:
      - {action: upsert, key: k8s.cluster.name, value: old$$name}
      - {action: upsert, key: env, value: prod}
`)
	require.NoError(t, err)

	schema, err := sqlitesqlschema.New(ctx, settings, sqlschema.Config{}, store)
	require.NoError(t, err)
	migration, err := NewAddCollectorVersionClusterFactory(schema).New(ctx, settings, Config{})
	require.NoError(t, err)
	require.NoError(t, migration.Up(ctx, db))
	require.NoError(t, migration.Up(ctx, db), "the migration must be idempotent")

	for id, want := range map[string][2]string{"read": {"old$name", `{"env":"prod"}`}, "broken": {"", "{}"}} {
		var name, labels string
		require.NoError(t, db.QueryRowContext(ctx, `SELECT cluster_name, cluster_labels FROM collector_config_version WHERE id = ?`, id).Scan(&name, &labels))
		assert.Equal(t, want, [2]string{name, labels})
	}
}
