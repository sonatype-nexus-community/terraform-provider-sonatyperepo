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
	cloudPubGroupPath      = "/service/rest/v1/repositories/pub/group"
	cloudPubGroupRepoPath  = cloudPubGroupPath + "/example-pub-group"
	cloudPubHostedPath     = "/service/rest/v1/repositories/pub/hosted"
	cloudPubHostedRepoPath = cloudPubHostedPath + "/example-pub-hosted"
	cloudPubProxyPath      = "/service/rest/v1/repositories/pub/proxy"
	cloudPubProxyRepoPath  = cloudPubProxyPath + "/example-pub-proxy"

	// cloudPubGroupBody is a Pub group repository as Sonatype Nexus Repository Cloud returns it: storage
	// has no blobStoreName and no writePolicy.
	cloudPubGroupBody = `{
	  "name" : "example-pub-group",
	  "format" : "pub",
	  "type" : "group",
	  "url" : "https://nexus.example.com/repository/example-pub-group",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "group" : {
	    "memberNames" : [ "example-pub-hosted", "example-pub-proxy" ]
	  }
	}`

	// cloudPubHostedBody is a Pub hosted repository as Sonatype Nexus Repository Cloud returns it: storage
	// has no blobStoreName.
	cloudPubHostedBody = `{
	  "name" : "example-pub-hosted",
	  "format" : "pub",
	  "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/example-pub-hosted",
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

	// cloudPubProxyBody is a Pub proxy repository as Sonatype Nexus Repository Cloud returns it: storage
	// has no blobStoreName, httpClient.authentication has no preemptive, and the inline firewall
	// mode is AUDIT.
	cloudPubProxyBody = `{
	  "name" : "example-pub-proxy",
	  "format" : "pub",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-pub-proxy",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "cleanup" : null,
	  "proxy" : {
	    "remoteUrl" : "https://pub.dev",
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
	    "mode" : "AUDIT"
	  }
	}`

	// cloudPubProxyMinimalBody is a Pub proxy repository with only the properties the Cloud API
	// requires: no firewall, cleanup, replication or routingRuleName.
	cloudPubProxyMinimalBody = `{
	  "name" : "example-pub-proxy",
	  "format" : "pub",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-pub-proxy",
	  "online" : true,
	  "storage" : { "strictContentTypeValidation" : true },
	  "proxy" : { "remoteUrl" : "https://pub.dev", "contentMaxAge" : 1440, "metadataMaxAge" : 1440 },
	  "negativeCache" : { "enabled" : true, "timeToLive" : 1440 },
	  "httpClient" : { "blocked" : false, "autoBlock" : true }
	}`

	// cloudPubGroupRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// cloudPubGroupFromState: no blobStoreName, no writePolicy.
	cloudPubGroupRequestBody = `{
		"name": "example-pub-group",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["example-pub-hosted", "example-pub-proxy"]}
	}`

	// cloudPubHostedRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// cloudPubHostedFromState: no blobStoreName.
	cloudPubHostedRequestBody = `{
		"name": "example-pub-hosted",
		"online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
		"cleanup": {"policyNames": ["example-policy"]},
		"component": {"proprietaryComponents": true}
	}`

	// cloudPubProxyRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// cloudPubProxyFromState with the AUDIT firewall mode: no blobStoreName, writePolicy or
	// preemptive, and routingRule sent as routingRuleName.
	cloudPubProxyRequestBody = `{
		"name": "example-pub-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"cleanup": {"policyNames": []},
		"proxy": {"remoteUrl": "https://pub.dev", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {
			"blocked": false,
			"autoBlock": true,
			"connection": {"retries": 0, "timeout": 60},
			"authentication": {"type": "username", "username": "example-user"}
		},
		"replication": {"preemptivePullEnabled": false},
		"routingRuleName": "example-rule",
		"firewall": {"mode": "AUDIT"}
	}`
)

var (
	cloudPubGroupFromState = sonatyperepoV382.PubGroupRepositoryApiRequest{
		Name:   "example-pub-group",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Group: sonatyperepoV382.GroupAttributes{
			MemberNames: []string{"example-pub-hosted", "example-pub-proxy"},
		},
	}

	cloudPubHostedFromState = sonatyperepoV382.PubHostedRepositoryApiRequest{
		Name:   "example-pub-hosted",
		Online: true,
		Storage: sonatyperepoV382.HostedStorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 "ALLOW_ONCE",
		},
		Cleanup:   &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{"example-policy"}},
		Component: &sonatyperepoV382.ComponentAttributes{ProprietaryComponents: sonatyperepoV382.PtrBool(true)},
	}

	cloudPubProxyFromState = sonatyperepoV382.PubProxyRepositoryApiRequest{
		Name:   "example-pub-proxy",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Cleanup: &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{}},
		Proxy: sonatyperepoV382.ProxyAttributes{
			RemoteUrl:      StringPointer("https://pub.dev"),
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
	}
)

func TestRepositoryManagementServiceCloudGetPubGroupRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudPubGroupBody
	})

	repo, httpResponse, err := service.GetPubGroupRepository(context.Background(), "example-pub-group")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-pub-group", *repo.Name)
	assert.Equal(t, "pub", *repo.Format)
	assert.Equal(t, "group", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-pub-group", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Equal(t, []string{"example-pub-hosted", "example-pub-proxy"}, repo.Group.MemberNames)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudPubGroupRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetPubHostedRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudPubHostedBody
	})

	repo, httpResponse, err := service.GetPubHostedRepository(context.Background(), "example-pub-hosted")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-pub-hosted", *repo.Name)
	assert.Equal(t, "pub", *repo.Format)
	assert.Equal(t, "hosted", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-pub-hosted", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Equal(t, "ALLOW_ONCE", repo.Storage.WritePolicy)
	assert.Equal(t, []string{"example-policy"}, repo.Cleanup.PolicyNames)
	assert.True(t, *repo.Component.ProprietaryComponents)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudPubHostedRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetPubProxyRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudPubProxyBody
	})

	repo, firewallMode, httpResponse, err := service.GetPubProxyRepository(context.Background(), "example-pub-proxy")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-pub-proxy", *repo.Name)
	assert.Equal(t, "pub", *repo.Format)
	assert.Equal(t, "proxy", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-pub-proxy", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Nil(t, repo.Cleanup)
	assert.Equal(t, "https://pub.dev", *repo.Proxy.RemoteUrl)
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
	require.NotNil(t, firewallMode)
	assert.Equal(t, FirewallModeAudit, *firewallMode)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudPubProxyRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetPubProxyRepositoryWithoutOptionalProperties(t *testing.T) {
	service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudPubProxyMinimalBody
	})

	repo, firewallMode, _, err := service.GetPubProxyRepository(context.Background(), "example-pub-proxy")

	require.NoError(t, err)
	require.NotNil(t, repo)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.Nil(t, repo.Cleanup)
	assert.Nil(t, repo.Replication)
	assert.Nil(t, repo.RoutingRuleName)
	assert.Nil(t, repo.HttpClient.Authentication)
	assert.Nil(t, firewallMode, "no firewall in the response means no firewall mode")
}

func TestRepositoryManagementServiceCloudGetPubRepositoryErrors(t *testing.T) {
	getters := []struct {
		name string
		get  func(s *repositoryManagementServiceCloud) ([]any, *http.Response, error)
	}{
		{
			name: "group",
			get: func(s *repositoryManagementServiceCloud) ([]any, *http.Response, error) {
				repo, httpResponse, err := s.GetPubGroupRepository(context.Background(), "example-pub-group")
				return []any{repo}, httpResponse, err
			},
		},
		{
			name: "hosted",
			get: func(s *repositoryManagementServiceCloud) ([]any, *http.Response, error) {
				repo, httpResponse, err := s.GetPubHostedRepository(context.Background(), "example-pub-hosted")
				return []any{repo}, httpResponse, err
			},
		},
		{
			name: "proxy",
			get: func(s *repositoryManagementServiceCloud) ([]any, *http.Response, error) {
				repo, firewallMode, httpResponse, err := s.GetPubProxyRepository(context.Background(), "example-pub-proxy")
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

func TestRepositoryManagementServiceCloudPubWrites(t *testing.T) {
	audit := FirewallModeAudit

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
				return s.CreatePubGroupRepository(context.Background(), cloudPubGroupFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudPubGroupPath,
			expectBody:   cloudPubGroupRequestBody,
		},
		{
			name:   "update group",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdatePubGroupRepository(context.Background(), "example-pub-group", cloudPubGroupFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudPubGroupRepoPath,
			expectBody:   cloudPubGroupRequestBody,
		},
		{
			name:   "create hosted",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreatePubHostedRepository(context.Background(), cloudPubHostedFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudPubHostedPath,
			expectBody:   cloudPubHostedRequestBody,
		},
		{
			name:   "update hosted",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdatePubHostedRepository(context.Background(), "example-pub-hosted", cloudPubHostedFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudPubHostedRepoPath,
			expectBody:   cloudPubHostedRequestBody,
		},
		{
			name:   "create proxy",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreatePubProxyRepository(context.Background(), cloudPubProxyFromState, &audit)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudPubProxyPath,
			expectBody:   cloudPubProxyRequestBody,
		},
		{
			name:   "update proxy",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdatePubProxyRepository(context.Background(), "example-pub-proxy", cloudPubProxyFromState, &audit)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudPubProxyRepoPath,
			expectBody:   cloudPubProxyRequestBody,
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

// TestRepositoryManagementServiceCloudPubProxyWritesWithoutFirewallMode checks that no firewall
// is sent when the caller passes no firewall mode.
func TestRepositoryManagementServiceCloudPubProxyWritesWithoutFirewallMode(t *testing.T) {
	tests := []struct {
		name  string
		write func(s *repositoryManagementServiceCloud) (*http.Response, error)
	}{
		{"create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreatePubProxyRepository(context.Background(), cloudPubProxyFromState, nil)
		}},
		{"update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdatePubProxyRepository(context.Background(), "example-pub-proxy", cloudPubProxyFromState, nil)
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
