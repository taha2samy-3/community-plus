package sqlmigration

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
)

type authDomainData struct {
	bun.BaseModel `bun:"table:auth_domain"`

	ID   string `bun:"id,pk,type:text"`
	Data string `bun:"data"`
}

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

	var rows []*authDomainData
	if err := tx.NewSelect().Model(&rows).Scan(ctx); err != nil {
		return err
	}

	for _, row := range rows {
		data, err := addSAMLSigningKeyTo(row.Data)
		if err != nil {
			migration.logger.WarnContext(ctx, "skipped an auth domain that cannot be read", slog.String("auth_domain_id", row.ID), errors.Attr(err))
			continue
		}
		if data == row.Data {
			continue
		}
		row.Data = data
		if _, err := tx.NewUpdate().Model(row).Column("data").WherePK().Exec(ctx); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (migration *addSAMLSigningKey) Down(context.Context, *bun.DB) error {
	return nil
}

// addSAMLSigningKeyTo returns data as it is when the domain needs no key, or has one.
func addSAMLSigningKeyTo(data string) (string, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(data), &fields); err != nil {
		return "", err
	}
	var config struct {
		Kind string `json:"kind"`
		Spec struct {
			Unsigned bool `json:"insecureSkipAuthNRequestsSigned"`
		} `json:"spec"`
	}
	if raw, ok := fields["config"]; ok {
		if err := json.Unmarshal(raw, &config); err != nil {
			return "", err
		}
	}
	existing, hasKey := fields["samlSigningKey"]
	if config.Kind != "saml" || config.Spec.Unsigned || hasKey && string(existing) != "null" {
		return data, nil
	}

	key, err := authtypes.NewSAMLSigningKey()
	if err != nil {
		return "", err
	}
	if fields["samlSigningKey"], err = json.Marshal(key); err != nil {
		return "", err
	}
	updated, err := json.Marshal(fields)
	return string(updated), err
}
