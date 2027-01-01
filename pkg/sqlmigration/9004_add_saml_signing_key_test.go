package sqlmigration

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/factory/factorytest"
	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/SigNoz/signoz/pkg/sqlstore/sqlitesqlstore"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAddSAMLSigningKey(t *testing.T) {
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
	_, err = db.ExecContext(ctx, `CREATE TABLE auth_domain (id TEXT PRIMARY KEY, name TEXT, data TEXT, org_id TEXT, created_at TIMESTAMP, updated_at TIMESTAMP)`)
	require.NoError(t, err)

	const (
		signed   = "0195f3a0-0000-7000-8000-000000000001"
		unsigned = "0195f3a0-0000-7000-8000-000000000002"
		broken   = "0195f3a0-0000-7000-8000-000000000003"
	)
	saml := func(extra string) string {
		return `{"enabled":true,"unknown":1,"config":{"kind":"saml","spec":{"entityId":"https://idp","location":"https://idp/sso","certificate":"x"` + extra + `}}}`
	}
	for id, data := range map[string]string{
		signed:   saml(""),
		unsigned: saml(`,"insecureSkipAuthNRequestsSigned":true`),
		broken:   `{}`,
	} {
		_, err = db.ExecContext(ctx, `INSERT INTO auth_domain VALUES (?, ?, ?, '0195f3a0-0000-7000-8000-000000000009', '2026-01-01', '2026-01-01')`, id, id, data)
		require.NoError(t, err)
	}
	load := func(id string) *authtypes.StorableAuthDomain {
		row := new(authtypes.StorableAuthDomain)
		require.NoError(t, db.NewSelect().Model(row).Where("id = ?", id).Scan(ctx))
		return row
	}

	migration, err := NewAddSAMLSigningKeyFactory().New(ctx, settings, Config{})
	require.NoError(t, err)
	require.NoError(t, migration.Up(ctx, db))

	domain, err := authtypes.NewAuthDomainFromStorableAuthDomain(load(signed))
	require.NoError(t, err)
	require.NotNil(t, domain.SAMLSigningKey())
	_, _, err = domain.SAMLSigningKey().KeyPair()
	require.NoError(t, err)
	assert.True(t, domain.Enabled())
	assert.Contains(t, load(signed).Data, `"unknown":1`)

	before := load(signed).Data
	require.NoError(t, migration.Up(ctx, db))
	assert.Equal(t, before, load(signed).Data, "the identity provider knows the certificate of the first key")
	assert.NotContains(t, load(unsigned).Data, "samlSigningKey")
	assert.Equal(t, `{}`, load(broken).Data)
}
