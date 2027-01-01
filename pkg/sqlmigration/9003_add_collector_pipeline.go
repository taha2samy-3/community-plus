package sqlmigration

import (
	"context"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/sqlschema"
	"github.com/SigNoz/signoz/pkg/sqlstore"
)

type addCollectorPipeline struct {
	sqlstore  sqlstore.SQLStore
	sqlschema sqlschema.SQLSchema
}

func NewAddCollectorPipelineFactory(sqlstore sqlstore.SQLStore, sqlschema sqlschema.SQLSchema) factory.ProviderFactory[SQLMigration, Config] {
	return factory.NewProviderFactory(factory.MustNewName("add_collector_pipeline"), func(_ context.Context, _ factory.ProviderSettings, _ Config) (SQLMigration, error) {
		return &addCollectorPipeline{sqlstore: sqlstore, sqlschema: sqlschema}, nil
	})
}

func (migration *addCollectorPipeline) Register(migrations *migrate.Migrations) error {
	return migrations.Register(migration.Up, migration.Down)
}

func (migration *addCollectorPipeline) Up(ctx context.Context, db *bun.DB) error {
	versions, versionConstraints, err := migration.sqlschema.GetTable(ctx, sqlschema.TableName("collector_config_version"))
	if err != nil {
		return err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	op := migration.sqlschema.Operator()
	sqls := op.CreateTable(&sqlschema.Table{
		Name: "collector_pipeline",
		Columns: []*sqlschema.Column{
			{Name: "id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "org_id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "signal", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "name", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "description", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "enabled", DataType: sqlschema.DataTypeBoolean, Nullable: false},
			{Name: "position", DataType: sqlschema.DataTypeInteger, Nullable: false},
			{Name: "rules", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "all_clusters", DataType: sqlschema.DataTypeBoolean, Nullable: false},
			{Name: "cluster_ids", DataType: sqlschema.DataTypeText, Nullable: false},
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
	})
	sqls = append(sqls, op.CreateIndex(&sqlschema.UniqueIndex{
		TableName:   "collector_pipeline",
		ColumnNames: []sqlschema.ColumnName{"org_id", "signal", "name"},
	})...)

	sqls = append(sqls, op.AddColumn(versions, versionConstraints, &sqlschema.Column{
		Name:     "pipelines",
		DataType: sqlschema.DataTypeText,
		Nullable: true,
	}, nil)...)

	for _, sql := range sqls {
		if _, err := tx.ExecContext(ctx, string(sql)); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (migration *addCollectorPipeline) Down(context.Context, *bun.DB) error {
	return nil
}
