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
	cloudPypiGroupPath      = "/service/rest/v1/repositories/pypi/group"
	cloudPypiGroupRepoPath  = cloudPypiGroupPath + "/example-pypi-group"
	cloudPypiHostedPath     = "/service/rest/v1/repositories/pypi/hosted"
	cloudPypiHostedRepoPath = cloudPypiHostedPath + "/example-pypi-hosted"
	cloudPypiProxyPath      = "/service/rest/v1/repositories/pypi/proxy"
	cloudPypiProxyRepoPath  = cloudPypiProxyPath + "/example-pypi-proxy"

	// cloudPypiGroupBody is a PyPI group repository as Sonatype Nexus Repository Cloud returns it: storage
	// has no blobStoreName and no writePolicy.
	cloudPypiGroupBody = `{
	  "name" : "example-pypi-group",
	  "format" : "pypi",
	  "type" : "group",
	  "url" : "https://nexus.example.com/repository/example-pypi-group",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "group" : {
	    "memberNames" : [ "example-pypi-hosted", "example-pypi-proxy" ],
	    "writableMember" : "example-pypi-hosted"
	  }
	}`

	// cloudPypiHostedBody is a PyPI hosted repository as Sonatype Nexus Repository Cloud returns it: storage
	// has no blobStoreName.
	cloudPypiHostedBody = `{
	  "name" : "example-pypi-hosted",
	  "format" : "pypi",
	  "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/example-pypi-hosted",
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

	// cloudPypiProxyBody is a PyPI proxy repository as Sonatype Nexus Repository Cloud returns it: storage
	// has no blobStoreName, httpClient.authentication has no preemptive, pypi has the deprecated
	// removeQuarantinedVersions and a suffix but no indexPath, and the inline firewall mode is PCCS.
	cloudPypiProxyBody = `{
	  "name" : "example-pypi-proxy",
	  "format" : "pypi",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-pypi-proxy",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "cleanup" : null,
	  "proxy" : {
	    "remoteUrl" : "https://pypi.org",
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
	    "mode" : "PCCS"
	  },
	  "pypi" : {
	    "removeQuarantinedVersions" : true,
	    "suffix" : "/simple"
	  }
	}`

	// cloudPypiProxyMinimalBody is a PyPI proxy repository with only the properties the Cloud API
	// requires: no firewall, pypi, cleanup, replication or routingRuleName.
	cloudPypiProxyMinimalBody = `{
	  "name" : "example-pypi-proxy",
	  "format" : "pypi",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-pypi-proxy",
	  "online" : true,
	  "storage" : { "strictContentTypeValidation" : true },
	  "proxy" : { "remoteUrl" : "https://pypi.org", "contentMaxAge" : 1440, "metadataMaxAge" : 1440 },
	  "negativeCache" : { "enabled" : true, "timeToLive" : 1440 },
	  "httpClient" : { "blocked" : false, "autoBlock" : true }
	}`

	// cloudPypiGroupRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// cloudPypiGroupFromState: no blobStoreName, no writePolicy.
	cloudPypiGroupRequestBody = `{
		"name": "example-pypi-group",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["example-pypi-hosted", "example-pypi-proxy"], "writableMember": "example-pypi-hosted"}
	}`

	// cloudPypiHostedRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// cloudPypiHostedFromState: no blobStoreName.
	cloudPypiHostedRequestBody = `{
		"name": "example-pypi-hosted",
		"online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
		"cleanup": {"policyNames": ["example-policy"]},
		"component": {"proprietaryComponents": true}
	}`

	// cloudPypiProxyRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// cloudPypiProxyFromState with the PCCS firewall mode: no blobStoreName, writePolicy,
	// pypi.removeQuarantined or pypi.indexPath, routingRule sent as routingRuleName, and
	// preemptive kept, as the Cloud PyPI proxy request accepts it.
	cloudPypiProxyRequestBody = `{
		"name": "example-pypi-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"cleanup": {"policyNames": []},
		"proxy": {"remoteUrl": "https://pypi.org", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {
			"blocked": false,
			"autoBlock": true,
			"connection": {"retries": 0, "timeout": 60},
			"authentication": {"type": "username", "username": "example-user", "preemptive": true}
		},
		"replication": {"preemptivePullEnabled": false},
		"routingRuleName": "example-rule",
		"pypi": {},
		"firewall": {"mode": "PCCS"}
	}`
)

var (
	cloudPypiGroupFromState = sonatyperepoV382.PypiGroupRepositoryApiRequest{
		Name:   "example-pypi-group",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Group: sonatyperepoV382.GroupDeployAttributes{
			MemberNames:    []string{"example-pypi-hosted", "example-pypi-proxy"},
			WritableMember: StringPointer("example-pypi-hosted"),
		},
	}

	cloudPypiHostedFromState = sonatyperepoV382.PypiHostedRepositoryApiRequest{
		Name:   "example-pypi-hosted",
		Online: true,
		Storage: sonatyperepoV382.HostedStorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 "ALLOW_ONCE",
		},
		Cleanup:   &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{"example-policy"}},
		Component: &sonatyperepoV382.ComponentAttributes{ProprietaryComponents: sonatyperepoV382.PtrBool(true)},
	}

	cloudPypiProxyFromState = sonatyperepoV382.PypiProxyRepositoryApiRequest{
		Name:   "example-pypi-proxy",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Cleanup: &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{}},
		Proxy: sonatyperepoV382.ProxyAttributes{
			RemoteUrl:      StringPointer("https://pypi.org"),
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
		Pypi: &sonatyperepoV382.PyPiProxyAttributes{
			IndexPath:         StringPointer("/simple"),
			RemoveQuarantined: true,
		},
	}
)

func TestRepositoryManagementServiceCloudGetPypiGroupRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudPypiGroupBody
	})

	repo, httpResponse, err := service.GetPypiGroupRepository(context.Background(), "example-pypi-group")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-pypi-group", *repo.Name)
	assert.Equal(t, "pypi", *repo.Format)
	assert.Equal(t, "group", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-pypi-group", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Equal(t, []string{"example-pypi-hosted", "example-pypi-proxy"}, repo.Group.MemberNames)
	assert.Equal(t, "example-pypi-hosted", *repo.Group.WritableMember)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudPypiGroupRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetPypiHostedRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudPypiHostedBody
	})

	repo, httpResponse, err := service.GetPypiHostedRepository(context.Background(), "example-pypi-hosted")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-pypi-hosted", *repo.Name)
	assert.Equal(t, "pypi", *repo.Format)
	assert.Equal(t, "hosted", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-pypi-hosted", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Equal(t, "ALLOW_ONCE", repo.Storage.WritePolicy)
	assert.Equal(t, []string{"example-policy"}, repo.Cleanup.PolicyNames)
	assert.True(t, *repo.Component.ProprietaryComponents)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudPypiHostedRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetPypiProxyRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudPypiProxyBody
	})

	repo, firewallMode, httpResponse, err := service.GetPypiProxyRepository(context.Background(), "example-pypi-proxy")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-pypi-proxy", repo.Name)
	assert.Equal(t, "pypi", repo.Format)
	assert.Equal(t, "proxy", repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-pypi-proxy", repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Nil(t, repo.Cleanup)
	assert.Equal(t, "https://pypi.org", *repo.Proxy.RemoteUrl)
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
	assert.False(t, repo.Pypi.RemoveQuarantined, "PCCS is reported through the firewall mode, not pypi.removeQuarantined")
	assert.Nil(t, repo.Pypi.IndexPath)
	require.NotNil(t, firewallMode)
	assert.Equal(t, FirewallModePccs, *firewallMode)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudPypiProxyRepoPath}}, fake.received())
}

// TestRepositoryManagementServiceCloudGetPypiProxyRepositoryWithoutOptionalProperties reads a
// proxy with no pypi, which the Cloud API documents as optional but the V382 type requires.
func TestRepositoryManagementServiceCloudGetPypiProxyRepositoryWithoutOptionalProperties(t *testing.T) {
	service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudPypiProxyMinimalBody
	})

	repo, firewallMode, _, err := service.GetPypiProxyRepository(context.Background(), "example-pypi-proxy")

	require.NoError(t, err)
	require.NotNil(t, repo)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.Nil(t, repo.Cleanup)
	assert.Nil(t, repo.Replication)
	assert.Nil(t, repo.RoutingRuleName)
	assert.False(t, repo.Pypi.RemoveQuarantined)
	assert.Nil(t, repo.Pypi.IndexPath)
	assert.Nil(t, repo.HttpClient.Authentication)
	assert.Nil(t, firewallMode, "no firewall in the response means no firewall mode")
}

func TestRepositoryManagementServiceCloudGetPypiRepositoryErrors(t *testing.T) {
	getters := []struct {
		name string
		get  func(s *repositoryManagementServiceCloud) ([]any, *http.Response, error)
	}{
		{
			name: "group",
			get: func(s *repositoryManagementServiceCloud) ([]any, *http.Response, error) {
				repo, httpResponse, err := s.GetPypiGroupRepository(context.Background(), "example-pypi-group")
				return []any{repo}, httpResponse, err
			},
		},
		{
			name: "hosted",
			get: func(s *repositoryManagementServiceCloud) ([]any, *http.Response, error) {
				repo, httpResponse, err := s.GetPypiHostedRepository(context.Background(), "example-pypi-hosted")
				return []any{repo}, httpResponse, err
			},
		},
		{
			name: "proxy",
			get: func(s *repositoryManagementServiceCloud) ([]any, *http.Response, error) {
				repo, firewallMode, httpResponse, err := s.GetPypiProxyRepository(context.Background(), "example-pypi-proxy")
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

func TestRepositoryManagementServiceCloudPypiWrites(t *testing.T) {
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
				return s.CreatePypiGroupRepository(context.Background(), cloudPypiGroupFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudPypiGroupPath,
			expectBody:   cloudPypiGroupRequestBody,
		},
		{
			name:   "update group",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdatePypiGroupRepository(context.Background(), "example-pypi-group", cloudPypiGroupFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudPypiGroupRepoPath,
			expectBody:   cloudPypiGroupRequestBody,
		},
		{
			name:   "create hosted",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreatePypiHostedRepository(context.Background(), cloudPypiHostedFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudPypiHostedPath,
			expectBody:   cloudPypiHostedRequestBody,
		},
		{
			name:   "update hosted",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdatePypiHostedRepository(context.Background(), "example-pypi-hosted", cloudPypiHostedFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudPypiHostedRepoPath,
			expectBody:   cloudPypiHostedRequestBody,
		},
		{
			name:   "create proxy",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreatePypiProxyRepository(context.Background(), cloudPypiProxyFromState, &pccs)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudPypiProxyPath,
			expectBody:   cloudPypiProxyRequestBody,
		},
		{
			name:   "update proxy",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdatePypiProxyRepository(context.Background(), "example-pypi-proxy", cloudPypiProxyFromState, &pccs)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudPypiProxyRepoPath,
			expectBody:   cloudPypiProxyRequestBody,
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

// TestRepositoryManagementServiceCloudPypiProxyWritesWithoutFirewallMode checks that no firewall
// is sent when the caller passes no firewall mode.
func TestRepositoryManagementServiceCloudPypiProxyWritesWithoutFirewallMode(t *testing.T) {
	tests := []struct {
		name  string
		write func(s *repositoryManagementServiceCloud) (*http.Response, error)
	}{
		{"create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreatePypiProxyRepository(context.Background(), cloudPypiProxyFromState, nil)
		}},
		{"update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdatePypiProxyRepository(context.Background(), "example-pypi-proxy", cloudPypiProxyFromState, nil)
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
