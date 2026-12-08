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
	cloudP2ProxyPath     = "/service/rest/v1/repositories/p2/proxy"
	cloudP2ProxyRepoPath = cloudP2ProxyPath + "/example-p2-proxy"

	// cloudP2ProxyBody is a P2 proxy repository as Sonatype Nexus Repository Cloud returns it: storage has
	// no blobStoreName, httpClient.authentication has no preemptive, and it has an inline firewall
	// mode, which RepositoryManagementService does not return for P2.
	cloudP2ProxyBody = `{
	  "name" : "example-p2-proxy",
	  "format" : "p2",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-p2-proxy",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "cleanup" : {
	    "policyNames" : [ "example-policy" ]
	  },
	  "proxy" : {
	    "remoteUrl" : "https://download.eclipse.org/releases/latest",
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

	// cloudP2ProxyMinimalBody is a P2 proxy repository with only the properties the Cloud API
	// requires: no firewall, cleanup, replication or routingRuleName.
	cloudP2ProxyMinimalBody = `{
	  "name" : "example-p2-proxy",
	  "format" : "p2",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-p2-proxy",
	  "online" : true,
	  "storage" : { "strictContentTypeValidation" : true },
	  "proxy" : { "remoteUrl" : "https://download.eclipse.org/releases/latest", "contentMaxAge" : 1440, "metadataMaxAge" : 1440 },
	  "negativeCache" : { "enabled" : true, "timeToLive" : 1440 },
	  "httpClient" : { "blocked" : false, "autoBlock" : true }
	}`

	// cloudP2ProxyRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// cloudP2ProxyFromState: no blobStoreName, writePolicy, preemptive or firewall, and
	// routingRule sent as routingRuleName.
	cloudP2ProxyRequestBody = `{
		"name": "example-p2-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"cleanup": {"policyNames": ["example-policy"]},
		"proxy": {"remoteUrl": "https://download.eclipse.org/releases/latest", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {
			"blocked": false,
			"autoBlock": true,
			"connection": {"retries": 0, "timeout": 60},
			"authentication": {"type": "username", "username": "example-user"}
		},
		"replication": {"preemptivePullEnabled": false},
		"routingRuleName": "example-rule"
	}`
)

var cloudP2ProxyFromState = sonatyperepoV382.P2ProxyRepositoryApiRequest{
	Name:   "example-p2-proxy",
	Online: true,
	Storage: sonatyperepoV382.StorageAttributes{
		BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
		StrictContentTypeValidation: true,
		WritePolicy:                 StringPointer("ALLOW"),
	},
	Cleanup: &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{"example-policy"}},
	Proxy: sonatyperepoV382.ProxyAttributes{
		RemoteUrl:      StringPointer("https://download.eclipse.org/releases/latest"),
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

func TestRepositoryManagementServiceCloudGetP2ProxyRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudP2ProxyBody
	})

	repo, httpResponse, err := service.GetP2ProxyRepository(context.Background(), "example-p2-proxy")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-p2-proxy", *repo.Name)
	assert.Equal(t, "p2", *repo.Format)
	assert.Equal(t, "proxy", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-p2-proxy", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Equal(t, []string{"example-policy"}, repo.Cleanup.PolicyNames)
	assert.Equal(t, "https://download.eclipse.org/releases/latest", *repo.Proxy.RemoteUrl)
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
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudP2ProxyRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetP2ProxyRepositoryWithoutOptionalProperties(t *testing.T) {
	service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudP2ProxyMinimalBody
	})

	repo, _, err := service.GetP2ProxyRepository(context.Background(), "example-p2-proxy")

	require.NoError(t, err)
	require.NotNil(t, repo)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.Nil(t, repo.Cleanup)
	assert.Nil(t, repo.Replication)
	assert.Nil(t, repo.RoutingRuleName)
	assert.Nil(t, repo.HttpClient.Authentication)
}

func TestRepositoryManagementServiceCloudGetP2ProxyRepositoryErrors(t *testing.T) {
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

			repo, httpResponse, err := service.GetP2ProxyRepository(context.Background(), "example-p2-proxy")

			require.Error(t, err)
			assert.Nil(t, repo)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
		})
	}
}

func TestRepositoryManagementServiceCloudP2ProxyWrites(t *testing.T) {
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
				return s.CreateP2ProxyRepository(context.Background(), cloudP2ProxyFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudP2ProxyPath,
		},
		{
			name:   "update",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateP2ProxyRepository(context.Background(), "example-p2-proxy", cloudP2ProxyFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudP2ProxyRepoPath,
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
			assert.JSONEq(t, cloudP2ProxyRequestBody, received[0].Body)
		})
	}
}
