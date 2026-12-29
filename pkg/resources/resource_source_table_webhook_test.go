package resources

import (
	"context"
	"testing"

	"github.com/MaterializeInc/terraform-provider-materialize/pkg/testhelpers"
	"github.com/MaterializeInc/terraform-provider-materialize/pkg/utils"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
)

func inSourceTableWebhook() map[string]interface{} {
	return map[string]interface{}{
		"name":          "webhook_table",
		"schema_name":   "schema",
		"database_name": "database",
		"body_format":   "JSON",
		"include_headers": []interface{}{
			map[string]interface{}{
				"all": true,
			},
		},
		"check_options": []interface{}{
			map[string]interface{}{
				"field": []interface{}{map[string]interface{}{
					"body": true,
				}},
				"alias": "bytes",
			},
			map[string]interface{}{
				"field": []interface{}{map[string]interface{}{
					"headers": true,
				}},
				"alias": "headers",
			},
		},
		"check_expression": "check_expression",
	}
}

func TestResourceSourceTableWebhookCreate(t *testing.T) {
	r := require.New(t)
	d := schema.TestResourceDataRaw(t, SourceTableWebhook().Schema, inSourceTableWebhook())
	r.NotNil(d)

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		// Create
		mock.ExpectExec(
			`CREATE TABLE "database"."schema"."webhook_table" FROM WEBHOOK BODY FORMAT JSON INCLUDE HEADERS CHECK \( WITH \(BODY AS bytes\, HEADERS AS headers\) check_expression\);`,
		).WillReturnResult(sqlmock.NewResult(1, 1))

		// Query Id
		ip := `WHERE mz_databases.name = 'database' AND mz_schemas.name = 'schema' AND mz_tables.name = 'webhook_table'`
		testhelpers.MockSourceTableWebhookScan(mock, ip)

		// Query Params
		pp := `WHERE mz_tables.id = 'u1'`
		testhelpers.MockSourceTableWebhookScan(mock, pp)

		if err := sourceTableWebhookCreate(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}
	})
}

func TestResourceSourceTableWebhookDelete(t *testing.T) {
	r := require.New(t)
	d := schema.TestResourceDataRaw(t, SourceTableWebhook().Schema, inSourceTableWebhook())
	r.NotNil(d)

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		mock.ExpectExec(`DROP TABLE "database"."schema"."webhook_table";`).WillReturnResult(sqlmock.NewResult(1, 1))

		if err := sourceTableDelete(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}
	})
}

func TestResourceSourceTableWebhookUpdate(t *testing.T) {
	r := require.New(t)
	d := schema.TestResourceDataRaw(t, SourceTableWebhook().Schema, inSourceTableWebhook())
	d.SetId("u1")
	d.Set("name", "webhook_table")
	r.NotNil(d)

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		mock.ExpectExec(`ALTER TABLE "database"."schema"."" RENAME TO "database"."schema"."webhook_table"`).WillReturnResult(sqlmock.NewResult(1, 1))

		// Query Params
		pp := `WHERE mz_tables.id = 'u1'`
		testhelpers.MockSourceTableWebhookScan(mock, pp)

		if err := sourceTableWebhookUpdate(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}
	})
}

func TestResourceSourceTableWebhookRead(t *testing.T) {
	r := require.New(t)
	d := schema.TestResourceDataRaw(t, SourceTableWebhook().Schema, inSourceTableWebhook())
	d.SetId("u1")
	r.NotNil(d)

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		// Query Params
		pp := `WHERE mz_tables.id = 'u1'`
		testhelpers.MockSourceTableWebhookScan(mock, pp)

		if err := sourceTableWebhookRead(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}

		r.Equal("table", d.Get("name").(string))
		r.Equal("schema", d.Get("schema_name").(string))
		r.Equal("database", d.Get("database_name").(string))
	})
}

func TestResourceSourceTableWebhookCreateWithTextFormat(t *testing.T) {
	r := require.New(t)
	in := map[string]interface{}{
		"name":          "webhook_table",
		"schema_name":   "schema",
		"database_name": "database",
		"body_format":   "TEXT",
	}
	d := schema.TestResourceDataRaw(t, SourceTableWebhook().Schema, in)
	r.NotNil(d)

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		// Create
		mock.ExpectExec(
			`CREATE TABLE "database"."schema"."webhook_table" FROM WEBHOOK BODY FORMAT TEXT;`,
		).WillReturnResult(sqlmock.NewResult(1, 1))

		// Query Id
		ip := `WHERE mz_databases.name = 'database' AND mz_schemas.name = 'schema' AND mz_tables.name = 'webhook_table'`
		testhelpers.MockSourceTableWebhookScan(mock, ip)

		// Query Params
		pp := `WHERE mz_tables.id = 'u1'`
		testhelpers.MockSourceTableWebhookScan(mock, pp)

		if err := sourceTableWebhookCreate(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}
	})
}

func TestResourceSourceTableWebhookCreateWithIncludeHeader(t *testing.T) {
	r := require.New(t)
	in := map[string]interface{}{
		"name":          "webhook_table",
		"schema_name":   "schema",
		"database_name": "database",
		"body_format":   "JSON",
		"include_header": []interface{}{
			map[string]interface{}{
				"header": "x-api-key",
				"alias":  "api_key",
			},
		},
	}
	d := schema.TestResourceDataRaw(t, SourceTableWebhook().Schema, in)
	r.NotNil(d)

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		// Create
		mock.ExpectExec(
			`CREATE TABLE "database"."schema"."webhook_table" FROM WEBHOOK BODY FORMAT JSON INCLUDE HEADER 'x-api-key' AS api_key;`,
		).WillReturnResult(sqlmock.NewResult(1, 1))

		// Query Id
		ip := `WHERE mz_databases.name = 'database' AND mz_schemas.name = 'schema' AND mz_tables.name = 'webhook_table'`
		testhelpers.MockSourceTableWebhookScan(mock, ip)

		// Query Params
		pp := `WHERE mz_tables.id = 'u1'`
		testhelpers.MockSourceTableWebhookScan(mock, pp)

		if err := sourceTableWebhookCreate(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}
	})
}

func TestResourceSourceTableWebhookHeaderAliasRequired(t *testing.T) {
	header := map[string]interface{}{"header": "x-event-type"}
	config := func() *terraform.ResourceConfig {
		return terraform.NewResourceConfigRaw(map[string]interface{}{
			"name":           "webhook",
			"body_format":    "JSON",
			"include_header": []interface{}{header},
		})
	}
	require.True(t, SourceTableWebhook().Validate(config()).HasError())

	header["alias"] = "event_type"
	require.False(t, SourceTableWebhook().Validate(config()).HasError())
}
