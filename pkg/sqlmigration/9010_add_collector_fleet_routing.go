package sqlmigration

import (
	"context"
	"slices"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/sqlschema"
)

type addCollectorFleetRouting struct {
	sqlschema sqlschema.SQLSchema
}

func NewAddCollectorFleetRoutingFactory(sqlschema sqlschema.SQLSchema) factory.ProviderFactory[SQLMigration, Config] {
	return factory.NewProviderFactory(factory.MustNewName("add_collector_fleet_routing"), func(_ context.Context, _ factory.ProviderSettings, _ Config) (SQLMigration, error) {
		return &addCollectorFleetRouting{sqlschema: sqlschema}, nil
	})
}

func (migration *addCollectorFleetRouting) Register(migrations *migrate.Migrations) error {
	return migrations.Register(migration.Up, migration.Down)
}

func (migration *addCollectorFleetRouting) Up(ctx context.Context, db *bun.DB) error {
	additions := []struct {
		table    string
		column   string
		dataType sqlschema.DataType
	}{
		{"collector_cluster", "destination_config", sqlschema.DataTypeText},
		{"collector_cluster", "extra_destinations", sqlschema.DataTypeText},
		{"collector_cluster", "routing_rules", sqlschema.DataTypeText},
		{"collector_pipeline", "label_selector", sqlschema.DataTypeText},
		{"collector_source", "cluster_overrides", sqlschema.DataTypeText},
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

	if _, _, err := migration.sqlschema.GetTable(ctx, sqlschema.TableName("collector_bundle")); err != nil {
		op := migration.sqlschema.Operator()
		statements = append(statements, op.CreateTable(&sqlschema.Table{
			Name: "collector_bundle",
			Columns: []*sqlschema.Column{
				{Name: "id", DataType: sqlschema.DataTypeText, Nullable: false},
				{Name: "org_id", DataType: sqlschema.DataTypeText, Nullable: false},
				{Name: "signal", DataType: sqlschema.DataTypeText, Nullable: false},
				{Name: "name", DataType: sqlschema.DataTypeText, Nullable: false},
				{Name: "description", DataType: sqlschema.DataTypeText, Nullable: false},
				{Name: "steps", DataType: sqlschema.DataTypeText, Nullable: false},
				{Name: "created_by", DataType: sqlschema.DataTypeText, Nullable: false},
				{Name: "updated_by", DataType: sqlschema.DataTypeText, Nullable: false},
				{Name: "created_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
				{Name: "updated_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
			},
			PrimaryKeyConstraint: &sqlschema.PrimaryKeyConstraint{ColumnNames: []sqlschema.ColumnName{"id"}},
			ForeignKeyConstraints: []*sqlschema.ForeignKeyConstraint{
				{
					ReferencingColumnName: sqlschema.ColumnName("org_id"),
					ReferencedTableName:   sqlschema.TableName("organizations"),
					ReferencedColumnName:  sqlschema.ColumnName("id"),
				},
			},
		})...)
		statements = append(statements, op.CreateIndex(&sqlschema.UniqueIndex{
			TableName:   "collector_bundle",
			ColumnNames: []sqlschema.ColumnName{"org_id", "signal", "name"},
		})...)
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

func (migration *addCollectorFleetRouting) Down(context.Context, *bun.DB) error {
	return nil
}
