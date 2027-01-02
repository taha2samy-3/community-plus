package sqlmigration

import (
	"context"
	"slices"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/sqlschema"
)

type addCollectorHASync struct {
	sqlschema sqlschema.SQLSchema
}

func NewAddCollectorHASyncFactory(sqlschema sqlschema.SQLSchema) factory.ProviderFactory[SQLMigration, Config] {
	return factory.NewProviderFactory(factory.MustNewName("add_collector_ha_sync"), func(_ context.Context, _ factory.ProviderSettings, _ Config) (SQLMigration, error) {
		return &addCollectorHASync{sqlschema: sqlschema}, nil
	})
}

func (migration *addCollectorHASync) Register(migrations *migrate.Migrations) error {
	return migrations.Register(migration.Up, migration.Down)
}

func (migration *addCollectorHASync) Up(ctx context.Context, db *bun.DB) error {
	additions := []struct {
		column   string
		dataType sqlschema.DataType
	}{
		{"restart_requested_at", sqlschema.DataTypeTimestamp},
		{"restart_claimed_at", sqlschema.DataTypeTimestamp},
		{"offered_config_hash", sqlschema.DataTypeText},
		{"offered_config_at", sqlschema.DataTypeTimestamp},
		{"ws_connected", sqlschema.DataTypeBoolean},
	}

	table, constraints, err := migration.sqlschema.GetTable(ctx, sqlschema.TableName("collector_instance"))
	if err != nil {
		return err
	}
	var statements [][]byte
	for _, add := range additions {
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

func (migration *addCollectorHASync) Down(context.Context, *bun.DB) error {
	return nil
}
