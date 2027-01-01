package sqlmigration

import (
	"context"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/sqlschema"
)

type addCollectorVersionRules struct {
	sqlschema sqlschema.SQLSchema
}

func NewAddCollectorVersionRulesFactory(sqlschema sqlschema.SQLSchema) factory.ProviderFactory[SQLMigration, Config] {
	return factory.NewProviderFactory(factory.MustNewName("add_collector_version_rules"), func(_ context.Context, _ factory.ProviderSettings, _ Config) (SQLMigration, error) {
		return &addCollectorVersionRules{sqlschema: sqlschema}, nil
	})
}

func (migration *addCollectorVersionRules) Register(migrations *migrate.Migrations) error {
	return migrations.Register(migration.Up, migration.Down)
}

func (migration *addCollectorVersionRules) Up(ctx context.Context, db *bun.DB) error {
	table, constraints, err := migration.sqlschema.GetTable(ctx, sqlschema.TableName("collector_config_version"))
	if err != nil {
		return err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	column := &sqlschema.Column{Name: "pipeline_rules", DataType: sqlschema.DataTypeText, Nullable: true}
	for _, sql := range migration.sqlschema.Operator().AddColumn(table, constraints, column, nil) {
		if _, err := tx.ExecContext(ctx, string(sql)); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (migration *addCollectorVersionRules) Down(context.Context, *bun.DB) error {
	return nil
}
