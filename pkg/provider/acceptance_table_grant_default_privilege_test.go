package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccGrantTableDefaultPrivilege_basic(t *testing.T) {
	privilege := randomPrivilege("TABLE")
	granteeName := acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)
	targetName := acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccGrantTableDefaultPrivilegeResource(granteeName, targetName, privilege),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr("materialize_table_grant_default_privilege.test", "id", terraformGrantDefaultIdRegex),
					resource.TestCheckResourceAttr("materialize_table_grant_default_privilege.test", "grantee_name", granteeName),
					resource.TestCheckResourceAttr("materialize_table_grant_default_privilege.test", "privilege", privilege),
					resource.TestCheckResourceAttr("materialize_table_grant_default_privilege.test", "target_role_name", targetName),
					resource.TestCheckNoResourceAttr("materialize_table_grant_default_privilege.test", "schema_name"),
					resource.TestCheckNoResourceAttr("materialize_table_grant_default_privilege.test", "database_name"),
				),
			},
		},
	})
}

func TestAccGrantTableDefaultPrivilege_scoped(t *testing.T) {
	privilege := randomPrivilege("TABLE")
	nameSpace := acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccGrantTableDefaultPrivilegeScopedResource(nameSpace, privilege),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr("materialize_table_grant_default_privilege.test", "id", regexp.MustCompile(`^aws/us-east-1:GRANT DEFAULT\|TABLE\|u\d+\|u\d+\|u\d+\|u\d+\|`)),
					resource.TestCheckResourceAttr("materialize_table_grant_default_privilege.test", "database_name", nameSpace+"_database"),
					resource.TestCheckResourceAttr("materialize_table_grant_default_privilege.test", "schema_name", nameSpace+"_schema"),
				),
			},
		},
	})
}

func TestAccGrantTableDefaultPrivilege_disappears(t *testing.T) {
	privilege := randomPrivilege("TABLE")
	granteeName := acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)
	targetName := acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccGrantTableDefaultPrivilegeResource(granteeName, targetName, privilege),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckGrantDefaultPrivilegeExists("TABLE", "materialize_table_grant_default_privilege.test", granteeName, targetName, privilege),
					testAccCheckGrantDefaultPrivilegeRevoked("TABLE", granteeName, targetName, privilege),
				),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func testAccGrantTableDefaultPrivilegeResource(granteeName, targetName, privilege string) string {
	return fmt.Sprintf(`
	resource "materialize_role" "test_grantee" {
		name = "%[1]s"
	}

	resource "materialize_role" "test_target" {
		name = "%[2]s"
	}

	resource "materialize_table_grant_default_privilege" "test" {
		grantee_name     = materialize_role.test_grantee.name
		privilege        = "%[3]s"
		target_role_name = materialize_role.test_target.name
	}
	`, granteeName, targetName, privilege)
}

func testAccGrantTableDefaultPrivilegeScopedResource(nameSpace, privilege string) string {
	return fmt.Sprintf(`
	resource "materialize_role" "test_grantee" {
		name = "%[1]s_grantee"
	}

	resource "materialize_role" "test_target" {
		name = "%[1]s_target"
	}

	resource "materialize_database" "test" {
		name = "%[1]s_database"
	}

	resource "materialize_schema" "test" {
		name          = "%[1]s_schema"
		database_name = materialize_database.test.name
	}

	resource "materialize_table_grant_default_privilege" "test" {
		grantee_name     = materialize_role.test_grantee.name
		privilege        = "%[2]s"
		target_role_name = materialize_role.test_target.name
		database_name    = materialize_database.test.name
		schema_name      = materialize_schema.test.name
	}
	`, nameSpace, privilege)
}
