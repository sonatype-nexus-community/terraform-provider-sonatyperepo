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
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

const (
	cloudGitlfsHostedPath     = "/service/rest/v1/repositories/gitlfs/hosted"
	cloudGitlfsHostedRepoPath = cloudGitlfsHostedPath + "/example-hosted"

	// cloudGitlfsHostedBody is a Git LFS hosted repository shaped like a Sonatype Nexus Repository Cloud
	// response: storage has no blobStoreName.
	cloudGitlfsHostedBody = `{
	  "name" : "example-hosted",
	  "format" : "gitlfs",
	  "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/example-hosted",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true,
	    "writePolicy" : "ALLOW"
	  },
	  "cleanup" : {
	    "policyNames" : [ "example-cleanup" ]
	  },
	  "component" : {
	    "proprietaryComponents" : false
	  }
	}`

	// cloudGitlfsHostedRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for the
	// Git LFS hosted repository in cloudGitlfsHostedBody: no blobStoreName.
	cloudGitlfsHostedRequestBody = `{
		"name": "example-hosted",
		"online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW"},
		"cleanup": {"policyNames": ["example-cleanup"]},
		"component": {"proprietaryComponents": false}
	}`
)

// gitlfsHostedRequestFromApi builds the request the model layer would send for repo, keeping the
// Cloud read's blob store name, as a null blob_store_name in state would.
func gitlfsHostedRequestFromApi(repo *sonatyperepoV382.SimpleApiHostedRepository) sonatyperepoV382.GitLfsHostedRepositoryApiRequest {
	return sonatyperepoV382.GitLfsHostedRepositoryApiRequest{
		Name:      *repo.Name,
		Online:    repo.Online,
		Storage:   repo.Storage,
		Cleanup:   repo.Cleanup,
		Component: repo.Component,
	}
}

// TestCloudGitlfsHostedBodyNeedsCloudReadBridge pins the missing-field decode path: the V382
// type rejects the Cloud body because it has no storage.blobStoreName.
func TestCloudGitlfsHostedBodyNeedsCloudReadBridge(t *testing.T) {
	var direct sonatyperepoV382.SimpleApiHostedRepository
	err := json.Unmarshal([]byte(cloudGitlfsHostedBody), &direct)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no value given for required property blobStoreName")

	var cloud sonatyperepoCloud.GitLfsHostedApiRepository
	require.NoError(t, json.Unmarshal([]byte(cloudGitlfsHostedBody), &cloud), "the Cloud client must decode its own body")

	var bridged sonatyperepoV382.SimpleApiHostedRepository
	require.NoError(t, cloudReadBridge(cloud, &bridged))
	assert.True(t, IsAbsentBlobStoreName(bridged.Storage.BlobStoreName))
}

func TestRepositoryManagementServiceCloudGetGitlfsHostedRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudGitlfsHostedBody
	})

	repo, httpResponse, err := service.GetGitlfsHostedRepository(context.Background(), "example-hosted")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-hosted", *repo.Name)
	assert.Equal(t, "gitlfs", *repo.Format)
	assert.Equal(t, "hosted", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-hosted", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Equal(t, "ALLOW", repo.Storage.WritePolicy)
	require.NotNil(t, repo.Cleanup)
	assert.Equal(t, []string{"example-cleanup"}, repo.Cleanup.PolicyNames)
	require.NotNil(t, repo.Component)
	assert.False(t, *repo.Component.ProprietaryComponents)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudGitlfsHostedRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetGitlfsHostedRepositoryErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, ``},
		{"server error", http.StatusInternalServerError, `{}`},
		{"body the Cloud client cannot decode", http.StatusOK, `{"name":"example-hosted"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, tc.body
			})

			repo, httpResponse, err := service.GetGitlfsHostedRepository(context.Background(), "example-hosted")

			require.Error(t, err)
			assert.Nil(t, repo)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
		})
	}
}

func TestRepositoryManagementServiceCloudGitlfsHostedWrites(t *testing.T) {
	fromState := sonatyperepoV382.GitLfsHostedRepositoryApiRequest{
		Name:   "example-hosted",
		Online: true,
		Storage: sonatyperepoV382.HostedStorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 "ALLOW",
		},
		Cleanup:   &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{"example-cleanup"}},
		Component: &sonatyperepoV382.ComponentAttributes{ProprietaryComponents: sonatyperepoV382.PtrBool(false)},
	}

	tests := []struct {
		name         string
		status       int
		write        func(s *repositoryManagementServiceCloud) (*http.Response, error)
		expectMethod string
		expectPath   string
	}{
		{
			name:   "create",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateGitlfsHostedRepository(context.Background(), fromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudGitlfsHostedPath,
		},
		{
			name:   "update",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateGitlfsHostedRepository(context.Background(), "example-hosted", fromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudGitlfsHostedRepoPath,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, ""
			})

			httpResponse, err := tc.write(service)

			require.NoError(t, err)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
			received := fake.received()
			require.Len(t, received, 1)
			assert.Equal(t, tc.expectMethod, received[0].Method)
			assert.Equal(t, tc.expectPath, received[0].Path)
			assert.JSONEq(t, cloudGitlfsHostedRequestBody, received[0].Body)
		})
	}
}

func TestRepositoryManagementServiceCloudGitlfsHostedWriteError(t *testing.T) {
	tests := []struct {
		name  string
		write func(s *repositoryManagementServiceCloud) (*http.Response, error)
	}{
		{"create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateGitlfsHostedRepository(context.Background(), sonatyperepoV382.GitLfsHostedRepositoryApiRequest{Name: "example-hosted"})
		}},
		{"update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateGitlfsHostedRepository(context.Background(), "example-hosted", sonatyperepoV382.GitLfsHostedRepositoryApiRequest{Name: "example-hosted"})
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusBadRequest, `[{"id":"*","message":"invalid"}]`
			})

			httpResponse, err := tc.write(service)

			require.Error(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusBadRequest, httpResponse.StatusCode)
		})
	}
}

// TestRepositoryManagementServiceCloudGitlfsHostedRoundTrip reads a Cloud-shaped repository and
// writes it straight back, as an apply with no changes does: what is sent must match what Cloud
// returned, with no blob store name added along the way.
func TestRepositoryManagementServiceCloudGitlfsHostedRoundTrip(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(r cloudRequest) (int, string) {
		if r.Method == http.MethodGet {
			return http.StatusOK, cloudGitlfsHostedBody
		}
		return http.StatusNoContent, ""
	})

	repo, _, err := service.GetGitlfsHostedRepository(context.Background(), "example-hosted")
	require.NoError(t, err)
	_, err = service.UpdateGitlfsHostedRepository(context.Background(), "example-hosted", gitlfsHostedRequestFromApi(repo))
	require.NoError(t, err)

	received := fake.received()
	require.Len(t, received, 2)
	assert.Equal(t, http.MethodPut, received[1].Method)
	assert.Equal(t, cloudGitlfsHostedRepoPath, received[1].Path)
	assert.JSONEq(t, cloudGitlfsHostedRequestBody, received[1].Body)
}
