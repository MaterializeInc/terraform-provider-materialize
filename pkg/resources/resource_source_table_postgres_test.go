package resources

import (
	"context"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/MaterializeInc/terraform-provider-materialize/pkg/testhelpers"
	"github.com/MaterializeInc/terraform-provider-materialize/pkg/utils"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
)

func inSourceTablePostgres() map[string]interface{} {
	return map[string]interface{}{
		"name":          "table",
		"schema_name":   "schema",
		"database_name": "database",
		"source": []interface{}{
			map[string]interface{}{
				"name":          "source",
				"schema_name":   "public",
				"database_name": "materialize",
			},
		},
		"upstream_name":        "upstream_table",
		"upstream_schema_name": "upstream_schema",
		"text_columns":         []interface{}{"column1", "column2"},
		"exclude_columns":      []interface{}{"exclude1", "exclude2"},
	}
}

func TestResourceSourceTablePostgresCreate(t *testing.T) {
	r := require.New(t)
	d := schema.TestResourceDataRaw(t, SourceTablePostgres().Schema, inSourceTablePostgres())
	r.NotNil(d)

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		// Create
		mock.ExpectExec(`CREATE TABLE "database"."schema"."table"
            FROM SOURCE "materialize"."public"."source"
            \(REFERENCE "upstream_schema"."upstream_table"\)
            WITH \(TEXT COLUMNS \("column1", "column2"\), EXCLUDE COLUMNS \("exclude1", "exclude2"\)\);`).
			WillReturnResult(sqlmock.NewResult(1, 1))

		// Query Id
		ip := `WHERE mz_databases.name = 'database' AND mz_schemas.name = 'schema' AND mz_tables.name = 'table'`
		testhelpers.MockSourceTablePostgresScan(mock, ip)

		// Query Params
		pp := `WHERE mz_tables.id = 'u1'`
		testhelpers.MockSourceTablePostgresScan(mock, pp)

		if err := sourceTablePostgresCreate(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}
	})
}

func TestResourceSourceTablePostgresRead(t *testing.T) {
	r := require.New(t)
	d := schema.TestResourceDataRaw(t, SourceTablePostgres().Schema, inSourceTablePostgres())
	d.SetId("u1")
	r.NotNil(d)

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		// Query Params
		pp := `WHERE mz_tables.id = 'u1'`
		testhelpers.MockSourceTablePostgresScan(mock, pp)

		if err := sourceTablePostgresRead(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}

		r.Equal("table", d.Get("name").(string))
		r.Equal("schema", d.Get("schema_name").(string))
		r.Equal("database", d.Get("database_name").(string))
		r.Equal(`"database"."schema"."table"`, d.Get("qualified_sql_name"))
	})
}

func TestResourceSourceTablePostgresUpdate(t *testing.T) {
	r := require.New(t)
	d := schema.TestResourceDataRaw(t, SourceTablePostgres().Schema, inSourceTablePostgres())
	d.SetId("u1")
	d.Set("name", "old_table")
	r.NotNil(d)

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		mock.ExpectExec(`ALTER TABLE "database"."schema"."" RENAME TO "database"."schema"."table"`).WillReturnResult(sqlmock.NewResult(1, 1))

		// Query Params
		pp := `WHERE mz_tables.id = 'u1'`
		testhelpers.MockSourceTablePostgresScan(mock, pp)

		if err := sourceTablePostgresUpdate(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}
	})
}

func TestResourceSourceTablePostgresCreateWithExcludeColumns(t *testing.T) {
	r := require.New(t)
	in := map[string]interface{}{
		"name":          "table",
		"schema_name":   "schema",
		"database_name": "database",
		"source": []interface{}{
			map[string]interface{}{
				"name":          "source",
				"schema_name":   "public",
				"database_name": "materialize",
			},
		},
		"upstream_name":        "upstream_table",
		"upstream_schema_name": "upstream_schema",
		"exclude_columns":      []interface{}{"exclude1", "exclude2"},
	}
	d := schema.TestResourceDataRaw(t, SourceTablePostgres().Schema, in)
	r.NotNil(d)

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		// Create
		mock.ExpectExec(`CREATE TABLE "database"."schema"."table"
            FROM SOURCE "materialize"."public"."source"
            \(REFERENCE "upstream_schema"."upstream_table"\)
            WITH \(EXCLUDE COLUMNS \("exclude1", "exclude2"\)\);`).
			WillReturnResult(sqlmock.NewResult(1, 1))

		// Query Id
		ip := `WHERE mz_databases.name = 'database' AND mz_schemas.name = 'schema' AND mz_tables.name = 'table'`
		testhelpers.MockSourceTablePostgresScan(mock, ip)

		// Query Params
		pp := `WHERE mz_tables.id = 'u1'`
		testhelpers.MockSourceTablePostgresScan(mock, pp)

		if err := sourceTablePostgresCreate(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}
	})
}

func TestResourceSourceTablePostgresCreateWithExcludeConstraints(t *testing.T) {
	r := require.New(t)
	in := map[string]interface{}{
		"name":          "table",
		"schema_name":   "schema",
		"database_name": "database",
		"source": []interface{}{
			map[string]interface{}{
				"name":          "source",
				"schema_name":   "public",
				"database_name": "materialize",
			},
		},
		"upstream_name":        "upstream_table",
		"upstream_schema_name": "upstream_schema",
		"exclude_constraints":  []interface{}{"upstream_table_pkey", "Upstream_Email_Key"},
	}
	d := schema.TestResourceDataRaw(t, SourceTablePostgres().Schema, in)
	r.NotNil(d)

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		// Create
		mock.ExpectExec(`CREATE TABLE "database"."schema"."table"
            FROM SOURCE "materialize"."public"."source"
            \(REFERENCE "upstream_schema"."upstream_table"\)
            WITH \(EXCLUDE CONSTRAINTS \('upstream_table_pkey', 'Upstream_Email_Key'\)\);`).
			WillReturnResult(sqlmock.NewResult(1, 1))

		// Query Id
		ip := `WHERE mz_databases.name = 'database' AND mz_schemas.name = 'schema' AND mz_tables.name = 'table'`
		testhelpers.MockSourceTablePostgresScan(mock, ip)

		// Query Params
		pp := `WHERE mz_tables.id = 'u1'`
		testhelpers.MockSourceTablePostgresScan(mock, pp)

		if err := sourceTablePostgresCreate(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}
	})
}

func TestResourceSourceTablePostgresCreateWithExcludeAllNotNullConstraints(t *testing.T) {
	r := require.New(t)
	in := map[string]interface{}{
		"name":          "table",
		"schema_name":   "schema",
		"database_name": "database",
		"source": []interface{}{
			map[string]interface{}{
				"name":          "source",
				"schema_name":   "public",
				"database_name": "materialize",
			},
		},
		"upstream_name":                    "upstream_table",
		"upstream_schema_name":             "upstream_schema",
		"exclude_constraints":              []interface{}{"upstream_table_pkey"},
		"exclude_all_not_null_constraints": true,
	}
	d := schema.TestResourceDataRaw(t, SourceTablePostgres().Schema, in)
	r.NotNil(d)

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		// Create
		mock.ExpectExec(`CREATE TABLE "database"."schema"."table"
            FROM SOURCE "materialize"."public"."source"
            \(REFERENCE "upstream_schema"."upstream_table"\)
            WITH \(EXCLUDE CONSTRAINTS \('upstream_table_pkey'\), EXCLUDE ALL NOT NULL CONSTRAINTS\);`).
			WillReturnResult(sqlmock.NewResult(1, 1))

		// Query Id
		ip := `WHERE mz_databases.name = 'database' AND mz_schemas.name = 'schema' AND mz_tables.name = 'table'`
		testhelpers.MockSourceTablePostgresScan(mock, ip)

		// Query Params
		pp := `WHERE mz_tables.id = 'u1'`
		testhelpers.MockSourceTablePostgresScan(mock, pp)

		if err := sourceTablePostgresCreate(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}
	})
}

func TestResourceSourceTablePostgresCreateWithExcludeAllConstraints(t *testing.T) {
	r := require.New(t)
	in := map[string]interface{}{
		"name":          "table",
		"schema_name":   "schema",
		"database_name": "database",
		"source": []interface{}{
			map[string]interface{}{
				"name":          "source",
				"schema_name":   "public",
				"database_name": "materialize",
			},
		},
		"upstream_name":           "upstream_table",
		"upstream_schema_name":    "upstream_schema",
		"exclude_all_constraints": true,
	}
	d := schema.TestResourceDataRaw(t, SourceTablePostgres().Schema, in)
	r.NotNil(d)

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		// Create
		mock.ExpectExec(`CREATE TABLE "database"."schema"."table"
            FROM SOURCE "materialize"."public"."source"
            \(REFERENCE "upstream_schema"."upstream_table"\)
            WITH \(EXCLUDE ALL CONSTRAINTS\);`).
			WillReturnResult(sqlmock.NewResult(1, 1))

		// Query Id
		ip := `WHERE mz_databases.name = 'database' AND mz_schemas.name = 'schema' AND mz_tables.name = 'table'`
		testhelpers.MockSourceTablePostgresScan(mock, ip)

		// Query Params
		pp := `WHERE mz_tables.id = 'u1'`
		testhelpers.MockSourceTablePostgresScan(mock, pp)

		if err := sourceTablePostgresCreate(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}
	})
}

func TestResourceSourceTablePostgresCreateWithTextAndExcludeColumns(t *testing.T) {
	r := require.New(t)
	in := map[string]interface{}{
		"name":          "table",
		"schema_name":   "schema",
		"database_name": "database",
		"source": []interface{}{
			map[string]interface{}{
				"name":          "source",
				"schema_name":   "public",
				"database_name": "materialize",
			},
		},
		"upstream_name":        "upstream_table",
		"upstream_schema_name": "upstream_schema",
		"text_columns":         []interface{}{"column1", "column2"},
		"exclude_columns":      []interface{}{"exclude1", "exclude2"},
	}
	d := schema.TestResourceDataRaw(t, SourceTablePostgres().Schema, in)
	r.NotNil(d)

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		// Create
		mock.ExpectExec(`CREATE TABLE "database"."schema"."table"
            FROM SOURCE "materialize"."public"."source"
            \(REFERENCE "upstream_schema"."upstream_table"\)
            WITH \(TEXT COLUMNS \("column1", "column2"\), EXCLUDE COLUMNS \("exclude1", "exclude2"\)\);`).
			WillReturnResult(sqlmock.NewResult(1, 1))

		// Query Id
		ip := `WHERE mz_databases.name = 'database' AND mz_schemas.name = 'schema' AND mz_tables.name = 'table'`
		testhelpers.MockSourceTablePostgresScan(mock, ip)

		// Query Params
		pp := `WHERE mz_tables.id = 'u1'`
		testhelpers.MockSourceTablePostgresScan(mock, pp)

		if err := sourceTablePostgresCreate(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}
	})
}

func TestResourceSourceTablePostgresDelete(t *testing.T) {
	r := require.New(t)
	d := schema.TestResourceDataRaw(t, SourceTablePostgres().Schema, inSourceTablePostgres())
	d.SetId("u1")
	r.NotNil(d)

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		mock.ExpectExec(`DROP TABLE "database"."schema"."table"`).WillReturnResult(sqlmock.NewResult(1, 1))

		if err := sourceTableDelete(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}
	})
}

func TestResourceSourceTablePostgresExcludeConstraintsPlanCheck(t *testing.T) {
	r := require.New(t)
	res := SourceTablePostgres()
	plan := func(extra map[string]interface{}) error {
		cfg := map[string]interface{}{
			"name":          "table",
			"upstream_name": "upstream_table",
			"source":        []interface{}{map[string]interface{}{"name": "source"}},
		}
		for k, v := range extra {
			cfg[k] = v
		}
		_, err := res.Diff(context.TODO(), nil, terraform.NewResourceConfigRaw(cfg), nil)
		return err
	}

	r.NoError(plan(map[string]interface{}{"exclude_constraints": []interface{}{"orders_pkey"}}))
	r.NoError(plan(map[string]interface{}{"exclude_all_constraints": true}))
	// an explicit false next to a list is fine, which ConflictsWith would have rejected
	r.NoError(plan(map[string]interface{}{"exclude_constraints": []interface{}{"orders_pkey"}, "exclude_all_constraints": false}))
	r.NoError(plan(map[string]interface{}{"exclude_constraints": []interface{}{}, "exclude_all_constraints": true}))
	r.ErrorContains(plan(map[string]interface{}{"exclude_constraints": []interface{}{"orders_pkey"}, "exclude_all_constraints": true}), "cannot be combined")
}
