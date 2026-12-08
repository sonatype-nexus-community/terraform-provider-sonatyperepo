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

package repository

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	tfschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"terraform-provider-sonatyperepo/internal/provider/capability"
	"terraform-provider-sonatyperepo/internal/provider/common"
	"terraform-provider-sonatyperepo/internal/provider/model"
	"terraform-provider-sonatyperepo/internal/provider/repository/format"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"

	"github.com/sonatype-nexus-community/terraform-provider-shared/errors"
	"github.com/sonatype-nexus-community/terraform-provider-shared/schema"
)

const (
	REPOSITORY_ERROR_RESPONSE_PREFIX           = "Error response: "
	REPOSITORY_GENERAL_ERROR_RESPONSE_GENERAL  = REPOSITORY_ERROR_RESPONSE_PREFIX + " %s"
	REPOSITORY_GENERAL_ERROR_RESPONSE_WITH_ERR = REPOSITORY_ERROR_RESPONSE_PREFIX + " %s - %s"
	REPOSITORY_ERROR_DID_NOT_EXIST             = "%s %s Repository did not exist to %s"
	REPOSITORY_ERROR_UPDATE_FAILED             = "Error updating %s %s Repository"
)

// Generic to all Repository Resources
type repositoryResource struct {
	common.BaseResource
	RepositoryFormat format.RepositoryFormat
	RepositoryType   format.RepositoryType
}

// Metadata returns the resource type name.
func (r *repositoryResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = fmt.Sprintf("%s_%s", req.ProviderTypeName, r.RepositoryFormat.ResourceName(r.RepositoryType))
}

// Set Schema for this Resource
func (r *repositoryResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	schema := standardRepositorySchema(r.RepositoryFormat.Key(), r.RepositoryType, r.RepositoryFormat.AdditionalSchemaDescription())
	maps.Copy(schema.Attributes, r.RepositoryFormat.FormatSchemaAttributes())
	resp.Schema = schema
}

func (r *repositoryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	// Parse and validate plan
	plan, diags := r.validateAndParsePlan(ctx, req)
	if diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}

	// Setup context with auth
	ctx = r.AuthContext(ctx)

	// Build an API-safe copy of the plan that omits http_client.connection when the
	// user's config left it unset, so we don't send computed defaults to NXRM as if
	// they were explicitly configured. State is still populated from the original plan.
	apiPlan := suppressUnconfiguredConnectionFromConfig(ctx, plan, req.Config)

	// Verify IQ connection if needed for firewall
	if r.usesCapabilityBasedFirewall() && !r.verifyIQConnectionIfNeeded(ctx, apiPlan, &resp.Diagnostics) {
		return
	}

	// Create the repository
	if !r.createRepository(ctx, apiPlan, resp) {
		return
	}

	// Fetch complete data
	apiResponse, ok := r.readCreatedRepository(ctx, apiPlan, &resp.Diagnostics, &resp.State)
	if !ok {
		return
	}

	// Map to state
	stateModel := r.RepositoryFormat.UpdateStateFromApi(plan, apiResponse)
	// Copy various fields not returned by a READ from Plan (e.g., sensitive auth fields)
	stateModel = r.RepositoryFormat.UpdateStateFromPlanForNonApiFields(plan, stateModel)
	stateModel = preserveEmptyCleanup(plan, stateModel)
	stateModel = r.RepositoryFormat.UpdatePlanForState(stateModel)

	// Configure firewall if needed
	if r.usesCapabilityBasedFirewall() && r.isProxyWithFirewall() {
		stateModel = r.configureFirewall(ctx, apiPlan, stateModel, &resp.Diagnostics, &resp.State)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// Save to state
	resp.Diagnostics.Append(resp.State.Set(ctx, stateModel)...)
	// Keep the planned value of attributes Sonatype Nexus Repository Cloud does not return
	resp.Diagnostics.Append(r.restoreCloudIgnoredAttributes(ctx, req.Plan, &resp.State)...)
}

// suppressUnconfiguredConnectionFromConfig returns a copy of plan with
// HttpClient.Connection zeroed out (nil) if the raw Config left http_client.connection
// unset. This prevents outbound API requests from including a fully populated
// connection object made up entirely of schema-computed defaults, which NXRM would
// otherwise treat as explicitly-configured custom HTTP client settings.
//
// Proxy repository formats promote an HttpClient field (via embedding
// RepositoryProxyModel); non-proxy formats don't have one, in which case plan is
// returned unchanged. The original plan value is left untouched - callers should keep
// using it for anything that feeds into Terraform state.
func suppressUnconfiguredConnectionFromConfig(ctx context.Context, plan any, config tfsdk.Config) any {
	planVal := reflect.ValueOf(plan)
	if planVal.Kind() != reflect.Struct {
		return plan
	}

	httpClientField := planVal.FieldByName("HttpClient")
	if !httpClientField.IsValid() {
		// Not a proxy repository format - nothing to do
		return plan
	}

	// Decode raw Config into an instance of the same concrete type as plan
	configPtr := reflect.New(planVal.Type())
	diags := config.Get(ctx, configPtr.Interface())
	if diags.HasError() {
		return plan
	}

	configConnField := configPtr.Elem().FieldByName("HttpClient").FieldByName("Connection")
	if !configConnField.IsValid() || !configConnField.IsNil() {
		// Config explicitly set connection (or field doesn't exist) - leave plan untouched
		return plan
	}

	// Config left `connection` unset: clone plan and nil its Connection so the
	// outbound API request omits it, without touching the value used for state.
	clonePtr := reflect.New(planVal.Type())
	clonePtr.Elem().Set(planVal)
	clonePtr.Elem().FieldByName("HttpClient").FieldByName("Connection").Set(
		reflect.Zero(configConnField.Type()),
	)
	return clonePtr.Elem().Interface()
}

// preserveEmptyCleanup keeps an explicitly configured, empty `cleanup` object in state.
//
// NXRM returns no policy names both when `cleanup` was omitted and when it was configured with
// no policies, so the format models map an empty API cleanup to nil. When the prior value (the
// plan on create/update, the existing state on read) holds a non-nil `cleanup` with no policies,
// mapping it back to null would fail with "Provider produced inconsistent result after apply"
// (or produce a perpetual diff on refresh). In that case the prior empty value is retained.
// Where the prior value had policies and the API now returns none, that is genuine drift and is
// left as null. Models without a promoted Cleanup field are returned unchanged.
func preserveEmptyCleanup(prior, state any) any {
	priorVal := reflect.ValueOf(prior)
	stateVal := reflect.ValueOf(state)
	if priorVal.Kind() != reflect.Struct || stateVal.Kind() != reflect.Struct {
		return state
	}

	priorField := priorVal.FieldByName("Cleanup")
	if !priorField.IsValid() || priorField.Type() != reflect.TypeOf((*model.RepositoryCleanupModel)(nil)) {
		return state
	}
	priorCleanup, _ := priorField.Interface().(*model.RepositoryCleanupModel)
	if priorCleanup == nil || len(priorCleanup.PolicyNames) > 0 {
		return state
	}

	clonePtr := reflect.New(stateVal.Type())
	clonePtr.Elem().Set(stateVal)
	stateField := clonePtr.Elem().FieldByName("Cleanup")
	if !stateField.IsValid() || !stateField.IsNil() {
		return state
	}
	retained := *priorCleanup
	stateField.Set(reflect.ValueOf(&retained))
	return clonePtr.Elem().Interface()
}

// validateAndParsePlan retrieves and validates the plan
func (r *repositoryResource) validateAndParsePlan(ctx context.Context, req resource.CreateRequest) (interface{}, diag.Diagnostics) {
	plan, diags := r.RepositoryFormat.PlanAsModel(ctx, req.Plan)
	if diags.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting Plan data has errors: %v", diags.Errors()))
		return nil, diags
	}

	messages := r.RepositoryFormat.ValidatePlanForNxrmVersion(plan, r.NxrmVersion)
	messages = append(messages, r.validateFirewallQuarantineAndPccs(plan)...)
	if len(messages) > 0 {
		for _, m := range messages {
			diags.AddError(
				fmt.Sprintf("Plan is not supported for Sonatype Nexus Repository Manager: %s", r.NxrmVersion.String()),
				m,
			)
		}
	}
	return plan, diags
}

// validateFirewallQuarantineAndPccs rejects `quarantine = true` together with `pccs_enabled = true`
// on NXRM 3.94+ (GH-511). Those versions take a single inline `firewall.mode` in which PCCS and
// Quarantine are mutually exclusive, so the server resolves the pair to PCCS and reports
// quarantine back as false - contradicting the plan and failing the apply with "Provider produced
// inconsistent result after apply" after the repository has already been created. Earlier versions
// configure the two independently (Capability and removeQuarantined), so the pair stays valid there.
func (r *repositoryResource) validateFirewallQuarantineAndPccs(plan any) []string {
	if r.RepositoryType != format.REPO_TYPE_PROXY ||
		!r.NxrmVersion.SupportsInlineFirewall() ||
		!r.RepositoryFormat.SupportsRepositoryFirewallPccs() ||
		!r.RepositoryFormat.HasFirewallConfig(plan) {
		return nil
	}
	if r.RepositoryFormat.GetRepositoryFirewallEnabled(plan) &&
		r.RepositoryFormat.GetRepositoryFirewallQuarantineEnabled(plan) &&
		r.RepositoryFormat.GetRepositoryFirewallPccsEnabled(plan) {
		return []string{
			"repository_firewall.quarantine and repository_firewall.pccs_enabled cannot both be true: " +
				"Sonatype Nexus Repository 3.94.0 and later treat Quarantine and PCCS as mutually exclusive " +
				"Firewall modes (PCCS takes precedence). Set quarantine = false to use PCCS, or " +
				"pccs_enabled = false to use Quarantine.",
		}
	}
	return nil
}

// verifyIQConnectionIfNeeded checks IQ connection for proxy repositories with firewall enabled
func (r *repositoryResource) verifyIQConnectionIfNeeded(ctx context.Context, plan any, respDiags *diag.Diagnostics) bool {
	if r.RepositoryType != format.REPO_TYPE_PROXY || !r.RepositoryFormat.SupportsRepositoryFirewall() || !r.RepositoryFormat.GetRepositoryFirewallEnabled(plan) {
		return true
	}

	iqCheckResponse, httpResponse, err := r.Services.Configuration.VerifyIqConnection(ctx)
	if err != nil || httpResponse.StatusCode != http.StatusOK || !*iqCheckResponse.Success {
		respDiags.AddError("Sonatype IQ Connection not successful", "Unable to configure Repository Firewall as not connected to Sonatype IQ Server")
		return false
	}
	return true
}

// createRepository creates the repository via API
func (r *repositoryResource) createRepository(ctx context.Context, plan any, resp *resource.CreateResponse) bool {
	httpResponse, err := r.RepositoryFormat.DoCreateRequest(plan, r.Services.Repository, ctx)
	if err != nil {
		errors.HandleAPIError(
			fmt.Sprintf("Error creating %s %s Repository", r.RepositoryFormat.Key(), r.RepositoryType.String()),
			&err,
			httpResponse,
			&resp.Diagnostics,
		)
		return false
	}
	if !slices.Contains(r.RepositoryFormat.ApiCreateSuccessResponseCodes(), httpResponse.StatusCode) {
		errors.HandleAPIError(
			fmt.Sprintf("Creation of %s %s Repository was not successful", r.RepositoryFormat.Key(), r.RepositoryType.String()),
			&err,
			httpResponse,
			&resp.Diagnostics,
		)
		return false
	}
	return true
}

// readCreatedRepository fetches the repository data immediately after create.
// The 10 s middleware delay covers normal HA propagation; we retry twice with
// a 1 s pause as a backstop for nodes still under load.
func (r *repositoryResource) readCreatedRepository(ctx context.Context, plan interface{}, respDiags *diag.Diagnostics, respState *tfsdk.State) (interface{}, bool) {
	maxAttempts := 1
	if r.NodeCount > 1 {
		maxAttempts = 2
	}

	var (
		apiResponse  interface{}
		httpResponse *http.Response
		err          error
	)

	for attempt := 0; attempt < maxAttempts; attempt++ {
		apiResponse, httpResponse, err = r.RepositoryFormat.DoReadRequest(plan, r.Services.Repository, ctx)
		if err == nil && apiResponse != nil {
			return apiResponse, true
		}
		if attempt < maxAttempts-1 {
			tflog.Info(ctx, fmt.Sprintf("HA: repository not yet visible after create, retrying (%d/%d)", attempt+1, maxAttempts))
			time.Sleep(1 * time.Second)
		}
	}

	if err == nil {
		err = fmt.Errorf("repository not yet visible after create")
	}
	r.handleCreateReadError(ctx, httpResponse, err, respDiags, respState)
	return nil, false
}

// handleCreateReadError handles errors from the read operation after create
func (r *repositoryResource) handleCreateReadError(ctx context.Context, httpResponse *http.Response, err error, respDiags *diag.Diagnostics, respState *tfsdk.State) {
	if httpResponse != nil && httpResponse.StatusCode == http.StatusNotFound {
		respState.RemoveResource(ctx)
		errors.HandleAPIWarning(
			fmt.Sprintf(REPOSITORY_ERROR_DID_NOT_EXIST, r.RepositoryType.String(), r.RepositoryFormat.Key(), "read"),
			&err,
			httpResponse,
			respDiags,
		)
	} else {
		errors.HandleAPIError(
			fmt.Sprintf(REPOSITORY_ERROR_DID_NOT_EXIST, r.RepositoryType.String(), r.RepositoryFormat.Key(), "read"),
			&err,
			httpResponse,
			respDiags,
		)
	}
}

// isProxyWithFirewall checks if this is a proxy repository supporting firewall
func (r *repositoryResource) isProxyWithFirewall() bool {
	return r.RepositoryType == format.REPO_TYPE_PROXY && r.RepositoryFormat.SupportsRepositoryFirewall()
}

// usesCapabilityBasedFirewall reports whether firewall configuration for this
// Nexus Repository Manager version must go through the Capability API. NXRM 3.94+
// instead sets firewall mode inline on the repository payload itself (see
// format.ComputeFirewallMode), so none of the Capability-based orchestration below
// applies there.
func (r *repositoryResource) usesCapabilityBasedFirewall() bool {
	return r.NxrmVersion.SupportsCapabilities() && !r.NxrmVersion.SupportsInlineFirewall()
}

// configureFirewall handles firewall capability configuration for proxy repositories
func (r *repositoryResource) configureFirewall(ctx context.Context, plan interface{}, stateModel interface{}, respDiags *diag.Diagnostics, respState *tfsdk.State) interface{} {
	capabilityHelper := capability.NewCapabilityHelper(r.Client, common.CAPABILITY_TYPE_FIREWALL_AUDIT_QUARANTINE)
	auditAndQuarantineCapability := capabilityHelper.FindCapabilityByRepositoryId(ctx, r.RepositoryFormat.GetRepositoryId(stateModel), respDiags)

	if auditAndQuarantineCapability == nil && r.RepositoryFormat.HasFirewallConfig(plan) {
		auditAndQuarantineCapability = capabilityHelper.CreateCapability(
			ctx,
			r.RepositoryFormat.GetRepositoryId(plan),
			r.RepositoryFormat.GetRepositoryFirewallEnabled(plan),
			r.RepositoryFormat.GetRepositoryFirewallQuarantineEnabled(plan),
			respDiags,
		)
	} else if auditAndQuarantineCapability != nil {
		if !r.RepositoryFormat.HasFirewallConfig(plan) {
			capabilityHelper.DeleteCapability(ctx, *auditAndQuarantineCapability.Id, respDiags)

			// Refresh the Audit & Quarantine Capability - should be nil
			auditAndQuarantineCapability = capabilityHelper.FindCapabilityByRepositoryId(ctx, r.RepositoryFormat.GetRepositoryId(stateModel), respDiags)
		} else {
			var err error
			auditAndQuarantineCapability, err = capabilityHelper.UpdateCapability(
				ctx,
				*auditAndQuarantineCapability.Id,
				r.RepositoryFormat.GetRepositoryId(plan),
				r.RepositoryFormat.GetRepositoryFirewallEnabled(plan),
				r.RepositoryFormat.GetRepositoryFirewallQuarantineEnabled(plan),
				respDiags,
			)
			if err != nil {
				return stateModel
			}
		}
	}
	stateModel = r.RepositoryFormat.UpateStateWithCapability(stateModel, auditAndQuarantineCapability)

	// Handle PCCS if supported
	if r.RepositoryFormat.SupportsRepositoryFirewallPccs() && r.RepositoryFormat.GetRepositoryFirewallPccsEnabled(plan) {
		if !r.updateRepository(ctx, plan, stateModel, respDiags) {
			return stateModel
		}
		// Fetch complete data
		apiResponse, ok := r.readCreatedRepository(ctx, plan, respDiags, respState)
		if !ok {
			return stateModel
		}

		stateModel = r.RepositoryFormat.UpdateStateFromApi(stateModel, apiResponse)
		stateModel = r.RepositoryFormat.UpdatePlanForState(stateModel)
	}

	return stateModel
}

func (r *repositoryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// Retrieve values from state
	stateModel, diags := r.RepositoryFormat.StateAsModel(ctx, req.State)
	resp.Diagnostics.Append(diags...)

	// Handle any errors
	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting request data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	// Set API Context
	ctx = r.AuthContext(ctx)

	// Make API Request
	apiResponse, httpResponse, err := r.RepositoryFormat.DoReadRequest(stateModel, r.Services.Repository, ctx)

	// Handle any errors. A failed request may have no response (for example after a transport error).
	if err != nil {
		if httpResponse != nil && httpResponse.StatusCode == http.StatusNotFound {
			resp.State.RemoveResource(ctx)
			errors.HandleAPIWarning(
				fmt.Sprintf(REPOSITORY_ERROR_DID_NOT_EXIST, r.RepositoryType.String(), r.RepositoryFormat.Key(), "read"),
				&err,
				httpResponse,
				&resp.Diagnostics,
			)
		} else {
			errors.HandleAPIError(
				fmt.Sprintf(REPOSITORY_ERROR_DID_NOT_EXIST, r.RepositoryType.String(), r.RepositoryFormat.Key(), "read"),
				&err,
				httpResponse,
				&resp.Diagnostics,
			)
		}
		return
	}

	// Update State from Response
	priorStateModel := stateModel
	stateModel = r.RepositoryFormat.UpdateStateFromApi(stateModel, apiResponse)
	stateModel = preserveEmptyCleanup(priorStateModel, stateModel)
	resp.Diagnostics.Append(resp.State.Set(ctx, &stateModel)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Keep the prior value of attributes Sonatype Nexus Repository Cloud does not return
	resp.Diagnostics.Append(r.restoreCloudIgnoredAttributes(ctx, req.State, &resp.State)...)
}

func (r *repositoryResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Retrieve values from plan
	planModel, diags := r.RepositoryFormat.PlanAsModel(ctx, req.Plan)
	resp.Diagnostics.Append(diags...)

	// Retrieve values from state
	stateModel, diags := r.RepositoryFormat.StateAsModel(ctx, req.State)
	resp.Diagnostics.Append(diags...)

	if !resp.Diagnostics.HasError() {
		for _, m := range r.validateFirewallQuarantineAndPccs(planModel) {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Plan is not supported for Sonatype Nexus Repository Manager: %s", r.NxrmVersion.String()),
				m,
			)
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	// Setup context with auth
	ctx = r.AuthContext(ctx)

	// Build an API-safe copy of the plan that omits http_client.connection when the
	// user's config left it unset, so we don't send computed defaults to NXRM as if
	// they were explicitly configured. State is still populated from the original plan.
	apiPlanModel := suppressUnconfiguredConnectionFromConfig(ctx, planModel, req.Config)

	// Verify IQ connection if needed for firewall
	if r.usesCapabilityBasedFirewall() && !r.verifyIQConnectionIfNeeded(ctx, apiPlanModel, &resp.Diagnostics) {
		return
	}

	// Update the repository
	if !r.updateRepository(ctx, apiPlanModel, stateModel, &resp.Diagnostics) {
		return
	}

	// Fetch complete data
	apiResponse, ok := r.readCreatedRepository(ctx, apiPlanModel, &resp.Diagnostics, &resp.State)
	if !ok {
		return
	}

	// Map to state
	stateModel = r.RepositoryFormat.UpdateStateFromApi(stateModel, apiResponse)
	// Copy various fields not returned by a READ from Plan
	stateModel = r.RepositoryFormat.UpdateStateFromPlanForNonApiFields(planModel, stateModel)
	stateModel = preserveEmptyCleanup(planModel, stateModel)
	// Update State finally for Plan
	stateModel = r.RepositoryFormat.UpdatePlanForState(stateModel)

	// Configure firewall if needed
	if r.usesCapabilityBasedFirewall() && r.isProxyWithFirewall() {
		stateModel = r.configureFirewall(ctx, apiPlanModel, stateModel, &resp.Diagnostics, &resp.State)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// Save to state
	resp.Diagnostics.Append(resp.State.Set(ctx, stateModel)...)
	// Keep the planned value of attributes Sonatype Nexus Repository Cloud does not return
	resp.Diagnostics.Append(r.restoreCloudIgnoredAttributes(ctx, req.Plan, &resp.State)...)
}

func (r *repositoryResource) updateRepository(ctx context.Context, planModel, stateModel any, respDiags *diag.Diagnostics) bool {
	// Make API requet
	httpResponse, err := r.RepositoryFormat.DoUpdateRequest(planModel, stateModel, r.Services.Repository, ctx)

	// Handle any errors. A failed request may have no response (for example after a transport error).
	if err != nil {
		if httpResponse != nil && httpResponse.StatusCode == http.StatusNotFound {
			errors.HandleAPIWarning(
				fmt.Sprintf(REPOSITORY_ERROR_DID_NOT_EXIST, r.RepositoryType.String(), r.RepositoryFormat.Key(), "update"),
				&err,
				httpResponse,
				respDiags,
			)
		} else {
			// Any non-404 failure (e.g. a 400 from NXRM's own request validation) is not a
			// "repository did not exist" condition - report it as a plain update failure so
			// the diagnostic title doesn't misdirect from the actual server-reported reason,
			// which HandleAPIError still appends in full (see GH-491).
			errors.HandleAPIError(
				fmt.Sprintf(REPOSITORY_ERROR_UPDATE_FAILED, r.RepositoryFormat.Key(), r.RepositoryType.String()),
				&err,
				httpResponse,
				respDiags,
			)
		}
		return false
	}
	return true
}

func (r *repositoryResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Retrieve values from state
	state, diags := r.RepositoryFormat.StateAsModel(ctx, req.State)
	resp.Diagnostics.Append(diags...)

	// Handle any errors
	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting state data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	// Request Context
	ctx = r.AuthContext(ctx)

	// Make API request
	repoNameStructField := reflect.Indirect(reflect.ValueOf(state)).FieldByName("Name").Interface()
	repositoryName, ok := repoNameStructField.(basetypes.StringValue)
	if !ok {
		resp.Diagnostics.AddError(
			"Failed to determine Repository Name to delete from State",
			fmt.Sprintf("%s %s", REPOSITORY_ERROR_RESPONSE_PREFIX, repoNameStructField),
		)
		return
	}

	// Attempt deletion with retries
	success := r.attemptDeleteWithRetries(ctx, repositoryName.ValueString(), resp)
	if resp.Diagnostics.HasError() {
		return
	}

	// Check if deletion was successful after all retry attempts
	if !success {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Failed to delete %s %s Repository after 3 attempts", r.RepositoryFormat.Key(), r.RepositoryType.String()),
			fmt.Sprintf("Repository '%s' could not be deleted. This may be due to dependencies (e.g., group membership, routing rules) or internal Nexus state issues. Please check Nexus logs and ensure the repository is not referenced by other resources.", repositoryName.ValueString()),
		)
	}
}

func (r *repositoryResource) attemptDeleteWithRetries(ctx context.Context, repositoryName string, resp *resource.DeleteResponse) bool {
	maxAttempts := 3
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		httpResponse, err := r.RepositoryFormat.DoDeleteRequest(repositoryName, r.Services.Repository, ctx)

		// Trap 500 Error as they occur when Repo is not in appropriate internal state. A failed request may have no
		// response (for example after a transport error), which handleDeleteError reports.
		if httpResponse != nil && httpResponse.StatusCode == http.StatusInternalServerError {
			tflog.Info(ctx, fmt.Sprintf("Unexpected response when deleting %s %s Repository (attempt %d)", r.RepositoryFormat.Key(), r.RepositoryFormat, attempt))
			time.Sleep(5 * time.Second)
			continue
		}

		if err != nil {
			r.handleDeleteError(ctx, httpResponse, err, resp)
			return false
		}

		if httpResponse.StatusCode == http.StatusNoContent {
			return true
		}

		tflog.Warn(ctx, fmt.Sprintf("Unexpected response when deleting %s %s Repository (attempt %d/%d): %s",
			r.RepositoryFormat.Key(), r.RepositoryType.String(), attempt, maxAttempts, httpResponse.Status))
		time.Sleep(5 * time.Second)
	}
	return false
}

func (r *repositoryResource) handleDeleteError(ctx context.Context, httpResponse *http.Response, err error, resp *resource.DeleteResponse) {
	if httpResponse != nil && httpResponse.StatusCode == http.StatusNotFound {
		resp.State.RemoveResource(ctx)
		resp.Diagnostics.AddWarning(
			fmt.Sprintf(REPOSITORY_ERROR_DID_NOT_EXIST, r.RepositoryType.String(), r.RepositoryFormat.Key(), "delete"),
			fmt.Sprintf(REPOSITORY_GENERAL_ERROR_RESPONSE_GENERAL, httpResponse.Status),
		)
		return
	}
	// A failed request may have no response (for example after a transport error), and so no status
	status := "no response"
	if httpResponse != nil {
		status = httpResponse.Status
	}
	resp.Diagnostics.AddError(
		fmt.Sprintf(REPOSITORY_ERROR_DID_NOT_EXIST, r.RepositoryFormat.Key(), r.RepositoryFormat, "delete"),
		fmt.Sprintf(REPOSITORY_GENERAL_ERROR_RESPONSE_WITH_ERR, status, err),
	)
}

// ImportState imports the resource by name.
func (r *repositoryResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// The import ID is the repository name
	repositoryName := req.ID

	// Set API Context
	ctx = r.AuthContext(ctx)

	// Call format-specific import request to fetch repository data from API
	apiResponse, httpResponse, err := r.RepositoryFormat.DoImportRequest(repositoryName, r.Services.Repository, ctx)

	// Handle errors
	if err != nil {
		if httpResponse != nil && httpResponse.StatusCode == http.StatusNotFound {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Repository '%s' not found", repositoryName),
				fmt.Sprintf("The %s %s repository '%s' does not exist or you do not have permission to access it.",
					r.RepositoryFormat.Key(), r.RepositoryType.String(), repositoryName),
			)
		} else {
			errors.HandleAPIError(
				fmt.Sprintf("Error importing %s %s repository", r.RepositoryFormat.Key(), r.RepositoryType.String()),
				&err,
				httpResponse,
				&resp.Diagnostics,
			)
		}
		return
	}

	// Validate that the imported repository matches the expected format and type
	if err := r.RepositoryFormat.ValidateRepositoryForImport(apiResponse, r.RepositoryFormat.Key(), r.RepositoryType); err != nil {
		resp.Diagnostics.AddError(
			"Invalid repository type for import",
			fmt.Sprintf("The repository '%s' exists but is not a %s %s repository: %s",
				repositoryName, r.RepositoryFormat.Key(), r.RepositoryType.String(), err.Error()),
		)
		return
	}

	// UpdateStateFromApi expects an empty instance of the proper model type and returns a populated one
	// Pass nil as the first parameter - UpdateStateFromApi will create the proper model type
	stateModel := r.RepositoryFormat.UpdateStateFromApi(nil, apiResponse)

	// Update plan for state (sets last_updated timestamp)
	stateModel = r.RepositoryFormat.UpdatePlanForState(stateModel)

	// If PROXY that Supports Repository Firewall - check for any existing Capability
	if r.usesCapabilityBasedFirewall() && r.RepositoryType == format.REPO_TYPE_PROXY && r.RepositoryFormat.SupportsRepositoryFirewall() {
		// See if Capability alread exists
		capabilityHelper := capability.NewCapabilityHelper(r.Client, common.CAPABILITY_TYPE_FIREWALL_AUDIT_QUARANTINE)
		auditAndQuarantineCapability := capabilityHelper.FindCapabilityByRepositoryId(ctx, r.RepositoryFormat.GetRepositoryId(stateModel), &resp.Diagnostics)
		if auditAndQuarantineCapability != nil {
			auditAndQuarantineCapability, err = capabilityHelper.UpdateCapability(
				ctx,
				*auditAndQuarantineCapability.Id,
				r.RepositoryFormat.GetRepositoryId(stateModel),
				r.RepositoryFormat.GetRepositoryFirewallEnabled(stateModel),
				r.RepositoryFormat.GetRepositoryFirewallQuarantineEnabled(stateModel),
				&resp.Diagnostics,
			)
			if err != nil {
				return
			}
		}
		stateModel = r.RepositoryFormat.UpateStateWithCapability(stateModel, auditAndQuarantineCapability)
	}

	// Set the state
	resp.Diagnostics.Append(resp.State.Set(ctx, stateModel)...)
	// Attributes Sonatype Nexus Repository Cloud does not return take their default, as a configuration without them plans
	resp.Diagnostics.Append(r.setCloudIgnoredAttributeDefaults(ctx, &resp.State)...)
}

func standardRepositorySchema(repoFormat string, repoType format.RepositoryType, additionalDescription string) tfschema.Schema {
	storageAttributes := map[string]tfschema.Attribute{
		// Optional so that the same configuration works on Sonatype Nexus Repository Cloud; ModifyPlan
		// requires it for self-hosted Sonatype Nexus Repository (see checkBlobStoreName)
		"blob_store_name": schema.ResourceOptionalString(BLOB_STORE_NAME_DESCRIPTION),
		"strict_content_type_validation": schema.ResourceRequiredBool(
			"Whether this Repository validates that all content uploaded to this repository is of a MIME type appropriate for the repository format",
		),
	}

	// Write Policy is only for Hosted Repositories
	if repoType == format.REPO_TYPE_HOSTED {
		storageAttributes["write_policy"] = schema.ResourceRequiredStringEnum(
			"Controls if deployments of and updates to assets are allowed",
			[]string{common.WRITE_POLICY_ALLOW, common.WRITE_POLICY_ALLOW_ONCE, common.WRITE_POLICY_DENY}...,
		)
	}

	// LatestPolicy is only for Docker and OCI Hosted Repositories -- both reuse the same
	// DockerHostedStorageAttributes API shape (see model.dockerHostedStorageModel).
	if (repoFormat == common.REPO_FORMAT_DOCKER || repoFormat == common.REPO_FORMAT_OCI) && repoType == format.REPO_TYPE_HOSTED {
		storageAttributes["latest_policy"] = schema.ResourceOptionalBoolWithDefault(
			`Whether to allow redeploying the 'latest' tag but defer to the Deployment Policy for all other tags. Only applicable for Hosted Docker/OCI Repositories when Deployment Policy is set to Disable.

  **NOTE:** The APIs for Sonatype Nexus Repository do not currently allow for reading this value - hence during import this may result in terraform plan changes as we defualt to false.`,
			false,
		)
	}
	return tfschema.Schema{
		Description: fmt.Sprintf("Manage %s %s Repositories.%s", cases.Title(language.Und).String(repoType.String()), repoFormat, additionalDescription),
		Attributes: map[string]tfschema.Attribute{
			"name": schema.ResourceRequiredStringWithPlanModifier(
				"Name of the Repository",
				[]planmodifier.String{stringplanmodifier.RequiresReplace()},
			),
			"url": schema.ResourceOptionalStringWithPlanModifier(
				"URL to access the Repository",
				[]planmodifier.String{stringplanmodifier.UseStateForUnknown()}...,
			),
			"online":  schema.ResourceRequiredBool("Whether this Repository is online and accepting incoming requests"),
			"storage": schema.ResourceRequiredSingleNestedAttribute("Storage configuration for this Repository", storageAttributes),
			"cleanup": schema.ResourceOptionalSingleNestedAttribute("Repository Cleanup configuration",
				map[string]tfschema.Attribute{
					"policy_names": schema.ResourceOptionalStringSet("Set of Cleanup Policies that will apply to this Repository"),
				},
			),
			"last_updated": schema.ResourceLastUpdated(),
		},
	}
}
