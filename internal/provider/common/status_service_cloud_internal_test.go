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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newCloudStatusTestService returns a Cloud status adapter pointed at the fake Nexus Repository
// Cloud server of newCloudRepositoryTestService.
func newCloudStatusTestService(t *testing.T, respond func(r cloudRequest) (int, string)) (*statusServiceCloud, *cloudTestServer) {
	t.Helper()
	repository, fake := newCloudRepositoryTestService(t, respond)
	return &statusServiceCloud{client: repository.client}, fake
}

func TestStatusServiceCloudIsWritable(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		expectErr bool
	}{
		{"available", http.StatusOK, false},
		{"unauthorized", http.StatusUnauthorized, true},
		{"unavailable", http.StatusServiceUnavailable, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudStatusTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, ""
			})

			httpResponse, err := service.IsWritable(context.Background())

			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
			assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: "/service/rest/v1/status/writable"}}, fake.received())
		})
	}
}

// Sonatype Nexus Repository Cloud has no cluster status checks endpoint, so ClusterNodeCount fails without
// calling the API, whatever the server would answer.
func TestStatusServiceCloudClusterNodeCount(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusNotFound} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			service, fake := newCloudStatusTestService(t, func(_ cloudRequest) (int, string) {
				return status, `[{},{}]`
			})

			count, httpResponse, err := service.ClusterNodeCount(context.Background())

			require.ErrorIs(t, err, errCloudClusterStatusUnsupported)
			assert.ErrorIs(t, err, errCloudUnsupported)
			assert.EqualError(t, err, "cluster status checks are not supported for Sonatype Nexus Repository Cloud")
			assert.Zero(t, count)
			assertCloudUnsupportedResponse(t, httpResponse)
			assert.Empty(t, fake.received(), "there is no endpoint to call")
		})
	}
}
