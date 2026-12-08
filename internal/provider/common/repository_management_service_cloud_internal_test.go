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
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

// cloudMavenHostedBody is a Maven hosted repository shaped like the Sonatype Nexus Repository Cloud
// response in issue #551: storage has no blobStoreName, and maven has only versionPolicy and
// layoutPolicy (no contentDisposition).
const cloudMavenHostedBody = `{
  "name" : "example-hosted",
  "format" : "maven2",
  "type" : "hosted",
  "url" : "https://nexus.example.com/repository/example-hosted",
  "online" : true,
  "storage" : {
    "strictContentTypeValidation" : true,
    "writePolicy" : "ALLOW"
  },
  "cleanup" : null,
  "component" : {
    "proprietaryComponents" : false
  },
  "maven" : {
    "versionPolicy" : "RELEASE",
    "layoutPolicy" : "STRICT"
  }
}`

// cloudRepositoryListBody is a repository list as Sonatype Nexus Repository Cloud returns it; "online"
// has no V382 equivalent and must be dropped by the bridge.
const cloudRepositoryListBody = `[ {
  "name" : "example-hosted",
  "format" : "maven2",
  "type" : "hosted",
  "url" : "https://nexus.example.com/repository/example-hosted",
  "online" : true,
  "attributes" : { }
}, {
  "name" : "example-group",
  "format" : "maven2",
  "type" : "group",
  "url" : "https://nexus.example.com/repository/example-group",
  "online" : true,
  "attributes" : { }
} ]`

// cloudRequest is one request received by the fake Sonatype Nexus Repository Cloud server.
type cloudRequest struct {
	Method string
	Path   string
	Body   string
}

// cloudTestServer is a fake Sonatype Nexus Repository Cloud server that records every request and
// answers it with respond.
type cloudTestServer struct {
	mu       sync.Mutex
	requests []cloudRequest
	respond  func(r cloudRequest) (int, string)
}

func (s *cloudTestServer) received() []cloudRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]cloudRequest(nil), s.requests...)
}

// newCloudRepositoryTestService returns a Cloud repository adapter pointed at a fake Sonatype Nexus
// Repository Cloud server. The adapter's base path is /service/rest, as the provider configures it.
func newCloudRepositoryTestService(t *testing.T, respond func(r cloudRequest) (int, string)) (*repositoryManagementServiceCloud, *cloudTestServer) {
	t.Helper()

	fake := &cloudTestServer{respond: respond}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		request := cloudRequest{Method: r.Method, Path: r.URL.Path, Body: string(body)}
		fake.mu.Lock()
		fake.requests = append(fake.requests, request)
		fake.mu.Unlock()

		status, responseBody := fake.respond(request)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(responseBody))
	}))
	t.Cleanup(server.Close)

	configuration := sonatyperepoCloud.NewConfiguration()
	configuration.Servers = sonatyperepoCloud.ServerConfigurations{{URL: server.URL + "/service/rest"}}
	return &repositoryManagementServiceCloud{client: sonatyperepoCloud.NewAPIClient(configuration)}, fake
}

// TestCloudMavenHostedBodyNeedsCloudReadBridge pins the problem cloudReadBridge solves: the V382
// types reject a Cloud repository body because it has no storage.blobStoreName.
func TestCloudMavenHostedBodyNeedsCloudReadBridge(t *testing.T) {
	var direct sonatyperepoV382.MavenHostedApiRepository
	err := json.Unmarshal([]byte(cloudMavenHostedBody), &direct)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no value given for required property blobStoreName")

	var cloud sonatyperepoCloud.MavenHostedApiRepository
	require.NoError(t, json.Unmarshal([]byte(cloudMavenHostedBody), &cloud), "the Cloud client must decode its own body")

	var bridged sonatyperepoV382.MavenHostedApiRepository
	require.NoError(t, cloudReadBridge(cloud, &bridged))
	assert.True(t, IsAbsentBlobStoreName(bridged.Storage.BlobStoreName))
}

func TestCloudReadBridge(t *testing.T) {
	tests := []struct {
		name  string
		src   string
		dst   func() any
		check func(t *testing.T, dst any)
	}{
		{
			name: "maven hosted without blobStoreName or contentDisposition",
			src:  cloudMavenHostedBody,
			dst:  func() any { return &sonatyperepoV382.MavenHostedApiRepository{} },
			check: func(t *testing.T, dst any) {
				repo := dst.(*sonatyperepoV382.MavenHostedApiRepository)
				assert.Equal(t, "example-hosted", *repo.Name)
				assert.True(t, repo.Online)
				assert.Equal(t, CLOUD_ABSENT_BLOB_STORE_NAME, repo.Storage.BlobStoreName)
				assert.True(t, repo.Storage.StrictContentTypeValidation)
				assert.Equal(t, "ALLOW", repo.Storage.WritePolicy)
				assert.Equal(t, "RELEASE", *repo.Maven.VersionPolicy)
				assert.Equal(t, "STRICT", *repo.Maven.LayoutPolicy)
				assert.Nil(t, repo.Maven.ContentDisposition, "absent contentDisposition stays nil")
				assert.Nil(t, repo.Cleanup, "a null cleanup stays nil")
				require.NotNil(t, repo.Component)
				assert.False(t, *repo.Component.ProprietaryComponents)
			},
		},
		{
			name: "a blobStoreName in the response is never surfaced",
			src:  `{"online":true,"storage":{"blobStoreName":"default","strictContentTypeValidation":false,"writePolicy":"DENY"},"maven":{}}`,
			dst:  func() any { return &sonatyperepoV382.MavenHostedApiRepository{} },
			check: func(t *testing.T, dst any) {
				repo := dst.(*sonatyperepoV382.MavenHostedApiRepository)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Equal(t, "DENY", repo.Storage.WritePolicy)
			},
		},
		{
			name: "group storage without blobStoreName",
			src:  `{"name":"example-group","online":true,"storage":{"strictContentTypeValidation":true},"group":{"memberNames":["a","b"]}}`,
			dst:  func() any { return &sonatyperepoV382.SimpleApiGroupRepository{} },
			check: func(t *testing.T, dst any) {
				repo := dst.(*sonatyperepoV382.SimpleApiGroupRepository)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.True(t, repo.Storage.StrictContentTypeValidation)
				assert.Equal(t, []string{"a", "b"}, repo.Group.MemberNames)
			},
		},
		{
			name: "docker hosted storage without blobStoreName",
			src:  `{"strictContentTypeValidation":true,"writePolicy":"ALLOW_ONCE"}`,
			dst:  func() any { return &sonatyperepoV382.DockerHostedStorageAttributes{} },
			check: func(t *testing.T, dst any) {
				storage := dst.(*sonatyperepoV382.DockerHostedStorageAttributes)
				assert.True(t, IsAbsentBlobStoreName(storage.BlobStoreName))
				assert.Equal(t, "ALLOW_ONCE", storage.WritePolicy)
			},
		},
		{
			name: "every element of a list",
			src:  `[{"strictContentTypeValidation":true},{"strictContentTypeValidation":false}]`,
			dst:  func() any { return &[]sonatyperepoV382.StorageAttributes{} },
			check: func(t *testing.T, dst any) {
				storage := *dst.(*[]sonatyperepoV382.StorageAttributes)
				require.Len(t, storage, 2)
				for _, s := range storage {
					assert.True(t, IsAbsentBlobStoreName(s.BlobStoreName))
				}
			},
		},
		{
			name: "types without a blob store are unchanged",
			src:  cloudRepositoryListBody,
			dst:  func() any { return &[]sonatyperepoV382.RepositoryXO{} },
			check: func(t *testing.T, dst any) {
				repos := *dst.(*[]sonatyperepoV382.RepositoryXO)
				require.Len(t, repos, 2)
				assert.Equal(t, "example-hosted", *repos[0].Name)
				assert.Equal(t, "group", *repos[1].Type)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dst := tc.dst()
			require.NoError(t, cloudReadBridge(json.RawMessage(tc.src), dst))
			tc.check(t, dst)
		})
	}
}

func TestSetAbsentBlobStoreNames(t *testing.T) {
	storageType := reflect.TypeOf(sonatyperepoV382.HostedStorageAttributes{})
	repositoryType := reflect.TypeOf(&sonatyperepoV382.MavenHostedApiRepository{})

	tests := []struct {
		name     string
		raw      string
		typ      reflect.Type
		expected string
	}{
		{"missing key is set", `{"writePolicy":"ALLOW"}`, storageType, `{"blobStoreName":"","writePolicy":"ALLOW"}`},
		{"present key is replaced", `{"blobStoreName":"default"}`, storageType, `{"blobStoreName":""}`},
		{"nested object is set", `{"storage":{}}`, repositoryType, `{"storage":{"blobStoreName":""}}`},
		{"unknown keys are kept for the prune step", `{"extra":1}`, storageType, `{"blobStoreName":"","extra":1}`},
		{"null is left alone", `null`, storageType, `null`},
		{"null nested object is left alone", `{"storage":null}`, repositoryType, `{"storage":null}`},
		{"not an object is left alone", `"text"`, storageType, `"text"`},
		{"types without the key are unchanged", `{"maven":{}}`, repositoryType, `{"maven":{}}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := setAbsentBlobStoreNames(json.RawMessage(tc.raw), tc.typ)
			require.NoError(t, err)
			assert.JSONEq(t, tc.expected, string(got))
		})
	}
}

func TestSetMissingRequiredLists(t *testing.T) {
	groupType := reflect.TypeOf(sonatyperepoCloud.GroupAttributes{})
	groupRequestType := reflect.TypeOf(&sonatyperepoCloud.MavenGroupRepositoryApiRequest{})

	tests := []struct {
		name     string
		raw      string
		typ      reflect.Type
		expected string
	}{
		{"missing required list is added", `{}`, groupType, `{"memberNames":[]}`},
		{"present list is kept", `{"memberNames":["a"]}`, groupType, `{"memberNames":["a"]}`},
		{"nested object is filled", `{"name":"g","group":{}}`, groupRequestType, `{"name":"g","group":{"memberNames":[]}}`},
		{"missing nested object is not created", `{"name":"g"}`, groupRequestType, `{"name":"g"}`},
		{"optional list is not added", `{}`, reflect.TypeOf(sonatyperepoCloud.SwiftHttpClientAttributes{}), `{}`},
		{"every element of a list", `[{},{"memberNames":["a"]}]`, reflect.TypeOf([]sonatyperepoCloud.GroupAttributes{}), `[{"memberNames":[]},{"memberNames":["a"]}]`},
		{"unknown keys are kept for the prune step", `{"extra":1}`, groupType, `{"extra":1,"memberNames":[]}`},
		{"null is left alone", `null`, groupType, `null`},
		{"null nested object is left alone", `{"group":null}`, groupRequestType, `{"group":null}`},
		{"not an object is left alone", `"text"`, groupType, `"text"`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := setMissingRequiredLists(json.RawMessage(tc.raw), tc.typ)
			require.NoError(t, err)
			assert.JSONEq(t, tc.expected, string(got))
		})
	}
}

func TestIsAbsentBlobStoreName(t *testing.T) {
	tests := []struct {
		name          string
		blobStoreName string
		expected      bool
	}{
		{"read from Cloud", CLOUD_ABSENT_BLOB_STORE_NAME, true},
		{"default blob store", DEFAULT_BLOB_STORE_NAME, false},
		{"named blob store", "my-blob-store", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, IsAbsentBlobStoreName(tc.blobStoreName))
		})
	}
}

func TestCloudWriteBridge(t *testing.T) {
	tests := []struct {
		name               string
		blobStoreName      string
		contentDisposition *string
	}{
		{"blob store name and content disposition set", DEFAULT_BLOB_STORE_NAME, StringPointer("ATTACHMENT")},
		{"no blob store name (null in state)", CLOUD_ABSENT_BLOB_STORE_NAME, StringPointer("INLINE")},
		{"no content disposition", DEFAULT_BLOB_STORE_NAME, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			body := sonatyperepoV382.MavenHostedRepositoryApiRequest{
				Name:   "example-hosted",
				Online: true,
				Storage: sonatyperepoV382.HostedStorageAttributes{
					BlobStoreName:               tc.blobStoreName,
					StrictContentTypeValidation: true,
					WritePolicy:                 "ALLOW",
				},
				Maven: sonatyperepoV382.MavenAttributes{
					ContentDisposition: tc.contentDisposition,
					LayoutPolicy:       StringPointer("STRICT"),
					VersionPolicy:      StringPointer("RELEASE"),
				},
			}

			var cloudBody sonatyperepoCloud.MavenHostedRepositoryApiRequest
			require.NoError(t, cloudWriteBridge(body, &cloudBody))
			sent, err := json.Marshal(cloudBody)
			require.NoError(t, err)

			assert.JSONEq(t, `{
				"name": "example-hosted",
				"online": true,
				"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW"},
				"maven": {"layoutPolicy": "STRICT", "versionPolicy": "RELEASE"}
			}`, string(sent))
		})
	}
}

func TestRepositoryManagementServiceCloudListRepositories(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudRepositoryListBody
	})

	repos, httpResponse, err := service.ListRepositories(context.Background())

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.Len(t, repos, 2)
	assert.Equal(t, "example-hosted", *repos[0].Name)
	assert.Equal(t, "maven2", *repos[0].Format)
	assert.Equal(t, "hosted", *repos[0].Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-hosted", *repos[0].Url)
	assert.Equal(t, "example-group", *repos[1].Name)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: "/service/rest/v1/repositories"}}, fake.received())
}

func TestRepositoryManagementServiceCloudListRepositoriesError(t *testing.T) {
	service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusForbidden, `{}`
	})

	repos, httpResponse, err := service.ListRepositories(context.Background())

	require.Error(t, err)
	assert.Nil(t, repos)
	require.NotNil(t, httpResponse)
	assert.Equal(t, http.StatusForbidden, httpResponse.StatusCode)
}

func TestRepositoryManagementServiceCloudDeleteRepository(t *testing.T) {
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
			service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, ""
			})

			httpResponse, err := service.DeleteRepository(context.Background(), "example-hosted")

			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
			assert.Equal(t, []cloudRequest{{Method: http.MethodDelete, Path: "/service/rest/v1/repositories/example-hosted"}}, fake.received())
		})
	}
}
