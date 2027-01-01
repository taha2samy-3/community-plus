package sqlmigration

import (
	"context"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/sqlschema"
)

type addCollectorRoles struct {
	sqlschema sqlschema.SQLSchema
}

func NewAddCollectorRolesFactory(sqlschema sqlschema.SQLSchema) factory.ProviderFactory[SQLMigration, Config] {
	return factory.NewProviderFactory(factory.MustNewName("add_collector_roles"), func(_ context.Context, _ factory.ProviderSettings, _ Config) (SQLMigration, error) {
		return &addCollectorRoles{sqlschema: sqlschema}, nil
	})
}

func (migration *addCollectorRoles) Register(migrations *migrate.Migrations) error {
	return migrations.Register(migration.Up, migration.Down)
}

func (migration *addCollectorRoles) Up(ctx context.Context, db *bun.DB) error {
	var statements [][]byte
	for _, added := range []struct{ table, column string }{
		{"collector_instance", "details"},
		{"collector_config_version", "role_yaml"},
	} {
		table, constraints, err := migration.sqlschema.GetTable(ctx, sqlschema.TableName(added.table))
		if err != nil {
			return err
		}
		column := &sqlschema.Column{Name: sqlschema.ColumnName(added.column), DataType: sqlschema.DataTypeText, Nullable: true}
		statements = append(statements, migration.sqlschema.Operator().AddColumn(table, constraints, column, nil)...)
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

func (migration *addCollectorRoles) Down(context.Context, *bun.DB) error {
	return nil
}
