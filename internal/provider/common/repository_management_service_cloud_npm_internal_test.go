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

	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

const (
	cloudNpmGroupPath      = "/service/rest/v1/repositories/npm/group"
	cloudNpmGroupRepoPath  = cloudNpmGroupPath + "/example-npm-group"
	cloudNpmHostedPath     = "/service/rest/v1/repositories/npm/hosted"
	cloudNpmHostedRepoPath = cloudNpmHostedPath + "/example-npm-hosted"
	cloudNpmProxyPath      = "/service/rest/v1/repositories/npm/proxy"
	cloudNpmProxyRepoPath  = cloudNpmProxyPath + "/example-npm-proxy"

	// cloudNpmGroupBody is an npm group repository as Sonatype Nexus Repository Cloud returns it: storage
	// has no blobStoreName and no writePolicy.
	cloudNpmGroupBody = `{
	  "name" : "example-npm-group",
	  "format" : "npm",
	  "type" : "group",
	  "url" : "https://nexus.example.com/repository/example-npm-group",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "group" : {
	    "memberNames" : [ "example-npm-hosted", "example-npm-proxy" ],
	    "writableMember" : "example-npm-hosted"
	  }
	}`

	// cloudNpmHostedBody is an npm hosted repository as Sonatype Nexus Repository Cloud returns it: storage
	// has no blobStoreName.
	cloudNpmHostedBody = `{
	  "name" : "example-npm-hosted",
	  "format" : "npm",
	  "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/example-npm-hosted",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true,
	    "writePolicy" : "ALLOW_ONCE"
	  },
	  "cleanup" : {
	    "policyNames" : [ "example-policy" ]
	  },
	  "component" : {
	    "proprietaryComponents" : true
	  }
	}`

	// cloudNpmProxyBody is an npm proxy repository as Sonatype Nexus Repository Cloud returns it: storage
	// has no blobStoreName, httpClient.authentication has no preemptive, npm has only the
	// deprecated removeQuarantinedVersions, and the inline firewall mode is PCCS.
	cloudNpmProxyBody = `{
	  "name" : "example-npm-proxy",
	  "format" : "npm",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-npm-proxy",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "cleanup" : null,
	  "proxy" : {
	    "remoteUrl" : "https://registry.npmjs.org",
	    "contentMaxAge" : 1440,
	    "metadataMaxAge" : 1440
	  },
	  "negativeCache" : {
	    "enabled" : true,
	    "timeToLive" : 1440
	  },
	  "httpClient" : {
	    "blocked" : false,
	    "autoBlock" : true,
	    "connection" : {
	      "retries" : 0,
	      "timeout" : 60,
	      "enableCircularRedirects" : false,
	      "enableCookies" : false,
	      "useTrustStore" : false
	    },
	    "authentication" : {
	      "type" : "username",
	      "username" : "example-user"
	    }
	  },
	  "routingRuleName" : "example-rule",
	  "replication" : {
	    "preemptivePullEnabled" : false
	  },
	  "firewall" : {
	    "mode" : "PCCS"
	  },
	  "npm" : {
	    "removeQuarantinedVersions" : true
	  }
	}`

	// cloudNpmProxyMinimalBody is an npm proxy repository with only the properties the Cloud API
	// requires: no firewall, npm, cleanup, replication or routingRuleName.
	cloudNpmProxyMinimalBody = `{
	  "name" : "example-npm-proxy",
	  "format" : "npm",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-npm-proxy",
	  "online" : true,
	  "storage" : { "strictContentTypeValidation" : true },
	  "proxy" : { "remoteUrl" : "https://registry.npmjs.org", "contentMaxAge" : 1440, "metadataMaxAge" : 1440 },
	  "negativeCache" : { "enabled" : true, "timeToLive" : 1440 },
	  "httpClient" : { "blocked" : false, "autoBlock" : true }
	}`

	// cloudNpmGroupRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// cloudNpmGroupFromState: no blobStoreName, no writePolicy.
	cloudNpmGroupRequestBody = `{
		"name": "example-npm-group",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["example-npm-hosted", "example-npm-proxy"], "writableMember": "example-npm-hosted"}
	}`

	// cloudNpmHostedRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// cloudNpmHostedFromState: no blobStoreName.
	cloudNpmHostedRequestBody = `{
		"name": "example-npm-hosted",
		"online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
		"cleanup": {"policyNames": ["example-policy"]},
		"component": {"proprietaryComponents": true}
	}`

	// cloudNpmProxyRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// cloudNpmProxyFromState with the PCCS firewall mode: no blobStoreName, writePolicy,
	// preemptive or npm.removeQuarantined, and routingRule sent as routingRuleName.
	cloudNpmProxyRequestBody = `{
		"name": "example-npm-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"cleanup": {"policyNames": []},
		"proxy": {"remoteUrl": "https://registry.npmjs.org", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {
			"blocked": false,
			"autoBlock": true,
			"connection": {"retries": 0, "timeout": 60},
			"authentication": {"type": "username", "username": "example-user"}
		},
		"replication": {"preemptivePullEnabled": false},
		"routingRuleName": "example-rule",
		"npm": {},
		"firewall": {"mode": "PCCS"}
	}`
)

var (
	cloudNpmGroupFromState = sonatyperepoV382.NpmGroupRepositoryApiRequest{
		Name:   "example-npm-group",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Group: sonatyperepoV382.GroupDeployAttributes{
			MemberNames:    []string{"example-npm-hosted", "example-npm-proxy"},
			WritableMember: StringPointer("example-npm-hosted"),
		},
	}

	cloudNpmHostedFromState = sonatyperepoV382.NpmHostedRepositoryApiRequest{
		Name:   "example-npm-hosted",
		Online: true,
		Storage: sonatyperepoV382.HostedStorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 "ALLOW_ONCE",
		},
		Cleanup:   &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{"example-policy"}},
		Component: &sonatyperepoV382.ComponentAttributes{ProprietaryComponents: sonatyperepoV382.PtrBool(true)},
	}

	cloudNpmProxyFromState = sonatyperepoV382.NpmProxyRepositoryApiRequest{
		Name:   "example-npm-proxy",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Cleanup: &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{}},
		Proxy: sonatyperepoV382.ProxyAttributes{
			RemoteUrl:      StringPointer("https://registry.npmjs.org"),
			ContentMaxAge:  1440,
			MetadataMaxAge: 1440,
		},
		NegativeCache: sonatyperepoV382.NegativeCacheAttributes{Enabled: true, TimeToLive: 1440},
		HttpClient: sonatyperepoV382.HttpClientAttributes{
			Blocked:   sonatyperepoV382.PtrBool(false),
			AutoBlock: sonatyperepoV382.PtrBool(true),
			Connection: &sonatyperepoV382.HttpClientConnectionAttributes{
				Retries: sonatyperepoV382.PtrInt32(0),
				Timeout: sonatyperepoV382.PtrInt32(60),
			},
			Authentication: &sonatyperepoV382.HttpClientConnectionAuthenticationAttributes{
				Type:       StringPointer("username"),
				Username:   StringPointer("example-user"),
				Preemptive: sonatyperepoV382.PtrBool(true),
			},
		},
		Replication: &sonatyperepoV382.ReplicationAttributes{PreemptivePullEnabled: false},
		RoutingRule: StringPointer("example-rule"),
		Npm:         &sonatyperepoV382.NpmAttributes{RemoveQuarantined: true},
	}
)

func TestRepositoryManagementServiceCloudGetNpmGroupRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudNpmGroupBody
	})

	repo, httpResponse, err := service.GetNpmGroupRepository(context.Background(), "example-npm-group")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-npm-group", *repo.Name)
	assert.Equal(t, "npm", *repo.Format)
	assert.Equal(t, "group", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-npm-group", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Equal(t, []string{"example-npm-hosted", "example-npm-proxy"}, repo.Group.MemberNames)
	assert.Equal(t, "example-npm-hosted", *repo.Group.WritableMember)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudNpmGroupRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetNpmHostedRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudNpmHostedBody
	})

	repo, httpResponse, err := service.GetNpmHostedRepository(context.Background(), "example-npm-hosted")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-npm-hosted", *repo.Name)
	assert.Equal(t, "npm", *repo.Format)
	assert.Equal(t, "hosted", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-npm-hosted", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Equal(t, "ALLOW_ONCE", repo.Storage.WritePolicy)
	assert.Equal(t, []string{"example-policy"}, repo.Cleanup.PolicyNames)
	assert.True(t, *repo.Component.ProprietaryComponents)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudNpmHostedRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetNpmProxyRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudNpmProxyBody
	})

	repo, firewallMode, httpResponse, err := service.GetNpmProxyRepository(context.Background(), "example-npm-proxy")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-npm-proxy", *repo.Name)
	assert.Equal(t, "npm", *repo.Format)
	assert.Equal(t, "proxy", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-npm-proxy", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Nil(t, repo.Cleanup)
	assert.Equal(t, "https://registry.npmjs.org", *repo.Proxy.RemoteUrl)
	assert.Equal(t, int32(1440), repo.Proxy.ContentMaxAge)
	assert.Equal(t, int32(1440), repo.Proxy.MetadataMaxAge)
	assert.True(t, repo.NegativeCache.Enabled)
	assert.Equal(t, int32(1440), repo.NegativeCache.TimeToLive)
	assert.False(t, *repo.HttpClient.Blocked)
	assert.True(t, *repo.HttpClient.AutoBlock)
	assert.Equal(t, int32(60), *repo.HttpClient.Connection.Timeout)
	assert.Equal(t, "username", *repo.HttpClient.Authentication.Type)
	assert.Equal(t, "example-user", *repo.HttpClient.Authentication.Username)
	assert.Nil(t, repo.HttpClient.Authentication.Preemptive)
	assert.Equal(t, "example-rule", *repo.RoutingRuleName)
	assert.False(t, repo.Replication.PreemptivePullEnabled)
	require.NotNil(t, repo.Npm)
	assert.False(t, repo.Npm.RemoveQuarantined, "PCCS is reported through the firewall mode, not npm.removeQuarantined")
	require.NotNil(t, firewallMode)
	assert.Equal(t, FirewallModePccs, *firewallMode)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudNpmProxyRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetNpmProxyRepositoryWithoutOptionalProperties(t *testing.T) {
	service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudNpmProxyMinimalBody
	})

	repo, firewallMode, _, err := service.GetNpmProxyRepository(context.Background(), "example-npm-proxy")

	require.NoError(t, err)
	require.NotNil(t, repo)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.Nil(t, repo.Cleanup)
	assert.Nil(t, repo.Replication)
	assert.Nil(t, repo.RoutingRuleName)
	assert.Nil(t, repo.Npm)
	assert.Nil(t, repo.HttpClient.Authentication)
	assert.Nil(t, firewallMode, "no firewall in the response means no firewall mode")
}

func TestRepositoryManagementServiceCloudGetNpmRepositoryErrors(t *testing.T) {
	getters := []struct {
		name string
		get  func(s *repositoryManagementServiceCloud) ([]any, *http.Response, error)
	}{
		{
			name: "group",
			get: func(s *repositoryManagementServiceCloud) ([]any, *http.Response, error) {
				repo, httpResponse, err := s.GetNpmGroupRepository(context.Background(), "example-npm-group")
				return []any{repo}, httpResponse, err
			},
		},
		{
			name: "hosted",
			get: func(s *repositoryManagementServiceCloud) ([]any, *http.Response, error) {
				repo, httpResponse, err := s.GetNpmHostedRepository(context.Background(), "example-npm-hosted")
				return []any{repo}, httpResponse, err
			},
		},
		{
			name: "proxy",
			get: func(s *repositoryManagementServiceCloud) ([]any, *http.Response, error) {
				repo, firewallMode, httpResponse, err := s.GetNpmProxyRepository(context.Background(), "example-npm-proxy")
				return []any{repo, firewallMode}, httpResponse, err
			},
		},
	}
	responses := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, ``},
		{"server error", http.StatusInternalServerError, `{}`},
		{"body the Cloud client cannot decode", http.StatusOK, `{"name":"example"}`},
	}

	for _, getter := range getters {
		for _, tc := range responses {
			t.Run(getter.name+" "+tc.name, func(t *testing.T) {
				service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
					return tc.status, tc.body
				})

				results, httpResponse, err := getter.get(service)

				require.Error(t, err)
				for _, result := range results {
					assert.Nil(t, result)
				}
				require.NotNil(t, httpResponse)
				assert.Equal(t, tc.status, httpResponse.StatusCode)
			})
		}
	}
}

func TestRepositoryManagementServiceCloudNpmWrites(t *testing.T) {
	pccs := FirewallModePccs

	tests := []struct {
		name         string
		status       int
		write        func(s *repositoryManagementServiceCloud) (*http.Response, error)
		expectMethod string
		expectPath   string
		expectBody   string
	}{
		{
			name:   "create group",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateNpmGroupRepository(context.Background(), cloudNpmGroupFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudNpmGroupPath,
			expectBody:   cloudNpmGroupRequestBody,
		},
		{
			name:   "update group",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateNpmGroupRepository(context.Background(), "example-npm-group", cloudNpmGroupFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudNpmGroupRepoPath,
			expectBody:   cloudNpmGroupRequestBody,
		},
		{
			name:   "create hosted",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateNpmHostedRepository(context.Background(), cloudNpmHostedFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudNpmHostedPath,
			expectBody:   cloudNpmHostedRequestBody,
		},
		{
			name:   "update hosted",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateNpmHostedRepository(context.Background(), "example-npm-hosted", cloudNpmHostedFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudNpmHostedRepoPath,
			expectBody:   cloudNpmHostedRequestBody,
		},
		{
			name:   "create proxy",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateNpmProxyRepository(context.Background(), cloudNpmProxyFromState, &pccs)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudNpmProxyPath,
			expectBody:   cloudNpmProxyRequestBody,
		},
		{
			name:   "update proxy",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateNpmProxyRepository(context.Background(), "example-npm-proxy", cloudNpmProxyFromState, &pccs)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudNpmProxyRepoPath,
			expectBody:   cloudNpmProxyRequestBody,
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
			assert.JSONEq(t, tc.expectBody, received[0].Body)
		})
	}
}

// TestRepositoryManagementServiceCloudNpmProxyWritesWithoutFirewallMode checks that no firewall
// is sent when the caller passes no firewall mode.
func TestRepositoryManagementServiceCloudNpmProxyWritesWithoutFirewallMode(t *testing.T) {
	tests := []struct {
		name  string
		write func(s *repositoryManagementServiceCloud) (*http.Response, error)
	}{
		{"create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateNpmProxyRepository(context.Background(), cloudNpmProxyFromState, nil)
		}},
		{"update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateNpmProxyRepository(context.Background(), "example-npm-proxy", cloudNpmProxyFromState, nil)
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusNoContent, ""
			})

			_, err := tc.write(service)

			require.NoError(t, err)
			received := fake.received()
			require.Len(t, received, 1)
			var sent map[string]any
			require.NoError(t, json.Unmarshal([]byte(received[0].Body), &sent))
			assert.NotContains(t, sent, "firewall")
			assert.Equal(t, "example-rule", sent["routingRuleName"])
		})
	}
}
