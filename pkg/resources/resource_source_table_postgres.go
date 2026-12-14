package resources

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/MaterializeInc/terraform-provider-materialize/pkg/materialize"
	"github.com/MaterializeInc/terraform-provider-materialize/pkg/utils"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var sourceTablePostgresSchema = map[string]*schema.Schema{
	"name":               ObjectNameSchema("table", true, false),
	"schema_name":        SchemaNameSchema("table", false),
	"database_name":      DatabaseNameSchema("table", false),
	"qualified_sql_name": QualifiedNameSchema("table"),
	"source": IdentifierSchema(IdentifierSchemaParams{
		Elem:        "source",
		Description: "The source this table is created from.",
		Required:    true,
		ForceNew:    true,
	}),
	"upstream_name": {
		Type:        schema.TypeString,
		Required:    true,
		ForceNew:    true,
		Description: "The name of the table in the upstream database.",
	},
	"upstream_schema_name": {
		Type:        schema.TypeString,
		Optional:    true,
		ForceNew:    true,
		Description: "The schema of the table in the upstream database.",
	},
	"text_columns": {
		Description: "Columns to be decoded as text.",
		Type:        schema.TypeList,
		Elem:        &schema.Schema{Type: schema.TypeString},
		Optional:    true,
		ForceNew:    true,
	},
	"exclude_columns": {
		Description: "Exclude specific columns when reading data from PostgreSQL.",
		Type:        schema.TypeList,
		Elem:        &schema.Schema{Type: schema.TypeString},
		Optional:    true,
		ForceNew:    true,
	},
	"exclude_constraints": {
		Description: "Names of upstream `PRIMARY KEY` or `UNIQUE` constraints to leave out of the table, so they can later be dropped in PostgreSQL without stalling the source. `NOT NULL` constraints cannot be excluded by name; use `exclude_all_not_null_constraints`. Names are case sensitive. Requires Materialize v26.42 or later.",
		Type:        schema.TypeList,
		Elem:        &schema.Schema{Type: schema.TypeString},
		Optional:    true,
		ForceNew:    true,
	},
	"exclude_all_constraints": {
		Description: "Leave every upstream constraint out of the table. Cannot be combined with `exclude_constraints`. Requires Materialize v26.42 or later.",
		Type:        schema.TypeBool,
		Optional:    true,
		ForceNew:    true,
	},
	"exclude_all_not_null_constraints": {
		Description: "Ingest every column as nullable, so `NOT NULL` constraints can later be dropped in PostgreSQL without stalling the source. Primary key columns stay `NOT NULL` unless the primary key is also excluded. Columns in a `UNIQUE` constraint become nullable, so Materialize no longer uses that constraint as a key. Can be combined with `exclude_constraints`. Requires Materialize v26.47 or later.",
		Type:        schema.TypeBool,
		Optional:    true,
		ForceNew:    true,
	},
	"comment":        CommentSchema(false),
	"ownership_role": OwnershipRoleSchema(),
	"region":         RegionSchema(),
}

func SourceTablePostgres() *schema.Resource {
	return &schema.Resource{
		CreateContext: sourceTablePostgresCreate,
		ReadContext:   sourceTablePostgresRead,
		UpdateContext: sourceTablePostgresUpdate,
		DeleteContext: sourceTableDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		CustomizeDiff: sourceTablePostgresValidateExcludeConstraints,

		Schema: sourceTablePostgresSchema,
	}
}

// Materialize rejects the combination as well, but only at apply time. A
// ConflictsWith would also reject an explicit `exclude_all_constraints = false`
// next to a list, which a module driving the flag from a variable would hit.
func sourceTablePostgresValidateExcludeConstraints(ctx context.Context, d *schema.ResourceDiff, meta interface{}) error {
	if !d.NewValueKnown("exclude_all_constraints") || !d.NewValueKnown("exclude_constraints") {
		return nil
	}
	if d.Get("exclude_all_constraints").(bool) && len(d.Get("exclude_constraints").([]interface{})) > 0 {
		return fmt.Errorf("exclude_all_constraints cannot be combined with exclude_constraints")
	}
	return nil
}

func sourceTablePostgresCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	tableName := d.Get("name").(string)
	schemaName := d.Get("schema_name").(string)
	databaseName := d.Get("database_name").(string)

	metaDb, region, err := utils.GetDBClientFromMeta(meta, d)
	if err != nil {
		return diag.FromErr(err)
	}

	o := materialize.MaterializeObject{ObjectType: materialize.Table, Name: tableName, SchemaName: schemaName, DatabaseName: databaseName}
	b := materialize.NewSourceTablePostgresBuilder(metaDb, o)

	source := materialize.GetIdentifierSchemaStruct(d.Get("source"))
	b.Source(source)

	b.UpstreamName(d.Get("upstream_name").(string))

	if v, ok := d.GetOk("upstream_schema_name"); ok {
		b.UpstreamSchemaName(v.(string))
	}

	if v, ok := d.GetOk("text_columns"); ok {
		textColumns, err := materialize.GetSliceValueString("text_columns", v.([]interface{}))
		if err != nil {
			return diag.FromErr(err)
		}
		b.TextColumns(textColumns)
	}

	if v, ok := d.GetOk("exclude_columns"); ok && len(v.([]interface{})) > 0 {
		columns, err := materialize.GetSliceValueString("exclude_columns", v.([]interface{}))
		if err != nil {
			return diag.FromErr(err)
		}
		b.ExcludeColumns(columns)
	}

	if v, ok := d.GetOk("exclude_constraints"); ok && len(v.([]interface{})) > 0 {
		constraints, err := materialize.GetSliceValueString("exclude_constraints", v.([]interface{}))
		if err != nil {
			return diag.FromErr(err)
		}
		b.ExcludeConstraints(constraints)
	}

	if v, ok := d.GetOk("exclude_all_constraints"); ok {
		b.ExcludeAllConstraints(v.(bool))
	}

	if v, ok := d.GetOk("exclude_all_not_null_constraints"); ok {
		b.ExcludeAllNotNullConstraints(v.(bool))
	}

	if err := b.Create(); err != nil {
		return diag.FromErr(err)
	}

	// Handle ownership
	if v, ok := d.GetOk("ownership_role"); ok {
		ownership := materialize.NewOwnershipBuilder(metaDb, o)
		if err := ownership.Alter(v.(string)); err != nil {
			return rollbackCreate(b, o, "ownership", err)
		}
	}

	// Handle comments
	if v, ok := d.GetOk("comment"); ok {
		comment := materialize.NewCommentBuilder(metaDb, o)
		if err := comment.Object(v.(string)); err != nil {
			return rollbackCreate(b, o, "comment", err)
		}
	}

	i, err := materialize.SourceTablePostgresId(metaDb, o)
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(utils.TransformIdWithRegion(string(region), i))

	return sourceTablePostgresRead(ctx, d, meta)
}

func sourceTablePostgresUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	tableName := d.Get("name").(string)
	schemaName := d.Get("schema_name").(string)
	databaseName := d.Get("database_name").(string)

	metaDb, _, err := utils.GetDBClientFromMeta(meta, d)
	if err != nil {
		return diag.FromErr(err)
	}

	o := materialize.MaterializeObject{ObjectType: materialize.Table, Name: tableName, SchemaName: schemaName, DatabaseName: databaseName}

	if d.HasChange("name") {
		oldName, newName := d.GetChange("name")
		o := materialize.MaterializeObject{ObjectType: materialize.Table, Name: oldName.(string), SchemaName: schemaName, DatabaseName: databaseName}
		b := materialize.NewSourceTableBuilder(metaDb, o)
		if err := b.Rename(newName.(string)); err != nil {
			return diag.FromErr(err)
		}
	}

	if d.HasChange("ownership_role") {
		_, newRole := d.GetChange("ownership_role")
		b := materialize.NewOwnershipBuilder(metaDb, o)

		if err := b.Alter(newRole.(string)); err != nil {
			return diag.FromErr(err)
		}
	}

	if d.HasChange("comment") {
		_, newComment := d.GetChange("comment")
		b := materialize.NewCommentBuilder(metaDb, o)

		if err := b.Object(newComment.(string)); err != nil {
			return diag.FromErr(err)
		}
	}

	return sourceTablePostgresRead(ctx, d, meta)
}

func sourceTablePostgresRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	i := d.Id()

	metaDb, region, err := utils.GetDBClientFromMeta(meta, d)
	if err != nil {
		return diag.FromErr(err)
	}

	t, err := materialize.ScanSourceTablePostgres(metaDb, utils.ExtractId(i))
	if errors.Is(err, sql.ErrNoRows) {
		d.SetId("")
		return nil
	} else if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(utils.TransformIdWithRegion(string(region), i))

	if err := d.Set("name", t.TableName.String); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("schema_name", t.SchemaName.String); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("database_name", t.DatabaseName.String); err != nil {
		return diag.FromErr(err)
	}

	source := []interface{}{
		map[string]interface{}{
			"name":          t.SourceName.String,
			"schema_name":   t.SourceSchemaName.String,
			"database_name": t.SourceDatabaseName.String,
		},
	}
	if err := d.Set("source", source); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("upstream_name", t.UpstreamName.String); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("upstream_schema_name", t.UpstreamSchemaName.String); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("ownership_role", t.OwnerName.String); err != nil {
		return diag.FromErr(err)
	}

	if err := d.Set("comment", t.Comment.String); err != nil {
		return diag.FromErr(err)
	}

	return nil
}
