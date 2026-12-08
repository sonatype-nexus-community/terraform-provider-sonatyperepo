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
	cloudHuggingfaceProxyPath     = "/service/rest/v1/repositories/huggingface/proxy"
	cloudHuggingfaceProxyRepoPath = cloudHuggingfaceProxyPath + "/example-huggingface-proxy"

	// cloudHuggingfaceProxyBody is a Hugging Face proxy repository as Sonatype Nexus Repository Cloud
	// returns it: storage has no blobStoreName, httpClient.authentication has no preemptive, it
	// has xet attributes, and the inline firewall mode is QUARANTINE.
	cloudHuggingfaceProxyBody = `{
	  "name" : "example-huggingface-proxy",
	  "format" : "huggingface",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-huggingface-proxy",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "cleanup" : null,
	  "proxy" : {
	    "remoteUrl" : "https://huggingface.co",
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
	  "xet" : {
	    "enabled" : true,
	    "xetCasUrl" : "https://cas.example.com",
	    "xetCasUrlOrDefault" : "https://cas.example.com",
	    "xetTransferHostAllowList" : [ "transfer.example.com" ],
	    "xetTransferHostAllowListOrDefault" : [ "transfer.example.com" ]
	  }
	}`

	// cloudHuggingfaceProxyMinimalBody is a Hugging Face proxy repository with only the properties
	// the Cloud API requires: no firewall, xet, cleanup, replication or routingRuleName.
	cloudHuggingfaceProxyMinimalBody = `{
	  "name" : "example-huggingface-proxy",
	  "format" : "huggingface",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-huggingface-proxy",
	  "online" : true,
	  "storage" : { "strictContentTypeValidation" : true },
	  "proxy" : { "remoteUrl" : "https://huggingface.co", "contentMaxAge" : 1440, "metadataMaxAge" : 1440 },
	  "negativeCache" : { "enabled" : true, "timeToLive" : 1440 },
	  "httpClient" : { "blocked" : false, "autoBlock" : true }
	}`

	// cloudHuggingfaceProxyRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// cloudHuggingfaceProxyFromState with the QUARANTINE firewall mode: no blobStoreName,
	// writePolicy, preemptive or xet, and routingRule sent as routingRuleName.
	cloudHuggingfaceProxyRequestBody = `{
		"name": "example-huggingface-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"cleanup": {"policyNames": []},
		"proxy": {"remoteUrl": "https://huggingface.co", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {
			"blocked": false,
			"autoBlock": true,
			"connection": {"retries": 0, "timeout": 60},
			"authentication": {"type": "username", "username": "example-user"}
		},
		"replication": {"preemptivePullEnabled": false},
		"routingRuleName": "example-rule",
		"firewall": {"mode": "QUARANTINE"}
	}`
)

var cloudHuggingfaceProxyFromState = sonatyperepoV382.HuggingFaceProxyRepositoryApiRequest{
	Name:   "example-huggingface-proxy",
	Online: true,
	Storage: sonatyperepoV382.StorageAttributes{
		BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
		StrictContentTypeValidation: true,
		WritePolicy:                 StringPointer("ALLOW"),
	},
	Cleanup: &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{}},
	Proxy: sonatyperepoV382.ProxyAttributes{
		RemoteUrl:      StringPointer("https://huggingface.co"),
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

func TestRepositoryManagementServiceCloudGetHuggingfaceProxyRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudHuggingfaceProxyBody
	})

	repo, firewallMode, httpResponse, err := service.GetHuggingfaceProxyRepository(context.Background(), "example-huggingface-proxy")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-huggingface-proxy", *repo.Name)
	assert.Equal(t, "huggingface", *repo.Format)
	assert.Equal(t, "proxy", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-huggingface-proxy", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Nil(t, repo.Cleanup)
	assert.Equal(t, "https://huggingface.co", *repo.Proxy.RemoteUrl)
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
	assert.Equal(t, FirewallModeQuarantine, *firewallMode)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudHuggingfaceProxyRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetHuggingfaceProxyRepositoryWithoutOptionalProperties(t *testing.T) {
	service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudHuggingfaceProxyMinimalBody
	})

	repo, firewallMode, _, err := service.GetHuggingfaceProxyRepository(context.Background(), "example-huggingface-proxy")

	require.NoError(t, err)
	require.NotNil(t, repo)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.Nil(t, repo.Cleanup)
	assert.Nil(t, repo.Replication)
	assert.Nil(t, repo.RoutingRuleName)
	assert.Nil(t, repo.HttpClient.Authentication)
	assert.Nil(t, firewallMode, "no firewall in the response means no firewall mode")
}

func TestRepositoryManagementServiceCloudGetHuggingfaceProxyRepositoryErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, ``},
		{"server error", http.StatusInternalServerError, `{}`},
		{"body the Cloud client cannot decode", http.StatusOK, `{"name":"example"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, tc.body
			})

			repo, firewallMode, httpResponse, err := service.GetHuggingfaceProxyRepository(context.Background(), "example-huggingface-proxy")

			require.Error(t, err)
			assert.Nil(t, repo)
			assert.Nil(t, firewallMode)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
		})
	}
}

func TestRepositoryManagementServiceCloudHuggingfaceProxyWrites(t *testing.T) {
	quarantine := FirewallModeQuarantine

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
				return s.CreateHuggingfaceProxyRepository(context.Background(), cloudHuggingfaceProxyFromState, &quarantine)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudHuggingfaceProxyPath,
		},
		{
			name:   "update",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateHuggingfaceProxyRepository(context.Background(), "example-huggingface-proxy", cloudHuggingfaceProxyFromState, &quarantine)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudHuggingfaceProxyRepoPath,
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
			assert.JSONEq(t, cloudHuggingfaceProxyRequestBody, received[0].Body)
		})
	}
}

// TestRepositoryManagementServiceCloudHuggingfaceProxyWritesWithoutFirewallMode checks that no
// firewall is sent when the caller passes no firewall mode.
func TestRepositoryManagementServiceCloudHuggingfaceProxyWritesWithoutFirewallMode(t *testing.T) {
	tests := []struct {
		name  string
		write func(s *repositoryManagementServiceCloud) (*http.Response, error)
	}{
		{"create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateHuggingfaceProxyRepository(context.Background(), cloudHuggingfaceProxyFromState, nil)
		}},
		{"update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateHuggingfaceProxyRepository(context.Background(), "example-huggingface-proxy", cloudHuggingfaceProxyFromState, nil)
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
