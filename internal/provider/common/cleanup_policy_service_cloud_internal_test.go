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
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

const (
	cloudCleanupPoliciesPath = "/service/rest/v1/cleanup-policies"
	cloudCleanupPolicyPath   = cloudCleanupPoliciesPath + "/example-policy"

	// cloudCleanupPolicyBody is a cleanup policy as Sonatype Nexus Repository Cloud returns it, including
	// 'repositories', which V382 does not have.
	cloudCleanupPolicyBody = `{
  "name" : "example-policy",
  "format" : "maven2",
  "notes" : "Remove old pre-releases",
  "criteriaLastBlobUpdated" : 30,
  "criteriaLastDownloaded" : 60,
  "criteriaReleaseType" : "PRERELEASES",
  "criteriaAssetRegex" : ".*-SNAPSHOT.*",
  "repositories" : [ "example-hosted" ]
}`

	// cloudCleanupPolicyRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for the
	// cleanup policy in cloudCleanupPolicyBody: no 'repositories'.
	cloudCleanupPolicyRequestBody = `{
		"name": "example-policy",
		"format": "maven2",
		"notes": "Remove old pre-releases",
		"criteriaLastBlobUpdated": 30,
		"criteriaLastDownloaded": 60,
		"criteriaReleaseType": "PRERELEASES",
		"criteriaAssetRegex": ".*-SNAPSHOT.*"
	}`
)

// newCloudCleanupPolicyTestService returns a Cloud cleanup policy adapter pointed at a fake Sonatype Nexus
// Repository Cloud server, set up as newCloudRepositoryTestService sets one up.
func newCloudCleanupPolicyTestService(t *testing.T, respond func(r cloudRequest) (int, string)) (*cleanupPolicyServiceCloud, *cloudTestServer) {
	t.Helper()
	repository, fake := newCloudRepositoryTestService(t, respond)
	return &cleanupPolicyServiceCloud{client: repository.client}, fake
}

// decodeCleanupPolicyResponse decodes a GetByName response body as the cleanup policy resource
// does: straight into the V382 type, which rejects unknown fields.
func decodeCleanupPolicyResponse(t *testing.T, httpResponse *http.Response) (sonatyperepoV382.CleanupPolicyResourceXO, error) {
	t.Helper()
	body, err := io.ReadAll(httpResponse.Body)
	require.NoError(t, err)
	var policy sonatyperepoV382.CleanupPolicyResourceXO
	return policy, json.Unmarshal(body, &policy)
}

func TestNewServicesCloudCleanupPolicy(t *testing.T) {
	client := sonatyperepoCloud.NewAPIClient(sonatyperepoCloud.NewConfiguration())

	service, ok := NewServicesCloud(client).CleanupPolicy.(*cleanupPolicyServiceCloud)

	require.True(t, ok)
	assert.Same(t, client, service.client, "the Cloud adapter uses the client it was given")
}

// TestCloudCleanupPolicyBodyNeedsPruning pins the problem GetByName solves: the V382 type rejects
// a Cloud cleanup policy body because of its 'repositories' field.
func TestCloudCleanupPolicyBodyNeedsPruning(t *testing.T) {
	var direct sonatyperepoV382.CleanupPolicyResourceXO
	err := json.Unmarshal([]byte(cloudCleanupPolicyBody), &direct)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `unknown field "repositories"`)

	var cloud sonatyperepoCloud.CleanupPolicyResourceXO
	require.NoError(t, json.Unmarshal([]byte(cloudCleanupPolicyBody), &cloud), "the Cloud client must decode its own body")
}

func TestCleanupPolicyServiceCloudGetByName(t *testing.T) {
	service, fake := newCloudCleanupPolicyTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudCleanupPolicyBody
	})

	httpResponse, err := service.GetByName(context.Background(), "example-policy")

	require.NoError(t, err)
	require.NotNil(t, httpResponse)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	policy, err := decodeCleanupPolicyResponse(t, httpResponse)
	require.NoError(t, err, "the pruned body must decode into the V382 type")
	assert.Equal(t, "example-policy", policy.Name)
	assert.Equal(t, "maven2", policy.Format)
	assert.Equal(t, "Remove old pre-releases", *policy.Notes)
	assert.Equal(t, int64(30), *policy.CriteriaLastBlobUpdated)
	assert.Equal(t, int64(60), *policy.CriteriaLastDownloaded)
	assert.Equal(t, "PRERELEASES", *policy.CriteriaReleaseType)
	assert.Equal(t, ".*-SNAPSHOT.*", *policy.CriteriaAssetRegex)
	assert.Nil(t, policy.Retain)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudCleanupPolicyPath}}, fake.received())
}

func TestCleanupPolicyServiceCloudGetByNameErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, ``},
		{"server error", http.StatusInternalServerError, `{}`},
		{"body the Cloud client cannot decode", http.StatusOK, `{"name":"example-policy"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, _ := newCloudCleanupPolicyTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, tc.body
			})

			httpResponse, err := service.GetByName(context.Background(), "example-policy")

			require.Error(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
		})
	}
}

func TestCleanupPolicyServiceCloudWrites(t *testing.T) {
	fromState := sonatyperepoV382.CleanupPolicyResourceXO{
		Name:                    "example-policy",
		Format:                  "maven2",
		Notes:                   StringPointer("Remove old pre-releases"),
		CriteriaLastBlobUpdated: sonatyperepoV382.PtrInt64(30),
		CriteriaLastDownloaded:  sonatyperepoV382.PtrInt64(60),
		CriteriaReleaseType:     StringPointer("PRERELEASES"),
		CriteriaAssetRegex:      StringPointer(".*-SNAPSHOT.*"),
	}

	tests := []struct {
		name         string
		status       int
		write        func(s *cleanupPolicyServiceCloud) (*http.Response, error)
		expectErr    bool
		expectMethod string
		expectPath   string
	}{
		{
			name:   "create",
			status: http.StatusCreated,
			write: func(s *cleanupPolicyServiceCloud) (*http.Response, error) {
				return s.Create(context.Background(), fromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudCleanupPoliciesPath,
		},
		{
			name:   "update",
			status: http.StatusNoContent,
			write: func(s *cleanupPolicyServiceCloud) (*http.Response, error) {
				return s.Update(context.Background(), "example-policy", fromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudCleanupPolicyPath,
		},
		{
			name:   "create rejected",
			status: http.StatusBadRequest,
			write: func(s *cleanupPolicyServiceCloud) (*http.Response, error) {
				return s.Create(context.Background(), fromState)
			},
			expectErr:    true,
			expectMethod: http.MethodPost,
			expectPath:   cloudCleanupPoliciesPath,
		},
		{
			name:   "update of a policy that does not exist",
			status: http.StatusNotFound,
			write: func(s *cleanupPolicyServiceCloud) (*http.Response, error) {
				return s.Update(context.Background(), "example-policy", fromState)
			},
			expectErr:    true,
			expectMethod: http.MethodPut,
			expectPath:   cloudCleanupPolicyPath,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudCleanupPolicyTestService(t, func(_ cloudRequest) (int, string) {
				if tc.expectErr {
					return tc.status, `[{"id":"*","message":"invalid"}]`
				}
				return tc.status, ""
			})

			httpResponse, err := tc.write(service)

			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
			received := fake.received()
			require.Len(t, received, 1)
			assert.Equal(t, tc.expectMethod, received[0].Method)
			assert.Equal(t, tc.expectPath, received[0].Path)
			assert.JSONEq(t, cloudCleanupPolicyRequestBody, received[0].Body)
		})
	}
}

func TestCleanupPolicyServiceCloudDeleteByName(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		expectErr bool
	}{
		{"deleted", http.StatusNoContent, false},
		{"not found", http.StatusNotFound, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudCleanupPolicyTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, ""
			})

			httpResponse, err := service.DeleteByName(context.Background(), "example-policy")

			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
			assert.Equal(t, []cloudRequest{{Method: http.MethodDelete, Path: cloudCleanupPolicyPath}}, fake.received())
		})
	}
}

// TestCleanupPolicyServiceCloudRoundTrip reads a Cloud-shaped cleanup policy as the resource does
// and writes it straight back, as an apply with no changes does: what is sent must be what Cloud
// returned, less 'repositories', which the API only replaces on update when it is provided.
func TestCleanupPolicyServiceCloudRoundTrip(t *testing.T) {
	service, fake := newCloudCleanupPolicyTestService(t, func(r cloudRequest) (int, string) {
		if r.Method == http.MethodGet {
			return http.StatusOK, cloudCleanupPolicyBody
		}
		return http.StatusNoContent, ""
	})

	httpResponse, err := service.GetByName(context.Background(), "example-policy")
	require.NoError(t, err)
	policy, err := decodeCleanupPolicyResponse(t, httpResponse)
	require.NoError(t, err)
	_, err = service.Update(context.Background(), "example-policy", policy)
	require.NoError(t, err)

	received := fake.received()
	require.Len(t, received, 2)
	assert.Equal(t, http.MethodPut, received[1].Method)
	assert.Equal(t, cloudCleanupPolicyPath, received[1].Path)
	assert.JSONEq(t, cloudCleanupPolicyRequestBody, received[1].Body)
}
