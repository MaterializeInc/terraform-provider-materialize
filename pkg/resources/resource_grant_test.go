package resources

import (
	"context"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/MaterializeInc/terraform-provider-materialize/pkg/testhelpers"
	"github.com/MaterializeInc/terraform-provider-materialize/pkg/utils"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
)

// Confirm id is updated with region for 0.4.0
// All resources share the same read function
func TestResourceGrantPrivilegeReadIdMigration(t *testing.T) {
	utils.SetDefaultRegion("aws/us-east-1")
	r := require.New(t)

	in := map[string]interface{}{
		"role_name":    "joe",
		"privilege":    "CREATE",
		"cluster_name": "materialize",
	}
	d := schema.TestResourceDataRaw(t, GrantCluster().Schema, in)
	r.NotNil(d)

	// Set id before migration
	d.SetId("GRANT|CLUSTER|u1|u1|CREATE")

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		// Query Params
		pp := `WHERE mz_clusters.id = 'u1'`
		testhelpers.MockClusterScan(mock, pp)

		if err := grantRead(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}

		if d.Id() != "aws/us-east-1:GRANT|CLUSTER|u1|u1|CREATE" {
			t.Fatalf("unexpected id of %s", d.Id())
		}
	})
}

// A cluster swap or rename drops the cluster the id in state refers to
func TestResourceGrantPrivilegeReadClusterSwapped(t *testing.T) {
	utils.SetDefaultRegion("aws/us-east-1")
	r := require.New(t)

	in := map[string]interface{}{
		"role_name":    "joe",
		"privilege":    "USAGE",
		"cluster_name": "materialize",
	}
	d := schema.TestResourceDataRaw(t, GrantCluster().Schema, in)
	r.NotNil(d)

	d.SetId("aws/us-east-1:GRANT|CLUSTER|u99|u1|USAGE")

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		// Query Params
		pp := `WHERE mz_clusters.id = 'u99'`
		testhelpers.MockClusterScanNoRows(mock, pp)

		// Query Cluster Id
		cp := `WHERE mz_clusters.name = 'materialize'`
		testhelpers.MockClusterScan(mock, cp)

		// Query Params
		np := `WHERE mz_clusters.id = 'u1'`
		testhelpers.MockClusterScan(mock, np)

		if err := grantRead(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}

		if d.Id() != "aws/us-east-1:GRANT|CLUSTER|u1|u1|USAGE" {
			t.Fatalf("unexpected id of %s", d.Id())
		}
	})
}

func TestResourceGrantPrivilegeReadClusterDropped(t *testing.T) {
	utils.SetDefaultRegion("aws/us-east-1")
	r := require.New(t)

	in := map[string]interface{}{
		"role_name":    "joe",
		"privilege":    "USAGE",
		"cluster_name": "materialize",
	}
	d := schema.TestResourceDataRaw(t, GrantCluster().Schema, in)
	r.NotNil(d)

	d.SetId("aws/us-east-1:GRANT|CLUSTER|u99|u1|USAGE")

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		// Query Params
		pp := `WHERE mz_clusters.id = 'u99'`
		testhelpers.MockClusterScanNoRows(mock, pp)

		// Query Cluster Id
		cp := `WHERE mz_clusters.name = 'materialize'`
		testhelpers.MockClusterScanNoRows(mock, cp)

		if err := grantRead(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}

		if d.Id() != "" {
			t.Fatalf("unexpected id of %s", d.Id())
		}
	})
}

// A cluster id imported into another grant resource has no cluster_name to
// re-resolve from, which must not take the provider down
func TestResourceGrantPrivilegeReadClusterIdOnOtherResource(t *testing.T) {
	utils.SetDefaultRegion("aws/us-east-1")
	r := require.New(t)

	d := schema.TestResourceDataRaw(t, GrantDatabase().Schema, map[string]interface{}{})
	r.NotNil(d)

	d.SetId("aws/us-east-1:GRANT|CLUSTER|u99|u1|USAGE")

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		pp := `WHERE mz_clusters.id = 'u99'`
		testhelpers.MockClusterScanNoRows(mock, pp)

		if err := grantRead(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}

		r.Empty(d.Id(), "an unresolvable grant should be removed from state")
	})
}

// A grant that is no longer present on the object should leave state, otherwise
// the next plan sees no drift and the grant is never recreated
func TestResourceGrantPrivilegeReadRevoked(t *testing.T) {
	utils.SetDefaultRegion("aws/us-east-1")
	r := require.New(t)

	in := map[string]interface{}{
		"role_name":    "joe",
		"privilege":    "USAGE",
		"cluster_name": "materialize",
	}
	d := schema.TestResourceDataRaw(t, GrantCluster().Schema, in)
	r.NotNil(d)

	// u99 holds no privileges on the cluster
	d.SetId("aws/us-east-1:GRANT|CLUSTER|u1|u99|USAGE")

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		testhelpers.MockClusterScan(mock, `WHERE mz_clusters.id = 'u1'`)

		if err := grantRead(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}

		r.Empty(d.Id(), "a revoked grant should be removed from state")
	})
}

// The swapped-in cluster does not always carry the grant. Re-resolving must not
// hide that, or the grant is silently missing and no plan ever restores it
func TestResourceGrantPrivilegeReadClusterSwappedWithoutGrant(t *testing.T) {
	utils.SetDefaultRegion("aws/us-east-1")
	r := require.New(t)

	in := map[string]interface{}{
		"role_name":    "joe",
		"privilege":    "USAGE",
		"cluster_name": "materialize",
	}
	d := schema.TestResourceDataRaw(t, GrantCluster().Schema, in)
	r.NotNil(d)

	d.SetId("aws/us-east-1:GRANT|CLUSTER|u99|u77|USAGE")

	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		// The id in state was dropped by the swap
		testhelpers.MockClusterScanNoRows(mock, `WHERE mz_clusters.id = 'u99'`)

		// The name resolves to the new cluster, which holds no grant for u77
		testhelpers.MockClusterScan(mock, `WHERE mz_clusters.name = 'materialize'`)
		testhelpers.MockClusterScan(mock, `WHERE mz_clusters.id = 'u1'`)

		if err := grantRead(context.TODO(), d, db); err != nil {
			t.Fatal(err)
		}

		r.Empty(d.Id(), "a grant absent from the swapped-in cluster should be removed from state")
	})
}

func TestGrantImport(t *testing.T) {
	scoped := func(field, name string) map[string]interface{} {
		return map[string]interface{}{field: name, "schema_name": "schema", "database_name": "database"}
	}

	for _, tc := range []struct {
		id       string
		resource *schema.Resource
		scan     func(sqlmock.Sqlmock, string)
		catalog  string
		names    map[string]interface{}
	}{
		{"CLUSTER|u1|p|USAGE", GrantCluster(), testhelpers.MockClusterScan, "mz_clusters", map[string]interface{}{"cluster_name": "cluster"}},
		{"DATABASE|u1|u1|CREATE", GrantDatabase(), testhelpers.MockDatabaseScan, "mz_databases", map[string]interface{}{"database_name": "database"}},
		{"SCHEMA|u1|u1|USAGE", GrantSchema(), testhelpers.MockSchemaScan, "mz_schemas", map[string]interface{}{"schema_name": "schema", "database_name": "database"}},
		{"TABLE|u1|u8|SELECT", GrantTable(), testhelpers.MockTableScan, "mz_tables", scoped("table_name", "table")},
		{"VIEW|u1|u8|SELECT", GrantView(), testhelpers.MockViewScan, "mz_views", scoped("view_name", "view")},
		{"MATERIALIZED VIEW|u1|u8|SELECT", GrantMaterializedView(), testhelpers.MockMaterializeViewScan, "mz_materialized_views", scoped("materialized_view_name", "view")},
		{"SOURCE|u1|u8|SELECT", GrantSource(), testhelpers.MockSourceScan, "mz_sources", scoped("source_name", "source")},
		{"CONNECTION|u1|u1|USAGE", GrantConnection(), testhelpers.MockConnectionScan, "mz_connections", scoped("connection_name", "connection")},
		{"TYPE|u1|u1|USAGE", GrantType(), testhelpers.MockTypeScan, "mz_types", scoped("type_name", "type")},
		{"SECRET|u1|u1|USAGE", GrantSecret(), testhelpers.MockSecretScan, "mz_secrets", scoped("secret_name", "secret")},
	} {
		t.Run(tc.id, func(t *testing.T) {
			testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
				id := "aws/us-east-1:GRANT|" + tc.id
				r := tc.resource
				d := r.Data(nil)
				d.SetId(id)
				tc.scan(mock, "WHERE "+tc.catalog+".id = 'u1'")
				parts := strings.Split(tc.id, "|")
				cfg := tc.names
				cfg["privilege"] = parts[3]
				cfg["role_name"] = "PUBLIC"
				if parts[2] != "p" {
					testhelpers.MockRoleScan(mock, "WHERE mz_roles.id = '"+parts[2]+"'")
					cfg["role_name"] = "joe"
				}
				states, err := r.Importer.StateContext(t.Context(), d, db)
				require.NoError(t, err)
				require.Len(t, states, 1)
				imported := states[0].State()
				for field, value := range cfg {
					require.Equal(t, value, imported.Attributes[field], field)
				}

				tc.scan(mock, "WHERE "+tc.catalog+".id = 'u1'")
				state, diags := r.RefreshWithoutUpgrade(t.Context(), imported, db)
				require.Empty(t, diags)
				require.NotNil(t, state)
				require.Equal(t, id, state.ID)
				require.Equal(t, "aws/us-east-1", state.Attributes["region"])
				require.NoError(t, mock.ExpectationsWereMet())
				diff, err := r.Diff(t.Context(), state, terraform.NewResourceConfigRaw(cfg), nil)
				require.NoError(t, err)
				require.True(t, diff == nil || diff.Empty(), "unexpected diff after import: %v", diff)
			})
		})
	}
}

func TestGrantImportMissingPrivilege(t *testing.T) {
	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		r := GrantTable()
		d := r.Data(nil)
		d.SetId("aws/us-east-1:GRANT|TABLE|u1|u8|DELETE")
		testhelpers.MockTableScan(mock, "WHERE mz_tables.id = 'u1'")
		_, err := r.Importer.StateContext(t.Context(), d, db)
		require.ErrorContains(t, err, "DELETE")
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestGrantImportRejectsWrongObjectType(t *testing.T) {
	r := GrantSchema()
	d := r.Data(nil)
	d.SetId("aws/us-east-1:GRANT|DATABASE|u1|u1|USAGE")
	_, err := r.Importer.StateContext(t.Context(), d, nil)
	require.ErrorContains(t, err, "expected SCHEMA")
	require.ErrorContains(t, err, "DATABASE")
}

func TestGrantImportRejectsMalformedID(t *testing.T) {
	r := GrantTable()
	for _, id := range []string{
		"GRANT|TABLE|u1|u8",
		"GRANT|TABLE||u8|SELECT",
		"GRANT|TABLE|u1||SELECT",
		"GRANT|TABLE|u1|u8|",
		"aws/us-east-1:OTHER|TABLE|u1|u8|SELECT",
		":GRANT|TABLE|u1|u8|SELECT",
	} {
		d := r.Data(nil)
		d.SetId(id)
		_, err := r.Importer.StateContext(t.Context(), d, nil)
		require.ErrorContains(t, err, "invalid grant ID", id)
	}
}

func TestGrantRefreshUsesPrivilegeFromState(t *testing.T) {
	testhelpers.WithMockProviderMeta(t, func(db *utils.ProviderMeta, mock sqlmock.Sqlmock) {
		r := GrantTable()
		d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
			"table_name": "table", "database_name": "database", "schema_name": "schema",
			"role_name": "joe", "privilege": "SELECT",
		})
		id := "aws/us-east-1:GRANT|TABLE|u1|u8|"
		d.SetId(id)
		testhelpers.MockTableScan(mock, "WHERE mz_tables.id = 'u1'")
		require.Empty(t, r.ReadContext(t.Context(), d, db))
		require.Equal(t, id, d.Id())
		require.NoError(t, mock.ExpectationsWereMet())
	})
}
