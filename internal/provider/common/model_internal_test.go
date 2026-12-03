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

package common

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/stretchr/testify/assert"

	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

// Sonatype Nexus Repository Cloud answers 404 for the cluster status check. That must not stop
// the provider from configuring, while other failures (such as bad credentials) must.
func TestClusterNodeCount(t *testing.T) {
	testCases := map[string]struct {
		status            int
		body              string
		expectedNodeCount int32
		expectedErrors    int
		expectedWarnings  int
	}{
		"cluster check not exposed": {
			status:            http.StatusNotFound,
			body:              `{"status-message":"NOT_FOUND","status-code":404}`,
			expectedNodeCount: 1,
			expectedWarnings:  1,
		},
		"unauthorized stays fatal": {
			status:         http.StatusUnauthorized,
			expectedErrors: 1,
		},
		"two nodes": {
			status:            http.StatusOK,
			body:              `[{},{}]`,
			expectedNodeCount: 2,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			var gotPath string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()

			configuration := sonatyperepo.NewConfiguration()
			configuration.Servers = sonatyperepo.ServerConfigurations{{URL: server.URL}}
			data := SonatypeDataSourceData{Client: sonatyperepo.NewAPIClient(configuration)}
			diags := diag.Diagnostics{}

			data.ClusterNodeCount(context.Background(), &diags)

			assert.Equal(t, "/beta/status/check/cluster", gotPath)
			assert.Equal(t, tc.expectedNodeCount, data.NodeCount)
			assert.Equal(t, tc.expectedErrors, diags.ErrorsCount(), "%v", diags)
			assert.Equal(t, tc.expectedWarnings, diags.WarningsCount(), "%v", diags)
		})
	}
}
