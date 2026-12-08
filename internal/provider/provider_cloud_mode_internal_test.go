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

package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"terraform-provider-sonatyperepo/internal/provider/common"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	writablePath = "/service/rest/v1/status/writable"
	clusterPath  = "/service/rest/beta/status/check/cluster"
)

// bootstrapServer answers the provider's bootstrap requests. With serverHeader set it behaves like an
// on-prem server; without it, and with no cluster status check, it behaves like Sonatype Nexus
// Repository Cloud. It records the paths it was asked for.
type bootstrapServer struct {
	*httptest.Server
	mu    sync.Mutex
	paths []string
}

func newBootstrapServer(t *testing.T, serverHeader string) *bootstrapServer {
	t.Helper()
	s := &bootstrapServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.paths = append(s.paths, r.URL.Path)
		s.mu.Unlock()
		if serverHeader != "" {
			w.Header().Set("Server", serverHeader)
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == writablePath:
			w.WriteHeader(http.StatusOK)
		case r.URL.Path == clusterPath && serverHeader != "":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[{}]`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"status-message":"NOT_FOUND","status-code":404}`))
		}
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *bootstrapServer) requestedPaths() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string{}, s.paths...)
}

// configureProvider runs Configure with the given provider configuration attributes; every other
// attribute is null.
func configureProvider(t *testing.T, attributes map[string]tftypes.Value) *provider.ConfigureResponse {
	t.Helper()
	ctx := context.Background()
	p := &SonatypeRepoProvider{version: "test"}

	schemaResp := &provider.SchemaResponse{}
	p.Schema(ctx, provider.SchemaRequest{}, schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError(), "%v", schemaResp.Diagnostics)

	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	require.True(t, ok)
	values := map[string]tftypes.Value{}
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range attributes {
		values[name] = value
	}

	resp := &provider.ConfigureResponse{}
	p.Configure(ctx, provider.ConfigureRequest{
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, values)},
	}, resp)
	return resp
}

func stringValue(s string) tftypes.Value {
	return tftypes.NewValue(tftypes.String, s)
}

// TestConfigureCloudMode checks Configure end to end: on-prem detection is unchanged, while in Cloud
// mode the Server header and version_hint are not used, the cluster status check is not called and
// the Sonatype Nexus Repository Cloud services are used.
func TestConfigureCloudMode(t *testing.T) {
	testCases := map[string]struct {
		cloudMode         *string
		env               string
		serverHeader      string
		versionHint       string
		expectedCloud     bool
		expectedPaths     []string
		expectedVersion   common.SystemVersion
		expectedServices  string
		expectedErrors    int
		expectedWarnings  int
		expectedNodeCount int32
	}{
		"on-prem server, auto": {
			serverHeader:      "Nexus/3.95.1-01 (PRO)",
			expectedPaths:     []string{writablePath, clusterPath},
			expectedVersion:   common.ParseServerHeaderToVersion("Nexus/3.95.1-01 (PRO)"),
			expectedServices:  "V395",
			expectedNodeCount: 1,
		},
		"on-prem server, cloud_mode off wins over NXRM_CLOUD_MODE on": {
			cloudMode:         common.StringPointer("off"),
			env:               "on",
			serverHeader:      "Nexus/3.93.2-01 (OSS)",
			expectedPaths:     []string{writablePath, clusterPath},
			expectedVersion:   common.ParseServerHeaderToVersion("Nexus/3.93.2-01 (OSS)"),
			expectedServices:  "V382",
			expectedNodeCount: 1,
		},
		"on-prem server uses version_hint": {
			serverHeader:      "Nexus/3.95.1-01 (PRO)",
			versionHint:       "3.93.2-01 (OSS)",
			expectedPaths:     []string{writablePath, clusterPath},
			expectedVersion:   common.ParseServerHeaderToVersion("Nexus/3.93.2-01 (OSS)"),
			expectedServices:  "V382",
			expectedNodeCount: 1,
		},
		"cloud_mode on": {
			cloudMode:         common.StringPointer("on"),
			expectedCloud:     true,
			expectedPaths:     []string{writablePath},
			expectedVersion:   common.CloudModeVersion(),
			expectedServices:  "Cloud",
			expectedWarnings:  1, // the test server's host does not match the Cloud domain
			expectedNodeCount: 1,
		},
		"NXRM_CLOUD_MODE on": {
			env:               "on",
			expectedCloud:     true,
			expectedPaths:     []string{writablePath},
			expectedVersion:   common.CloudModeVersion(),
			expectedServices:  "Cloud",
			expectedWarnings:  1,
			expectedNodeCount: 1,
		},
		"cloud_mode on ignores a Server header": {
			cloudMode:         common.StringPointer("on"),
			serverHeader:      "Nexus/3.93.2-01 (OSS)",
			expectedCloud:     true,
			expectedPaths:     []string{writablePath},
			expectedVersion:   common.CloudModeVersion(),
			expectedServices:  "Cloud",
			expectedWarnings:  1,
			expectedNodeCount: 1,
		},
		"cloud_mode on ignores version_hint, with a warning": {
			cloudMode:         common.StringPointer("on"),
			versionHint:       "3.93.2-01 (OSS)",
			expectedCloud:     true,
			expectedPaths:     []string{writablePath},
			expectedVersion:   common.CloudModeVersion(),
			expectedServices:  "Cloud",
			expectedWarnings:  2,
			expectedNodeCount: 1,
		},
		"invalid NXRM_CLOUD_MODE": {
			env:            "maybe",
			expectedPaths:  []string{},
			expectedErrors: 1,
		},
		"invalid cloud_mode": {
			cloudMode:      common.StringPointer("maybe"),
			expectedPaths:  []string{},
			expectedErrors: 1,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Setenv(common.CLOUD_MODE_ENV_VAR, tc.env)
			server := newBootstrapServer(t, tc.serverHeader)
			attributes := map[string]tftypes.Value{
				"url":      stringValue(server.URL),
				"username": stringValue("user"),
				"password": stringValue("password"),
			}
			if tc.cloudMode != nil {
				attributes["cloud_mode"] = stringValue(*tc.cloudMode)
			}
			if tc.versionHint != "" {
				attributes["version_hint"] = stringValue(tc.versionHint)
			}

			resp := configureProvider(t, attributes)

			assert.Equal(t, tc.expectedErrors, resp.Diagnostics.ErrorsCount(), "%v", resp.Diagnostics)
			assert.Equal(t, tc.expectedWarnings, resp.Diagnostics.WarningsCount(), "%v", resp.Diagnostics)
			assert.Equal(t, tc.expectedPaths, server.requestedPaths())
			if tc.expectedErrors > 0 {
				assert.Nil(t, resp.ResourceData)
				return
			}

			ds, ok := resp.ResourceData.(common.SonatypeDataSourceData)
			require.True(t, ok)
			assert.Equal(t, tc.expectedCloud, ds.IsCloud())
			assert.Equal(t, tc.expectedVersion, ds.NxrmVersion)
			assert.Equal(t, tc.expectedNodeCount, ds.NodeCount)
			assert.Contains(t, fmt.Sprintf("%T", ds.Services.Repository), tc.expectedServices)
		})
	}
}

func TestConfigureUnknownCloudMode(t *testing.T) {
	t.Setenv(common.CLOUD_MODE_ENV_VAR, "")
	server := newBootstrapServer(t, "Nexus/3.95.1-01 (PRO)")

	resp := configureProvider(t, map[string]tftypes.Value{
		"url":        stringValue(server.URL),
		"username":   stringValue("user"),
		"password":   stringValue("password"),
		"cloud_mode": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})

	assert.Equal(t, 1, resp.Diagnostics.ErrorsCount(), "%v", resp.Diagnostics)
	assert.Empty(t, server.requestedPaths())
}

func TestCloudModeSchemaValidation(t *testing.T) {
	ctx := context.Background()
	schemaResp := &provider.SchemaResponse{}
	(&SonatypeRepoProvider{}).Schema(ctx, provider.SchemaRequest{}, schemaResp)
	attribute, ok := schemaResp.Schema.Attributes["cloud_mode"].(schema.StringAttribute)
	require.True(t, ok)
	assert.True(t, attribute.IsOptional())

	testCases := map[string]struct {
		value         types.String
		expectedError bool
	}{
		"null":    {value: types.StringNull()},
		"auto":    {value: types.StringValue("auto")},
		"on":      {value: types.StringValue("on")},
		"off":     {value: types.StringValue("off")},
		"empty":   {value: types.StringValue(""), expectedError: true},
		"invalid": {value: types.StringValue("true"), expectedError: true},
		"upper":   {value: types.StringValue("ON"), expectedError: true},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			resp := &validator.StringResponse{}
			for _, v := range attribute.Validators {
				v.ValidateString(ctx, validator.StringRequest{Path: path.Root("cloud_mode"), ConfigValue: tc.value}, resp)
			}
			assert.Equal(t, tc.expectedError, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
		})
	}
}
