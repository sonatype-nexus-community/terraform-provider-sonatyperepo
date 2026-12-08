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
	cloudNugetGroupPath      = "/service/rest/v1/repositories/nuget/group"
	cloudNugetGroupRepoPath  = cloudNugetGroupPath + "/example-nuget-group"
	cloudNugetHostedPath     = "/service/rest/v1/repositories/nuget/hosted"
	cloudNugetHostedRepoPath = cloudNugetHostedPath + "/example-nuget-hosted"
	cloudNugetProxyPath      = "/service/rest/v1/repositories/nuget/proxy"
	cloudNugetProxyRepoPath  = cloudNugetProxyPath + "/example-nuget-proxy"

	// cloudNugetGroupBody is a NuGet group repository as Sonatype Nexus Repository Cloud returns it: storage
	// has no blobStoreName and no writePolicy.
	cloudNugetGroupBody = `{
	  "name" : "example-nuget-group",
	  "format" : "nuget",
	  "type" : "group",
	  "url" : "https://nexus.example.com/repository/example-nuget-group",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "group" : {
	    "memberNames" : [ "example-nuget-hosted", "example-nuget-proxy" ]
	  }
	}`

	// cloudNugetHostedBody is a NuGet hosted repository as Sonatype Nexus Repository Cloud returns it:
	// storage has no blobStoreName.
	cloudNugetHostedBody = `{
	  "name" : "example-nuget-hosted",
	  "format" : "nuget",
	  "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/example-nuget-hosted",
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

	// cloudNugetProxyBody is a NuGet proxy repository as Sonatype Nexus Repository Cloud returns it: storage
	// has no blobStoreName, httpClient.authentication has no preemptive, nugetProxy has the symbol
	// server attributes, and the inline firewall mode is QUARANTINE.
	cloudNugetProxyBody = `{
	  "name" : "example-nuget-proxy",
	  "format" : "nuget",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-nuget-proxy",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "cleanup" : null,
	  "proxy" : {
	    "remoteUrl" : "https://api.nuget.org/v3/index.json",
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
	      "timeout" : 60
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
	    "mode" : "QUARANTINE"
	  },
	  "nugetProxy" : {
	    "nugetVersion" : "V3",
	    "queryCacheItemMaxAge" : 3600,
	    "allowAnonymousSymbolAccess" : true,
	    "symbolServerUrl" : "https://symbols.example.com/download/symbols"
	  }
	}`

	// cloudNugetProxyMinimalBody is a NuGet proxy repository with only the properties the Cloud
	// API requires: no firewall, cleanup, replication or routingRuleName.
	cloudNugetProxyMinimalBody = `{
	  "name" : "example-nuget-proxy",
	  "format" : "nuget",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-nuget-proxy",
	  "online" : true,
	  "storage" : { "strictContentTypeValidation" : true },
	  "proxy" : { "remoteUrl" : "https://api.nuget.org/v3/index.json", "contentMaxAge" : 1440, "metadataMaxAge" : 1440 },
	  "negativeCache" : { "enabled" : true, "timeToLive" : 1440 },
	  "httpClient" : { "blocked" : false, "autoBlock" : true },
	  "nugetProxy" : { }
	}`

	// cloudNugetGroupRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// cloudNugetGroupFromState: no blobStoreName, no writePolicy.
	cloudNugetGroupRequestBody = `{
		"name": "example-nuget-group",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["example-nuget-hosted", "example-nuget-proxy"]}
	}`

	// cloudNugetHostedRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// cloudNugetHostedFromState: no blobStoreName.
	cloudNugetHostedRequestBody = `{
		"name": "example-nuget-hosted",
		"online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
		"cleanup": {"policyNames": ["example-policy"]},
		"component": {"proprietaryComponents": true}
	}`

	// cloudNugetProxyRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// cloudNugetProxyFromState with the QUARANTINE firewall mode: no blobStoreName, writePolicy
	// or preemptive, no symbol server attributes, and routingRule sent as routingRuleName.
	cloudNugetProxyRequestBody = `{
		"name": "example-nuget-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"cleanup": {"policyNames": []},
		"proxy": {"remoteUrl": "https://api.nuget.org/v3/index.json", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {
			"blocked": false,
			"autoBlock": true,
			"connection": {"retries": 0, "timeout": 60},
			"authentication": {"type": "username", "username": "example-user"}
		},
		"replication": {"preemptivePullEnabled": false},
		"routingRuleName": "example-rule",
		"nugetProxy": {"nugetVersion": "V3", "queryCacheItemMaxAge": 3600},
		"firewall": {"mode": "QUARANTINE"}
	}`
)

var (
	cloudNugetGroupFromState = sonatyperepoV382.NugetGroupRepositoryApiRequest{
		Name:   "example-nuget-group",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Group: sonatyperepoV382.GroupAttributes{
			MemberNames: []string{"example-nuget-hosted", "example-nuget-proxy"},
		},
	}

	cloudNugetHostedFromState = sonatyperepoV382.NugetHostedRepositoryApiRequest{
		Name:   "example-nuget-hosted",
		Online: true,
		Storage: sonatyperepoV382.HostedStorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 "ALLOW_ONCE",
		},
		Cleanup:   &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{"example-policy"}},
		Component: &sonatyperepoV382.ComponentAttributes{ProprietaryComponents: sonatyperepoV382.PtrBool(true)},
	}

	cloudNugetProxyFromState = sonatyperepoV382.NugetProxyRepositoryApiRequest{
		Name:   "example-nuget-proxy",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Cleanup: &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{}},
		Proxy: sonatyperepoV382.ProxyAttributes{
			RemoteUrl:      StringPointer("https://api.nuget.org/v3/index.json"),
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
		NugetProxy: sonatyperepoV382.NugetAttributes{
			NugetVersion:         StringPointer("V3"),
			QueryCacheItemMaxAge: sonatyperepoV382.PtrInt32(3600),
		},
	}
)

func TestRepositoryManagementServiceCloudGetNugetGroupRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudNugetGroupBody
	})

	repo, httpResponse, err := service.GetNugetGroupRepository(context.Background(), "example-nuget-group")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-nuget-group", *repo.Name)
	assert.Equal(t, "nuget", *repo.Format)
	assert.Equal(t, "group", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-nuget-group", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Equal(t, []string{"example-nuget-hosted", "example-nuget-proxy"}, repo.Group.MemberNames)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudNugetGroupRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetNugetHostedRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudNugetHostedBody
	})

	repo, httpResponse, err := service.GetNugetHostedRepository(context.Background(), "example-nuget-hosted")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-nuget-hosted", *repo.Name)
	assert.Equal(t, "nuget", *repo.Format)
	assert.Equal(t, "hosted", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-nuget-hosted", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Equal(t, "ALLOW_ONCE", repo.Storage.WritePolicy)
	assert.Equal(t, []string{"example-policy"}, repo.Cleanup.PolicyNames)
	assert.True(t, *repo.Component.ProprietaryComponents)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudNugetHostedRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetNugetProxyRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudNugetProxyBody
	})

	repo, firewallMode, httpResponse, err := service.GetNugetProxyRepository(context.Background(), "example-nuget-proxy")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-nuget-proxy", *repo.Name)
	assert.Equal(t, "nuget", *repo.Format)
	assert.Equal(t, "proxy", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-nuget-proxy", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Nil(t, repo.Cleanup)
	assert.Equal(t, "https://api.nuget.org/v3/index.json", *repo.Proxy.RemoteUrl)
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
	assert.Equal(t, "V3", *repo.NugetProxy.NugetVersion)
	assert.Equal(t, int32(3600), *repo.NugetProxy.QueryCacheItemMaxAge)
	require.NotNil(t, firewallMode)
	assert.Equal(t, FirewallModeQuarantine, *firewallMode)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudNugetProxyRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetNugetProxyRepositoryWithoutOptionalProperties(t *testing.T) {
	service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudNugetProxyMinimalBody
	})

	repo, firewallMode, _, err := service.GetNugetProxyRepository(context.Background(), "example-nuget-proxy")

	require.NoError(t, err)
	require.NotNil(t, repo)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.Nil(t, repo.Cleanup)
	assert.Nil(t, repo.Replication)
	assert.Nil(t, repo.RoutingRuleName)
	assert.Nil(t, repo.NugetProxy.NugetVersion)
	assert.Nil(t, repo.NugetProxy.QueryCacheItemMaxAge)
	assert.Nil(t, repo.HttpClient.Authentication)
	assert.Nil(t, firewallMode, "no firewall in the response means no firewall mode")
}

func TestRepositoryManagementServiceCloudGetNugetRepositoryErrors(t *testing.T) {
	getters := []struct {
		name string
		get  func(s *repositoryManagementServiceCloud) ([]any, *http.Response, error)
	}{
		{
			name: "group",
			get: func(s *repositoryManagementServiceCloud) ([]any, *http.Response, error) {
				repo, httpResponse, err := s.GetNugetGroupRepository(context.Background(), "example-nuget-group")
				return []any{repo}, httpResponse, err
			},
		},
		{
			name: "hosted",
			get: func(s *repositoryManagementServiceCloud) ([]any, *http.Response, error) {
				repo, httpResponse, err := s.GetNugetHostedRepository(context.Background(), "example-nuget-hosted")
				return []any{repo}, httpResponse, err
			},
		},
		{
			name: "proxy",
			get: func(s *repositoryManagementServiceCloud) ([]any, *http.Response, error) {
				repo, firewallMode, httpResponse, err := s.GetNugetProxyRepository(context.Background(), "example-nuget-proxy")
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

func TestRepositoryManagementServiceCloudNugetWrites(t *testing.T) {
	quarantine := FirewallModeQuarantine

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
				return s.CreateNugetGroupRepository(context.Background(), cloudNugetGroupFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudNugetGroupPath,
			expectBody:   cloudNugetGroupRequestBody,
		},
		{
			name:   "update group",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateNugetGroupRepository(context.Background(), "example-nuget-group", cloudNugetGroupFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudNugetGroupRepoPath,
			expectBody:   cloudNugetGroupRequestBody,
		},
		{
			name:   "create hosted",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateNugetHostedRepository(context.Background(), cloudNugetHostedFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudNugetHostedPath,
			expectBody:   cloudNugetHostedRequestBody,
		},
		{
			name:   "update hosted",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateNugetHostedRepository(context.Background(), "example-nuget-hosted", cloudNugetHostedFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudNugetHostedRepoPath,
			expectBody:   cloudNugetHostedRequestBody,
		},
		{
			name:   "create proxy",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateNugetProxyRepository(context.Background(), cloudNugetProxyFromState, &quarantine)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudNugetProxyPath,
			expectBody:   cloudNugetProxyRequestBody,
		},
		{
			name:   "update proxy",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateNugetProxyRepository(context.Background(), "example-nuget-proxy", cloudNugetProxyFromState, &quarantine)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudNugetProxyRepoPath,
			expectBody:   cloudNugetProxyRequestBody,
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

// TestRepositoryManagementServiceCloudNugetProxyWritesWithoutFirewallMode checks that no
// firewall is sent when the caller passes no firewall mode.
func TestRepositoryManagementServiceCloudNugetProxyWritesWithoutFirewallMode(t *testing.T) {
	tests := []struct {
		name  string
		write func(s *repositoryManagementServiceCloud) (*http.Response, error)
	}{
		{"create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateNugetProxyRepository(context.Background(), cloudNugetProxyFromState, nil)
		}},
		{"update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateNugetProxyRepository(context.Background(), "example-nuget-proxy", cloudNugetProxyFromState, nil)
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
