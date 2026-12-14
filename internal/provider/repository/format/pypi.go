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

package format

import (
	"context"
	"maps"
	"net/http"
	"terraform-provider-sonatyperepo/internal/provider/common"
	"terraform-provider-sonatyperepo/internal/provider/model"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	tfschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
	"github.com/sonatype-nexus-community/terraform-provider-shared/schema"
)

type PyPiRepositoryFormat struct {
	BaseRepositoryFormat
}

type PyPiRepositoryFormatHosted struct {
	PyPiRepositoryFormat
}

type PyPiRepositoryFormatProxy struct {
	PyPiRepositoryFormat
}

type PyPiRepositoryFormatGroup struct {
	PyPiRepositoryFormat
}

// --------------------------------------------
// Generic PyPi Format Functions
// --------------------------------------------
func (f *PyPiRepositoryFormat) Key() string {
	return common.REPO_FORMAT_PYPI
}

func (f *PyPiRepositoryFormat) ResourceName(repoType RepositoryType) string {
	return resourceName(f.Key(), repoType)
}

// --------------------------------------------
// Hosted PyPi Format Functions
// --------------------------------------------
func (f *PyPiRepositoryFormatHosted) DoCreateRequest(plan any, apiClient common.RepositoryManagementService, ctx context.Context) (*http.Response, error) {
	// Cast to correct Plan Model Type
	planModel := (plan).(model.RepositoryPyPiHostedModel)

	// Call API to Create
	return apiClient.CreatePypiHostedRepository(ctx, planModel.ToApiCreateModel())
}

func (f *PyPiRepositoryFormatHosted) DoReadRequest(state any, apiClient common.RepositoryManagementService, ctx context.Context) (any, *http.Response, error) {
	// Cast to correct State Model Type
	stateModel := (state).(model.RepositoryPyPiHostedModel)

	// Call to API to Read
	apiResponse, httpResponse, err := apiClient.GetPypiHostedRepository(ctx, stateModel.Name.ValueString())
	if err != nil {
		return nil, httpResponse, err
	}
	return *apiResponse, httpResponse, err
}

func (f *PyPiRepositoryFormatHosted) DoUpdateRequest(plan any, state any, apiClient common.RepositoryManagementService, ctx context.Context) (*http.Response, error) {
	// Cast to correct Plan Model Type
	planModel := (plan).(model.RepositoryPyPiHostedModel)

	// Cast to correct State Model Type
	stateModel := (state).(model.RepositoryPyPiHostedModel)

	// Call API to Create
	return apiClient.UpdatePypiHostedRepository(ctx, stateModel.Name.ValueString(), planModel.ToApiUpdateModel())
}

func (f *PyPiRepositoryFormatHosted) FormatSchemaAttributes() map[string]tfschema.Attribute {
	return commonHostedSchemaAttributes()
}

func (f *PyPiRepositoryFormatHosted) PlanAsModel(ctx context.Context, plan tfsdk.Plan) (any, diag.Diagnostics) {
	var planModel model.RepositoryPyPiHostedModel
	return planModel, plan.Get(ctx, &planModel)
}

func (f *PyPiRepositoryFormatHosted) StateAsModel(ctx context.Context, state tfsdk.State) (any, diag.Diagnostics) {
	var stateModel model.RepositoryPyPiHostedModel
	return stateModel, state.Get(ctx, &stateModel)
}

func (f *PyPiRepositoryFormatHosted) UpdatePlanForState(plan any) any {
	var planModel = (plan).(model.RepositoryPyPiHostedModel)
	planModel.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))
	return planModel
}

func (f *PyPiRepositoryFormatHosted) UpdateStateFromApi(state any, api any) any {
	var stateModel model.RepositoryPyPiHostedModel
	// During import, state might be nil, so we create a new model
	if state != nil {
		stateModel = (state).(model.RepositoryPyPiHostedModel)
	}
	stateModel.FromApiModel((api).(sonatyperepo.SimpleApiHostedRepository))
	return stateModel
}

// DoImportRequest implements the import functionality for PyPI Hosted repositories
func (f *PyPiRepositoryFormatHosted) DoImportRequest(repositoryName string, apiClient common.RepositoryManagementService, ctx context.Context) (any, *http.Response, error) {
	// Call to API to Read repository for import
	apiResponse, httpResponse, err := apiClient.GetPypiHostedRepository(ctx, repositoryName)
	if err != nil {
		return nil, httpResponse, err
	}
	return *apiResponse, httpResponse, nil
}

// --------------------------------------------
// PROXY PyPi Format Functions
// --------------------------------------------
func (f *PyPiRepositoryFormatProxy) DoCreateRequest(plan any, apiClient common.RepositoryManagementService, ctx context.Context) (*http.Response, error) {
	// Cast to correct Plan Model Type
	planModel := (plan).(model.RepositoryPyPiProxyModel)

	// Compute inline firewall mode (NXRM 3.94+); ignored by pre-3.94 service implementations
	firewallMode := ComputeFirewallMode(f, planModel)

	// Call API to Create
	return apiClient.CreatePypiProxyRepository(ctx, planModel.ToApiCreateModel(), &firewallMode)
}

func (f *PyPiRepositoryFormatProxy) DoReadRequest(state any, apiClient common.RepositoryManagementService, ctx context.Context) (any, *http.Response, error) {
	// Cast to correct State Model Type
	stateModel := (state).(model.RepositoryPyPiProxyModel)

	// Call to API to Read
	apiResponse, firewallMode, httpResponse, err := apiClient.GetPypiProxyRepository(ctx, stateModel.Name.ValueString())
	if err != nil {
		return nil, httpResponse, err
	}
	return ProxyApiResponseWithFirewall{Repository: *apiResponse, FirewallMode: firewallMode}, httpResponse, err
}

func (f *PyPiRepositoryFormatProxy) DoUpdateRequest(plan any, state any, apiClient common.RepositoryManagementService, ctx context.Context) (*http.Response, error) {
	// Cast to correct Plan Model Type
	planModel := (plan).(model.RepositoryPyPiProxyModel)

	// Cast to correct State Model Type
	stateModel := (state).(model.RepositoryPyPiProxyModel)

	// Compute inline firewall mode (NXRM 3.94+); ignored by pre-3.94 service implementations
	firewallMode := ComputeFirewallMode(f, planModel)

	// Call API to Create
	return apiClient.UpdatePypiProxyRepository(ctx, stateModel.Name.ValueString(), planModel.ToApiUpdateModel(), &firewallMode)
}

// DoImportRequest implements the import functionality for PyPI Proxy repositories
func (f *PyPiRepositoryFormatProxy) DoImportRequest(repositoryName string, apiClient common.RepositoryManagementService, ctx context.Context) (any, *http.Response, error) {
	// Call to API to Read repository for import
	apiResponse, firewallMode, httpResponse, err := apiClient.GetPypiProxyRepository(ctx, repositoryName)
	if err != nil {
		return nil, httpResponse, err
	}
	return ProxyApiResponseWithFirewall{Repository: *apiResponse, FirewallMode: firewallMode}, httpResponse, nil
}

func (f *PyPiRepositoryFormatProxy) FormatSchemaAttributes() map[string]tfschema.Attribute {
	additionalAttributes := commonProxySchemaAttributes(f.SupportsRepositoryFirewall(), f.SupportsRepositoryFirewallPccs(), f.SupportsPreemptiveAuthentication())
	maps.Copy(additionalAttributes, pypiProxySchemaAttributes())
	return additionalAttributes
}

// pypiProxySchemaAttributes defines `pypi`, the PyPI specific configuration of a proxy (GH-590).
// NXRM 3.97+ always has a Remote Index Path (/simple unless set), so `pypi` is Computed with a
// matching default, and `remote_index_path` defaults to the same - a configuration that omits either
// plans no changes, while a value changed outside Terraform shows as drift.
func pypiProxySchemaAttributes() map[string]tfschema.Attribute {
	thisAttr := schema.ResourceComputedOptionalSingleNestedAttribute(
		"PyPI specific configuration for this Repository",
		map[string]tfschema.Attribute{
			"remote_index_path": schema.ResourceOptionalStringWithDefault(
				"Remote Index Path: the suffix appended to the Remote URL to reach the PyPI Simple API (NXRM `pypi.suffix`), "+
					"for a remote index that does not serve `/simple` (for example `/cpu` with a Remote URL of `https://download.pytorch.org/whl`). "+
					"Requires Sonatype Nexus Repository 3.97.0 or later - ignored, with a warning, on earlier versions",
				common.DEFAULT_PYPI_REMOTE_INDEX_PATH,
			),
		},
	)
	thisAttr.Default = objectdefault.StaticValue(types.ObjectValueMust(
		map[string]attr.Type{"remote_index_path": types.StringType},
		map[string]attr.Value{"remote_index_path": types.StringValue(common.DEFAULT_PYPI_REMOTE_INDEX_PATH)},
	))
	thisAttr.PlanModifiers = []planmodifier.Object{
		objectplanmodifier.UseStateForUnknown(),
	}
	return map[string]tfschema.Attribute{
		"pypi": thisAttr,
	}
}

// PyPI proxy is one of only three formats (alongside Maven and Terraform) whose NXRM API
// supports pre-emptive authentication - see GH-493.
func (f *PyPiRepositoryFormatProxy) SupportsPreemptiveAuthentication() bool {
	return true
}

func (f *PyPiRepositoryFormatProxy) PlanAsModel(ctx context.Context, plan tfsdk.Plan) (any, diag.Diagnostics) {
	var planModel model.RepositoryPyPiProxyModel
	return planModel, plan.Get(ctx, &planModel)
}

func (f *PyPiRepositoryFormatProxy) StateAsModel(ctx context.Context, state tfsdk.State) (any, diag.Diagnostics) {
	var stateModel model.RepositoryPyPiProxyModel
	return stateModel, state.Get(ctx, &stateModel)
}

func (f *PyPiRepositoryFormatProxy) UpdatePlanForState(plan any) any {
	var planModel = (plan).(model.RepositoryPyPiProxyModel)
	planModel.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))
	return planModel
}

func (f *PyPiRepositoryFormatProxy) UpdateStateFromApi(state any, api any) any {
	var stateModel model.RepositoryPyPiProxyModel
	// During import, state might be nil, so we create a new model
	if state != nil {
		stateModel = (state).(model.RepositoryPyPiProxyModel)
	}

	// NXRM 3.94+ returns the repository wrapped with its inline firewall mode; use that
	// directly instead of the Capability-based UpateStateWithCapability path.
	if wrapped, ok := api.(ProxyApiResponseWithFirewall); ok {
		stateModel.FromApiModel((wrapped.Repository).(sonatyperepo.PyPiProxyApiRepository))
		if wrapped.FirewallMode != nil {
			keep, enabled, quarantine, pccsEnabled := ResolveFirewallBlockFlags(stateModel.FirewallAuditAndQuarantine != nil, *wrapped.FirewallMode)
			if !keep {
				stateModel.FirewallAuditAndQuarantine = nil
			} else {
				if stateModel.FirewallAuditAndQuarantine == nil {
					stateModel.FirewallAuditAndQuarantine = model.NewFirewallAuditAndQuarantineWithPccsModelWithDefaults()
				}
				stateModel.FirewallAuditAndQuarantine.CapabilityId = types.StringNull()
				stateModel.FirewallAuditAndQuarantine.Enabled = types.BoolValue(enabled)
				stateModel.FirewallAuditAndQuarantine.Quarantine = types.BoolValue(quarantine)
				stateModel.FirewallAuditAndQuarantine.PccsEnabled = types.BoolValue(pccsEnabled)
			}
		}
		return stateModel
	}

	stateModel.FromApiModel((api).(sonatyperepo.PyPiProxyApiRepository))
	return stateModel
}

func (f *PyPiRepositoryFormatProxy) UpdateStateFromPlanForNonApiFields(plan, state any) any {
	var planModel = (plan).(model.RepositoryPyPiProxyModel)
	var stateModel model.RepositoryPyPiProxyModel
	// During import, state might be nil, so we create a new model
	if state != nil {
		stateModel = (state).(model.RepositoryPyPiProxyModel)
	}

	stateModel.MapMissingApiFieldsFromPlan(planModel)
	stateModel.FirewallAuditAndQuarantine = ReconcileFirewallBlockWithPccsPlan(stateModel.FirewallAuditAndQuarantine, planModel.FirewallAuditAndQuarantine)
	return stateModel
}

// PyPI Proxy Repositories support Repository Firewall PCCS
func (f *PyPiRepositoryFormatProxy) SupportsRepositoryFirewallPccs() bool {
	return true
}

func (f *PyPiRepositoryFormatProxy) GetRepositoryId(state any) string {
	var stateModel model.RepositoryPyPiProxyModel
	// During import, state might be nil, so we create a new model
	if state != nil {
		stateModel = (state).(model.RepositoryPyPiProxyModel)
	}
	return stateModel.Name.ValueString()
}

func (f *PyPiRepositoryFormatProxy) UpateStateWithCapability(state any, capability *sonatyperepo.CapabilityDTO) any {
	var stateModel = (state).(model.RepositoryPyPiProxyModel)
	if capability != nil {
		if stateModel.FirewallAuditAndQuarantine == nil {
			stateModel.FirewallAuditAndQuarantine = model.NewFirewallAuditAndQuarantineWithPccsModelWithDefaults()
		}
		stateModel.FirewallAuditAndQuarantine.MapFromCapabilityDTO(capability)
	}
	return stateModel
}

// Returns true only if `repository_firewall` block is supplied
func (f *PyPiRepositoryFormatProxy) HasFirewallConfig(state any) bool {
	var stateModel model.RepositoryPyPiProxyModel
	// During import, state might be nil, so we create a new model
	if state != nil {
		stateModel = (state).(model.RepositoryPyPiProxyModel)
	}
	if stateModel.FirewallAuditAndQuarantine != nil {
		return true
	}
	return false
}

func (f *PyPiRepositoryFormatProxy) GetRepositoryFirewallEnabled(state any) bool {
	var stateModel model.RepositoryPyPiProxyModel
	// During import, state might be nil, so we create a new model
	if state != nil {
		stateModel = (state).(model.RepositoryPyPiProxyModel)
	}
	if stateModel.FirewallAuditAndQuarantine == nil {
		return false
	}
	return stateModel.FirewallAuditAndQuarantine.Enabled.ValueBool()
}

func (f *PyPiRepositoryFormatProxy) GetRepositoryFirewallQuarantineEnabled(state any) bool {
	var stateModel model.RepositoryPyPiProxyModel
	// During import, state might be nil, so we create a new model
	if state != nil {
		stateModel = (state).(model.RepositoryPyPiProxyModel)
	}
	return stateModel.FirewallAuditAndQuarantine.Quarantine.ValueBool()
}

func (f *PyPiRepositoryFormatProxy) GetRepositoryFirewallPccsEnabled(state any) bool {
	var stateModel model.RepositoryPyPiProxyModel
	// During import, state might be nil, so we create a new model
	if state != nil {
		stateModel = (state).(model.RepositoryPyPiProxyModel)
	}
	if stateModel.FirewallAuditAndQuarantine != nil {
		return stateModel.FirewallAuditAndQuarantine.PccsEnabled.ValueBool()
	} else {
		return false
	}
}

// --------------------------------------------
// GORUP PyPi Format Functions
// --------------------------------------------
func (f *PyPiRepositoryFormatGroup) DoCreateRequest(plan any, apiClient common.RepositoryManagementService, ctx context.Context) (*http.Response, error) {
	// Cast to correct Plan Model Type
	planModel := (plan).(model.RepositoryPyPiGroupModel)

	// Call API to Create
	return apiClient.CreatePypiGroupRepository(ctx, planModel.ToApiCreateModel())
}

func (f *PyPiRepositoryFormatGroup) DoReadRequest(state any, apiClient common.RepositoryManagementService, ctx context.Context) (any, *http.Response, error) {
	// Cast to correct State Model Type
	stateModel := (state).(model.RepositoryPyPiGroupModel)

	// Call to API to Read
	apiResponse, httpResponse, err := apiClient.GetPypiGroupRepository(ctx, stateModel.Name.ValueString())
	if err != nil {
		return nil, httpResponse, err
	}
	return *apiResponse, httpResponse, err
}

func (f *PyPiRepositoryFormatGroup) DoUpdateRequest(plan any, state any, apiClient common.RepositoryManagementService, ctx context.Context) (*http.Response, error) {
	// Cast to correct Plan Model Type
	planModel := (plan).(model.RepositoryPyPiGroupModel)

	// Cast to correct State Model Type
	stateModel := (state).(model.RepositoryPyPiGroupModel)

	// Call API to Create
	return apiClient.UpdatePypiGroupRepository(ctx, stateModel.Name.ValueString(), planModel.ToApiUpdateModel())
}

func (f *PyPiRepositoryFormatGroup) FormatSchemaAttributes() map[string]tfschema.Attribute {
	return commonGroupSchemaAttributes(true)
}

func (f *PyPiRepositoryFormatGroup) PlanAsModel(ctx context.Context, plan tfsdk.Plan) (any, diag.Diagnostics) {
	var planModel model.RepositoryPyPiGroupModel
	return planModel, plan.Get(ctx, &planModel)
}

func (f *PyPiRepositoryFormatGroup) StateAsModel(ctx context.Context, state tfsdk.State) (any, diag.Diagnostics) {
	var stateModel model.RepositoryPyPiGroupModel
	return stateModel, state.Get(ctx, &stateModel)
}

func (f *PyPiRepositoryFormatGroup) UpdatePlanForState(plan any) any {
	var planModel = (plan).(model.RepositoryPyPiGroupModel)
	planModel.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))
	return planModel
}

func (f *PyPiRepositoryFormatGroup) UpdateStateFromApi(state any, api any) any {
	var stateModel model.RepositoryPyPiGroupModel
	// During import, state might be nil, so we create a new model
	if state != nil {
		stateModel = (state).(model.RepositoryPyPiGroupModel)
	}
	stateModel.FromApiModel((api).(sonatyperepo.SimpleApiGroupDeployRepository))
	return stateModel
}

// DoImportRequest implements the import functionality for PyPI Group repositories
func (f *PyPiRepositoryFormatGroup) DoImportRequest(repositoryName string, apiClient common.RepositoryManagementService, ctx context.Context) (any, *http.Response, error) {
	// Call to API to Read repository for import
	apiResponse, httpResponse, err := apiClient.GetPypiGroupRepository(ctx, repositoryName)
	if err != nil {
		return nil, httpResponse, err
	}
	return *apiResponse, httpResponse, nil
}
