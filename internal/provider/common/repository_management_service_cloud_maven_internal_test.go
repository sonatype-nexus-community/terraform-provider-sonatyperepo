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

	// cloudMavenHostedRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for the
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

const (
	cloudMavenGroupPath     = "/service/rest/v1/repositories/maven/group"
	cloudMavenGroupRepoPath = cloudMavenGroupPath + "/example-group"
	cloudMavenProxyPath     = "/service/rest/v1/repositories/maven/proxy"
	cloudMavenProxyRepoPath = cloudMavenProxyPath + "/example-proxy"

	// cloudMavenGroupBody is a Maven group repository as Sonatype Nexus Repository Cloud returns it: no
	// storage.blobStoreName.
	cloudMavenGroupBody = `{
	  "name" : "example-group",
	  "format" : "maven2",
	  "type" : "group",
	  "url" : "https://nexus.example.com/repository/example-group",
	  "online" : true,
	  "storage" : {"strictContentTypeValidation" : true},
	  "group" : {"memberNames" : ["example-hosted", "example-proxy"]}
	}`

	// cloudMavenProxyBody is a Maven proxy repository as Sonatype Nexus Repository Cloud returns it: no
	// storage.blobStoreName or maven.contentDisposition, the routing rule as routingRuleName and
	// the firewall mode as firewall.mode.
	cloudMavenProxyBody = `{
	  "name" : "example-proxy",
	  "format" : "maven2",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-proxy",
	  "online" : true,
	  "storage" : {"strictContentTypeValidation" : true},
	  "cleanup" : {"policyNames" : ["example-policy"]},
	  "proxy" : {"remoteUrl" : "https://repo.example.com/maven2/", "contentMaxAge" : -1, "metadataMaxAge" : 1440},
	  "negativeCache" : {"enabled" : true, "timeToLive" : 1440},
	  "httpClient" : {"blocked" : false, "autoBlock" : true, "authentication" : {"type" : "username", "username" : "example-user", "preemptive" : true}},
	  "routingRuleName" : "example-rule",
	  "firewall" : {"mode" : "QUARANTINE"},
	  "maven" : {"versionPolicy" : "RELEASE", "layoutPolicy" : "PERMISSIVE"}
	}`

	// v382MavenGroupRequest is a Maven group request as the model layer builds it, with a blob store
	// name and a write policy, neither of which Cloud's group storage has.
	v382MavenGroupRequest = `{
		"name": "example-group",
		"online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": true, "writePolicy": "ALLOW"},
		"group": {"memberNames": ["example-hosted", "example-proxy"]}
	}`

	// cloudMavenGroupRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// v382MavenGroupRequest.
	cloudMavenGroupRequestBody = `{
		"name": "example-group",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["example-hosted", "example-proxy"]}
	}`

	// v382MavenProxyRequest is a Maven proxy request as the model layer builds it, with a blob store
	// name and a content disposition, and the routing rule as routingRule.
	v382MavenProxyRequest = `{
		"name": "example-proxy",
		"online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": true},
		"cleanup": {"policyNames": ["example-policy"]},
		"proxy": {"remoteUrl": "https://repo.example.com/maven2/", "contentMaxAge": -1, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"blocked": false, "autoBlock": true, "authentication": {"type": "username", "username": "example-user", "password": "example-password", "preemptive": true}},
		"routingRule": "example-rule",
		"maven": {"contentDisposition": "ATTACHMENT", "versionPolicy": "RELEASE", "layoutPolicy": "PERMISSIVE"}
	}`

	// cloudMavenProxyRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// v382MavenProxyRequest with no firewall mode: no blobStoreName or contentDisposition, the
	// routing rule as routingRuleName, and preemptive kept, as Cloud's Maven proxy supports it.
	cloudMavenProxyRequestBody = `{
		"name": "example-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"cleanup": {"policyNames": ["example-policy"]},
		"proxy": {"remoteUrl": "https://repo.example.com/maven2/", "contentMaxAge": -1, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"blocked": false, "autoBlock": true, "authentication": {"type": "username", "username": "example-user", "password": "example-password", "preemptive": true}},
		"routingRuleName": "example-rule",
		"maven": {"versionPolicy": "RELEASE", "layoutPolicy": "PERMISSIVE"}
	}`
)

func TestRepositoryManagementServiceCloudMavenGroupAndProxyReads(t *testing.T) {
	testCloudRepositoryReads(t, []cloudRepositoryReadCase{
		{
			name: "group",
			body: cloudMavenGroupBody,
			path: cloudMavenGroupRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, httpResponse, err := s.GetMavenGroupRepository(context.Background(), "example-group")
				require.NoError(t, err)
				assert.Equal(t, "example-group", *repo.Name)
				assert.Equal(t, "maven2", *repo.Format)
				assert.Equal(t, "group", *repo.Type)
				assert.True(t, repo.Online)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.True(t, repo.Storage.StrictContentTypeValidation)
				assert.Equal(t, []string{"example-hosted", "example-proxy"}, repo.Group.MemberNames)
				return httpResponse
			},
		},
		{
			name: "proxy",
			body: cloudMavenProxyBody,
			path: cloudMavenProxyRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, firewallMode, httpResponse, err := s.GetMavenProxyRepository(context.Background(), "example-proxy")
				require.NoError(t, err)
				assert.Equal(t, "example-proxy", *repo.Name)
				assert.Equal(t, "proxy", *repo.Type)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Equal(t, []string{"example-policy"}, repo.Cleanup.PolicyNames)
				assert.Equal(t, "https://repo.example.com/maven2/", *repo.Proxy.RemoteUrl)
				assert.Equal(t, int32(-1), repo.Proxy.ContentMaxAge)
				assert.Equal(t, int32(1440), repo.NegativeCache.TimeToLive)
				assert.True(t, *repo.HttpClient.AutoBlock)
				assert.True(t, *repo.HttpClient.Authentication.Preemptive)
				assert.Equal(t, "example-rule", *repo.RoutingRuleName)
				assert.Equal(t, "RELEASE", *repo.Maven.VersionPolicy)
				assert.Equal(t, "PERMISSIVE", *repo.Maven.LayoutPolicy)
				assert.Nil(t, repo.Maven.ContentDisposition)
				require.NotNil(t, firewallMode)
				assert.Equal(t, FirewallModeQuarantine, *firewallMode)
				return httpResponse
			},
		},
		{
			name: "proxy without firewall",
			body: `{"name":"example-proxy","format":"maven2","type":"proxy","url":"https://nexus.example.com/repository/example-proxy","online":true,` +
				`"storage":{"strictContentTypeValidation":true},"proxy":{"remoteUrl":"https://repo.example.com/maven2/","contentMaxAge":-1,"metadataMaxAge":1440},` +
				`"negativeCache":{"enabled":false,"timeToLive":1440},"httpClient":{},"maven":{"versionPolicy":"RELEASE","layoutPolicy":"STRICT"}}`,
			path: cloudMavenProxyRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, firewallMode, httpResponse, err := s.GetMavenProxyRepository(context.Background(), "example-proxy")
				require.NoError(t, err)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Nil(t, repo.RoutingRuleName)
				assert.Nil(t, firewallMode)
				return httpResponse
			},
		},
	})
}

func TestRepositoryManagementServiceCloudMavenGroupAndProxyWrites(t *testing.T) {
	testCloudRepositoryWrites(t, []cloudRepositoryWriteCase{
		{
			name: "create group",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateMavenGroupRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.MavenGroupRepositoryApiRequest](t, v382MavenGroupRequest))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudMavenGroupPath,
			expectBody:   cloudMavenGroupRequestBody,
		},
		{
			name: "update group",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateMavenGroupRepository(context.Background(), "example-group", v382RequestFromJSON[sonatyperepoV382.MavenGroupRepositoryApiRequest](t, v382MavenGroupRequest))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudMavenGroupRepoPath,
			expectBody:   cloudMavenGroupRequestBody,
		},
		{
			// The V382 types omit an empty memberNames, which Cloud's group requires.
			name: "create group with no members",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateMavenGroupRepository(context.Background(), sonatyperepoV382.MavenGroupRepositoryApiRequest{Name: "example-group", Online: true})
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudMavenGroupPath,
			expectBody:   `{"name":"example-group","online":true,"storage":{"strictContentTypeValidation":false},"group":{"memberNames":[]}}`,
		},
		{
			name: "create proxy",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateMavenProxyRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.MavenProxyRepositoryApiRequest](t, v382MavenProxyRequest), firewallModePointer(FirewallModeAudit))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudMavenProxyPath,
			expectBody:   withCloudFirewallMode(t, cloudMavenProxyRequestBody, FirewallModeAudit),
		},
		{
			name: "update proxy",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateMavenProxyRepository(context.Background(), "example-proxy", v382RequestFromJSON[sonatyperepoV382.MavenProxyRepositoryApiRequest](t, v382MavenProxyRequest), firewallModePointer(FirewallModeDisabled))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudMavenProxyRepoPath,
			expectBody:   withCloudFirewallMode(t, cloudMavenProxyRequestBody, FirewallModeDisabled),
		},
		{
			name: "update proxy with no firewall mode",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateMavenProxyRepository(context.Background(), "example-proxy", v382RequestFromJSON[sonatyperepoV382.MavenProxyRepositoryApiRequest](t, v382MavenProxyRequest), nil)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudMavenProxyRepoPath,
			expectBody:   cloudMavenProxyRequestBody,
		},
	})
}

func TestRepositoryManagementServiceCloudMavenGroupAndProxyReadErrors(t *testing.T) {
	testCloudRepositoryReadErrors(t, []cloudRepositoryReadErrorCase{
		{"group", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetMavenGroupRepository(context.Background(), "example-group")
			return repo, nil, httpResponse, err
		}},
		{"proxy", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			return s.GetMavenProxyRepository(context.Background(), "example-proxy")
		}},
	})
}
