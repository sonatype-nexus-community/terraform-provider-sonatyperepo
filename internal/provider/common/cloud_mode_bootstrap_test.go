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

package common_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"terraform-provider-sonatyperepo/internal/provider/common"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/stretchr/testify/assert"

	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

// statusServer answers every request with the given status, body and (if set) Server header, and
// records the paths it was asked for.
type statusServer struct {
	*httptest.Server
	mu    sync.Mutex
	paths []string
}

func newStatusServer(t *testing.T, status int, body, serverHeader string) *statusServer {
	t.Helper()
	s := &statusServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.paths = append(s.paths, r.URL.Path)
		s.mu.Unlock()
		if serverHeader != "" {
			w.Header().Set("Server", serverHeader)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *statusServer) client() *sonatyperepo.APIClient {
	configuration := sonatyperepo.NewConfiguration()
	configuration.Servers = sonatyperepo.ServerConfigurations{{URL: s.URL}}
	return sonatyperepo.NewAPIClient(configuration)
}

func (s *statusServer) requestedPaths() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string{}, s.paths...)
}

// IsCloud must report the provider's Cloud mode on the provider data and on every resource and data
// source configured from it.
func TestIsCloud(t *testing.T) {
	for name, cloudMode := range map[string]bool{"cloud mode on": true, "cloud mode off": false} {
		t.Run(name, func(t *testing.T) {
			providerData := common.SonatypeDataSourceData{CloudMode: cloudMode}
			assert.Equal(t, cloudMode, providerData.IsCloud(), "provider data")

			r := &common.BaseResource{}
			resourceResp := &resource.ConfigureResponse{}
			r.Configure(context.Background(), resource.ConfigureRequest{ProviderData: providerData}, resourceResp)
			assert.False(t, resourceResp.Diagnostics.HasError(), "%v", resourceResp.Diagnostics)
			assert.Equal(t, cloudMode, r.IsCloud(), "resource")

			d := &common.BaseDataSource{}
			dataSourceResp := &datasource.ConfigureResponse{}
			d.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: providerData}, dataSourceResp)
			assert.False(t, dataSourceResp.Diagnostics.HasError(), "%v", dataSourceResp.Diagnostics)
			assert.Equal(t, cloudMode, d.IsCloud(), "data source")
		})
	}

	t.Run("unconfigured", func(t *testing.T) {
		assert.False(t, (&common.BaseResource{}).IsCloud())
		assert.False(t, (&common.BaseDataSource{}).IsCloud())
	})
}

// Sonatype Nexus Repository Cloud does not offer the cluster status check, so Cloud mode must not
// call it, while on-prem behaviour is unchanged.
func TestClusterNodeCountCloudMode(t *testing.T) {
	testCases := map[string]struct {
		cloudMode         bool
		expectedPaths     []string
		expectedNodeCount int32
	}{
		"cloud mode skips the cluster check": {
			cloudMode:         true,
			expectedPaths:     []string{},
			expectedNodeCount: 1,
		},
		"on-prem calls the cluster check": {
			cloudMode:         false,
			expectedPaths:     []string{"/beta/status/check/cluster"},
			expectedNodeCount: 2,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			server := newStatusServer(t, http.StatusOK, `[{},{}]`, "")
			data := common.SonatypeDataSourceData{Client: server.client(), CloudMode: tc.cloudMode}
			diags := diag.Diagnostics{}

			data.ClusterNodeCount(context.Background(), &diags)

			assert.Equal(t, tc.expectedPaths, server.requestedPaths())
			assert.Equal(t, tc.expectedNodeCount, data.NodeCount)
			assert.Empty(t, diags)
		})
	}
}

// In Cloud mode the version is not read from the Server response header; on-prem it still is.
func TestCheckWritableAndGetVersionCloudMode(t *testing.T) {
	versionHint := "Nexus/3.95.1-01 (PRO)"

	testCases := map[string]struct {
		cloudMode       bool
		serverHeader    string
		versionHint     *string
		expectedVersion common.SystemVersion
	}{
		"on-prem parses the Server header": {
			serverHeader:    "Nexus/3.93.2-01 (OSS)",
			expectedVersion: common.ParseServerHeaderToVersion("Nexus/3.93.2-01 (OSS)"),
		},
		"on-prem without a Server header is unchanged": {
			expectedVersion: common.SystemVersion{},
		},
		"on-prem uses the version hint": {
			serverHeader:    "Nexus/3.93.2-01 (OSS)",
			versionHint:     &versionHint,
			expectedVersion: common.ParseServerHeaderToVersion(versionHint),
		},
		"cloud mode without a Server header": {
			cloudMode:       true,
			expectedVersion: common.CloudModeVersion(),
		},
		"cloud mode ignores a Server header": {
			cloudMode:       true,
			serverHeader:    "Nexus/3.93.2-01 (OSS)",
			expectedVersion: common.CloudModeVersion(),
		},
		"cloud mode uses the version hint": {
			cloudMode:       true,
			versionHint:     &versionHint,
			expectedVersion: common.ParseServerHeaderToVersion(versionHint),
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			server := newStatusServer(t, http.StatusOK, "", tc.serverHeader)
			data := common.SonatypeDataSourceData{Client: server.client(), CloudMode: tc.cloudMode}
			diags := diag.Diagnostics{}

			data.CheckWritableAndGetVersion(context.Background(), &diags, tc.versionHint)

			assert.Equal(t, []string{"/v1/status/writable"}, server.requestedPaths())
			assert.Empty(t, diags)
			assert.True(t, data.NxrmWritable)
			assert.Equal(t, tc.expectedVersion, data.NxrmVersion)
		})
	}
}
