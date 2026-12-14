package provider

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"github.com/MaterializeInc/terraform-provider-materialize/pkg/materialize"
	"github.com/MaterializeInc/terraform-provider-materialize/pkg/utils"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccSourceTablePostgres_basic(t *testing.T) {
	nameSpace := acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccSourceTablePostgresBasicResource(nameSpace),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSourceTablePostgresExists("materialize_source_table_postgres.test_postgres"),
					resource.TestMatchResourceAttr("materialize_source_table_postgres.test_postgres", "id", terraformObjectIdRegex),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_postgres", "name", nameSpace+"_table_postgres"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_postgres", "database_name", "materialize"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_postgres", "schema_name", nameSpace+"_schema"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_postgres", "text_columns.#", "1"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_postgres", "text_columns.0", "updated_at"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_postgres", "upstream_name", "table2"),
					testAccCheckSourceTablePostgresExists("materialize_source_table_postgres.test_exclude_constraints"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_exclude_constraints", "exclude_constraints.#", "1"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_exclude_constraints", "exclude_constraints.0", "table4_pkey"),
					testAccCheckSourceTablePostgresExists("materialize_source_table_postgres.test_exclude_all_constraints"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_exclude_all_constraints", "exclude_all_constraints", "true"),
					testAccCheckSourceTablePostgresExists("materialize_source_table_postgres.test_exclude_all_not_null_constraints"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_exclude_all_not_null_constraints", "exclude_all_not_null_constraints", "true"),
					testAccCheckSourceTableColumnNullable("materialize_source_table_postgres.test_exclude_all_not_null_constraints", "required_field", true),
					testAccCheckSourceTableColumnNullable("materialize_source_table_postgres.test_exclude_all_not_null_constraints", "id", false),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_postgres", "upstream_schema_name", "public"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_postgres", "source.#", "1"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_postgres", "source.0.name", nameSpace+"_source_postgres"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_postgres", "source.0.schema_name", nameSpace+"_schema"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_postgres", "source.0.database_name", "materialize"),
				),
			},
			{
				ResourceName:      "materialize_source_table_postgres.test_postgres",
				ImportState:       true,
				ImportStateVerify: false,
			},
		},
	})
}

func TestAccSourceTablePostgres_update(t *testing.T) {
	nameSpace := acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccSourceTablePostgresResource(nameSpace, "table2", "mz_system", ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSourceTablePostgresExists("materialize_source_table_postgres.test"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "name", nameSpace+"_table"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "upstream_name", "table2"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "text_columns.#", "1"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "ownership_role", "mz_system"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "comment", ""),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "source.#", "1"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "source.0.name", nameSpace+"_source"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "source.0.schema_name", nameSpace+"_schema"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "source.0.database_name", "materialize"),
				),
			},
			{
				Config: testAccSourceTablePostgresResource(nameSpace, "table3", nameSpace+"_role", "Updated comment"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSourceTablePostgresExists("materialize_source_table_postgres.test"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "name", nameSpace+"_table"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "upstream_name", "table3"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "text_columns.#", "1"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "ownership_role", nameSpace+"_role"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "comment", "Updated comment"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "source.#", "1"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "source.0.name", nameSpace+"_source"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test", "source.0.schema_name", nameSpace+"_schema"),
				),
			},
		},
	})
}

func TestAccSourceTablePostgres_disappears(t *testing.T) {
	nameSpace := acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckAllSourceTablePostgresDestroyed,
		Steps: []resource.TestStep{
			{
				Config: testAccSourceTablePostgresResource(nameSpace, "table2", "mz_system", ""),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSourceTablePostgresExists("materialize_source_table_postgres.test"),
					testAccCheckObjectDisappears(
						materialize.MaterializeObject{
							ObjectType: materialize.Table,
							Name:       nameSpace + "_table",
						},
					),
				),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func testAccSourceTablePostgresBasicResource(nameSpace string) string {
	return fmt.Sprintf(`
	resource "materialize_schema" "test_schema" {
		name          = "%[1]s_schema"
		database_name = "materialize"
	}

	resource "materialize_secret" "postgres_password" {
		name  = "%[1]s_secret_postgres"
		value = "c2VjcmV0Cg=="
	}

	resource "materialize_connection_postgres" "postgres_connection" {
		name    = "%[1]s_connection_postgres"
		host    = "postgres"
		port    = 5432
		user {
			text = "postgres"
		}
		password {
			name = materialize_secret.postgres_password.name
		}
		database = "postgres"
	}

	resource "materialize_source_postgres" "test_source_postgres" {
		name         = "%[1]s_source_postgres"
		schema_name  = materialize_schema.test_schema.name
		cluster_name = "quickstart"

		postgres_connection {
			name = materialize_connection_postgres.postgres_connection.name
		}
		publication = "mz_source"
		table {
			upstream_name  = "table2"
			upstream_schema_name = "public"
		}
	}

	resource "materialize_source_table_postgres" "test_postgres" {
		name           = "%[1]s_table_postgres"
		schema_name    = materialize_schema.test_schema.name
		database_name  = "materialize"

		source {
			name          = materialize_source_postgres.test_source_postgres.name
			schema_name   = materialize_schema.test_schema.name
			database_name = "materialize"
		}

		upstream_name         = "table2"
		upstream_schema_name  = "public"

		text_columns = [
			"updated_at"
		]
	}

	resource "materialize_source_table_postgres" "test_exclude_constraints" {
		name           = "%[1]s_table_exclude_constraints"
		schema_name    = materialize_schema.test_schema.name
		database_name  = "materialize"

		source {
			name          = materialize_source_postgres.test_source_postgres.name
			schema_name   = materialize_schema.test_schema.name
			database_name = "materialize"
		}

		upstream_name         = "table4"
		upstream_schema_name  = "public"

		exclude_constraints = ["table4_pkey"]
	}

	resource "materialize_source_table_postgres" "test_exclude_all_constraints" {
		name           = "%[1]s_table_exclude_all_constraints"
		schema_name    = materialize_schema.test_schema.name
		database_name  = "materialize"

		source {
			name          = materialize_source_postgres.test_source_postgres.name
			schema_name   = materialize_schema.test_schema.name
			database_name = "materialize"
		}

		upstream_name         = "table7"
		upstream_schema_name  = "public"

		exclude_all_constraints = true
	}

	resource "materialize_source_table_postgres" "test_exclude_all_not_null_constraints" {
		name           = "%[1]s_table_exclude_all_not_null_constraints"
		schema_name    = materialize_schema.test_schema.name
		database_name  = "materialize"

		source {
			name          = materialize_source_postgres.test_source_postgres.name
			schema_name   = materialize_schema.test_schema.name
			database_name = "materialize"
		}

		upstream_name         = "table7"
		upstream_schema_name  = "public"

		exclude_all_not_null_constraints = true
	}
	`, nameSpace)
}

func testAccSourceTablePostgresResource(nameSpace, upstreamName, ownershipRole, comment string) string {
	return fmt.Sprintf(`
	resource "materialize_schema" "test_schema" {
		name          = "%[1]s_schema"
		database_name = "materialize"
	}

	resource "materialize_secret" "postgres_password" {
		name  = "%[1]s_secret"
		value = "c2VjcmV0Cg=="
	}

	resource "materialize_connection_postgres" "postgres_connection" {
		name    = "%[1]s_connection"
		host    = "postgres"
		port    = 5432
		user {
			text = "postgres"
		}
		password {
			name          = materialize_secret.postgres_password.name
			database_name = materialize_secret.postgres_password.database_name
			schema_name   = materialize_secret.postgres_password.schema_name
		}
		database = "postgres"
	}

	resource "materialize_source_postgres" "test_source" {
		name         = "%[1]s_source"
		schema_name  = materialize_schema.test_schema.name
		cluster_name = "quickstart"

		postgres_connection {
			name          = materialize_connection_postgres.postgres_connection.name
			schema_name   = materialize_connection_postgres.postgres_connection.schema_name
			database_name = materialize_connection_postgres.postgres_connection.database_name
		}
		publication = "mz_source"
		table {
			upstream_name  = "%[2]s"
			upstream_schema_name = "public"
		}
	}

	resource "materialize_role" "test_role" {
		name = "%[1]s_role"
	}

	resource "materialize_source_table_postgres" "test" {
		name           = "%[1]s_table"
		schema_name    = materialize_schema.test_schema.name
		database_name  = "materialize"

		source {
			name          = materialize_source_postgres.test_source.name
			schema_name   = materialize_schema.test_schema.name
			database_name = "materialize"
		}

		upstream_name         = "%[2]s"
		upstream_schema_name  = "public"

		text_columns = [
			"id"
		]

		ownership_role = "%[3]s"
		comment        = "%[4]s"

		depends_on = [materialize_role.test_role]
	}
	`, nameSpace, upstreamName, ownershipRole, comment)
}

func testAccCheckSourceTablePostgresExists(name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		meta := testAccProvider.Meta()
		db, _, err := utils.GetDBClientFromMeta(meta, nil)
		if err != nil {
			return fmt.Errorf("error getting DB client: %s", err)
		}
		r, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("source table not found: %s", name)
		}
		_, err = materialize.ScanSourceTable(db, utils.ExtractId(r.Primary.ID))
		return err
	}
}

func testAccCheckSourceTableColumnNullable(name, column string, nullable bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		meta := testAccProvider.Meta()
		db, _, err := utils.GetDBClientFromMeta(meta, nil)
		if err != nil {
			return fmt.Errorf("error getting DB client: %s", err)
		}
		r, ok := s.RootModule().Resources[name]
		if !ok {
			return fmt.Errorf("source table not found: %s", name)
		}
		var got bool
		q := fmt.Sprintf(`SELECT nullable FROM mz_columns WHERE id = %s AND name = %s;`,
			materialize.QuoteString(utils.ExtractId(r.Primary.ID)),
			materialize.QuoteString(column),
		)
		if err := db.Get(&got, q); err != nil {
			return err
		}
		if got != nullable {
			return fmt.Errorf("column %s on %s: nullable is %t, want %t", column, name, got, nullable)
		}
		return nil
	}
}

func testAccCheckAllSourceTablePostgresDestroyed(s *terraform.State) error {
	meta := testAccProvider.Meta()
	db, _, err := utils.GetDBClientFromMeta(meta, nil)
	if err != nil {
		return fmt.Errorf("error getting DB client: %s", err)
	}

	for _, r := range s.RootModule().Resources {
		if r.Type != "materialize_source_table_postgres" {
			continue
		}

		_, err := materialize.ScanSourceTable(db, utils.ExtractId(r.Primary.ID))
		if err == nil {
			return fmt.Errorf("source table %v still exists", utils.ExtractId(r.Primary.ID))
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	return nil
}

func TestAccSourceTablePostgres_withJSONB(t *testing.T) {
	nameSpace := acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccSourceTablePostgresWithJSONBResource(nameSpace),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSourceTablePostgresExists("materialize_source_table_postgres.test_jsonb"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_jsonb", "name", nameSpace+"_table_jsonb"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_jsonb", "upstream_name", "table5"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_jsonb", "text_columns.#", "2"),
				),
			},
		},
	})
}

func TestAccSourceTablePostgres_withSpecialCharacters(t *testing.T) {
	nameSpace := acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccSourceTablePostgresWithSpecialCharsResource(nameSpace),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSourceTablePostgresExists("materialize_source_table_postgres.test_special"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_special", "name", nameSpace+"_table_special"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_special", "upstream_name", "table6"),
				),
			},
		},
	})
}

func TestAccSourceTablePostgres_withNumericTypes(t *testing.T) {
	nameSpace := acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccSourceTablePostgresWithNumericTypesResource(nameSpace),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckSourceTablePostgresExists("materialize_source_table_postgres.test_numeric"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_numeric", "name", nameSpace+"_table_numeric"),
					resource.TestCheckResourceAttr("materialize_source_table_postgres.test_numeric", "upstream_name", "table8"),
				),
			},
		},
	})
}

func testAccSourceTablePostgresWithJSONBResource(nameSpace string) string {
	return fmt.Sprintf(`
	resource "materialize_schema" "test_schema" {
		name          = "%[1]s_schema"
		database_name = "materialize"
	}

	resource "materialize_secret" "postgres_password" {
		name  = "%[1]s_secret"
		value = "c2VjcmV0Cg=="
	}

	resource "materialize_connection_postgres" "postgres_connection" {
		name    = "%[1]s_connection"
		host    = "postgres"
		port    = 5432
		user {
			text = "postgres"
		}
		password {
			name = materialize_secret.postgres_password.name
		}
		database = "postgres"
	}

	resource "materialize_source_postgres" "test_source" {
		name         = "%[1]s_source"
		schema_name  = materialize_schema.test_schema.name
		cluster_name = "quickstart"

		postgres_connection {
			name = materialize_connection_postgres.postgres_connection.name
		}
		publication = "mz_source"
		table {
			upstream_name  = "table5"
			upstream_schema_name = "public"
		}
	}

	resource "materialize_source_table_postgres" "test_jsonb" {
		name           = "%[1]s_table_jsonb"
		schema_name    = materialize_schema.test_schema.name
		database_name  = "materialize"

		source {
			name          = materialize_source_postgres.test_source.name
			schema_name   = materialize_schema.test_schema.name
			database_name = "materialize"
		}

		upstream_name         = "table5"
		upstream_schema_name  = "public"

		text_columns = [
			"data",
			"tags"
		]
	}
	`, nameSpace)
}

func testAccSourceTablePostgresWithSpecialCharsResource(nameSpace string) string {
	return fmt.Sprintf(`
	resource "materialize_schema" "test_schema" {
		name          = "%[1]s_schema"
		database_name = "materialize"
	}

	resource "materialize_secret" "postgres_password" {
		name  = "%[1]s_secret"
		value = "c2VjcmV0Cg=="
	}

	resource "materialize_connection_postgres" "postgres_connection" {
		name    = "%[1]s_connection"
		host    = "postgres"
		port    = 5432
		user {
			text = "postgres"
		}
		password {
			name = materialize_secret.postgres_password.name
		}
		database = "postgres"
	}

	resource "materialize_source_postgres" "test_source" {
		name         = "%[1]s_source"
		schema_name  = materialize_schema.test_schema.name
		cluster_name = "quickstart"

		postgres_connection {
			name = materialize_connection_postgres.postgres_connection.name
		}
		publication = "mz_source"
		table {
			upstream_name  = "table6"
			upstream_schema_name = "public"
		}
	}

	resource "materialize_source_table_postgres" "test_special" {
		name           = "%[1]s_table_special"
		schema_name    = materialize_schema.test_schema.name
		database_name  = "materialize"

		source {
			name          = materialize_source_postgres.test_source.name
			schema_name   = materialize_schema.test_schema.name
			database_name = "materialize"
		}

		upstream_name         = "table6"
		upstream_schema_name  = "public"
	}
	`, nameSpace)
}

func testAccSourceTablePostgresWithNumericTypesResource(nameSpace string) string {
	return fmt.Sprintf(`
	resource "materialize_schema" "test_schema" {
		name          = "%[1]s_schema"
		database_name = "materialize"
	}

	resource "materialize_secret" "postgres_password" {
		name  = "%[1]s_secret"
		value = "c2VjcmV0Cg=="
	}

	resource "materialize_connection_postgres" "postgres_connection" {
		name    = "%[1]s_connection"
		host    = "postgres"
		port    = 5432
		user {
			text = "postgres"
		}
		password {
			name = materialize_secret.postgres_password.name
		}
		database = "postgres"
	}

	resource "materialize_source_postgres" "test_source" {
		name         = "%[1]s_source"
		schema_name  = materialize_schema.test_schema.name
		cluster_name = "quickstart"

		postgres_connection {
			name = materialize_connection_postgres.postgres_connection.name
		}
		publication = "mz_source"
		table {
			upstream_name  = "table8"
			upstream_schema_name = "public"
		}
	}

	resource "materialize_source_table_postgres" "test_numeric" {
		name           = "%[1]s_table_numeric"
		schema_name    = materialize_schema.test_schema.name
		database_name  = "materialize"

		source {
			name          = materialize_source_postgres.test_source.name
			schema_name   = materialize_schema.test_schema.name
			database_name = "materialize"
		}

		upstream_name         = "table8"
		upstream_schema_name  = "public"
	}
	`, nameSpace)
}
