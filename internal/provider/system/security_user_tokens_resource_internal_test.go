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
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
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

// fakeUserTokensService is a UserTokensService that records every call. ServiceStatus returns
// status, and SetServiceStatus stores and returns the configuration it is given.
type fakeUserTokensService struct {
	t      *testing.T
	status sonatyperepo.UserTokensApiModel
	calls  []string
}

var _ common.UserTokensService = &fakeUserTokensService{}

func (f *fakeUserTokensService) ServiceStatus(_ context.Context) (*sonatyperepo.UserTokensApiModel, *http.Response, error) {
	f.calls = append(f.calls, "ServiceStatus")
	status := f.status
	return &status, &http.Response{StatusCode: http.StatusOK}, nil
}

func (f *fakeUserTokensService) SetServiceStatus(_ context.Context, body sonatyperepo.UserTokensApiModel) (*sonatyperepo.UserTokensApiModel, *http.Response, error) {
	f.t.Helper()
	encoded, err := json.Marshal(body)
	require.NoError(f.t, err)
	f.calls = append(f.calls, "SetServiceStatus "+string(encoded))
	f.status = body
	return &body, &http.Response{StatusCode: http.StatusOK}, nil
}

func securityUserTokenSchema(t *testing.T) tfschema.Schema {
	t.Helper()
	resp := &resource.SchemaResponse{}
	NewSecurityUserTokenResource().Schema(context.Background(), resource.SchemaRequest{}, resp)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	return resp.Schema
}

// securityUserTokenValue returns the resource object for m.
func securityUserTokenValue(t *testing.T, s tfschema.Schema, m model.SecurityUserTokenModel) tftypes.Value {
	t.Helper()
	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(context.Background()), nil)}
	diags := state.Set(context.Background(), &m)
	require.False(t, diags.HasError(), "%v", diags)
	return state.Raw
}

// TestSecurityUserTokenResourceUsesService checks that every operation of the resource reads and
// sets the user token configuration through the UserTokensService, with no API client.
func TestSecurityUserTokenResourceUsesService(t *testing.T) {
	ctx := context.Background()
	s := securityUserTokenSchema(t)
	configured := model.SecurityUserTokenModel{
		Enabled:           types.BoolValue(true),
		ExpirationDays:    types.Int32Value(30),
		ExpirationEnabled: types.BoolValue(true),
		ProtectContent:    types.BoolValue(false),
		LastUpdated:       types.StringNull(),
	}
	prior := configured
	prior.LastUpdated = types.StringValue("Saturday, 05-Dec-26 10:00:00 UTC")
	setConfigured := `SetServiceStatus {"enabled":true,"expirationDays":30,"expirationEnabled":true,"protectContent":false}`

	tests := []struct {
		name        string
		operation   func(r *securityUserTokenResource) diag.Diagnostics
		expectCalls []string
	}{
		{
			name: "create",
			operation: func(r *securityUserTokenResource) diag.Diagnostics {
				value := securityUserTokenValue(t, s, configured)
				resp := &resource.CreateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}}
				r.Create(ctx, resource.CreateRequest{Config: tfsdk.Config{Schema: s, Raw: value}, Plan: tfsdk.Plan{Schema: s, Raw: value}}, resp)
				return resp.Diagnostics
			},
			expectCalls: []string{setConfigured},
		},
		{
			name: "read",
			operation: func(r *securityUserTokenResource) diag.Diagnostics {
				resp := &resource.ReadResponse{State: tfsdk.State{Schema: s, Raw: securityUserTokenValue(t, s, prior)}}
				r.Read(ctx, resource.ReadRequest{State: resp.State}, resp)
				return resp.Diagnostics
			},
			expectCalls: []string{"ServiceStatus"},
		},
		{
			name: "update",
			operation: func(r *securityUserTokenResource) diag.Diagnostics {
				resp := &resource.UpdateResponse{State: tfsdk.State{Schema: s, Raw: securityUserTokenValue(t, s, prior)}}
				r.Update(ctx, resource.UpdateRequest{State: resp.State, Plan: tfsdk.Plan{Schema: s, Raw: securityUserTokenValue(t, s, configured)}}, resp)
				return resp.Diagnostics
			},
			expectCalls: []string{setConfigured},
		},
		{
			name: "delete",
			operation: func(r *securityUserTokenResource) diag.Diagnostics {
				resp := &resource.DeleteResponse{State: tfsdk.State{Schema: s, Raw: securityUserTokenValue(t, s, prior)}}
				r.Delete(ctx, resource.DeleteRequest{State: resp.State}, resp)
				return resp.Diagnostics
			},
			expectCalls: []string{fmt.Sprintf(`SetServiceStatus {"enabled":false,"expirationDays":%d}`, common.SECURITY_USER_TOKEN_DEFAULT_EXPIRATION_DAYS)},
		},
		{
			name: "import",
			operation: func(r *securityUserTokenResource) diag.Diagnostics {
				resp := &resource.ImportStateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}}
				r.ImportState(ctx, resource.ImportStateRequest{ID: "user-tokens"}, resp)
				return resp.Diagnostics
			},
			expectCalls: []string{"ServiceStatus"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service := &fakeUserTokensService{t: t, status: sonatyperepo.UserTokensApiModel{
				Enabled:           common.NewTrue(),
				ExpirationDays:    func() *int32 { days := int32(30); return &days }(),
				ExpirationEnabled: common.NewTrue(),
				ProtectContent:    common.NewFalse(),
			}}
			r := &securityUserTokenResource{}
			r.Services = common.Services{UserTokens: service}
			require.Nil(t, r.Client)

			diags := tc.operation(r)

			require.False(t, diags.HasError(), "%v", diags)
			assert.Equal(t, tc.expectCalls, service.calls)
		})
	}
}
