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
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	tfschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"terraform-provider-sonatyperepo/internal/provider/common"
	"terraform-provider-sonatyperepo/internal/provider/model"

	"github.com/sonatype-nexus-community/terraform-provider-shared/errors"
	"github.com/sonatype-nexus-community/terraform-provider-shared/schema"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ resource.Resource                = &cloudUserRolesResource{}
	_ resource.ResourceWithConfigure   = &cloudUserRolesResource{}
	_ resource.ResourceWithImportState = &cloudUserRolesResource{}
	_ resource.ResourceWithModifyPlan  = &cloudUserRolesResource{}
)

// cloudUserRolesResource is the resource implementation. It manages the roles of an existing Nexus Repository Cloud
// user, and never creates or deletes the user.
type cloudUserRolesResource struct {
	common.BaseResource
}

// NewCloudUserRolesResource is a helper function to simplify the provider implementation.
func NewCloudUserRolesResource() resource.Resource {
	return &cloudUserRolesResource{}
}

// Metadata returns the resource type name.
func (r *cloudUserRolesResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + cloudUserRolesTypeName
}

// Schema defines the schema for the resource.
func (r *cloudUserRolesResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replaceString := []planmodifier.String{stringplanmodifier.RequiresReplace()}

	realm := schema.ResourceRequiredStringWithPlanModifier(
		cloudUserRealmDescription()+" Changing this manages the roles of a different user.",
		replaceString,
	)
	realm.Validators = []validator.String{stringvalidator.OneOf(common.AllCloudUserRealms()...)}

	userId := schema.ResourceRequiredStringWithPlanModifier(
		"The user ID of the existing user, exactly as Nexus Repository Cloud reports it (see the `sonatyperepo_cloud_users` "+
			"data source). Changing this manages the roles of a different user.",
		replaceString,
	)
	userId.Validators = []validator.String{stringvalidator.LengthAtLeast(1)}

	resp.Schema = tfschema.Schema{
		MarkdownDescription: "Manage the roles of an existing Nexus Repository Cloud user.\n\n" +
			cloudOnlyNote + "\n\n" +
			cloudUserInvitedNote + " Until then, creating or reading this resource fails with an error saying so.\n\n" +
			"~> **Authoritative.** `roles` is the complete set of roles of the user. Creating or updating this resource " +
			"replaces every role the user has, including roles assigned outside Terraform, for example in the Nexus " +
			"Repository Cloud UI. Manage each user with no more than one `sonatyperepo_cloud_user_roles`.\n\n" +
			"~> **Destroying this resource removes every role from the user, but does not delete the user.**\n\n" +
			"If the user is deleted from Nexus Repository Cloud, reading this resource fails: remove it from the " +
			"configuration and from the Terraform state (for example with `terraform state rm`).",
		Attributes: map[string]tfschema.Attribute{
			"realm":   realm,
			"user_id": userId,
			"roles": schema.ResourceRequiredStringSet(
				"The complete set of roles of the user, as role IDs (for example the `id` of a `sonatyperepo_role`). This " +
					"set is authoritative: applying it replaces every role the user has, including roles assigned outside " +
					"Terraform. An empty set removes every role.",
			),
			"last_updated": schema.ResourceLastUpdated(),
		},
	}
}

// ModifyPlan fails the plan outside Cloud mode, or while this resource is not yet available, so that the error is
// reported before anything is applied.
func (r *cloudUserRolesResource) ModifyPlan(_ context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	r.FailPlanIfNotSupportedOnCloud(cloudUserRolesTypeName, req, resp)
	if resp.Diagnostics.HasError() || req.Plan.Raw.IsNull() {
		return
	}
	failIfCloudUsersUnavailable(r.Services, cloudUserRolesTypeName, &resp.Diagnostics)
}

// failIfUnavailable adds an error to diags and returns true when the provider is not in Cloud mode, or has no Cloud
// users service. Call it first in Create, Read, Update and Delete, and return when it returns true.
func (r *cloudUserRolesResource) failIfUnavailable(diags *diag.Diagnostics) bool {
	return r.FailIfNotCloud(cloudUserRolesTypeName, diags) || failIfCloudUsersUnavailable(r.Services, cloudUserRolesTypeName, diags)
}

// Create replaces the roles of the existing user with the planned roles and sets the initial Terraform state.
func (r *cloudUserRolesResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if r.failIfUnavailable(&resp.Diagnostics) {
		return
	}

	var plan model.CloudUserRolesModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting plan data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	ctx = r.AuthContext(ctx)

	// The user roles API takes no realm, so check that the user is in the realm before changing anything.
	if !r.userExists(ctx, plan.Realm.ValueString(), plan.UserId.ValueString(), &resp.Diagnostics) {
		return
	}

	roles, httpResponse, err := r.Services.CloudUsers.ReplaceRoles(ctx, plan.UserId.ValueString(), plan.RolesToApi())
	if !handleCloudUserRolesResponse("Error setting the roles of Nexus Repository Cloud user", plan, err, httpResponse, &resp.Diagnostics) {
		return
	}

	plan.MapRolesFromApi(roles)
	plan.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

// Read refreshes the Terraform state with the latest data.
func (r *cloudUserRolesResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if r.failIfUnavailable(&resp.Diagnostics) {
		return
	}

	var state model.CloudUserRolesModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting state data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	ctx = r.AuthContext(ctx)

	if !r.userExists(ctx, state.Realm.ValueString(), state.UserId.ValueString(), &resp.Diagnostics) {
		return
	}

	roles, httpResponse, err := r.Services.CloudUsers.GetRoles(ctx, state.UserId.ValueString())
	if !handleCloudUserRolesResponse("Error reading the roles of Nexus Repository Cloud user", state, err, httpResponse, &resp.Diagnostics) {
		return
	}

	state.MapRolesFromApi(roles)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Update replaces the roles of the user with the planned roles. The realm and user ID cannot change in place.
func (r *cloudUserRolesResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if r.failIfUnavailable(&resp.Diagnostics) {
		return
	}

	var plan model.CloudUserRolesModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting plan data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	ctx = r.AuthContext(ctx)

	roles, httpResponse, err := r.Services.CloudUsers.ReplaceRoles(ctx, plan.UserId.ValueString(), plan.RolesToApi())
	if !handleCloudUserRolesResponse("Error setting the roles of Nexus Repository Cloud user", plan, err, httpResponse, &resp.Diagnostics) {
		return
	}

	plan.MapRolesFromApi(roles)
	plan.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

// Delete removes every role from the user. It does not delete the user.
func (r *cloudUserRolesResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if r.failIfUnavailable(&resp.Diagnostics) {
		return
	}

	var state model.CloudUserRolesModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting state data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	ctx = r.AuthContext(ctx)

	_, httpResponse, err := r.Services.CloudUsers.ReplaceRoles(ctx, state.UserId.ValueString(), []string{})
	// A user that no longer exists has no roles left to remove.
	if err != nil && httpResponse != nil && errors.IsNotFound(httpResponse.StatusCode) {
		tflog.Info(ctx, fmt.Sprintf("Nexus Repository Cloud user %q no longer exists, so has no roles to remove", state.UserId.ValueString()))
		return
	}
	handleCloudUserRolesResponse("Error removing the roles of Nexus Repository Cloud user", state, err, httpResponse, &resp.Diagnostics)
}

// ImportState imports the roles of an existing user, identified as <realm>/<user_id>. Read then fills in the roles.
func (r *cloudUserRolesResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// A realm never contains "/", so everything after the first one is the user ID.
	realm, userId, ok := strings.Cut(req.ID, "/")
	if !ok || realm == "" || userId == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: <realm>/<user_id> - e.g. %s/jane.doe@example.com. Got: %q", common.CLOUD_USER_REALM_OAUTH2, req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("realm"), realm)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("user_id"), userId)...)
}

// userExists adds an error to diags and returns false unless Nexus Repository Cloud reports the user userId in
// realm.
func (r *cloudUserRolesResource) userExists(ctx context.Context, realm, userId string, diags *diag.Diagnostics) bool {
	user, httpResponse, err := r.Services.CloudUsers.GetUser(ctx, realm, userId)
	if err != nil {
		errors.HandleAPIError(
			"Error reading Nexus Repository Cloud user",
			&err,
			httpResponse,
			diags,
		)
		return false
	}
	if user == nil {
		diags.AddError(cloudUserNotFoundSummary, cloudUserNotFoundDetail(realm, userId))
		return false
	}
	return true
}

// handleCloudUserRolesResponse adds an error to diags and returns false unless a user roles API call for the user
// in m succeeded. The API answers 404 Not Found for a user it does not report, including a user who has not signed
// in yet, which is reported as such.
func handleCloudUserRolesResponse(message string, m model.CloudUserRolesModel, err error, httpResponse *http.Response, diags *diag.Diagnostics) bool {
	if err != nil {
		if httpResponse != nil && errors.IsNotFound(httpResponse.StatusCode) {
			diags.AddError(cloudUserNotFoundSummary, cloudUserNotFoundDetail(m.Realm.ValueString(), m.UserId.ValueString()))
			return false
		}
		errors.HandleAPIError(message, &err, httpResponse, diags)
		return false
	}
	if httpResponse.StatusCode != http.StatusOK {
		diags.AddError(
			message,
			fmt.Sprintf("Unexpected Response Code whilst calling the user roles API: %d: %s", httpResponse.StatusCode, httpResponse.Status),
		)
		return false
	}
	return true
}
