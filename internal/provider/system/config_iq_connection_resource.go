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

package system

import (
	"context"
	"fmt"
	"net/http"
	"terraform-provider-sonatyperepo/internal/provider/common"
	"terraform-provider-sonatyperepo/internal/provider/model"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	tfschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"

	"github.com/sonatype-nexus-community/terraform-provider-shared/schema"
)

// Ensure resource satisfies various resource interfaces.
var (
	_ resource.Resource                = &systemConfigIqConnectionResource{}
	_ resource.ResourceWithImportState = &systemConfigIqConnectionResource{}
	_ resource.ResourceWithModifyPlan  = &systemConfigIqConnectionResource{}
)

// systemConfigIqConnectionResource is the resource implementation.
type systemConfigIqConnectionResource struct {
	common.BaseResource
}

// NewSystemConfigIqConnectionResource is a helper function to simplify the provider implementation.
func NewSystemConfigIqConnectionResource() resource.Resource {
	return &systemConfigIqConnectionResource{}
}

// Metadata returns the resource type name.
func (r *systemConfigIqConnectionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + iqConnectionTypeName
}

// Schema defines the schema for the resource.
//
// url, nexus_trust_store_enabled, authentication_method and fail_open_mode_enabled are optional so that the same
// configuration works on Sonatype Nexus Repository Cloud, which ignores them; ModifyPlan requires them for
// self-hosted Sonatype Nexus Repository (see iqConnectionCloudIgnoredAttributes).
func (r *systemConfigIqConnectionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = tfschema.Schema{
		Description: "Configure the Sonatype IQ Server Connection. On Sonatype Nexus Repository Cloud, only `enabled`, " +
			"`username`, `password` and `show_iq_server_link` are applied; every other attribute is ignored.",
		Attributes: map[string]tfschema.Attribute{
			"enabled": schema.ResourceRequiredBool("Whether to use Sonatype Repository Firewall"),
			"url": schema.ResourceOptionalString(iqConnectionRequiredSelfHostedDescription(
				"The address of your Sonatype IQ Server.",
			)),
			"nexus_trust_store_enabled": schema.ResourceOptionalBool(iqConnectionRequiredSelfHostedDescription(
				"Use certificates stored in the Nexus Repository Manager truststore to connect to Sonatype IQ Server.",
			)),
			"authentication_method": schema.ResourceOptionalStringEnum(
				iqConnectionRequiredSelfHostedDescription("Authentication method for Sonatype IQ Connection."),
				common.IQ_AUTHENTICATON_TYPE_USER,
				common.IQ_AUTHENTICATON_TYPE_PKI,
			),
			"username": schema.ResourceRequiredString("User with access to Sonatype Repository Firewall"),
			"password": schema.ResourceSensitiveRequiredString("Credentials for the Sonatype Repository Firewall User"),
			"connection_timeout": schema.ResourceOptionalInt32WithDefaultAndValidator(
				iqConnectionCloudIgnoredDescription("Seconds to wait for activity before stopping and retrying the connection."),
				common.IQ_DEFAULT_CONNECTION_TIMEOUT_SECONDS,
				int32validator.Between(
					common.IQ_MIN_CONNECTION_TIMEOUT_SECONDS,
					common.IQ_MAX_CONNECTION_TIMEOUT_SECONDS,
				),
			),
			"properties": schema.ResourceOptionalStringWithDefault(
				iqConnectionCloudIgnoredDescription("Additional properties to configure for Sonatype Repository Firewall."),
				"",
			),
			"show_iq_server_link": schema.ResourceRequiredBool("Show Sonatype Repository Firewall link in Browse menu when server is enabled"),
			"fail_open_mode_enabled": schema.ResourceOptionalBool(iqConnectionRequiredSelfHostedDescription(
				"Allow by default when quarantine is enabled and the connection to Sonatype IQ Server fails.",
			)),
			"last_updated": schema.ResourceLastUpdated(),
		},
	}
}

// iqConnectionCloudIgnoredDescription is the schema description of an optional attribute that Sonatype Nexus
// Repository Cloud ignores.
func iqConnectionCloudIgnoredDescription(description string) string {
	return description + " " + IQ_CONNECTION_CLOUD_IGNORED_DESCRIPTION
}

// iqConnectionRequiredSelfHostedDescription is the schema description of an attribute that self-hosted Sonatype
// Nexus Repository requires and Sonatype Nexus Repository Cloud ignores.
func iqConnectionRequiredSelfHostedDescription(description string) string {
	return description + " " + IQ_CONNECTION_REQUIRED_SELF_HOSTED_DESCRIPTION + " " + IQ_CONNECTION_CLOUD_IGNORED_DESCRIPTION
}

// Create creates the resource and sets the initial Terraform state.
func (r *systemConfigIqConnectionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	// Call Update API
	plan := r.doUpdateRequest(ctx, &req.Plan, &resp.Diagnostics)
	if plan == nil {
		return
	}

	// Update State
	plan.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))
	diags := resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Read refreshes the Terraform state with the latest data.
func (r *systemConfigIqConnectionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// Retrieve values from state
	var state model.IqConnectionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting request data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	priorTimeout := state.ConnectionTimeout // save before MapFromApi overwrites for NXRM 3.86/87

	ctx = r.AuthContext(ctx)

	// Read API Call
	apiResponse, httpResponse, err := r.Services.Configuration.GetIqConnectionConfiguration(ctx)

	if err != nil {
		if httpResponse == nil {
			// A failed request may have no response (for example after a transport error)
			resp.Diagnostics.AddError(
				"Error Reading Sonatype IQ Connection Configuration",
				fmt.Sprintf("Unable to read Sonatype IQ Connection Configuration: %s", err),
			)
		} else if httpResponse.StatusCode == 404 {
			resp.State.RemoveResource(ctx)
			resp.Diagnostics.AddWarning(
				"Sonatype IQ Connection does not exist",
				fmt.Sprintf("Unable to read Sonatype IQ Connection Configuration: %d: %s", httpResponse.StatusCode, httpResponse.Status),
			)
		} else {
			resp.Diagnostics.AddError(
				"Error Reading Sonatype IQ Connection Configuration",
				fmt.Sprintf("Unable to read Sonatype IQ Connection Configuration: %s: %s", httpResponse.Status, err),
			)
		}
		return
	}

	// Update State based on Response
	state.MapFromApi(apiResponse)

	// Older NXRM versions (e.g. 3.86, 3.87) omit TimeoutSeconds from the GET
	// response. Preserve whatever is in state rather than writing null and
	// causing phantom drift against the schema default.
	if state.ConnectionTimeout.IsNull() {
		state.ConnectionTimeout = priorTimeout
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Keep the prior value of attributes Sonatype Nexus Repository Cloud cannot set
	resp.Diagnostics.Append(r.restoreCloudIgnoredAttributes(ctx, req.State, &resp.State)...)
}

// Update updates the resource and sets the updated Terraform state on success.
func (r *systemConfigIqConnectionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Call Update API
	plan := r.doUpdateRequest(ctx, &req.Plan, &resp.Diagnostics)
	if plan == nil {
		return
	}

	// Update State
	plan.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))
	diags := resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Delete deletes the resource and removes the Terraform state on success.
func (r *systemConfigIqConnectionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	ctx = r.AuthContext(ctx)

	// Disable API Call
	httpResponse, err := r.Services.Configuration.DisableIq(ctx)

	if err != nil {
		if httpResponse == nil {
			// A failed request may have no response (for example after a transport error)
			resp.Diagnostics.AddError(
				"Error disabling Sonatype IQ Connection Configuration",
				fmt.Sprintf("Unable to disable Sonatype IQ Connection Configuration: %s", err),
			)
		} else if httpResponse.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			resp.Diagnostics.AddWarning(
				"Sonatype IQ Connection does not exist",
				fmt.Sprintf("Unable to disable Sonatype IQ Connection Configuration: %d: %s", httpResponse.StatusCode, httpResponse.Status),
			)
		} else {
			resp.Diagnostics.AddError(
				"Error disabling Sonatype IQ Connection Configuration",
				fmt.Sprintf("Unable to disable Sonatype IQ Connection Configuration: %s: %s", httpResponse.Status, err),
			)
		}
		return
	}

	// Remove resource from State
	resp.State.RemoveResource(ctx)
}

func (r *systemConfigIqConnectionResource) doUpdateRequest(ctx context.Context, reqPlan *tfsdk.Plan, respDiags *diag.Diagnostics) *model.IqConnectionModel {
	var plan model.IqConnectionModel
	respDiags.Append(reqPlan.Get(ctx, &plan)...)

	if respDiags.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting request data has errors: %v", respDiags.Errors()))
		return nil
	}

	ctx = r.AuthContext(ctx)

	apiModel := sonatyperepo.NewIqConnectionXoWithDefaults()
	plan.MapToApi(apiModel)
	_, httpResponse, err := r.Services.Configuration.UpdateIqConnectionConfiguration(ctx, *apiModel)

	// Handle Error. A failed request may have no response (for example after a transport error).
	if err != nil && httpResponse == nil {
		respDiags.AddError(
			"Error setting Sonatype IQ Connection configuration",
			fmt.Sprintf("Error setting Sonatype IQ Connection configuration: %s", err),
		)
		return nil
	} else if err != nil {
		respDiags.AddError(
			"Error setting Sonatype IQ Connection configuration",
			fmt.Sprintf("Error setting Sonatype IQ Connection configuration: %d: %s", httpResponse.StatusCode, httpResponse.Status),
		)
		return nil
	} else if httpResponse.StatusCode != http.StatusNoContent && httpResponse.StatusCode != http.StatusOK { // 200 returned by NXRM 3.92.0+
		respDiags.AddError(
			"Error setting Sonatype IQ Connection configuration",
			fmt.Sprintf("Unexpected Response Code whilst setting Sonatype IQ Connection configuration: %d: %s", httpResponse.StatusCode, httpResponse.Status),
		)
	}

	return &plan
}

// ImportState imports the resource into Terraform state.
func (r *systemConfigIqConnectionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Since this is a singleton resource (system IQ configuration),
	// we don't need to validate the ID - any non-empty string is acceptable
	if req.ID == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID cannot be empty. Use any non-empty string (e.g., 'system-iq-config') to import the system IQ Server configuration.",
		)
		return
	}

	// Set the ID to a fixed value since this is a singleton resource
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("last_updated"), types.StringValue(time.Now().Format(time.RFC850)))...)
	// Attributes Sonatype Nexus Repository Cloud cannot set take their default, as a configuration without them plans. The
	// Read that follows the import keeps them.
	resp.Diagnostics.Append(r.setCloudIgnoredAttributeDefaults(ctx, &resp.State)...)

	tflog.Info(ctx, fmt.Sprintf("Imported system IQ Server configuration with ID: %s", req.ID))
}
