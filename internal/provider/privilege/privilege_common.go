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

package privilege

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"terraform-provider-sonatyperepo/internal/provider/common"
	"terraform-provider-sonatyperepo/internal/provider/privilege/privilege_type"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	tfschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/sonatype-nexus-community/terraform-provider-shared/errors"
	"github.com/sonatype-nexus-community/terraform-provider-shared/schema"
)

const privilegeNamePattern = `^[a-zA-Z0-9\-]{1}[a-zA-Z0-9_\-\.]*$`

const (
	PRIVILEGE_ERROR_RESPONSE_PREFIX           = "Error response: "
	PRIVILEGE_GENERAL_ERROR_RESPONSE_GENERAL  = PRIVILEGE_ERROR_RESPONSE_PREFIX + " %s"
	PRIVILEGE_GENERAL_ERROR_RESPONSE_WITH_ERR = PRIVILEGE_ERROR_RESPONSE_PREFIX + " %s - %s"
	PRIVILEGE_ERROR_DID_NOT_EXIST             = "%s Privilege did not exist to %s"
)

// errNoHttpResponse is reported for a privilege request that returned neither an error nor an HTTP response, so
// that the missing response is not dereferenced to read its status code.
var errNoHttpResponse = fmt.Errorf("no HTTP response was received")

// Generic Resource for all Privilege Types
type privilegeResource struct {
	common.BaseResource
	PrivilegeType     privilege_type.PrivilegeType
	PrivilegeTypeType privilege_type.PrivilegeTypeType
}

// Metadata returns the resource type name.
func (r *privilegeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_%s", req.ProviderTypeName, r.PrivilegeType.ResourceName(r.PrivilegeTypeType))
}

// ModifyPlan fails the plan in Cloud mode when Sonatype Nexus Repository Cloud does not support this Privilege type.
func (r *privilegeResource) ModifyPlan(_ context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	r.FailPlanIfNotSupportedOnCloud(r.PrivilegeType.ResourceName(r.PrivilegeTypeType), req, resp)
}

// Schema defines the schema for the resource.
func (r *privilegeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	schema := basePrivilegeSchema(r.PrivilegeTypeType)
	maps.Copy(schema.Attributes, r.PrivilegeType.PrivilegeTypeSchemaAttributes())
	if r.PrivilegeType.IsDeprecated() {
		schema.DeprecationMessage = "Groovy scripting has been disbaled by default since Sonatype Nexus Repository 3.21.2 - see https://help.sonatype.com/en/script-api.html"
	}
	resp.Schema = schema
}

// Create creates the resource and sets the initial Terraform state.
func (r *privilegeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	// Retrieve values from plan
	plan, diags := r.PrivilegeType.PlanAsModel(ctx, req.Plan)
	resp.Diagnostics.Append(diags...)

	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting Plan data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	// Request Context
	ctx = r.AuthContext(ctx)

	// Make API requet
	httpResponse, err := r.PrivilegeType.DoCreateRequest(plan, r.Services.Privilege, ctx)

	// Handle Errors
	if err != nil {
		errors.HandleAPIError(
			fmt.Sprintf("Error creating %s Privilege", r.PrivilegeTypeType.String()),
			&err,
			httpResponse,
			&resp.Diagnostics,
		)
		return
	}
	if httpResponse == nil {
		err = errNoHttpResponse
	}
	if httpResponse == nil || !slices.Contains(r.PrivilegeType.ApiCreateSuccessResponseCodes(), httpResponse.StatusCode) {
		errors.HandleAPIError(
			fmt.Sprintf("Creation of %s Privilege was not successful", r.PrivilegeTypeType.String()),
			&err,
			httpResponse,
			&resp.Diagnostics,
		)
	}

	stateModel := r.PrivilegeType.UpdatePlanForState(plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, stateModel)...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Read refreshes the Terraform state with the latest data.
func (r *privilegeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// Retrieve values from state
	stateModel, diags := r.PrivilegeType.StateAsModel(ctx, req.State)
	resp.Diagnostics.Append(diags...)

	// Handle any errors
	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting request data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	// Set API Context
	ctx = r.AuthContext(ctx)

	// Make API Request
	apiResponse, httpResponse, err := r.PrivilegeType.DoReadRequest(stateModel, r.Services.Privilege, ctx)

	// Handle any errors. A failed request may have no response (for example after a transport error).
	if err != nil {
		if httpResponse != nil && httpResponse.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			errors.HandleAPIWarning(
				fmt.Sprintf(PRIVILEGE_ERROR_DID_NOT_EXIST, r.PrivilegeTypeType.String(), "read"),
				&err,
				httpResponse,
				&resp.Diagnostics,
			)
		} else {
			errors.HandleAPIError(
				fmt.Sprintf(PRIVILEGE_ERROR_DID_NOT_EXIST, r.PrivilegeTypeType.String(), "read"),
				&err,
				httpResponse,
				&resp.Diagnostics,
			)
		}
		return
	}

	// Update State from Response
	r.PrivilegeType.UpdateStateFromApi(stateModel, apiResponse)
	resp.Diagnostics.Append(resp.State.Set(ctx, &stateModel)...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Update updates the resource and sets the updated Terraform state on success.
func (r *privilegeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Retrieve values from plan
	planModel, diags := r.PrivilegeType.PlanAsModel(ctx, req.Plan)
	resp.Diagnostics.Append(diags...)

	// Retrieve values from state
	stateModel, diags := r.PrivilegeType.StateAsModel(ctx, req.State)
	resp.Diagnostics.Append(diags...)

	// Request Context
	ctx = r.AuthContext(ctx)

	// Make API requet
	httpResponse, err := r.PrivilegeType.DoUpdateRequest(planModel, stateModel, r.Services.Privilege, ctx)

	// Handle any errors. A failed request may have no response (for example after a transport error).
	if err != nil {
		if httpResponse != nil && httpResponse.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			errors.HandleAPIWarning(
				fmt.Sprintf(PRIVILEGE_ERROR_DID_NOT_EXIST, r.PrivilegeTypeType.String(), "update"),
				&err,
				httpResponse,
				&resp.Diagnostics,
			)
		} else {
			errors.HandleAPIError(
				fmt.Sprintf(PRIVILEGE_ERROR_DID_NOT_EXIST, r.PrivilegeTypeType.String(), "update"),
				&err,
				httpResponse,
				&resp.Diagnostics,
			)
		}
		return
	}

	stateModel = r.PrivilegeType.UpdatePlanForState(planModel)
	resp.Diagnostics.Append(resp.State.Set(ctx, stateModel)...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Delete deletes the resource and removes the Terraform state on success.
func (r *privilegeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Retrieve values from state
	state, diags := r.PrivilegeType.StateAsModel(ctx, req.State)
	resp.Diagnostics.Append(diags...)

	// Handle any errors
	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting state data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	// Request Context
	ctx = r.AuthContext(ctx)

	// Make API request
	privilegeNameStructField := reflect.Indirect(reflect.ValueOf(state)).FieldByName("Name").Interface()
	privilegeName, ok := privilegeNameStructField.(basetypes.StringValue)
	if !ok {
		resp.Diagnostics.AddError(
			"Failed to determine Privilege Name to delete from State",
			fmt.Sprintf("%s %s", PRIVILEGE_ERROR_RESPONSE_PREFIX, privilegeNameStructField),
		)
		return
	}
	httpResponse, err := r.PrivilegeType.DoDeleteRequest(privilegeName.ValueString(), r.Services.Privilege, ctx)

	// A failed request may have no response (for example after a transport error)
	if err != nil {
		if httpResponse != nil && httpResponse.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			errors.HandleAPIWarning(
				fmt.Sprintf(PRIVILEGE_ERROR_DID_NOT_EXIST, r.PrivilegeTypeType.String(), "delete"),
				&err,
				httpResponse,
				&resp.Diagnostics,
			)
		} else {
			errors.HandleAPIError(
				fmt.Sprintf(PRIVILEGE_ERROR_DID_NOT_EXIST, r.PrivilegeTypeType.String(), "delete"),
				&err,
				httpResponse,
				&resp.Diagnostics,
			)
		}
		return
	}
	if httpResponse == nil {
		err = errNoHttpResponse
	}
	if httpResponse == nil || httpResponse.StatusCode != http.StatusNoContent {
		errors.HandleAPIError(
			fmt.Sprintf("Unexpected response when deleting %s Privilege", r.PrivilegeTypeType.String()),
			&err,
			httpResponse,
			&resp.Diagnostics,
		)
	}
}

// ImportState imports the resource by name.
func (r *privilegeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// The import ID is the Privilege name
	privilegeName := req.ID

	if privilegeName == "" {
		resp.Diagnostics.AddError("Invalid Import ID", "Import ID cannot be empty.")
		return
	}

	// Call format-specific import request to fetch repository data from API
	apiResponse, httpResponse, err := r.PrivilegeType.DoImportRequest(privilegeName, r.Services.Privilege, r.AuthContext(ctx))

	// Handle errors
	if err != nil {
		if httpResponse != nil && httpResponse.StatusCode == http.StatusNotFound {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Privilege '%s' not found", privilegeName),
				fmt.Sprintf("The %s privilege '%s' does not exist or you do not have permission to access it.",
					r.PrivilegeTypeType.String(), privilegeName),
			)
		} else {
			errors.HandleAPIError(
				fmt.Sprintf("Error importing %s %s privilege", privilegeName, r.PrivilegeTypeType.String()),
				&err,
				httpResponse,
				&resp.Diagnostics,
			)
		}
		return
	}

	// UpdateStateFromApi expects an empty instance of the proper model type and returns a populated one
	// Pass nil as the first parameter - UpdateStateFromApi will create the proper model type
	stateModel := r.PrivilegeType.UpdateStateFromApi(nil, apiResponse)

	// Update plan for state (sets last_updated timestamp)
	stateModel = r.PrivilegeType.UpdatePlanForState(stateModel)

	// Set the state
	resp.Diagnostics.Append(resp.State.Set(ctx, stateModel)...)
}

func basePrivilegeSchema(privilegeTypeType privilege_type.PrivilegeTypeType) tfschema.Schema {
	return tfschema.Schema{
		Description: fmt.Sprintf("Manage a Privilege of type %s", privilegeTypeType.String()),
		Attributes: map[string]tfschema.Attribute{
			"name": schema.ResourceRequiredStringWithRegex(
				"The name of the privilege. This value cannot be changed.",
				regexp.MustCompile(privilegeNamePattern),
				fmt.Sprintf("Please provide a name that complies with the Regular Expression: `%s`", privilegeNamePattern),
			),
			"description": schema.ResourceRequiredString("Friendly description of this Privilege"),
			"read_only":   schema.ResourceComputedBoolWithDefault("Indicates whether the privilege can be changed. External values supplied to this will be ignored by the system.", false),
			"type": schema.ResourceComputedStringWithDefault(
				"The type of privilege, each type covers different portions of the system. External values supplied to this will be ignored by the system.",
				privilegeTypeType.String(),
			),
			"last_updated": schema.ResourceLastUpdated(),
		},
	}
}
