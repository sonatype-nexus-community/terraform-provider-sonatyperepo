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
	cloudCondaProxyPath     = "/service/rest/v1/repositories/conda/proxy"
	cloudCondaProxyRepoPath = cloudCondaProxyPath + "/example-proxy"

	// cloudCondaProxyBody is a Conda proxy repository shaped like a Sonatype Nexus Repository Cloud
	// response: storage has no blobStoreName. Unlike most proxy formats, Conda authentication
	// keeps preemptive on Cloud.
	cloudCondaProxyBody = `{
	  "name" : "example-proxy",
	  "format" : "conda",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-proxy",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "cleanup" : null,
	  "proxy" : {
	    "remoteUrl" : "https://repo.anaconda.com/pkgs/",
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
	      "enableCircularRedirects" : false,
	      "enableCookies" : false,
	      "useTrustStore" : false
	    },
	    "authentication" : {
	      "type" : "username",
	      "username" : "example-user",
	      "preemptive" : true
	    }
	  },
	  "routingRuleName" : "example-rule",
	  "firewall" : {
	    "mode" : "QUARANTINE"
	  }
	}`

	// cloudCondaProxyRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for the
	// Conda proxy repository in cloudCondaProxyBody: the routing rule as routingRuleName, the
	// firewall mode as firewall.mode, preemptive, and no blobStoreName or writePolicy.
	cloudCondaProxyRequestBody = `{
		"name": "example-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://repo.anaconda.com/pkgs/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {
			"blocked": false,
			"autoBlock": true,
			"connection": {"enableCircularRedirects": false, "enableCookies": false, "useTrustStore": false},
			"authentication": {"type": "username", "username": "example-user", "preemptive": true}
		},
		"routingRuleName": "example-rule",
		"firewall": {"mode": "QUARANTINE"}
	}`
)

// condaProxyRequestFromApi builds the request the model layer would send for repo, reading the
// routing rule from routingRuleName as the model layer does.
func condaProxyRequestFromApi(repo *sonatyperepoV382.SimpleApiProxyRepository) sonatyperepoV382.CondaProxyRepositoryApiRequest {
	return sonatyperepoV382.CondaProxyRepositoryApiRequest{
		Name:          *repo.Name,
		Online:        repo.Online,
		Storage:       repo.Storage,
		Cleanup:       repo.Cleanup,
		Proxy:         repo.Proxy,
		NegativeCache: repo.NegativeCache,
		HttpClient:    repo.HttpClient,
		Replication:   repo.Replication,
		RoutingRule:   repo.RoutingRuleName,
	}
}

// TestCloudCondaProxyBodyNeedsCloudReadBridge pins the missing-field decode path: the V382 type
// rejects the Cloud body because it has no storage.blobStoreName.
func TestCloudCondaProxyBodyNeedsCloudReadBridge(t *testing.T) {
	var direct sonatyperepoV382.SimpleApiProxyRepository
	err := json.Unmarshal([]byte(cloudCondaProxyBody), &direct)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no value given for required property blobStoreName")

	var cloud sonatyperepoCloud.CondaProxyApiRepository
	require.NoError(t, json.Unmarshal([]byte(cloudCondaProxyBody), &cloud), "the Cloud client must decode its own body")

	var bridged sonatyperepoV382.SimpleApiProxyRepository
	require.NoError(t, cloudReadBridge(cloud, &bridged))
	assert.True(t, IsAbsentBlobStoreName(bridged.Storage.BlobStoreName))
}

func TestRepositoryManagementServiceCloudGetCondaProxyRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudCondaProxyBody
	})

	repo, firewallMode, httpResponse, err := service.GetCondaProxyRepository(context.Background(), "example-proxy")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-proxy", *repo.Name)
	assert.Equal(t, "conda", *repo.Format)
	assert.Equal(t, "proxy", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-proxy", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Nil(t, repo.Cleanup)
	assert.Equal(t, "https://repo.anaconda.com/pkgs/", *repo.Proxy.RemoteUrl)
	assert.Equal(t, int32(1440), repo.Proxy.MetadataMaxAge)
	assert.Equal(t, int32(1440), repo.NegativeCache.TimeToLive)
	assert.False(t, *repo.HttpClient.Blocked)
	require.NotNil(t, repo.HttpClient.Authentication)
	assert.Equal(t, "username", *repo.HttpClient.Authentication.Type)
	assert.True(t, *repo.HttpClient.Authentication.Preemptive)
	assert.Equal(t, "example-rule", *repo.RoutingRuleName)
	require.NotNil(t, firewallMode)
	assert.Equal(t, FirewallModeQuarantine, *firewallMode)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudCondaProxyRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetCondaProxyRepositoryFirewallMode(t *testing.T) {
	tests := []struct {
		name     string
		firewall any
		expected FirewallMode // "" means no firewall mode
	}{
		{"audit", map[string]string{"mode": "AUDIT"}, FirewallModeAudit},
		{"pccs", map[string]string{"mode": "PCCS"}, FirewallModePccs},
		{"no mode", map[string]string{}, ""},
		{"null", nil, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var body map[string]any
			require.NoError(t, json.Unmarshal([]byte(cloudCondaProxyBody), &body))
			body["firewall"] = tc.firewall
			b, err := json.Marshal(body)
			require.NoError(t, err)
			service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, string(b)
			})

			repo, firewallMode, _, err := service.GetCondaProxyRepository(context.Background(), "example-proxy")

			require.NoError(t, err)
			require.NotNil(t, repo)
			if tc.expected == "" {
				assert.Nil(t, firewallMode)
			} else {
				require.NotNil(t, firewallMode)
				assert.Equal(t, tc.expected, *firewallMode)
			}
		})
	}
}

// TestRepositoryManagementServiceCloudGetCondaProxyRepositoryWithoutHttpClient covers the Cloud
// API making httpClient optional on a Conda proxy, where V382 requires it: a read without one
// must still decode, with an empty httpClient.
func TestRepositoryManagementServiceCloudGetCondaProxyRepositoryWithoutHttpClient(t *testing.T) {
	var body map[string]any
	require.NoError(t, json.Unmarshal([]byte(cloudCondaProxyBody), &body))
	delete(body, "httpClient")
	b, err := json.Marshal(body)
	require.NoError(t, err)
	service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, string(b)
	})

	repo, firewallMode, _, err := service.GetCondaProxyRepository(context.Background(), "example-proxy")

	require.NoError(t, err)
	require.NotNil(t, repo)
	assert.Equal(t, sonatyperepoV382.HttpClientAttributes{}, repo.HttpClient)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	require.NotNil(t, firewallMode)
	assert.Equal(t, FirewallModeQuarantine, *firewallMode)
}

func TestRepositoryManagementServiceCloudGetCondaProxyRepositoryErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, ``},
		{"server error", http.StatusInternalServerError, `{}`},
		{"body the Cloud client cannot decode", http.StatusOK, `{"name":"example-proxy"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, tc.body
			})

			repo, firewallMode, httpResponse, err := service.GetCondaProxyRepository(context.Background(), "example-proxy")

			require.Error(t, err)
			assert.Nil(t, repo)
			assert.Nil(t, firewallMode)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
		})
	}
}

func TestRepositoryManagementServiceCloudCondaProxyWrites(t *testing.T) {
	fromState := sonatyperepoV382.CondaProxyRepositoryApiRequest{
		Name:   "example-proxy",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Proxy:         sonatyperepoV382.ProxyAttributes{RemoteUrl: StringPointer("https://repo.anaconda.com/pkgs/"), ContentMaxAge: 1440, MetadataMaxAge: 1440},
		NegativeCache: sonatyperepoV382.NegativeCacheAttributes{Enabled: true, TimeToLive: 1440},
		HttpClient: sonatyperepoV382.HttpClientAttributes{
			Blocked:   sonatyperepoV382.PtrBool(false),
			AutoBlock: sonatyperepoV382.PtrBool(true),
			Connection: &sonatyperepoV382.HttpClientConnectionAttributes{
				EnableCircularRedirects: sonatyperepoV382.PtrBool(false),
				EnableCookies:           sonatyperepoV382.PtrBool(false),
				UseTrustStore:           sonatyperepoV382.PtrBool(false),
			},
			Authentication: &sonatyperepoV382.HttpClientConnectionAuthenticationAttributes{
				Type:       StringPointer("username"),
				Username:   StringPointer("example-user"),
				Preemptive: sonatyperepoV382.PtrBool(true),
			},
		},
		RoutingRule: StringPointer("example-rule"),
	}

	tests := []struct {
		name         string
		status       int
		write        func(s *repositoryManagementServiceCloud, firewallMode *FirewallMode) (*http.Response, error)
		expectMethod string
		expectPath   string
	}{
		{
			name:   "create",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud, firewallMode *FirewallMode) (*http.Response, error) {
				return s.CreateCondaProxyRepository(context.Background(), fromState, firewallMode)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudCondaProxyPath,
		},
		{
			name:   "update",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud, firewallMode *FirewallMode) (*http.Response, error) {
				return s.UpdateCondaProxyRepository(context.Background(), "example-proxy", fromState, firewallMode)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudCondaProxyRepoPath,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, ""
			})

			mode := FirewallModeQuarantine
			httpResponse, err := tc.write(service, &mode)

			require.NoError(t, err)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
			received := fake.received()
			require.Len(t, received, 1)
			assert.Equal(t, tc.expectMethod, received[0].Method)
			assert.Equal(t, tc.expectPath, received[0].Path)
			assert.JSONEq(t, cloudCondaProxyRequestBody, received[0].Body)
		})

		t.Run(tc.name+" without a firewall mode", func(t *testing.T) {
			service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, ""
			})

			_, err := tc.write(service, nil)

			require.NoError(t, err)
			received := fake.received()
			require.Len(t, received, 1)
			assert.NotContains(t, received[0].Body, "firewall")
		})
	}
}

func TestRepositoryManagementServiceCloudCondaProxyWriteError(t *testing.T) {
	tests := []struct {
		name  string
		write func(s *repositoryManagementServiceCloud) (*http.Response, error)
	}{
		{"create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateCondaProxyRepository(context.Background(), sonatyperepoV382.CondaProxyRepositoryApiRequest{Name: "example-proxy"}, nil)
		}},
		{"update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateCondaProxyRepository(context.Background(), "example-proxy", sonatyperepoV382.CondaProxyRepositoryApiRequest{Name: "example-proxy"}, nil)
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

// TestRepositoryManagementServiceCloudCondaProxyRoundTrip reads a Cloud-shaped repository and
// writes it straight back, as an apply with no changes does: what is sent must match what Cloud
// returned, including the routing rule, firewall mode and preemptive.
func TestRepositoryManagementServiceCloudCondaProxyRoundTrip(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(r cloudRequest) (int, string) {
		if r.Method == http.MethodGet {
			return http.StatusOK, cloudCondaProxyBody
		}
		return http.StatusNoContent, ""
	})

	repo, firewallMode, _, err := service.GetCondaProxyRepository(context.Background(), "example-proxy")
	require.NoError(t, err)
	_, err = service.UpdateCondaProxyRepository(context.Background(), "example-proxy", condaProxyRequestFromApi(repo), firewallMode)
	require.NoError(t, err)

	received := fake.received()
	require.Len(t, received, 2)
	assert.Equal(t, http.MethodPut, received[1].Method)
	assert.Equal(t, cloudCondaProxyRepoPath, received[1].Path)
	assert.JSONEq(t, cloudCondaProxyRequestBody, received[1].Body)
}
