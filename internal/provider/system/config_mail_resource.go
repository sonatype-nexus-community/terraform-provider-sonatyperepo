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
	"time"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	tfschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"

	"terraform-provider-sonatyperepo/internal/provider/common"
	"terraform-provider-sonatyperepo/internal/provider/model"

	"github.com/sonatype-nexus-community/terraform-provider-shared/schema"
)

// Ensure resource satisfies various resource interfaces.
var (
	_ resource.Resource                = &systemConfigMailResource{}
	_ resource.ResourceWithImportState = &systemConfigMailResource{}
	_ resource.ResourceWithModifyPlan  = &systemConfigMailResource{}
)

// systemConfigMailResource is the resource implementation.
type systemConfigMailResource struct {
	common.BaseResource
}

// NewSystemConfigMailResource is a helper function to simplify the provider implementation.
func NewSystemConfigMailResource() resource.Resource {
	return &systemConfigMailResource{}
}

// Metadata returns the resource type name.
func (r *systemConfigMailResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_system_config_mail"
}

// ModifyPlan fails the plan in Cloud mode, because Sonatype Nexus Repository Cloud does not support this resource.
func (r *systemConfigMailResource) ModifyPlan(_ context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	r.FailPlanIfNotSupportedOnCloud("system_config_mail", req, resp)
}

// Schema defines the schema for the resource.
func (r *systemConfigMailResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = tfschema.Schema{
		Description: "Configure the System Email Server",
		Attributes: map[string]tfschema.Attribute{
			"enabled":                           schema.ResourceRequiredBool("Whether Email Server is enabled"),
			"host":                              schema.ResourceRequiredString("SMTP Server Hostname"),
			"port":                              schema.ResourceRequiredInt64("SMTP Server Port"),
			"username":                          schema.ResourceOptionalString("Username to use for authentication with SMTP Server"),
			"password":                          schema.ResourceSensitiveString("Password to use for authentication with SMTP Server"),
			"from_address":                      schema.ResourceRequiredString("From Address to use when sending emails"),
			"subject_prefix":                    schema.ResourceOptionalString("A prefix to use in Subject Lines for emails that are sent"),
			"start_tls_enabled":                 schema.ResourceRequiredBool("Enable STARTTLS support for insecure connections"),
			"start_tls_required":                schema.ResourceRequiredBool("Require STARTTLS support"),
			"ssl_on_connect_enabled":            schema.ResourceRequiredBool("Enable SSL/TLS encryption upon connection"),
			"ssl_server_identity_check_enabled": schema.ResourceRequiredBool("Enable server identity check"),
			"nexus_trust_store_enabled":         schema.ResourceRequiredBool("Use certificate connected to the Nexus Repository Truststore"),
			"last_updated":                      schema.ResourceLastUpdated(),
		},
	}
}

// ImportState imports the resource into Terraform state.
func (r *systemConfigMailResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Since this is a singleton resource (system email configuration),
	// we don't need to validate the ID - any non-empty string is acceptable
	if req.ID == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			"Import ID cannot be empty. Use any non-empty string (e.g., 'system-email-config') to import the system email configuration.",
		)
		return
	}

	// Set the ID to a fixed value since this is a singleton resource
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("last_updated"), types.StringValue("system-email-config"))...)

	tflog.Info(ctx, fmt.Sprintf("Imported system email configuration with ID: %s", req.ID))
}

// Create creates the resource and sets the initial Terraform state.
func (r *systemConfigMailResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	// Retrieve values from plan
	var plan model.EmailConfigurationModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &plan)...)

	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting request data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	// Call API to Create
	ctx = r.AuthContext(ctx)

	requestPayload := sonatyperepo.ApiEmailConfiguration{
		Enabled:                       plan.Enabled.ValueBoolPointer(),
		Host:                          plan.Host.ValueStringPointer(),
		Port:                          int32(*plan.Port.ValueInt64Pointer()),
		Username:                      plan.Username.ValueStringPointer(),
		Password:                      plan.Password.ValueStringPointer(),
		FromAddress:                   plan.FromAddress.ValueStringPointer(),
		SubjectPrefix:                 plan.SubjectPrefix.ValueStringPointer(),
		StartTlsEnabled:               plan.StartTLSEnabled.ValueBoolPointer(),
		StartTlsRequired:              plan.StartTLSRequired.ValueBoolPointer(),
		SslOnConnectEnabled:           plan.SSLOnConnectEnabled.ValueBoolPointer(),
		SslServerIdentityCheckEnabled: plan.SSLServerIdentityCheckEnabled.ValueBoolPointer(),
		NexusTrustStoreEnabled:        plan.NexusTrustStoreEnabled.ValueBoolPointer(),
	}
	apiResponse, err := r.Services.Configuration.SetEmailConfiguration(ctx, requestPayload)

	// Handle Error
	if err != nil {
		resp.Diagnostics.AddError(
			"Error setting Mail Server configuration",
			fmt.Sprintf("Error setting Mail Server configuration: %d: %s", apiResponse.StatusCode, apiResponse.Status),
		)
		return
	} else if apiResponse.StatusCode != http.StatusNoContent {
		resp.Diagnostics.AddError(
			"Error setting Mail Server configuration",
			fmt.Sprintf("Unexpected Response Code whilst setting Mail Server configuration: %d: %s", apiResponse.StatusCode, apiResponse.Status),
		)
	}

	plan.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))
	diags := resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Read refreshes the Terraform state with the latest data.
func (r *systemConfigMailResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// Retrieve values from state
	var state model.EmailConfigurationModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting request data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	ctx = r.AuthContext(ctx)

	// Read API Call
	apiResponse, httpResponse, err := r.Services.Configuration.GetEmailConfiguration(ctx)

	if err != nil {
		if httpResponse.StatusCode == 404 {
			resp.State.RemoveResource(ctx)
			resp.Diagnostics.AddWarning(
				"System Email Configuration does not exist",
				fmt.Sprintf("Unable to read System Email Configuration: %d: %s", httpResponse.StatusCode, httpResponse.Status),
			)
		} else {
			resp.Diagnostics.AddError(
				"Error Reading System Email Configuration",
				fmt.Sprintf("Unable to read System Email Configuration: %s: %s", httpResponse.Status, err),
			)
		}
		return
	} else {
		// Update State
		state.MapFromApi(apiResponse)

		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}
}

// Update updates the resource and sets the updated Terraform state on success.
func (r *systemConfigMailResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Retrieve values from plan & state
	var plan model.EmailConfigurationModel
	var state model.EmailConfigurationModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting plan data has errors: %v", resp.Diagnostics.Errors()))
		return
	}
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting state data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	ctx = r.AuthContext(ctx)

	// Call API to Update
	requestPayload := sonatyperepo.ApiEmailConfiguration{
		Enabled:                       plan.Enabled.ValueBoolPointer(),
		Host:                          plan.Host.ValueStringPointer(),
		Port:                          int32(*plan.Port.ValueInt64Pointer()),
		Username:                      plan.Username.ValueStringPointer(),
		Password:                      plan.Password.ValueStringPointer(),
		FromAddress:                   plan.FromAddress.ValueStringPointer(),
		SubjectPrefix:                 plan.SubjectPrefix.ValueStringPointer(),
		StartTlsEnabled:               plan.StartTLSEnabled.ValueBoolPointer(),
		StartTlsRequired:              plan.StartTLSRequired.ValueBoolPointer(),
		SslOnConnectEnabled:           plan.SSLOnConnectEnabled.ValueBoolPointer(),
		SslServerIdentityCheckEnabled: plan.SSLServerIdentityCheckEnabled.ValueBoolPointer(),
		NexusTrustStoreEnabled:        plan.NexusTrustStoreEnabled.ValueBoolPointer(),
	}
	apiResponse, err := r.Services.Configuration.SetEmailConfiguration(ctx, requestPayload)

	// Handle Error
	if err != nil {
		resp.Diagnostics.AddError(
			"Error setting Mail Server configuration",
			fmt.Sprintf("Error setting Mail Server configuration: %d: %s", apiResponse.StatusCode, apiResponse.Status),
		)
		return
	} else if apiResponse.StatusCode != http.StatusNoContent {
		resp.Diagnostics.AddError(
			"Error setting Mail Server configuration",
			fmt.Sprintf("Unexpected Response Code whilst setting Mail Server configuration: %d: %s", apiResponse.StatusCode, apiResponse.Status),
		)
	}

	plan.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))
	diags := resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

}

// Delete deletes the resource and removes the Terraform state on success.
func (r *systemConfigMailResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Retrieve values from state
	var state model.EmailConfigurationModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting state data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	ctx = r.AuthContext(ctx)

	apiResponse, err := r.Services.Configuration.DeleteEmailConfiguration(ctx)

	// Handle Error
	if err != nil {
		resp.Diagnostics.AddError(
			"Error removing SMTP Mail Server configuration",
			fmt.Sprintf("Error removing SMTP Mail Server configuration: %d: %s", apiResponse.StatusCode, apiResponse.Status),
		)
		return
	} else if apiResponse.StatusCode != http.StatusNoContent {
		resp.Diagnostics.AddError(
			"Error removing SMTP Mail Server configuration",
			fmt.Sprintf("Unexpected Response Code whilst removing SMTP Mail Server configuration: %d: %s", apiResponse.StatusCode, apiResponse.Status),
		)
	}
}
