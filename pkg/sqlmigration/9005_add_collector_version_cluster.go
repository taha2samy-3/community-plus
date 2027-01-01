package sqlmigration

import (
	"context"
	"strings"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
	"gopkg.in/yaml.v3"

	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/sqlschema"
)

type collectorVersionCluster struct {
	bun.BaseModel `bun:"table:collector_config_version"`

	ID            string            `bun:"id,pk,type:text"`
	YAML          string            `bun:"yaml,type:text"`
	ClusterName   string            `bun:"cluster_name,type:text"`
	ClusterLabels map[string]string `bun:"cluster_labels,type:text"`
}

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

	if err := addClusterToVersions(ctx, tx); err != nil {
		return err
	}

	return tx.Commit()
}

// addClusterToVersions reads what each version tells its collectors, because the settings of
// the cluster can have changed since.
func addClusterToVersions(ctx context.Context, tx bun.Tx) error {
	var versions []*collectorVersionCluster
	if err := tx.NewSelect().Model(&versions).Column("id", "yaml").Where("cluster_name IS NULL").Scan(ctx); err != nil {
		return err
	}
	for _, version := range versions {
		var config struct {
			Processors map[string]struct {
				Attributes []struct {
					Key   string `yaml:"key"`
					Value string `yaml:"value"`
				} `yaml:"attributes"`
			} `yaml:"processors"`
		}
		// A version that cannot be read has no name, and its collectors refuse it.
		_ = yaml.Unmarshal([]byte(version.YAML), &config)
		version.ClusterLabels = map[string]string{}
		for _, attribute := range config.Processors["resource/cluster"].Attributes {
			value := strings.ReplaceAll(attribute.Value, "$$", "$")
			if attribute.Key == "k8s.cluster.name" {
				version.ClusterName = value
			} else {
				version.ClusterLabels[attribute.Key] = value
			}
		}
		if _, err := tx.NewUpdate().Model(version).Column("cluster_name", "cluster_labels").WherePK().Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (migration *addCollectorVersionCluster) Down(context.Context, *bun.DB) error {
	return nil
}
