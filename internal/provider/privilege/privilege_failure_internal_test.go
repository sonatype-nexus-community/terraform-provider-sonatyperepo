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
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	tfschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"terraform-provider-sonatyperepo/internal/provider/common"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
)

// failureResponse is an error response from Nexus Repository with status and no body.
func failureResponse(status int) *http.Response {
	return &http.Response{StatusCode: status, Status: fmt.Sprintf("%d %s", status, http.StatusText(status)), Body: http.NoBody}
}

// privilegeFailureCases are the ways a privilege request fails, each made afresh as a response
// body can be read only once.
var privilegeFailureCases = map[string]func() *privilegeFailure{
	// The privilege was deleted outside Terraform
	"not found": func() *privilegeFailure {
		return &privilegeFailure{response: failureResponse(http.StatusNotFound), err: errors.New("404 Not Found")}
	},
	"server error": func() *privilegeFailure {
		return &privilegeFailure{response: failureResponse(http.StatusInternalServerError), err: errors.New("500 Internal Server Error")}
	},
	// No response was received, so the call returns none
	"transport error": func() *privilegeFailure {
		return &privilegeFailure{err: errors.New("dial tcp: connection refused")}
	},
	// The call returned neither a response nor an error
	"no response": func() *privilegeFailure {
		return &privilegeFailure{}
	},
}

// privilegeOutcome is what a failed privilege request must leave behind.
type privilegeOutcome int

const (
	// removedFromState: the privilege no longer exists, so it is removed from state with a warning
	removedFromState privilegeOutcome = iota
	// reportedAsError: an error diagnostic, and the state is left as it was
	reportedAsError
)

// privilegeOperation is one resource operation, run against a failing service. It returns the
// diagnostics, the state the operation left, and the state it started from.
type privilegeOperation struct {
	name string
	// outcomes are the expected outcome of each failure case the operation is tested with.
	outcomes map[string]privilegeOutcome
	run      func(t *testing.T, r *privilegeResource, s tfschema.Schema, tc privilegeResourceCase) (diag.Diagnostics, tfsdk.State, tfsdk.State)
}

func privilegeOperations() []privilegeOperation {
	ctx := context.Background()
	return []privilegeOperation{
		{
			name:     "create",
			outcomes: map[string]privilegeOutcome{"server error": reportedAsError, "transport error": reportedAsError, "no response": reportedAsError},
			run: func(t *testing.T, r *privilegeResource, s tfschema.Schema, tc privilegeResourceCase) (diag.Diagnostics, tfsdk.State, tfsdk.State) {
				plan := tfsdk.Plan{Schema: s, Raw: privilegeValue(t, s, tc, "Example privilege", tftypes.NewValue(tftypes.String, tftypes.UnknownValue))}
				resp := &resource.CreateResponse{State: nullPrivilegeState(s)}
				r.Create(ctx, resource.CreateRequest{Plan: plan}, resp)
				return resp.Diagnostics, resp.State, nullPrivilegeState(s)
			},
		},
		{
			name: "read",
			outcomes: map[string]privilegeOutcome{
				"not found": removedFromState, "server error": reportedAsError, "transport error": reportedAsError, "no response": reportedAsError,
			},
			run: func(t *testing.T, r *privilegeResource, s tfschema.Schema, tc privilegeResourceCase) (diag.Diagnostics, tfsdk.State, tfsdk.State) {
				state := priorPrivilegeState(t, s, tc)
				resp := &resource.ReadResponse{State: state}
				r.Read(ctx, resource.ReadRequest{State: state}, resp)
				return resp.Diagnostics, resp.State, state
			},
		},
		{
			// Update checks only the error of its request, so a call that returns neither a response nor an error succeeds
			name:     "update",
			outcomes: map[string]privilegeOutcome{"not found": removedFromState, "server error": reportedAsError, "transport error": reportedAsError},
			run: func(t *testing.T, r *privilegeResource, s tfschema.Schema, tc privilegeResourceCase) (diag.Diagnostics, tfsdk.State, tfsdk.State) {
				state := priorPrivilegeState(t, s, tc)
				plan := tfsdk.Plan{Schema: s, Raw: privilegeValue(t, s, tc, "Changed description", tftypes.NewValue(tftypes.String, tftypes.UnknownValue))}
				resp := &resource.UpdateResponse{State: state}
				r.Update(ctx, resource.UpdateRequest{State: state, Plan: plan}, resp)
				return resp.Diagnostics, resp.State, state
			},
		},
		{
			name: "delete",
			outcomes: map[string]privilegeOutcome{
				"not found": removedFromState, "server error": reportedAsError, "transport error": reportedAsError, "no response": reportedAsError,
			},
			run: func(t *testing.T, r *privilegeResource, s tfschema.Schema, tc privilegeResourceCase) (diag.Diagnostics, tfsdk.State, tfsdk.State) {
				state := priorPrivilegeState(t, s, tc)
				resp := &resource.DeleteResponse{State: state}
				r.Delete(ctx, resource.DeleteRequest{State: state}, resp)
				return resp.Diagnostics, resp.State, state
			},
		},
		{
			// An imported privilege that does not exist is an error, not a removal
			name: "import",
			outcomes: map[string]privilegeOutcome{
				"not found": reportedAsError, "server error": reportedAsError, "transport error": reportedAsError, "no response": reportedAsError,
			},
			run: func(t *testing.T, r *privilegeResource, s tfschema.Schema, _ privilegeResourceCase) (diag.Diagnostics, tfsdk.State, tfsdk.State) {
				resp := &resource.ImportStateResponse{State: nullPrivilegeState(s)}
				r.ImportState(ctx, resource.ImportStateRequest{ID: testPrivilegeName}, resp)
				return resp.Diagnostics, resp.State, nullPrivilegeState(s)
			},
		},
	}
}

// TestPrivilegeResourceFailures runs every operation of every privilege resource against a
// service whose request fails: with a 404 for a privilege deleted outside Terraform, with another
// error status, or with no response at all. No operation may dereference a missing response or
// privilege. A 404 removes the privilege from state with a warning, as the other resources do;
// any other failure is an error diagnostic that leaves the state as it was.
func TestPrivilegeResourceFailures(t *testing.T) {
	for _, tc := range privilegeResourceCases() {
		for _, operation := range privilegeOperations() {
			if operation.name == "import" && !tc.importable {
				continue
			}
			for failureName, expected := range operation.outcomes {
				t.Run(tc.name+" "+operation.name+" "+failureName, func(t *testing.T) {
					failure := privilegeFailureCases[failureName]()
					service := &fakePrivilegeService{t: t, privilege: tc.apiPrivilege, failure: failure}
					r, s := newTestPrivilegeResource(t, tc, service)

					diags, state, prior := operation.run(t, r, s, tc)

					require.Len(t, service.calls, 1, "the operation makes one request")
					switch expected {
					case removedFromState:
						assert.False(t, diags.HasError(), "%v", diags)
						assert.Equal(t, 1, diags.WarningsCount(), "%v", diags)
						assert.True(t, state.Raw.IsNull(), "the privilege is removed from state")
					case reportedAsError:
						require.True(t, diags.HasError(), "the failure is reported")
						if failure.err != nil && failureName != "not found" {
							// Import reports a 404 in its own words
							assert.Contains(t, diags.Errors()[0].Detail(), failure.err.Error())
						}
						if operation.name != "create" {
							// Create keeps its long-standing behaviour of saving the plan after an unexpected response
							assert.True(t, state.Raw.Equal(prior.Raw), "the state is left as it was")
						}
					}
				})
			}
		}
	}
}

// TestPrivilegeResourceReadOnCloud reads a privilege through the Sonatype Nexus Repository Cloud services:
// a privilege deleted outside Terraform (404) is removed from state with a warning, and a request
// that gets no response at all (the server is unreachable) is an error diagnostic, not a panic.
func TestPrivilegeResourceReadOnCloud(t *testing.T) {
	notFound := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(notFound.Close)
	unreachable := httptest.NewServer(http.NotFoundHandler())
	unreachable.Close()

	tests := []struct {
		name    string
		url     string
		removed bool
	}{
		{"not found", notFound.URL, true},
		{"unreachable", unreachable.URL, false},
	}

	for _, tc := range privilegeResourceCases() {
		for _, server := range tests {
			t.Run(tc.name+" "+server.name, func(t *testing.T) {
				r, s := newTestPrivilegeResource(t, tc, &fakePrivilegeService{t: t})
				configuration := sonatyperepoCloud.NewConfiguration()
				configuration.Servers = sonatyperepoCloud.ServerConfigurations{{URL: server.url + "/service/rest"}}
				r.CloudMode = true
				r.Services = common.NewServicesCloud(sonatyperepoCloud.NewAPIClient(configuration))
				state := priorPrivilegeState(t, s, tc)
				resp := &resource.ReadResponse{State: state}

				r.Read(context.Background(), resource.ReadRequest{State: state}, resp)

				if server.removed {
					assert.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
					assert.True(t, resp.State.Raw.IsNull(), "the privilege is removed from state")
					return
				}
				assert.True(t, resp.Diagnostics.HasError(), "the failure is reported")
				assert.True(t, resp.State.Raw.Equal(state.Raw), "the state is left as it was")
			})
		}
	}
}
