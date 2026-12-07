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

package privilege_type

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"terraform-provider-sonatyperepo/internal/provider/common"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	tfschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"

	"github.com/sonatype-nexus-community/terraform-provider-shared/schema"
)

// PrivilegeTypeType
// --------------------------------------------
type PrivilegeTypeType int8

const (
	TypeApplication PrivilegeTypeType = iota
	TypeRepositoryAdmin
	TypeRepositoryContentSelector
	TypeRepositoryView
	TypeScript
	TypeWildcard
)

func (pt PrivilegeTypeType) String() string {
	switch pt {
	case TypeApplication:
		return "application"
	case TypeRepositoryAdmin:
		return "repository-admin"
	case TypeRepositoryContentSelector:
		return "repository-content-selector"
	case TypeRepositoryView:
		return "repository-view"
	case TypeScript:
		return "script"
	case TypeWildcard:
		return "wildcard"
	}

	return "unknown"
}

func AllPrivilegeTypes() []string {
	return []string{
		TypeApplication.String(),
		TypeRepositoryAdmin.String(),
		TypeRepositoryContentSelector.String(),
		TypeRepositoryView.String(),
		TypeScript.String(),
		TypeWildcard.String(),
	}
}

// PrivilegeAction
// --------------------------------------------
type PrivilegeAction int8

const (
	ActionBrowse PrivilegeAction = iota
	ActionRead
	ActionEdit
	ActionAdd
	ActionDelete
	ActionAll
	ActionRun
)

func (pt PrivilegeAction) String() string {
	switch pt {
	case ActionAdd:
		return "ADD"
	case ActionAll:
		return "ALL"
	case ActionBrowse:
		return "BROWSE"
	case ActionDelete:
		return "DELETE"
	case ActionEdit:
		return "EDIT"
	case ActionRead:
		return "READ"
	case ActionRun:
		return "RUN"
	}

	return "unknown"
}

func AllActionsExceptRun() []string {
	return []string{
		ActionAdd.String(),
		ActionAll.String(),
		ActionBrowse.String(),
		ActionDelete.String(),
		ActionEdit.String(),
		ActionRead.String(),
	}
}

func BreadActions() []string {
	return []string{
		ActionAdd.String(),
		ActionBrowse.String(),
		ActionDelete.String(),
		ActionEdit.String(),
		ActionRead.String(),
	}
}

func BreadAndRunActions() []string {
	actions := BreadActions()
	actions = append(actions, ActionRun.String())
	return actions
}

// getPrivilege reads the privilege named privilegeName for DoReadRequest and DoImportRequest. A failed call returns
// no privilege, and may return no HTTP response either (for example after a transport error), so neither is
// dereferenced: the error and whatever response there is are handed back for the caller to report. A call that
// succeeds without a privilege fails rather than return one.
func getPrivilege(ctx context.Context, apiClient common.PrivilegeService, privilegeName string) (any, *http.Response, error) {
	apiResponse, httpResponse, err := apiClient.GetPrivilege(ctx, privilegeName)
	if err != nil {
		return nil, httpResponse, err
	}
	if apiResponse == nil {
		return nil, httpResponse, fmt.Errorf("no privilege %q was returned", privilegeName)
	}
	return *apiResponse, httpResponse, nil
}

// BasePrivilegeType that all Privilege Types build from
// --------------------------------------------
type BasePrivilegeType struct{}

func (f *BasePrivilegeType) DoDeleteRequest(privilegeName string, apiClient common.PrivilegeService, ctx context.Context) (*http.Response, error) {
	// Call API to Delete
	return apiClient.DeletePrivilege(ctx, privilegeName)
}

// DoImportRequest provides a base implementation for privilege import
func (f *BasePrivilegeType) DoImportRequest(privilegeName string, apiClient common.PrivilegeService, ctx context.Context) (any, *http.Response, error) {
	// For base implementation, we can't determine the specific privilege type
	// This should be overridden by each format implementation
	return nil, nil, fmt.Errorf("import not implemented for this Privilege Type")
}

func (f *BasePrivilegeType) ApiCreateSuccessResponseCodes() []int {
	return []int{http.StatusCreated}
}

func (f *BasePrivilegeType) ResourceName(privType PrivilegeTypeType) string {
	return fmt.Sprintf("privilege_%s", strings.ReplaceAll(privType.String(), "-", "_"))
}

func (f *BasePrivilegeType) IsDeprecated() bool {
	return false
}

// PrivilegeType that all Privilege Types must implement
// --------------------------------------------
type PrivilegeType interface {
	DoCreateRequest(plan any, apiClient common.PrivilegeService, ctx context.Context) (*http.Response, error)
	DoUpdateRequest(plan any, state any, apiClient common.PrivilegeService, ctx context.Context) (*http.Response, error)
	DoDeleteRequest(repositoryName string, apiClient common.PrivilegeService, ctx context.Context) (*http.Response, error)
	DoReadRequest(state any, apiClient common.PrivilegeService, ctx context.Context) (any, *http.Response, error)
	DoImportRequest(privilegeName string, apiClient common.PrivilegeService, ctx context.Context) (any, *http.Response, error)
	IsDeprecated() bool
	ApiCreateSuccessResponseCodes() []int
	PrivilegeTypeSchemaAttributes() map[string]tfschema.Attribute
	PlanAsModel(ctx context.Context, plan tfsdk.Plan) (any, diag.Diagnostics)
	StateAsModel(ctx context.Context, state tfsdk.State) (any, diag.Diagnostics)
	ResourceName(privType PrivilegeTypeType) string
	UpdatePlanForState(plan any) any
	UpdateStateFromApi(state any, api any) any
}

// Common Schema
func schemaAttributesActionFormatRepository() map[string]tfschema.Attribute {
	return map[string]tfschema.Attribute{
		"actions": schema.ResourceRequiredStringSetWithValidator(
			"A set of actions to associate with the privilege, using BREAD syntax (browse,read,edit,add,delete,all) as well as 'run' for script privileges.",
			setvalidator.All(
				setvalidator.ValueStringsAre(
					stringvalidator.OneOf(AllActionsExceptRun()...),
				),
			),
		),
		"format":     schema.ResourceRequiredString("The repository format (i.e 'nuget', 'npm') this privilege will grant access to (or * for all)."),
		"repository": schema.ResourceRequiredString("The name of the repository this privilege will grant access to (or * for all)."),
	}
}
