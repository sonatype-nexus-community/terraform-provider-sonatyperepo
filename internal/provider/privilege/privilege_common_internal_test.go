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
	"encoding/json"
	"maps"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	tfschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"terraform-provider-sonatyperepo/internal/provider/common"

	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

const testPrivilegeName = "example-privilege"

// privilegeCall is one call to a fakePrivilegeService: the operation, the privilege name it was
// given (if any) and the request body (if any) as JSON.
type privilegeCall struct {
	Operation string
	Name      string
	Body      string
}

// fakePrivilegeService is a PrivilegeService that records every call. GetPrivilege returns privilege.
type fakePrivilegeService struct {
	t         *testing.T
	privilege sonatyperepo.ApiPrivilegeRequest
	calls     []privilegeCall
	// failure, when set, is what every call returns instead of succeeding, with no privilege.
	failure *privilegeFailure
}

// privilegeFailure is the HTTP response (nil, for example after a transport error) and the error
// (nil, for a call that returned neither) that a failing fakePrivilegeService returns.
type privilegeFailure struct {
	response *http.Response
	err      error
}

var _ common.PrivilegeService = &fakePrivilegeService{}

func (f *fakePrivilegeService) write(operation string, name string, body any, status int) (*http.Response, error) {
	f.t.Helper()
	encoded, err := json.Marshal(body)
	require.NoError(f.t, err)
	f.calls = append(f.calls, privilegeCall{Operation: operation, Name: name, Body: string(encoded)})
	if f.failure != nil {
		return f.failure.response, f.failure.err
	}
	return &http.Response{StatusCode: status, Status: http.StatusText(status)}, nil
}

func (f *fakePrivilegeService) GetAllPrivileges(_ context.Context) ([]sonatyperepo.ApiPrivilegeRequest, *http.Response, error) {
	f.calls = append(f.calls, privilegeCall{Operation: "GetAllPrivileges"})
	if f.failure != nil {
		return nil, f.failure.response, f.failure.err
	}
	return []sonatyperepo.ApiPrivilegeRequest{f.privilege}, &http.Response{StatusCode: http.StatusOK}, nil
}

func (f *fakePrivilegeService) GetPrivilege(_ context.Context, privilegeName string) (*sonatyperepo.ApiPrivilegeRequest, *http.Response, error) {
	f.calls = append(f.calls, privilegeCall{Operation: "GetPrivilege", Name: privilegeName})
	if f.failure != nil {
		return nil, f.failure.response, f.failure.err
	}
	privilege := f.privilege
	return &privilege, &http.Response{StatusCode: http.StatusOK}, nil
}

func (f *fakePrivilegeService) DeletePrivilege(_ context.Context, privilegeName string) (*http.Response, error) {
	f.calls = append(f.calls, privilegeCall{Operation: "DeletePrivilege", Name: privilegeName})
	if f.failure != nil {
		return f.failure.response, f.failure.err
	}
	return &http.Response{StatusCode: http.StatusNoContent}, nil
}

func (f *fakePrivilegeService) CreateApplicationPrivilege(_ context.Context, body sonatyperepo.ApiPrivilegeApplicationRequest) (*http.Response, error) {
	return f.write("CreateApplicationPrivilege", "", body, http.StatusCreated)
}

func (f *fakePrivilegeService) UpdateApplicationPrivilege(_ context.Context, privilegeName string, body sonatyperepo.ApiPrivilegeApplicationRequest) (*http.Response, error) {
	return f.write("UpdateApplicationPrivilege", privilegeName, body, http.StatusNoContent)
}

func (f *fakePrivilegeService) CreateRepositoryAdminPrivilege(_ context.Context, body sonatyperepo.ApiPrivilegeRepositoryAdminRequest) (*http.Response, error) {
	return f.write("CreateRepositoryAdminPrivilege", "", body, http.StatusCreated)
}

func (f *fakePrivilegeService) UpdateRepositoryAdminPrivilege(_ context.Context, privilegeName string, body sonatyperepo.ApiPrivilegeRepositoryAdminRequest) (*http.Response, error) {
	return f.write("UpdateRepositoryAdminPrivilege", privilegeName, body, http.StatusNoContent)
}

func (f *fakePrivilegeService) CreateRepositoryContentSelectorPrivilege(_ context.Context, body sonatyperepo.ApiPrivilegeRepositoryContentSelectorRequest) (*http.Response, error) {
	return f.write("CreateRepositoryContentSelectorPrivilege", "", body, http.StatusCreated)
}

func (f *fakePrivilegeService) UpdateRepositoryContentSelectorPrivilege(_ context.Context, privilegeName string, body sonatyperepo.ApiPrivilegeRepositoryContentSelectorRequest) (*http.Response, error) {
	return f.write("UpdateRepositoryContentSelectorPrivilege", privilegeName, body, http.StatusNoContent)
}

func (f *fakePrivilegeService) CreateRepositoryViewPrivilege(_ context.Context, body sonatyperepo.ApiPrivilegeRepositoryViewRequest) (*http.Response, error) {
	return f.write("CreateRepositoryViewPrivilege", "", body, http.StatusCreated)
}

func (f *fakePrivilegeService) UpdateRepositoryViewPrivilege(_ context.Context, privilegeName string, body sonatyperepo.ApiPrivilegeRepositoryViewRequest) (*http.Response, error) {
	return f.write("UpdateRepositoryViewPrivilege", privilegeName, body, http.StatusNoContent)
}

func (f *fakePrivilegeService) CreateScriptPrivilege(_ context.Context, body sonatyperepo.ApiPrivilegeScriptRequest) (*http.Response, error) {
	return f.write("CreateScriptPrivilege", "", body, http.StatusCreated)
}

func (f *fakePrivilegeService) UpdateScriptPrivilege(_ context.Context, privilegeName string, body sonatyperepo.ApiPrivilegeScriptRequest) (*http.Response, error) {
	return f.write("UpdateScriptPrivilege", privilegeName, body, http.StatusNoContent)
}

func (f *fakePrivilegeService) CreateWildcardPrivilege(_ context.Context, body sonatyperepo.ApiPrivilegeWildcardRequest) (*http.Response, error) {
	return f.write("CreateWildcardPrivilege", "", body, http.StatusCreated)
}

func (f *fakePrivilegeService) UpdateWildcardPrivilege(_ context.Context, privilegeName string, body sonatyperepo.ApiPrivilegeWildcardRequest) (*http.Response, error) {
	return f.write("UpdateWildcardPrivilege", privilegeName, body, http.StatusNoContent)
}

func stringValue(value string) tftypes.Value {
	return tftypes.NewValue(tftypes.String, value)
}

func stringSetValue(values ...string) tftypes.Value {
	elements := make([]tftypes.Value, 0, len(values))
	for _, value := range values {
		elements = append(elements, stringValue(value))
	}
	return tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, elements)
}

// privilegeResourceCase is one privilege resource, with the attribute values of its type and the
// request bodies the resource is expected to send for them.
type privilegeResourceCase struct {
	name        string
	newResource func() resource.Resource
	// typeValues are the values of the attributes only this privilege type has.
	typeValues map[string]tftypes.Value
	// apiPrivilege is the privilege GetPrivilege returns, matching typeValues.
	apiPrivilege sonatyperepo.ApiPrivilegeRequest
	// operation names the Create<operation>Privilege and Update<operation>Privilege calls.
	operation string
	// body is the request body sent for typeValues with the description "Example privilege".
	body string
	// importable is false for a type whose resource does not support import.
	importable bool
}

func privilegeResourceCases() []privilegeResourceCase {
	description := "Example privilege"
	readOnly := false
	return []privilegeResourceCase{
		{
			name:        "application",
			newResource: NewApplicationPrivilegeResource,
			typeValues:  map[string]tftypes.Value{"domain": stringValue("users"), "actions": stringSetValue("READ")},
			apiPrivilege: sonatyperepo.ApiPrivilegeRequest{
				Type: "application", Name: testPrivilegeName, Description: &description, ReadOnly: &readOnly,
				Domain: common.StringPointer("users"), Actions: []string{"READ"},
			},
			operation:  "Application",
			body:       `{"actions":["READ"],"description":"Example privilege","domain":"users","name":"example-privilege"}`,
			importable: true,
		},
		{
			name:        "repository-admin",
			newResource: NewRepositoryAdminPrivilegeResource,
			typeValues:  map[string]tftypes.Value{"format": stringValue("*"), "repository": stringValue("*"), "actions": stringSetValue("ALL")},
			apiPrivilege: sonatyperepo.ApiPrivilegeRequest{
				Type: "repository-admin", Name: testPrivilegeName, Description: &description, ReadOnly: &readOnly,
				Format: common.StringPointer("*"), Repository: common.StringPointer("*"), Actions: []string{"ALL"},
			},
			operation:  "RepositoryAdmin",
			body:       `{"actions":["ALL"],"description":"Example privilege","format":"*","name":"example-privilege","repository":"*"}`,
			importable: true,
		},
		{
			name:        "repository-content-selector",
			newResource: NewRepositoryContentSelectorPrivilegeResource,
			typeValues: map[string]tftypes.Value{
				"format": stringValue("maven2"), "repository": stringValue("example-hosted"),
				"content_selector": stringValue("example-selector"), "actions": stringSetValue("READ"),
			},
			apiPrivilege: sonatyperepo.ApiPrivilegeRequest{
				Type: "repository-content-selector", Name: testPrivilegeName, Description: &description, ReadOnly: &readOnly,
				Format: common.StringPointer("maven2"), Repository: common.StringPointer("example-hosted"),
				ContentSelector: common.StringPointer("example-selector"), Actions: []string{"READ"},
			},
			operation:  "RepositoryContentSelector",
			body:       `{"actions":["READ"],"contentSelector":"example-selector","description":"Example privilege","format":"maven2","name":"example-privilege","repository":"example-hosted"}`,
			importable: true,
		},
		{
			name:        "repository-view",
			newResource: NewRepositoryViewPrivilegeResource,
			typeValues:  map[string]tftypes.Value{"format": stringValue("maven2"), "repository": stringValue("example-hosted"), "actions": stringSetValue("BROWSE")},
			apiPrivilege: sonatyperepo.ApiPrivilegeRequest{
				Type: "repository-view", Name: testPrivilegeName, Description: &description, ReadOnly: &readOnly,
				Format: common.StringPointer("maven2"), Repository: common.StringPointer("example-hosted"), Actions: []string{"BROWSE"},
			},
			operation:  "RepositoryView",
			body:       `{"actions":["BROWSE"],"description":"Example privilege","format":"maven2","name":"example-privilege","repository":"example-hosted"}`,
			importable: true,
		},
		{
			name:        "script",
			newResource: NewScriptPrivilegeResource,
			typeValues:  map[string]tftypes.Value{"script_name": stringValue("example-script"), "actions": stringSetValue("RUN")},
			apiPrivilege: sonatyperepo.ApiPrivilegeRequest{
				Type: "script", Name: testPrivilegeName, Description: &description, ReadOnly: &readOnly,
				ScriptName: common.StringPointer("example-script"), Actions: []string{"RUN"},
			},
			operation: "Script",
			body:      `{"actions":["RUN"],"description":"Example privilege","name":"example-privilege","scriptName":"example-script"}`,
		},
		{
			name:        "wildcard",
			newResource: NewWildcardPrivilegeResource,
			typeValues:  map[string]tftypes.Value{"pattern": stringValue("nexus:repository-view:*")},
			apiPrivilege: sonatyperepo.ApiPrivilegeRequest{
				Type: "wildcard", Name: testPrivilegeName, Description: &description, ReadOnly: &readOnly,
				Pattern: common.StringPointer("nexus:repository-view:*"),
			},
			operation:  "Wildcard",
			body:       `{"description":"Example privilege","name":"example-privilege","pattern":"nexus:repository-view:*"}`,
			importable: true,
		},
	}
}

// newTestPrivilegeResource returns the resource of tc using service and no API client, so a
// request the resource sent without going through service would fail.
func newTestPrivilegeResource(t *testing.T, tc privilegeResourceCase, service *fakePrivilegeService) (*privilegeResource, tfschema.Schema) {
	t.Helper()
	r, ok := tc.newResource().(*privilegeResource)
	require.True(t, ok)
	r.Services = common.Services{Privilege: service}
	require.Nil(t, r.Client)

	resp := &resource.SchemaResponse{}
	r.Schema(context.Background(), resource.SchemaRequest{}, resp)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	return r, resp.Schema
}

// privilegeValue returns the resource object of tc with description and lastUpdated.
func privilegeValue(t *testing.T, s tfschema.Schema, tc privilegeResourceCase, description string, lastUpdated tftypes.Value) tftypes.Value {
	t.Helper()
	values := map[string]tftypes.Value{
		"name":         stringValue(testPrivilegeName),
		"description":  stringValue(description),
		"read_only":    tftypes.NewValue(tftypes.Bool, false),
		"type":         stringValue(tc.apiPrivilege.Type),
		"last_updated": lastUpdated,
	}
	maps.Copy(values, tc.typeValues)

	objectType, ok := s.Type().TerraformType(context.Background()).(tftypes.Object)
	require.True(t, ok)
	require.Len(t, values, len(objectType.AttributeTypes), "a value is given for every attribute")
	return tftypes.NewValue(objectType, values)
}

func nullPrivilegeState(s tfschema.Schema) tfsdk.State {
	return tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(context.Background()), nil)}
}

func priorPrivilegeState(t *testing.T, s tfschema.Schema, tc privilegeResourceCase) tfsdk.State {
	t.Helper()
	return tfsdk.State{Schema: s, Raw: privilegeValue(t, s, tc, "Example privilege", stringValue("Saturday, 05-Dec-26 10:00:00 UTC"))}
}

func TestPrivilegeResourceCreateUsesService(t *testing.T) {
	for _, tc := range privilegeResourceCases() {
		t.Run(tc.name, func(t *testing.T) {
			service := &fakePrivilegeService{t: t, privilege: tc.apiPrivilege}
			r, s := newTestPrivilegeResource(t, tc, service)
			plan := tfsdk.Plan{Schema: s, Raw: privilegeValue(t, s, tc, "Example privilege", tftypes.NewValue(tftypes.String, tftypes.UnknownValue))}
			resp := &resource.CreateResponse{State: nullPrivilegeState(s)}

			r.Create(context.Background(), resource.CreateRequest{Plan: plan}, resp)

			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			assert.Equal(t, []privilegeCall{{Operation: "Create" + tc.operation + "Privilege", Body: tc.body}}, service.calls)
			var name types.String
			resp.Diagnostics.Append(resp.State.GetAttribute(context.Background(), path.Root("name"), &name)...)
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			assert.Equal(t, testPrivilegeName, name.ValueString())
		})
	}
}

func TestPrivilegeResourceReadUsesService(t *testing.T) {
	for _, tc := range privilegeResourceCases() {
		t.Run(tc.name, func(t *testing.T) {
			service := &fakePrivilegeService{t: t, privilege: tc.apiPrivilege}
			r, s := newTestPrivilegeResource(t, tc, service)
			state := priorPrivilegeState(t, s, tc)
			resp := &resource.ReadResponse{State: state}

			r.Read(context.Background(), resource.ReadRequest{State: state}, resp)

			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			assert.Equal(t, []privilegeCall{{Operation: "GetPrivilege", Name: testPrivilegeName}}, service.calls)
		})
	}
}

func TestPrivilegeResourceUpdateUsesService(t *testing.T) {
	for _, tc := range privilegeResourceCases() {
		t.Run(tc.name, func(t *testing.T) {
			service := &fakePrivilegeService{t: t, privilege: tc.apiPrivilege}
			r, s := newTestPrivilegeResource(t, tc, service)
			state := priorPrivilegeState(t, s, tc)
			plan := tfsdk.Plan{Schema: s, Raw: privilegeValue(t, s, tc, "Changed description", tftypes.NewValue(tftypes.String, tftypes.UnknownValue))}
			resp := &resource.UpdateResponse{State: state}

			r.Update(context.Background(), resource.UpdateRequest{State: state, Plan: plan}, resp)

			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			require.Len(t, service.calls, 1)
			assert.Equal(t, "Update"+tc.operation+"Privilege", service.calls[0].Operation)
			assert.Equal(t, testPrivilegeName, service.calls[0].Name)
			var sent, expected map[string]any
			require.NoError(t, json.Unmarshal([]byte(service.calls[0].Body), &sent))
			require.NoError(t, json.Unmarshal([]byte(tc.body), &expected))
			expected["description"] = "Changed description"
			assert.Equal(t, expected, sent)
		})
	}
}

func TestPrivilegeResourceDeleteUsesService(t *testing.T) {
	for _, tc := range privilegeResourceCases() {
		t.Run(tc.name, func(t *testing.T) {
			service := &fakePrivilegeService{t: t, privilege: tc.apiPrivilege}
			r, s := newTestPrivilegeResource(t, tc, service)
			state := priorPrivilegeState(t, s, tc)
			resp := &resource.DeleteResponse{State: state}

			r.Delete(context.Background(), resource.DeleteRequest{State: state}, resp)

			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			assert.Equal(t, []privilegeCall{{Operation: "DeletePrivilege", Name: testPrivilegeName}}, service.calls)
		})
	}
}

func TestPrivilegeResourceImportStateUsesService(t *testing.T) {
	for _, tc := range privilegeResourceCases() {
		t.Run(tc.name, func(t *testing.T) {
			service := &fakePrivilegeService{t: t, privilege: tc.apiPrivilege}
			r, s := newTestPrivilegeResource(t, tc, service)
			resp := &resource.ImportStateResponse{State: nullPrivilegeState(s)}

			r.ImportState(context.Background(), resource.ImportStateRequest{ID: testPrivilegeName}, resp)

			if !tc.importable {
				require.True(t, resp.Diagnostics.HasError(), "import is not supported")
				assert.Empty(t, service.calls)
				return
			}
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			assert.Equal(t, []privilegeCall{{Operation: "GetPrivilege", Name: testPrivilegeName}}, service.calls)

			// The imported state holds what the service returned.
			for name, expected := range tc.typeValues {
				actual, err := resp.State.Raw.ApplyTerraform5AttributePathStep(tftypes.AttributeName(name))
				require.NoError(t, err)
				assert.True(t, expected.Equal(actual.(tftypes.Value)), "%s: expected %v, got %v", name, expected, actual)
			}
			var description types.String
			resp.Diagnostics.Append(resp.State.GetAttribute(context.Background(), path.Root("description"), &description)...)
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			assert.Equal(t, "Example privilege", description.ValueString())
		})
	}
}
