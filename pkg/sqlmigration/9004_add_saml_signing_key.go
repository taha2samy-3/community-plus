package sqlmigration

import (
	"context"
	"log/slog"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
)

type addSAMLSigningKey struct {
	logger *slog.Logger
}

func NewAddSAMLSigningKeyFactory() factory.ProviderFactory[SQLMigration, Config] {
	return factory.NewProviderFactory(factory.MustNewName("add_saml_signing_key"), func(_ context.Context, settings factory.ProviderSettings, _ Config) (SQLMigration, error) {
		return &addSAMLSigningKey{logger: settings.Logger}, nil
	})
}

func (migration *addSAMLSigningKey) Register(migrations *migrate.Migrations) error {
	return migrations.Register(migration.Up, migration.Down)
}

// Up lets users of a SAML domain that was stored without a signing key log in.
func (migration *addSAMLSigningKey) Up(ctx context.Context, db *bun.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var rows []*authtypes.StorableAuthDomain
	if err := tx.NewSelect().Model(&rows).Scan(ctx); err != nil {
		return err
	}

	for _, row := range rows {
		domain, err := authtypes.NewAuthDomainFromStorableAuthDomain(row)
		if err != nil {
			migration.logger.WarnContext(ctx, "skipped an auth domain that cannot be read", slog.String("auth_domain_id", row.ID.StringValue()), errors.Attr(err))
			continue
		}
		added, err := domain.AddMissingSAMLSigningKey()
		if err != nil {
			return err
		}
		if !added {
			continue
		}
		if _, err := tx.NewUpdate().Model(domain.StorableAuthDomain()).Column("data").WherePK().Exec(ctx); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (migration *addSAMLSigningKey) Down(context.Context, *bun.DB) error {
	return nil
}
