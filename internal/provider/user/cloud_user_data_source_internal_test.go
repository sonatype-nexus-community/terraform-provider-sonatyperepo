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

package user

import (
	"context"
	"errors"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	tfschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"terraform-provider-sonatyperepo/internal/provider/common"
	"terraform-provider-sonatyperepo/internal/provider/model"

	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

// fullCloudUser is a user with every field that Sonatype Nexus Repository Cloud reports.
func fullCloudUser() *sonatyperepo.ApiUser {
	user := existingCloudUser()
	firstName, lastName, emailAddress, readOnly := "Jane", "Doe", testCloudUserId, false
	user.FirstName = &firstName
	user.LastName = &lastName
	user.EmailAddress = &emailAddress
	user.ReadOnly = &readOnly
	user.Roles = []string{"nx-anonymous", "example-role"}
	user.ExternalRoles = []string{"external-role"}
	return user
}

func dataSourceSchema(t *testing.T, d datasource.DataSource) tfschema.Schema {
	t.Helper()
	resp := &datasource.SchemaResponse{}
	d.Schema(context.Background(), datasource.SchemaRequest{}, resp)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	return resp.Schema
}

func nullDataSourceState(s tfschema.Schema) tfsdk.State {
	return tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(context.Background()), nil)}
}

// cloudUserConfig returns the configuration of the sonatyperepo_cloud_user data source for realm and userId.
func cloudUserConfig(t *testing.T, s tfschema.Schema, realm, userId string) tfsdk.Config {
	t.Helper()
	state := nullDataSourceState(s)
	diags := state.Set(context.Background(), &model.CloudUserModel{
		Realm:     types.StringValue(realm),
		UserModel: model.UserModel{BaseUserModel: model.BaseUserModel{UserId: types.StringValue(userId)}},
	})
	require.False(t, diags.HasError(), "%v", diags)
	return tfsdk.Config{Schema: s, Raw: state.Raw}
}

func TestCloudUserDataSourceRead(t *testing.T) {
	tests := []struct {
		name          string
		cloud         bool
		service       *fakeCloudUserService
		expectCalls   []string
		expectSummary string
		expectDetail  string
	}{
		{
			name:        "an existing user",
			cloud:       true,
			service:     &fakeCloudUserService{user: fullCloudUser()},
			expectCalls: []string{"GetUser OAuth2Realm jane.doe@example.com"},
		},
		{
			name:          "a user who has not signed in yet",
			cloud:         true,
			service:       &fakeCloudUserService{},
			expectCalls:   []string{"GetUser OAuth2Realm jane.doe@example.com"},
			expectSummary: cloudUserNotFoundSummary,
			expectDetail: `No user "jane.doe@example.com" was found in realm "OAuth2Realm". Users are invited outside Terraform, through the ` +
				"Sonatype Nexus Repository Cloud UI or API, and the user must have signed in at least once before Terraform can read them.",
		},
		{
			name:          "the users API fails",
			cloud:         true,
			service:       &fakeCloudUserService{userErr: errors.New("boom")},
			expectCalls:   []string{"GetUser OAuth2Realm jane.doe@example.com"},
			expectSummary: "Unable to read Sonatype Nexus Repository Cloud user",
		},
		{
			name:          "outside Cloud mode",
			service:       &fakeCloudUserService{user: fullCloudUser()},
			expectSummary: common.CLOUD_ONLY_SUMMARY,
			expectDetail:  common.CloudOnlyMessage(cloudUserTypeName),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := &cloudUserDataSource{}
			d.CloudMode = tc.cloud
			d.Services = common.Services{CloudUsers: tc.service}
			s := dataSourceSchema(t, d)
			resp := &datasource.ReadResponse{State: nullDataSourceState(s)}

			d.Read(context.Background(), datasource.ReadRequest{Config: cloudUserConfig(t, s, testCloudRealm, testCloudUserId)}, resp)

			assert.Equal(t, tc.expectCalls, tc.service.calls)
			if tc.expectSummary != "" {
				require.Equal(t, 1, resp.Diagnostics.ErrorsCount(), "%v", resp.Diagnostics)
				assert.Equal(t, tc.expectSummary, resp.Diagnostics[0].Summary())
				if tc.expectDetail != "" {
					assert.Equal(t, tc.expectDetail, resp.Diagnostics[0].Detail())
				}
				return
			}
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)

			var state model.CloudUserModel
			require.False(t, resp.State.Get(context.Background(), &state).HasError())
			assert.Equal(t, testCloudRealm, state.Realm.ValueString())
			assert.Equal(t, testCloudUserId, state.UserId.ValueString())
			assert.Equal(t, "Jane", state.FirstName.ValueString())
			assert.Equal(t, "Doe", state.LastName.ValueString())
			assert.Equal(t, testCloudUserId, state.EmailAddress.ValueString())
			assert.Equal(t, common.CLOUD_USER_SOURCE_OAUTH2, state.Source.ValueString())
			assert.Equal(t, "active", state.Status.ValueString())
			assert.False(t, state.ReadOnly.ValueBool())
			assert.Equal(t, roleValues("nx-anonymous", "example-role"), state.Roles)
			assert.Equal(t, roleValues("external-role"), state.ExternalRoles)
		})
	}
}

// TestCloudUserDataSourcesCloudUsersUnavailable checks that both data sources fail clearly, rather than panicking,
// in Cloud mode when the provider has no Cloud users service.
func TestCloudUserDataSourcesCloudUsersUnavailable(t *testing.T) {
	services := common.NewServices(common.SystemVersion{Major: 3, Minor: 98}, nil, nil, nil)

	tests := map[string]struct {
		typeName string
		read     func(t *testing.T) diag.Diagnostics
	}{
		cloudUserTypeName: {
			typeName: cloudUserTypeName,
			read: func(t *testing.T) diag.Diagnostics {
				d := &cloudUserDataSource{}
				d.CloudMode = true
				d.Services = services
				s := dataSourceSchema(t, d)
				resp := &datasource.ReadResponse{State: nullDataSourceState(s)}
				d.Read(context.Background(), datasource.ReadRequest{Config: cloudUserConfig(t, s, testCloudRealm, testCloudUserId)}, resp)
				return resp.Diagnostics
			},
		},
		cloudUsersTypeName: {
			typeName: cloudUsersTypeName,
			read: func(t *testing.T) diag.Diagnostics {
				d := &cloudUsersDataSource{}
				d.CloudMode = true
				d.Services = services
				s := dataSourceSchema(t, d)
				resp := &datasource.ReadResponse{State: nullDataSourceState(s)}
				d.Read(context.Background(), datasource.ReadRequest{Config: tfsdk.Config{Schema: s, Raw: nullDataSourceState(s).Raw}}, resp)
				return resp.Diagnostics
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var diags diag.Diagnostics
			require.NotPanics(t, func() { diags = tc.read(t) })

			require.Equal(t, 1, diags.ErrorsCount(), "%v", diags)
			assert.Equal(t, common.CLOUD_NOT_YET_AVAILABLE_SUMMARY, diags[0].Summary())
			assert.Equal(t, common.CloudNotYetAvailableMessage(tc.typeName), diags[0].Detail())
		})
	}
}

func TestCloudUsersDataSourceRead(t *testing.T) {
	tests := []struct {
		name          string
		cloud         bool
		service       *fakeCloudUserService
		expectCalls   []string
		expectUserIds []string
		expectSummary string
	}{
		{
			name:          "every user",
			cloud:         true,
			service:       &fakeCloudUserService{users: []sonatyperepo.ApiUser{*fullCloudUser(), *existingCloudUser()}},
			expectCalls:   []string{"ListUsers"},
			expectUserIds: []string{testCloudUserId, testCloudUserId},
		},
		{
			name:          "no users is an empty list",
			cloud:         true,
			service:       &fakeCloudUserService{},
			expectCalls:   []string{"ListUsers"},
			expectUserIds: []string{},
		},
		{
			name:          "the users API fails",
			cloud:         true,
			service:       &fakeCloudUserService{userErr: errors.New("boom")},
			expectCalls:   []string{"ListUsers"},
			expectSummary: "Unable to list Sonatype Nexus Repository Cloud users",
		},
		{
			name:          "outside Cloud mode",
			service:       &fakeCloudUserService{users: []sonatyperepo.ApiUser{*fullCloudUser()}},
			expectSummary: common.CLOUD_ONLY_SUMMARY,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := &cloudUsersDataSource{}
			d.CloudMode = tc.cloud
			d.Services = common.Services{CloudUsers: tc.service}
			s := dataSourceSchema(t, d)
			resp := &datasource.ReadResponse{State: nullDataSourceState(s)}

			d.Read(context.Background(), datasource.ReadRequest{Config: tfsdk.Config{Schema: s, Raw: nullDataSourceState(s).Raw}}, resp)

			assert.Equal(t, tc.expectCalls, tc.service.calls)
			if tc.expectSummary != "" {
				require.Equal(t, 1, resp.Diagnostics.ErrorsCount(), "%v", resp.Diagnostics)
				assert.Equal(t, tc.expectSummary, resp.Diagnostics[0].Summary())
				return
			}
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)

			var state model.UsersModel
			require.False(t, resp.State.Get(context.Background(), &state).HasError())
			require.NotNil(t, state.Users, "no users is an empty list, not null")
			userIds := make([]string, 0, len(state.Users))
			for _, user := range state.Users {
				userIds = append(userIds, user.UserId.ValueString())
			}
			assert.Equal(t, tc.expectUserIds, userIds)
			if len(state.Users) == 2 {
				assert.Equal(t, "Jane", state.Users[0].FirstName.ValueString())
				assert.Equal(t, roleValues("external-role"), state.Users[0].ExternalRoles)
				assert.True(t, state.Users[1].FirstName.IsNull(), "a field the API does not return stays null")
			}
		})
	}
}
