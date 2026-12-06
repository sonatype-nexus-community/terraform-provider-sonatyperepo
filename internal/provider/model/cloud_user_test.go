/*
 * Copyright (c) 2019-present Sonatype, Inc.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package model_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"terraform-provider-sonatyperepo/internal/provider/model"

	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

func TestCloudUserRolesModelRolesToApi(t *testing.T) {
	tests := []struct {
		name   string
		roles  []types.String
		expect []string
	}{
		{name: "no roles are sent as an empty list", roles: nil, expect: []string{}},
		{name: "an empty set is sent as an empty list", roles: []types.String{}, expect: []string{}},
		{name: "roles", roles: []types.String{types.StringValue("nx-anonymous"), types.StringValue("example-role")}, expect: []string{"nx-anonymous", "example-role"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := model.CloudUserRolesModel{Roles: tc.roles}

			roles := m.RolesToApi()

			require.NotNil(t, roles)
			assert.Equal(t, tc.expect, roles)
		})
	}
}

func TestCloudUserRolesModelMapRolesFromApi(t *testing.T) {
	tests := []struct {
		name   string
		roles  []string
		expect []types.String
	}{
		{name: "no roles are an empty set, not null", roles: nil, expect: []types.String{}},
		{name: "roles", roles: []string{"nx-anonymous", "example-role"}, expect: []types.String{types.StringValue("nx-anonymous"), types.StringValue("example-role")}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := model.CloudUserRolesModel{
				Realm:  types.StringValue("OAuth2Realm"),
				UserId: types.StringValue("jane.doe@example.com"),
				Roles:  []types.String{types.StringValue("replaced")},
			}

			m.MapRolesFromApi(tc.roles)

			require.NotNil(t, m.Roles)
			assert.Equal(t, tc.expect, m.Roles)
			assert.Equal(t, "OAuth2Realm", m.Realm.ValueString(), "the realm is not reported by the user roles API")
			assert.Equal(t, "jane.doe@example.com", m.UserId.ValueString())
		})
	}
}

func TestCloudUserModelMapFromApi(t *testing.T) {
	readOnly := false

	t.Run("every field", func(t *testing.T) {
		m := model.CloudUserModel{Realm: types.StringValue("OAuth2Realm")}

		m.MapFromApi(&sonatyperepo.ApiUser{
			UserId:        strPtr("jane.doe@example.com"),
			FirstName:     strPtr("Jane"),
			LastName:      strPtr("Doe"),
			EmailAddress:  strPtr("jane.doe@example.com"),
			Source:        strPtr("OAuth2"),
			Status:        "active",
			ReadOnly:      &readOnly,
			Roles:         []string{"nx-anonymous"},
			ExternalRoles: []string{"external-role"},
		})

		assert.Equal(t, "OAuth2Realm", m.Realm.ValueString(), "the realm is not reported by the users API")
		assert.Equal(t, "jane.doe@example.com", m.UserId.ValueString())
		assert.Equal(t, "Jane", m.FirstName.ValueString())
		assert.Equal(t, "Doe", m.LastName.ValueString())
		assert.Equal(t, "jane.doe@example.com", m.EmailAddress.ValueString())
		assert.Equal(t, "OAuth2", m.Source.ValueString())
		assert.Equal(t, "active", m.Status.ValueString())
		assert.False(t, m.ReadOnly.ValueBool())
		assert.Equal(t, []types.String{types.StringValue("nx-anonymous")}, m.Roles)
		assert.Equal(t, []types.String{types.StringValue("external-role")}, m.ExternalRoles)
	})

	t.Run("fields the API does not return stay null", func(t *testing.T) {
		m := model.CloudUserModel{Realm: types.StringValue("OAuth2Realm")}

		m.MapFromApi(&sonatyperepo.ApiUser{UserId: strPtr("jane.doe@example.com"), Source: strPtr("OAuth2"), Status: "active"})

		assert.True(t, m.EmailAddress.IsNull())
		assert.True(t, m.FirstName.IsNull())
		assert.True(t, m.LastName.IsNull())
		assert.True(t, m.ReadOnly.IsNull())
		assert.Equal(t, []types.String{}, m.Roles, "no roles are an empty set, not null")
		assert.Equal(t, []types.String{}, m.ExternalRoles)
	})
}
