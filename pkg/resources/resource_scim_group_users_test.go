package resources

import (
	"context"
	"net/http"
	"testing"

	"github.com/MaterializeInc/terraform-provider-materialize/pkg/clients"
	"github.com/MaterializeInc/terraform-provider-materialize/pkg/testhelpers"
	"github.com/MaterializeInc/terraform-provider-materialize/pkg/utils"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
)

func TestScimGroupUsersCreate(t *testing.T) {
	r := require.New(t)

	in := map[string]interface{}{
		"group_id": "test-group-id",
		"users":    []interface{}{"user1", "user2"},
	}
	d := schema.TestResourceDataRaw(t, ScimGroupUsersSchema, in)
	r.NotNil(d)

	testhelpers.WithMockFronteggServer(t, func(serverURL string) {
		client := &clients.FronteggClient{
			Endpoint:   serverURL,
			HTTPClient: &http.Client{},
		}

		providerMeta := &utils.ProviderMeta{
			Frontegg: client,
		}

		if err := scimGroupUsersCreate(context.TODO(), d, providerMeta); err != nil {
			t.Fatal(err)
		}

		// Assertions to check the state after create
		r.Equal("test-group-id", d.Id())
	})
}

func TestScimGroupUsersRead(t *testing.T) {
	r := require.New(t)

	testhelpers.WithMockFronteggServer(t, func(serverURL string) {
		client := &clients.FronteggClient{
			Endpoint:   serverURL,
			HTTPClient: &http.Client{},
		}

		providerMeta := &utils.ProviderMeta{
			Frontegg: client,
		}

		d := schema.TestResourceDataRaw(t, ScimGroupUsersSchema, nil)
		d.SetId("mock-group-id")

		if err := scimGroupUsersRead(context.TODO(), d, providerMeta); err != nil {
			t.Fatal(err)
		}

		r.Equal("mock-group-id", d.Id())
	})
}

func TestScimGroupUsersUpdate(t *testing.T) {

	testhelpers.WithMockFronteggServer(t, func(serverURL string) {
		client := &clients.FronteggClient{
			Endpoint:   serverURL,
			HTTPClient: &http.Client{},
		}

		providerMeta := &utils.ProviderMeta{
			Frontegg: client,
		}

		d := schema.TestResourceDataRaw(t, ScimGroupUsersSchema, nil)
		d.SetId("mock-group-id")
		d.Set("users", []interface{}{"user1", "user2"})

		if err := scimGroupUsersUpdate(context.TODO(), d, providerMeta); err != nil {
			t.Fatal(err)
		}

		// Assertions to check the state after update
	})
}

func TestScimGroupUsersDelete(t *testing.T) {
	r := require.New(t)

	testhelpers.WithMockFronteggServer(t, func(serverURL string) {
		client := &clients.FronteggClient{
			Endpoint:   serverURL,
			HTTPClient: &http.Client{},
		}

		providerMeta := &utils.ProviderMeta{
			Frontegg: client,
		}

		d := schema.TestResourceDataRaw(t, ScimGroupUsersSchema, nil)
		d.SetId("mock-group-id")
		d.Set("users", []interface{}{"user1", "user2"})

		if err := scimGroupUsersDelete(context.TODO(), d, providerMeta); err != nil {
			t.Fatal(err)
		}

		// Assertions to check the state after delete
		r.Empty(d.Id())
	})
}

func scimGroupUsersData(t *testing.T) *schema.ResourceData {
	d := schema.TestResourceDataRaw(t, ScimGroupUsersSchema, map[string]interface{}{
		"group_id": "gone-group",
		"users":    []interface{}{"u1"},
	})
	d.SetId("gone-group")
	return d
}

func TestScimGroupUsersReadGoneRemovesFromState(t *testing.T) {
	r := require.New(t)
	srv := fronteggStatusServer(http.StatusNotFound)
	defer srv.Close()

	d := scimGroupUsersData(t)
	r.False(scimGroupUsersRead(context.TODO(), d, fronteggMeta(srv)).HasError())
	r.Empty(d.Id())
}

func TestScimGroupUsersReadErrorKeepsState(t *testing.T) {
	r := require.New(t)
	srv := fronteggStatusServer(http.StatusInternalServerError)
	defer srv.Close()

	d := scimGroupUsersData(t)
	r.True(scimGroupUsersRead(context.TODO(), d, fronteggMeta(srv)).HasError())
	r.Equal("gone-group", d.Id())
}

func TestScimGroupUsersUpdateGoneReportsMissingGroup(t *testing.T) {
	r := require.New(t)
	srv := fronteggStatusServer(http.StatusNotFound)
	defer srv.Close()

	d := scimGroupUsersData(t)
	diags := scimGroupUsersUpdate(context.TODO(), d, fronteggMeta(srv))
	r.True(diags.HasError())
	r.Contains(diags[0].Summary, "does not exist")
	r.Empty(d.Id())
}

func TestScimGroupUsersDeleteGoneSucceeds(t *testing.T) {
	r := require.New(t)
	srv := fronteggStatusServer(http.StatusNotFound)
	defer srv.Close()

	d := scimGroupUsersData(t)
	r.False(scimGroupUsersDelete(context.TODO(), d, fronteggMeta(srv)).HasError())
	r.Empty(d.Id())
}

func TestScimGroupUsersReplacement(t *testing.T) {
	r := SCIM2GroupUsers()
	d := schema.TestResourceDataRaw(t, r.Schema, map[string]interface{}{
		"group_id": "group-a", "users": []interface{}{"user1"},
	})
	d.SetId("group-a")

	for _, tc := range []struct {
		group, user string
		replace     bool
	}{
		{"group-b", "user1", true},
		{"group-a", "user2", false},
	} {
		cfg := terraform.NewResourceConfigRaw(map[string]interface{}{
			"group_id": tc.group, "users": []interface{}{tc.user},
		})
		diff, err := r.Diff(t.Context(), d.State(), cfg, nil)
		require.NoError(t, err)
		require.NotNil(t, diff)
		require.False(t, diff.Empty())
		require.Equal(t, tc.replace, diff.RequiresNew(), "group %s, user %s", tc.group, tc.user)
	}
}
