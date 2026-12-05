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

	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

const (
	cloudMavenHostedPath     = "/service/rest/v1/repositories/maven/hosted"
	cloudMavenHostedRepoPath = cloudMavenHostedPath + "/example-hosted"

	// cloudMavenHostedRequestBody is what the provider sends to Nexus Repository Cloud for the
	// Maven hosted repository in cloudMavenHostedBody: no blobStoreName, no contentDisposition.
	cloudMavenHostedRequestBody = `{
		"name": "example-hosted",
		"online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW"},
		"component": {"proprietaryComponents": false},
		"maven": {"layoutPolicy": "STRICT", "versionPolicy": "RELEASE"}
	}`
)

// mavenHostedRequestFromApi builds the request the model layer would send for repo, keeping
// the Cloud read's blob store name, as a null blob_store_name in state would.
func mavenHostedRequestFromApi(repo *sonatyperepoV382.MavenHostedApiRepository) sonatyperepoV382.MavenHostedRepositoryApiRequest {
	return sonatyperepoV382.MavenHostedRepositoryApiRequest{
		Name:      *repo.Name,
		Online:    repo.Online,
		Storage:   repo.Storage,
		Cleanup:   repo.Cleanup,
		Component: repo.Component,
		Maven:     repo.Maven,
	}
}

func TestRepositoryManagementServiceCloudGetMavenHostedRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudMavenHostedBody
	})

	repo, httpResponse, err := service.GetMavenHostedRepository(context.Background(), "example-hosted")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-hosted", *repo.Name)
	assert.Equal(t, "maven2", *repo.Format)
	assert.Equal(t, "hosted", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-hosted", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Equal(t, "ALLOW", repo.Storage.WritePolicy)
	assert.Equal(t, "RELEASE", *repo.Maven.VersionPolicy)
	assert.Equal(t, "STRICT", *repo.Maven.LayoutPolicy)
	assert.Nil(t, repo.Maven.ContentDisposition)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudMavenHostedRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetMavenHostedRepositoryErrors(t *testing.T) {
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

			repo, httpResponse, err := service.GetMavenHostedRepository(context.Background(), "example-hosted")

			require.Error(t, err)
			assert.Nil(t, repo)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
		})
	}
}

func TestRepositoryManagementServiceCloudMavenHostedWrites(t *testing.T) {
	fromState := sonatyperepoV382.MavenHostedRepositoryApiRequest{
		Name:   "example-hosted",
		Online: true,
		Storage: sonatyperepoV382.HostedStorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 "ALLOW",
		},
		Component: &sonatyperepoV382.ComponentAttributes{ProprietaryComponents: sonatyperepoV382.PtrBool(false)},
		Maven: sonatyperepoV382.MavenAttributes{
			ContentDisposition: StringPointer("ATTACHMENT"),
			LayoutPolicy:       StringPointer("STRICT"),
			VersionPolicy:      StringPointer("RELEASE"),
		},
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
				return s.CreateMavenHostedRepository(context.Background(), fromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudMavenHostedPath,
		},
		{
			name:   "update",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateMavenHostedRepository(context.Background(), "example-hosted", fromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudMavenHostedRepoPath,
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
			assert.JSONEq(t, cloudMavenHostedRequestBody, received[0].Body)
		})
	}
}

func TestRepositoryManagementServiceCloudMavenHostedWriteError(t *testing.T) {
	service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusBadRequest, `[{"id":"*","message":"invalid"}]`
	})

	httpResponse, err := service.CreateMavenHostedRepository(context.Background(), sonatyperepoV382.MavenHostedRepositoryApiRequest{Name: "example-hosted"})

	require.Error(t, err)
	require.NotNil(t, httpResponse)
	assert.Equal(t, http.StatusBadRequest, httpResponse.StatusCode)
}

// TestRepositoryManagementServiceCloudMavenHostedRoundTrip reads a Cloud-shaped repository and
// writes it straight back, as an apply with no changes does: what is sent must match what Cloud
// returned, with no blob store name or content disposition added along the way.
func TestRepositoryManagementServiceCloudMavenHostedRoundTrip(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(r cloudRequest) (int, string) {
		if r.Method == http.MethodGet {
			return http.StatusOK, cloudMavenHostedBody
		}
		return http.StatusNoContent, ""
	})

	repo, _, err := service.GetMavenHostedRepository(context.Background(), "example-hosted")
	require.NoError(t, err)
	_, err = service.UpdateMavenHostedRepository(context.Background(), "example-hosted", mavenHostedRequestFromApi(repo))
	require.NoError(t, err)

	received := fake.received()
	require.Len(t, received, 2)
	assert.Equal(t, http.MethodPut, received[1].Method)
	assert.Equal(t, cloudMavenHostedRepoPath, received[1].Path)
	assert.JSONEq(t, cloudMavenHostedRequestBody, received[1].Body)
}
