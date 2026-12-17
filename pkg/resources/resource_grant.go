package resources

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/MaterializeInc/terraform-provider-materialize/pkg/materialize"
	"github.com/MaterializeInc/terraform-provider-materialize/pkg/utils"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"golang.org/x/exp/slices"
)

type GrantPrivilegeKey struct {
	objectType string
	objectId   string
	roleId     string
	privilege  string
}

func parsePrivilegeKey(id string) (GrantPrivilegeKey, error) {
	ie := strings.Split(id, "|")

	if len(ie) != 5 {
		return GrantPrivilegeKey{}, fmt.Errorf("%s cannot be parsed correctly", id)
	}

	return GrantPrivilegeKey{
		objectType: ie[1],
		objectId:   ie[2],
		roleId:     ie[3],
		privilege:  ie[4],
	}, nil
}

func grantRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	i := d.Id()

	metaDb, region, err := utils.GetDBClientFromMeta(meta, d)
	if err != nil {
		return diag.FromErr(err)
	}

	key, err := parsePrivilegeKey(i)
	if err != nil {
		log.Printf("[WARN] malformed privilege (%s), removing from state file", d.Id())
		d.SetId("")
		return nil
	}

	p, err := materialize.ScanPrivileges(metaDb, materialize.EntityType(key.objectType), key.objectId)
	if errors.Is(err, sql.ErrNoRows) && materialize.EntityType(key.objectType) == materialize.Cluster {
		// A swapped cluster leaves a dropped id in state, re-resolve it from the configured
		// name. cluster_name is absent when a cluster id was imported into another grant
		// resource, and then there is nothing to re-resolve from.
		clusterName, _ := d.Get("cluster_name").(string)
		if clusterName != "" {
			c, clusterErr := materialize.ScanCluster(metaDb, clusterName, true)
			if clusterErr != nil && !errors.Is(clusterErr, sql.ErrNoRows) {
				return diag.FromErr(clusterErr)
			}
			if clusterErr == nil {
				key.objectId = c.ClusterId.String
				ie := strings.Split(i, "|")
				ie[2] = key.objectId
				i = strings.Join(ie, "|")
				p, err = materialize.ScanPrivileges(metaDb, materialize.Cluster, key.objectId)
			}
		}
	}
	if errors.Is(err, sql.ErrNoRows) {
		log.Printf("[WARN] grant (%s) not found, removing from state file", d.Id())
		d.SetId("")
		return nil
	} else if err != nil {
		return diag.FromErr(err)
	}

	privilegeMap, err := materialize.MapGrantPrivileges(p)
	if err != nil {
		return diag.FromErr(err)
	}
	privilege := d.Get("privilege").(string)
	if !slices.Contains(privilegeMap[key.roleId], privilege) {
		log.Printf("[DEBUG] %s object does not contain privilege %s", i, privilege)
		// Remove id from state
		d.SetId("")
		return nil
	}

	d.SetId(utils.TransformIdWithRegion(string(region), i))
	return nil
}

func grantImport(objectType materialize.EntityType, nameField string) schema.StateContextFunc {
	return func(_ context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
		id := d.Id()
		if region, rest, ok := strings.Cut(id, ":"); ok && region != "" {
			id = rest
		}
		key, err := parsePrivilegeKey(id)
		if err != nil || !strings.HasPrefix(id, "GRANT|") || key.objectId == "" || key.roleId == "" || key.privilege == "" {
			return nil, fmt.Errorf("invalid grant ID %q", d.Id())
		}
		if materialize.EntityType(key.objectType) != objectType {
			return nil, fmt.Errorf("expected %s grant, got %s", objectType, key.objectType)
		}

		db, _, err := utils.GetDBClientFromMeta(meta, d)
		if err != nil {
			return nil, err
		}
		obj, err := materialize.ScanGrantObject(db, objectType, key.objectId)
		if err != nil {
			return nil, fmt.Errorf("looking up %s %s: %w", objectType, key.objectId, err)
		}
		privileges, err := materialize.MapGrantPrivileges(obj.Privileges)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(privileges[key.roleId], key.privilege) {
			return nil, fmt.Errorf("role %s does not have %s on %s %s", key.roleId, key.privilege, objectType, obj.Name)
		}
		role, err := materialize.RoleName(db, key.roleId)
		if err != nil {
			return nil, fmt.Errorf("looking up role %s: %w", key.roleId, err)
		}

		fields := map[string]string{"role_name": role, "privilege": key.privilege, nameField: obj.Name}
		if obj.SchemaName != "" {
			fields["schema_name"] = obj.SchemaName
		}
		if obj.DatabaseName != "" {
			fields["database_name"] = obj.DatabaseName
		}
		for field, value := range fields {
			if err := d.Set(field, value); err != nil {
				return nil, err
			}
		}
		return []*schema.ResourceData{d}, nil
	}
}
