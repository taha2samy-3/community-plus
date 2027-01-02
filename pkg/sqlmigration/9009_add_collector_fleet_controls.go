package sqlmigration

import (
	"context"
	"slices"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/sqlschema"
)

type addCollectorFleetControls struct {
	sqlschema sqlschema.SQLSchema
}

func NewAddCollectorFleetControlsFactory(sqlschema sqlschema.SQLSchema) factory.ProviderFactory[SQLMigration, Config] {
	return factory.NewProviderFactory(factory.MustNewName("add_collector_fleet_controls"), func(_ context.Context, _ factory.ProviderSettings, _ Config) (SQLMigration, error) {
		return &addCollectorFleetControls{sqlschema: sqlschema}, nil
	})
}

func (migration *addCollectorFleetControls) Register(migrations *migrate.Migrations) error {
	return migrations.Register(migration.Up, migration.Down)
}

func (migration *addCollectorFleetControls) Up(ctx context.Context, db *bun.DB) error {
	additions := []struct {
		table    string
		column   string
		dataType sqlschema.DataType
	}{
		{"collector_cluster", "prev_token_hash", sqlschema.DataTypeText},
		{"collector_cluster", "prev_token_expires_at", sqlschema.DataTypeTimestamp},
		{"collector_cluster", "health_options", sqlschema.DataTypeText},
		{"collector_cluster", "rollout_options", sqlschema.DataTypeText},
		{"collector_config_version", "rollout_paused", sqlschema.DataTypeBoolean},
		{"collector_config_version", "rollout_aborted", sqlschema.DataTypeBoolean},
		{"collector_config_version", "current_stage", sqlschema.DataTypeInteger},
		{"collector_instance", "available_components", sqlschema.DataTypeText},
		{"collector_instance", "available_components_hash", sqlschema.DataTypeText},
		{"collector_instance", "labels", sqlschema.DataTypeText},
		{"collector_instance", "ephemeral", sqlschema.DataTypeBoolean},
	}

	var statements [][]byte
	for _, add := range additions {
		table, constraints, err := migration.sqlschema.GetTable(ctx, sqlschema.TableName(add.table))
		if err != nil {
			return err
		}
		if slices.ContainsFunc(table.Columns, func(col *sqlschema.Column) bool {
			return col.Name == sqlschema.ColumnName(add.column)
		}) {
			continue
		}
		column := &sqlschema.Column{
			Name:     sqlschema.ColumnName(add.column),
			DataType: add.dataType,
			Nullable: true,
		}
		statements = append(statements, migration.sqlschema.Operator().AddColumn(table, constraints, column, nil)...)
	}

	if len(statements) == 0 {
		return nil
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, sql := range statements {
		if _, err := tx.ExecContext(ctx, string(sql)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (migration *addCollectorFleetControls) Down(context.Context, *bun.DB) error {
	return nil
}
