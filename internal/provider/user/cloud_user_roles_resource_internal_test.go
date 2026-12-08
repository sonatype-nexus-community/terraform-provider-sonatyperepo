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
	"fmt"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	tfschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"terraform-provider-sonatyperepo/internal/provider/common"
	"terraform-provider-sonatyperepo/internal/provider/model"

	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

const (
	testCloudRealm  = common.CLOUD_USER_REALM_OAUTH2
	testCloudUserId = "jane.doe@example.com"

	// signedInAtLeastOnce is the explanation every missing-user error must give.
	signedInAtLeastOnce = "the user must have signed in at least once before Terraform can manage their roles"
)

// fakeCloudUserService is a CloudUserService that records every call. GetUser returns user, the role calls answer
// with rolesStatus (200 when zero) and, on success, the roles the user has afterwards, and the status calls answer
// with statusStatus (success when zero) and, on success, the status the user has afterwards.
type fakeCloudUserService struct {
	user         *sonatyperepo.ApiUser
	users        []sonatyperepo.ApiUser
	userErr      error
	roles        []string
	rolesStatus  int
	status       string
	statusStatus int
	calls        []string
}

var _ common.CloudUserService = &fakeCloudUserService{}

func (f *fakeCloudUserService) response(status int) *http.Response {
	return &http.Response{StatusCode: status, Status: fmt.Sprintf("%d %s", status, http.StatusText(status))}
}

func (f *fakeCloudUserService) ListUsers(_ context.Context) ([]sonatyperepo.ApiUser, *http.Response, error) {
	f.calls = append(f.calls, "ListUsers")
	if f.userErr != nil {
		return nil, f.response(http.StatusInternalServerError), f.userErr
	}
	return f.users, f.response(http.StatusOK), nil
}

func (f *fakeCloudUserService) GetUser(_ context.Context, realm string, userId string) (*sonatyperepo.ApiUser, *http.Response, error) {
	f.calls = append(f.calls, fmt.Sprintf("GetUser %s %s", realm, userId))
	if f.userErr != nil {
		return nil, f.response(http.StatusInternalServerError), f.userErr
	}
	return f.user, f.response(http.StatusOK), nil
}

func (f *fakeCloudUserService) DeleteUser(_ context.Context, realm string, userId string) (*http.Response, error) {
	f.calls = append(f.calls, fmt.Sprintf("DeleteUser %s %s", realm, userId))
	return f.response(http.StatusNoContent), nil
}

func (f *fakeCloudUserService) GetRoles(_ context.Context, userId string) ([]string, *http.Response, error) {
	f.calls = append(f.calls, "GetRoles "+userId)
	return f.rolesResult()
}

func (f *fakeCloudUserService) ReplaceRoles(_ context.Context, userId string, roles []string) ([]string, *http.Response, error) {
	f.calls = append(f.calls, fmt.Sprintf("ReplaceRoles %s %q", userId, roles))
	if roles == nil {
		f.calls = append(f.calls, "ReplaceRoles was given nil roles")
	}
	if f.rolesStatus == 0 || f.rolesStatus == http.StatusOK {
		f.roles = roles
	}
	return f.rolesResult()
}

func (f *fakeCloudUserService) AddRoles(_ context.Context, userId string, roles []string) ([]string, *http.Response, error) {
	f.calls = append(f.calls, fmt.Sprintf("AddRoles %s %q", userId, roles))
	return f.rolesResult()
}

func (f *fakeCloudUserService) RemoveRoles(_ context.Context, userId string, roles []string) ([]string, *http.Response, error) {
	f.calls = append(f.calls, fmt.Sprintf("RemoveRoles %s %q", userId, roles))
	return f.rolesResult()
}

func (f *fakeCloudUserService) GetStatus(_ context.Context, userId string) (string, *http.Response, error) {
	f.calls = append(f.calls, "GetStatus "+userId)
	if f.statusStatus != 0 && f.statusStatus != http.StatusOK {
		return "", f.response(f.statusStatus), errors.New(http.StatusText(f.statusStatus))
	}
	return f.status, f.response(http.StatusOK), nil
}

func (f *fakeCloudUserService) UpdateStatus(_ context.Context, userId string, status string) (*http.Response, error) {
	f.calls = append(f.calls, fmt.Sprintf("UpdateStatus %s %s", userId, status))
	if f.statusStatus != 0 && f.statusStatus != http.StatusNoContent {
		return f.response(f.statusStatus), errors.New(http.StatusText(f.statusStatus))
	}
	f.status = status
	return f.response(http.StatusNoContent), nil
}

func (f *fakeCloudUserService) rolesResult() ([]string, *http.Response, error) {
	if f.rolesStatus != 0 && f.rolesStatus != http.StatusOK {
		return nil, f.response(f.rolesStatus), errors.New(http.StatusText(f.rolesStatus))
	}
	return f.roles, f.response(http.StatusOK), nil
}

// existingCloudUser is a user that Sonatype Nexus Repository Cloud reports.
func existingCloudUser() *sonatyperepo.ApiUser {
	userId, source := testCloudUserId, common.CLOUD_USER_SOURCE_OAUTH2
	return &sonatyperepo.ApiUser{UserId: &userId, Source: &source, Status: "active"}
}

func newTestCloudUserRolesResource(cloud bool, service *fakeCloudUserService) *cloudUserRolesResource {
	r := &cloudUserRolesResource{}
	r.CloudMode = cloud
	r.Services = common.Services{CloudUsers: service}
	return r
}

func cloudUserRolesSchema(t *testing.T) tfschema.Schema {
	t.Helper()
	resp := &resource.SchemaResponse{}
	NewCloudUserRolesResource().Schema(context.Background(), resource.SchemaRequest{}, resp)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	return resp.Schema
}

// cloudUserRolesValue returns the resource object for m.
func cloudUserRolesValue(t *testing.T, s tfschema.Schema, m model.CloudUserRolesModel) tftypes.Value {
	t.Helper()
	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(context.Background()), nil)}
	diags := state.Set(context.Background(), &m)
	require.False(t, diags.HasError(), "%v", diags)
	return state.Raw
}

func nullCloudUserRolesState(s tfschema.Schema) tfsdk.State {
	return tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(context.Background()), nil)}
}

// cloudUserRolesModel returns the model of the user's roles, with the status not managed and last_updated unknown
// as in a plan.
func cloudUserRolesModel(roles ...string) model.CloudUserRolesModel {
	m := model.CloudUserRolesModel{
		Realm:       types.StringValue(testCloudRealm),
		UserId:      types.StringValue(testCloudUserId),
		Status:      types.StringNull(),
		LastUpdated: types.StringUnknown(),
	}
	m.MapRolesFromApi(roles)
	return m
}

// withStatus returns m with the status managed and set to status.
func withStatus(m model.CloudUserRolesModel, status string) model.CloudUserRolesModel {
	m.Status = types.StringValue(status)
	return m
}

func stateModel(t *testing.T, state tfsdk.State) model.CloudUserRolesModel {
	t.Helper()
	var m model.CloudUserRolesModel
	diags := state.Get(context.Background(), &m)
	require.False(t, diags.HasError(), "%v", diags)
	return m
}

func roleValues(roles ...string) []types.String {
	values := make([]types.String, 0, len(roles))
	for _, r := range roles {
		values = append(values, types.StringValue(r))
	}
	return values
}

// assertCloudUserNotFound checks that diags holds exactly the missing-user error.
func assertCloudUserNotFound(t *testing.T, diags diag.Diagnostics) {
	t.Helper()
	require.Equal(t, 1, diags.ErrorsCount(), "%v", diags)
	assert.Equal(t, cloudUserNotFoundSummary, diags[0].Summary())
	assert.Contains(t, diags[0].Detail(), signedInAtLeastOnce)
	assert.Contains(t, diags[0].Detail(), `No user "jane.doe@example.com" was found in realm "OAuth2Realm"`)
}

func TestCloudUserNotFoundDetail(t *testing.T) {
	assert.Equal(t,
		`No user "jane.doe@example.com" was found in realm "OAuth2Realm". Users are invited outside Terraform, through the Sonatype Nexus Repository Cloud UI or API, `+
			`and the user must have signed in at least once before Terraform can manage their roles. If the user has been deleted, `+
			"remove this resource from the configuration and from the Terraform state (for example with `terraform state rm`).",
		cloudUserNotFoundDetail(testCloudRealm, testCloudUserId),
	)
}

// TestCloudUserRolesResourceSchema pins the parts of the schema that state the role semantics.
func TestCloudUserRolesResourceSchema(t *testing.T) {
	s := cloudUserRolesSchema(t)

	assert.Contains(t, s.MarkdownDescription, "~> **Authoritative.** `roles` is the complete set of roles of the user.")
	assert.Contains(t, s.MarkdownDescription, "removes every role from the user, but does not delete the user")
	assert.Contains(t, s.MarkdownDescription, "must have signed in at least once before Terraform can find them or manage their roles")
	assert.Contains(t, s.MarkdownDescription, "It leaves the status of the user unchanged.")
	assert.NotContains(t, s.MarkdownDescription, "cannot be created")

	status, ok := s.Attributes["status"].(tfschema.StringAttribute)
	require.True(t, ok, "status is a string")
	assert.True(t, status.Optional)
	assert.False(t, status.Computed, "a status that is not configured is not tracked")
	assert.Contains(t, status.MarkdownDescription, "one of `active`, `locked`, `disabled`")
	assert.Len(t, status.Validators, 1, "status is validated against the statuses that can be set")

	roles, ok := s.Attributes["roles"].(tfschema.SetAttribute)
	require.True(t, ok, "roles is a set")
	assert.True(t, roles.Required)
	assert.Equal(t, types.StringType, roles.ElementType)
	assert.Contains(t, roles.MarkdownDescription, "This set is authoritative")

	for _, name := range []string{"realm", "user_id"} {
		attribute, ok := s.Attributes[name].(tfschema.StringAttribute)
		require.True(t, ok, name)
		assert.True(t, attribute.Required, name)
		assert.Len(t, attribute.PlanModifiers, 1, "%s requires replacement", name)
	}
}

func TestCloudUserRolesResourceCreate(t *testing.T) {
	tests := []struct {
		name        string
		service     *fakeCloudUserService
		planRoles   []string
		expectCalls []string
		expectRoles []string
		expectError func(t *testing.T, diags diag.Diagnostics)
	}{
		{
			name:        "replaces the roles of an existing user",
			service:     &fakeCloudUserService{user: existingCloudUser(), roles: []string{"set-outside-terraform"}},
			planRoles:   []string{"nx-anonymous", "example-role"},
			expectCalls: []string{"GetUser OAuth2Realm jane.doe@example.com", `ReplaceRoles jane.doe@example.com ["nx-anonymous" "example-role"]`},
			expectRoles: []string{"nx-anonymous", "example-role"},
		},
		{
			name:        "an empty set removes every role",
			service:     &fakeCloudUserService{user: existingCloudUser(), roles: []string{"set-outside-terraform"}},
			planRoles:   []string{},
			expectCalls: []string{"GetUser OAuth2Realm jane.doe@example.com", `ReplaceRoles jane.doe@example.com []`},
			expectRoles: []string{},
		},
		{
			name:        "a user who has not signed in yet",
			service:     &fakeCloudUserService{},
			planRoles:   []string{"nx-anonymous"},
			expectCalls: []string{"GetUser OAuth2Realm jane.doe@example.com"},
			expectError: assertCloudUserNotFound,
		},
		{
			name:        "the user roles API does not find the user",
			service:     &fakeCloudUserService{user: existingCloudUser(), rolesStatus: http.StatusNotFound},
			planRoles:   []string{"nx-anonymous"},
			expectCalls: []string{"GetUser OAuth2Realm jane.doe@example.com", `ReplaceRoles jane.doe@example.com ["nx-anonymous"]`},
			expectError: assertCloudUserNotFound,
		},
		{
			name:        "the user roles API fails",
			service:     &fakeCloudUserService{user: existingCloudUser(), rolesStatus: http.StatusBadRequest},
			planRoles:   []string{"not-a-role"},
			expectCalls: []string{"GetUser OAuth2Realm jane.doe@example.com", `ReplaceRoles jane.doe@example.com ["not-a-role"]`},
			expectError: func(t *testing.T, diags diag.Diagnostics) {
				require.Equal(t, 1, diags.ErrorsCount(), "%v", diags)
				assert.Equal(t, "Error setting the roles of Sonatype Nexus Repository Cloud user", diags[0].Summary())
			},
		},
		{
			name:        "the users API fails",
			service:     &fakeCloudUserService{userErr: errors.New("boom")},
			planRoles:   []string{"nx-anonymous"},
			expectCalls: []string{"GetUser OAuth2Realm jane.doe@example.com"},
			expectError: func(t *testing.T, diags diag.Diagnostics) {
				require.Equal(t, 1, diags.ErrorsCount(), "%v", diags)
				assert.Equal(t, "Error reading Sonatype Nexus Repository Cloud user", diags[0].Summary())
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := cloudUserRolesSchema(t)
			r := newTestCloudUserRolesResource(true, tc.service)
			req := resource.CreateRequest{Plan: tfsdk.Plan{Schema: s, Raw: cloudUserRolesValue(t, s, cloudUserRolesModel(tc.planRoles...))}}
			resp := &resource.CreateResponse{State: nullCloudUserRolesState(s)}

			r.Create(context.Background(), req, resp)

			assert.Equal(t, tc.expectCalls, tc.service.calls)
			if tc.expectError != nil {
				tc.expectError(t, resp.Diagnostics)
				assert.True(t, resp.State.Raw.IsNull(), "nothing is saved to state")
				return
			}
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			state := stateModel(t, resp.State)
			assert.Equal(t, testCloudRealm, state.Realm.ValueString())
			assert.Equal(t, testCloudUserId, state.UserId.ValueString())
			assert.Equal(t, roleValues(tc.expectRoles...), state.Roles)
			assert.False(t, state.LastUpdated.IsUnknown())
		})
	}
}

func TestCloudUserRolesResourceRead(t *testing.T) {
	tests := []struct {
		name        string
		service     *fakeCloudUserService
		expectCalls []string
		expectRoles []string
		expectError func(t *testing.T, diags diag.Diagnostics)
	}{
		{
			name:        "reads the roles the user has",
			service:     &fakeCloudUserService{user: existingCloudUser(), roles: []string{"nx-anonymous", "set-outside-terraform"}},
			expectCalls: []string{"GetUser OAuth2Realm jane.doe@example.com", "GetRoles jane.doe@example.com"},
			expectRoles: []string{"nx-anonymous", "set-outside-terraform"},
		},
		{
			name:        "a user without roles",
			service:     &fakeCloudUserService{user: existingCloudUser()},
			expectCalls: []string{"GetUser OAuth2Realm jane.doe@example.com", "GetRoles jane.doe@example.com"},
			expectRoles: []string{},
		},
		{
			name:        "a user who does not exist",
			service:     &fakeCloudUserService{},
			expectCalls: []string{"GetUser OAuth2Realm jane.doe@example.com"},
			expectError: assertCloudUserNotFound,
		},
		{
			name:        "the user roles API does not find the user",
			service:     &fakeCloudUserService{user: existingCloudUser(), rolesStatus: http.StatusNotFound},
			expectCalls: []string{"GetUser OAuth2Realm jane.doe@example.com", "GetRoles jane.doe@example.com"},
			expectError: assertCloudUserNotFound,
		},
		{
			name:        "the user roles API fails",
			service:     &fakeCloudUserService{user: existingCloudUser(), rolesStatus: http.StatusInternalServerError},
			expectCalls: []string{"GetUser OAuth2Realm jane.doe@example.com", "GetRoles jane.doe@example.com"},
			expectError: func(t *testing.T, diags diag.Diagnostics) {
				require.Equal(t, 1, diags.ErrorsCount(), "%v", diags)
				assert.Equal(t, "Error reading the roles of Sonatype Nexus Repository Cloud user", diags[0].Summary())
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := cloudUserRolesSchema(t)
			r := newTestCloudUserRolesResource(true, tc.service)
			prior := cloudUserRolesModel("nx-anonymous")
			prior.LastUpdated = types.StringValue("Saturday, 05-Dec-26 10:00:00 UTC")
			state := tfsdk.State{Schema: s, Raw: cloudUserRolesValue(t, s, prior)}
			resp := &resource.ReadResponse{State: state}

			r.Read(context.Background(), resource.ReadRequest{State: state}, resp)

			assert.Equal(t, tc.expectCalls, tc.service.calls)
			if tc.expectError != nil {
				tc.expectError(t, resp.Diagnostics)
				return
			}
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			read := stateModel(t, resp.State)
			assert.Equal(t, roleValues(tc.expectRoles...), read.Roles)
			assert.Equal(t, testCloudRealm, read.Realm.ValueString())
			assert.Equal(t, testCloudUserId, read.UserId.ValueString())
			assert.Equal(t, prior.LastUpdated, read.LastUpdated)
		})
	}
}

func TestCloudUserRolesResourceUpdate(t *testing.T) {
	tests := []struct {
		name        string
		service     *fakeCloudUserService
		expectError func(t *testing.T, diags diag.Diagnostics)
	}{
		{name: "replaces every role", service: &fakeCloudUserService{roles: []string{"nx-anonymous", "set-outside-terraform"}}},
		{name: "the user roles API does not find the user", service: &fakeCloudUserService{rolesStatus: http.StatusNotFound}, expectError: assertCloudUserNotFound},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := cloudUserRolesSchema(t)
			r := newTestCloudUserRolesResource(true, tc.service)
			prior := cloudUserRolesModel("nx-anonymous")
			prior.LastUpdated = types.StringValue("Saturday, 05-Dec-26 10:00:00 UTC")
			req := resource.UpdateRequest{
				State: tfsdk.State{Schema: s, Raw: cloudUserRolesValue(t, s, prior)},
				Plan:  tfsdk.Plan{Schema: s, Raw: cloudUserRolesValue(t, s, cloudUserRolesModel("example-role"))},
			}
			resp := &resource.UpdateResponse{State: req.State}

			r.Update(context.Background(), req, resp)

			assert.Equal(t, []string{`ReplaceRoles jane.doe@example.com ["example-role"]`}, tc.service.calls)
			if tc.expectError != nil {
				tc.expectError(t, resp.Diagnostics)
				return
			}
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			updated := stateModel(t, resp.State)
			assert.Equal(t, roleValues("example-role"), updated.Roles)
			assert.False(t, updated.LastUpdated.IsUnknown())
		})
	}
}

// TestCloudUserRolesResourceDelete checks that destroying the resource removes every role and never deletes the
// user.
func TestCloudUserRolesResourceDelete(t *testing.T) {
	tests := []struct {
		name        string
		rolesStatus int
		expectError bool
	}{
		{name: "removes every role"},
		{name: "a user who no longer exists has no roles to remove", rolesStatus: http.StatusNotFound},
		{name: "the user roles API fails", rolesStatus: http.StatusInternalServerError, expectError: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := cloudUserRolesSchema(t)
			service := &fakeCloudUserService{user: existingCloudUser(), roles: []string{"nx-anonymous"}, rolesStatus: tc.rolesStatus}
			r := newTestCloudUserRolesResource(true, service)
			state := tfsdk.State{Schema: s, Raw: cloudUserRolesValue(t, s, cloudUserRolesModel("nx-anonymous"))}
			resp := &resource.DeleteResponse{State: state}

			r.Delete(context.Background(), resource.DeleteRequest{State: state}, resp)

			assert.Equal(t, []string{`ReplaceRoles jane.doe@example.com []`}, service.calls, "the user is not deleted")
			if tc.expectError {
				require.Equal(t, 1, resp.Diagnostics.ErrorsCount(), "%v", resp.Diagnostics)
				assert.Equal(t, "Error removing the roles of Sonatype Nexus Repository Cloud user", resp.Diagnostics[0].Summary())
				return
			}
			assert.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
		})
	}
}

func TestCloudUserRolesResourceCreateStatus(t *testing.T) {
	replaceRoles := `ReplaceRoles jane.doe@example.com ["nx-anonymous"]`
	tests := []struct {
		name         string
		planStatus   string
		statusStatus int
		answerOK     bool
		expectCalls  []string
		expectError  func(t *testing.T, diags diag.Diagnostics)
	}{
		{
			name:        "sets the status after the roles",
			planStatus:  "locked",
			expectCalls: []string{"GetUser OAuth2Realm jane.doe@example.com", replaceRoles, "UpdateStatus jane.doe@example.com locked"},
		},
		{
			name:        "leaves a status that is not managed unchanged",
			expectCalls: []string{"GetUser OAuth2Realm jane.doe@example.com", replaceRoles},
		},
		{
			name:         "the OAuth2 users API does not find the user",
			planStatus:   "disabled",
			statusStatus: http.StatusNotFound,
			expectCalls:  []string{"GetUser OAuth2Realm jane.doe@example.com", replaceRoles, "UpdateStatus jane.doe@example.com disabled"},
			expectError:  assertCloudUserNotFound,
		},
		{
			name:         "the OAuth2 users API fails",
			planStatus:   "disabled",
			statusStatus: http.StatusBadRequest,
			expectCalls:  []string{"GetUser OAuth2Realm jane.doe@example.com", replaceRoles, "UpdateStatus jane.doe@example.com disabled"},
			expectError: func(t *testing.T, diags diag.Diagnostics) {
				require.Equal(t, 1, diags.ErrorsCount(), "%v", diags)
				assert.Equal(t, "Error setting the status of Sonatype Nexus Repository Cloud user", diags[0].Summary())
			},
		},
		{
			name:        "the OAuth2 users API answers with an unexpected code",
			planStatus:  "active",
			answerOK:    true,
			expectCalls: []string{"GetUser OAuth2Realm jane.doe@example.com", replaceRoles, "UpdateStatus jane.doe@example.com active"},
			expectError: func(t *testing.T, diags diag.Diagnostics) {
				require.Equal(t, 1, diags.ErrorsCount(), "%v", diags)
				assert.Equal(t, "Error setting the status of Sonatype Nexus Repository Cloud user", diags[0].Summary())
				assert.Contains(t, diags[0].Detail(), "OAuth2 users API: 200")
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := cloudUserRolesSchema(t)
			service := &fakeCloudUserService{user: existingCloudUser(), status: "active", statusStatus: tc.statusStatus}
			plan := cloudUserRolesModel("nx-anonymous")
			if tc.planStatus != "" {
				plan = withStatus(plan, tc.planStatus)
			}
			r := newTestCloudUserRolesResource(true, service)
			if tc.answerOK {
				r.Services.CloudUsers = &okStatusCloudUserService{service}
			}
			req := resource.CreateRequest{Plan: tfsdk.Plan{Schema: s, Raw: cloudUserRolesValue(t, s, plan)}}
			resp := &resource.CreateResponse{State: nullCloudUserRolesState(s)}

			r.Create(context.Background(), req, resp)

			assert.Equal(t, tc.expectCalls, service.calls)
			if tc.expectError != nil {
				tc.expectError(t, resp.Diagnostics)
				assert.True(t, resp.State.Raw.IsNull(), "nothing is saved to state")
				return
			}
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			state := stateModel(t, resp.State)
			if tc.planStatus == "" {
				assert.True(t, state.Status.IsNull(), "a status that is not managed stays null")
				assert.Equal(t, "active", service.status)
			} else {
				assert.Equal(t, tc.planStatus, state.Status.ValueString())
				assert.Equal(t, tc.planStatus, service.status)
			}
		})
	}
}

// okStatusCloudUserService answers UpdateStatus with 200 OK rather than 204 No Content.
type okStatusCloudUserService struct {
	*fakeCloudUserService
}

func (f *okStatusCloudUserService) UpdateStatus(ctx context.Context, userId string, status string) (*http.Response, error) {
	_, _ = f.fakeCloudUserService.UpdateStatus(ctx, userId, status)
	return f.response(http.StatusOK), nil
}

func TestCloudUserRolesResourceReadStatus(t *testing.T) {
	tests := []struct {
		name         string
		priorStatus  string
		statusStatus int
		expectCalls  []string
		expectStatus string
		expectError  func(t *testing.T, diags diag.Diagnostics)
	}{
		{
			name:         "reports a status changed outside Terraform",
			priorStatus:  "active",
			expectCalls:  []string{"GetUser OAuth2Realm jane.doe@example.com", "GetRoles jane.doe@example.com", "GetStatus jane.doe@example.com"},
			expectStatus: "locked",
		},
		{
			name:        "does not track a status that is not managed",
			expectCalls: []string{"GetUser OAuth2Realm jane.doe@example.com", "GetRoles jane.doe@example.com"},
		},
		{
			name:         "the OAuth2 users API does not find the user",
			priorStatus:  "active",
			statusStatus: http.StatusNotFound,
			expectCalls:  []string{"GetUser OAuth2Realm jane.doe@example.com", "GetRoles jane.doe@example.com", "GetStatus jane.doe@example.com"},
			expectError:  assertCloudUserNotFound,
		},
		{
			name:         "the OAuth2 users API fails",
			priorStatus:  "active",
			statusStatus: http.StatusInternalServerError,
			expectCalls:  []string{"GetUser OAuth2Realm jane.doe@example.com", "GetRoles jane.doe@example.com", "GetStatus jane.doe@example.com"},
			expectError: func(t *testing.T, diags diag.Diagnostics) {
				require.Equal(t, 1, diags.ErrorsCount(), "%v", diags)
				assert.Equal(t, "Error reading the status of Sonatype Nexus Repository Cloud user", diags[0].Summary())
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := cloudUserRolesSchema(t)
			service := &fakeCloudUserService{user: existingCloudUser(), roles: []string{"nx-anonymous"}, status: "locked", statusStatus: tc.statusStatus}
			r := newTestCloudUserRolesResource(true, service)
			prior := cloudUserRolesModel("nx-anonymous")
			if tc.priorStatus != "" {
				prior = withStatus(prior, tc.priorStatus)
			}
			prior.LastUpdated = types.StringValue("Saturday, 05-Dec-26 10:00:00 UTC")
			state := tfsdk.State{Schema: s, Raw: cloudUserRolesValue(t, s, prior)}
			resp := &resource.ReadResponse{State: state}

			r.Read(context.Background(), resource.ReadRequest{State: state}, resp)

			assert.Equal(t, tc.expectCalls, service.calls)
			if tc.expectError != nil {
				tc.expectError(t, resp.Diagnostics)
				return
			}
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			read := stateModel(t, resp.State)
			if tc.expectStatus == "" {
				assert.True(t, read.Status.IsNull())
			} else {
				assert.Equal(t, tc.expectStatus, read.Status.ValueString())
			}
		})
	}
}

func TestCloudUserRolesResourceUpdateStatus(t *testing.T) {
	replaceRoles := `ReplaceRoles jane.doe@example.com ["example-role"]`
	tests := []struct {
		name         string
		priorStatus  string
		planStatus   string
		statusStatus int
		expectCalls  []string
		expectStatus string
		expectError  bool
	}{
		{
			name:         "sets a changed status",
			priorStatus:  "active",
			planStatus:   "disabled",
			expectCalls:  []string{replaceRoles, "UpdateStatus jane.doe@example.com disabled"},
			expectStatus: "disabled",
		},
		{
			name:         "starts managing the status",
			planStatus:   "locked",
			expectCalls:  []string{replaceRoles, "UpdateStatus jane.doe@example.com locked"},
			expectStatus: "locked",
		},
		{
			name:         "leaves an unchanged status alone",
			priorStatus:  "active",
			planStatus:   "active",
			expectCalls:  []string{replaceRoles},
			expectStatus: "active",
		},
		{
			name:        "stops managing the status without changing it",
			priorStatus: "locked",
			expectCalls: []string{replaceRoles},
		},
		{
			name:         "the OAuth2 users API fails",
			priorStatus:  "active",
			planStatus:   "disabled",
			statusStatus: http.StatusInternalServerError,
			expectCalls:  []string{replaceRoles, "UpdateStatus jane.doe@example.com disabled"},
			expectError:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := cloudUserRolesSchema(t)
			service := &fakeCloudUserService{roles: []string{"nx-anonymous"}, status: "active", statusStatus: tc.statusStatus}
			r := newTestCloudUserRolesResource(true, service)
			prior := cloudUserRolesModel("nx-anonymous")
			if tc.priorStatus != "" {
				prior = withStatus(prior, tc.priorStatus)
			}
			prior.LastUpdated = types.StringValue("Saturday, 05-Dec-26 10:00:00 UTC")
			plan := cloudUserRolesModel("example-role")
			if tc.planStatus != "" {
				plan = withStatus(plan, tc.planStatus)
			}
			req := resource.UpdateRequest{
				State: tfsdk.State{Schema: s, Raw: cloudUserRolesValue(t, s, prior)},
				Plan:  tfsdk.Plan{Schema: s, Raw: cloudUserRolesValue(t, s, plan)},
			}
			resp := &resource.UpdateResponse{State: req.State}

			r.Update(context.Background(), req, resp)

			assert.Equal(t, tc.expectCalls, service.calls)
			if tc.expectError {
				require.Equal(t, 1, resp.Diagnostics.ErrorsCount(), "%v", resp.Diagnostics)
				assert.Equal(t, "Error setting the status of Sonatype Nexus Repository Cloud user", resp.Diagnostics[0].Summary())
				return
			}
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			updated := stateModel(t, resp.State)
			if tc.expectStatus == "" {
				assert.True(t, updated.Status.IsNull())
			} else {
				assert.Equal(t, tc.expectStatus, updated.Status.ValueString())
			}
		})
	}
}

// TestCloudUserRolesResourceDeleteStatus checks that destroying the resource leaves a managed status unchanged.
func TestCloudUserRolesResourceDeleteStatus(t *testing.T) {
	s := cloudUserRolesSchema(t)
	service := &fakeCloudUserService{user: existingCloudUser(), roles: []string{"nx-anonymous"}, status: "locked"}
	r := newTestCloudUserRolesResource(true, service)
	state := tfsdk.State{Schema: s, Raw: cloudUserRolesValue(t, s, withStatus(cloudUserRolesModel("nx-anonymous"), "locked"))}
	resp := &resource.DeleteResponse{State: state}

	r.Delete(context.Background(), resource.DeleteRequest{State: state}, resp)

	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	assert.Equal(t, []string{`ReplaceRoles jane.doe@example.com []`}, service.calls, "the status is not changed")
	assert.Equal(t, "locked", service.status)
}

// cloudUserRolesOperations runs each operation of the resource, planning and applying the user's roles, and returns
// its diagnostics.
func cloudUserRolesOperations(t *testing.T) map[string]func(r *cloudUserRolesResource) diag.Diagnostics {
	t.Helper()
	s := cloudUserRolesSchema(t)
	value := cloudUserRolesValue(t, s, cloudUserRolesModel("nx-anonymous"))
	ctx := context.Background()

	return map[string]func(r *cloudUserRolesResource) diag.Diagnostics{
		"plan": func(r *cloudUserRolesResource) diag.Diagnostics {
			resp := &resource.ModifyPlanResponse{Plan: tfsdk.Plan{Schema: s, Raw: value}}
			r.ModifyPlan(ctx, resource.ModifyPlanRequest{State: nullCloudUserRolesState(s), Plan: resp.Plan}, resp)
			return resp.Diagnostics
		},
		"create": func(r *cloudUserRolesResource) diag.Diagnostics {
			resp := &resource.CreateResponse{State: nullCloudUserRolesState(s)}
			r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: s, Raw: value}}, resp)
			return resp.Diagnostics
		},
		"read": func(r *cloudUserRolesResource) diag.Diagnostics {
			resp := &resource.ReadResponse{State: tfsdk.State{Schema: s, Raw: value}}
			r.Read(ctx, resource.ReadRequest{State: resp.State}, resp)
			return resp.Diagnostics
		},
		"update": func(r *cloudUserRolesResource) diag.Diagnostics {
			resp := &resource.UpdateResponse{State: tfsdk.State{Schema: s, Raw: value}}
			r.Update(ctx, resource.UpdateRequest{State: resp.State, Plan: tfsdk.Plan{Schema: s, Raw: value}}, resp)
			return resp.Diagnostics
		},
		"delete": func(r *cloudUserRolesResource) diag.Diagnostics {
			resp := &resource.DeleteResponse{State: tfsdk.State{Schema: s, Raw: value}}
			r.Delete(ctx, resource.DeleteRequest{State: resp.State}, resp)
			return resp.Diagnostics
		},
	}
}

// TestCloudUserRolesResourceOutsideCloudMode checks that every operation fails clearly, without calling the
// service, when the provider is not in Cloud mode.
func TestCloudUserRolesResourceOutsideCloudMode(t *testing.T) {
	for name, operation := range cloudUserRolesOperations(t) {
		t.Run(name, func(t *testing.T) {
			service := &fakeCloudUserService{user: existingCloudUser()}

			diags := operation(newTestCloudUserRolesResource(false, service))

			require.Equal(t, 1, diags.ErrorsCount(), "%v", diags)
			assert.Equal(t, common.CLOUD_ONLY_SUMMARY, diags[0].Summary())
			assert.Equal(t, common.CloudOnlyMessage(cloudUserRolesTypeName), diags[0].Detail())
			assert.Empty(t, service.calls)
		})
		t.Run(name+" in Cloud mode", func(t *testing.T) {
			diags := operation(newTestCloudUserRolesResource(true, &fakeCloudUserService{user: existingCloudUser()}))
			assert.False(t, diags.HasError(), "%v", diags)
		})
	}
}

// TestCloudUserRolesResourceCloudUsersUnavailable checks that every operation fails clearly, rather than panicking,
// in Cloud mode when the provider has no Cloud users service.
func TestCloudUserRolesResourceCloudUsersUnavailable(t *testing.T) {
	for name, operation := range cloudUserRolesOperations(t) {
		t.Run(name, func(t *testing.T) {
			r := &cloudUserRolesResource{}
			r.CloudMode = true
			r.Services = common.NewServices(common.SystemVersion{Major: 3, Minor: 98}, nil, nil, nil)

			var diags diag.Diagnostics
			require.NotPanics(t, func() { diags = operation(r) })

			require.Equal(t, 1, diags.ErrorsCount(), "%v", diags)
			assert.Equal(t, common.CLOUD_NOT_YET_AVAILABLE_SUMMARY, diags[0].Summary())
			assert.Equal(t, common.CloudNotYetAvailableMessage(cloudUserRolesTypeName), diags[0].Detail())
		})
	}
}

func TestCloudUserRolesResourceImportState(t *testing.T) {
	tests := []struct {
		id           string
		expectRealm  string
		expectUserId string
	}{
		{id: "OAuth2Realm/jane.doe@example.com", expectRealm: "OAuth2Realm", expectUserId: "jane.doe@example.com"},
		{id: "OAuth2Realm/jane/doe", expectRealm: "OAuth2Realm", expectUserId: "jane/doe"},
		{id: "jane.doe@example.com"},
		{id: "/jane.doe@example.com"},
		{id: "OAuth2Realm/"},
		{id: ""},
	}

	for _, tc := range tests {
		t.Run(tc.id, func(t *testing.T) {
			s := cloudUserRolesSchema(t)
			resp := &resource.ImportStateResponse{State: nullCloudUserRolesState(s)}

			NewCloudUserRolesResource().(*cloudUserRolesResource).ImportState(context.Background(), resource.ImportStateRequest{ID: tc.id}, resp)

			if tc.expectRealm == "" {
				require.Equal(t, 1, resp.Diagnostics.ErrorsCount(), "%v", resp.Diagnostics)
				assert.Equal(t, "Unexpected Import Identifier", resp.Diagnostics[0].Summary())
				assert.Contains(t, resp.Diagnostics[0].Detail(), "<realm>/<user_id>")
				return
			}
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			var realm, userId types.String
			resp.Diagnostics.Append(resp.State.GetAttribute(context.Background(), path.Root("realm"), &realm)...)
			resp.Diagnostics.Append(resp.State.GetAttribute(context.Background(), path.Root("user_id"), &userId)...)
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			assert.Equal(t, tc.expectRealm, realm.ValueString())
			assert.Equal(t, tc.expectUserId, userId.ValueString())
		})
	}
}
