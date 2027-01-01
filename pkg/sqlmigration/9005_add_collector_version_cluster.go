package sqlmigration

import (
	"context"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/sqlschema"
)

type addCollectorVersionCluster struct {
	sqlschema sqlschema.SQLSchema
}

func NewAddCollectorVersionClusterFactory(sqlschema sqlschema.SQLSchema) factory.ProviderFactory[SQLMigration, Config] {
	return factory.NewProviderFactory(factory.MustNewName("add_collector_version_cluster"), func(_ context.Context, _ factory.ProviderSettings, _ Config) (SQLMigration, error) {
		return &addCollectorVersionCluster{sqlschema: sqlschema}, nil
	})
}

func (migration *addCollectorVersionCluster) Register(migrations *migrate.Migrations) error {
	return migrations.Register(migration.Up, migration.Down)
}

func (migration *addCollectorVersionCluster) Up(ctx context.Context, db *bun.DB) error {
	table, constraints, err := migration.sqlschema.GetTable(ctx, sqlschema.TableName("collector_config_version"))
	if err != nil {
		return err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, name := range []sqlschema.ColumnName{"cluster_name", "cluster_labels"} {
		column := &sqlschema.Column{Name: name, DataType: sqlschema.DataTypeText, Nullable: true}
		for _, sql := range migration.sqlschema.Operator().AddColumn(table, constraints, column, nil) {
			if _, err := tx.ExecContext(ctx, string(sql)); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

func (migration *addCollectorVersionCluster) Down(context.Context, *bun.DB) error {
	return nil
}
