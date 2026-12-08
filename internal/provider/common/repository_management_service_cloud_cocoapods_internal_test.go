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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

const (
	cloudCocoapodsProxyPath     = "/service/rest/v1/repositories/cocoapods/proxy"
	cloudCocoapodsProxyRepoPath = cloudCocoapodsProxyPath + "/cocoapods-proxy"

	// cloudCocoapodsProxyBody is a CocoaPods proxy repository shaped like a Sonatype Nexus Repository Cloud
	// response: storage has no blobStoreName or writePolicy, and httpClient.authentication has no
	// preemptive.
	cloudCocoapodsProxyBody = `{
	  "name" : "cocoapods-proxy",
	  "format" : "cocoapods",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/cocoapods-proxy",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "cleanup" : null,
	  "proxy" : {
	    "remoteUrl" : "https://upstream.example.com/cocoapods/",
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
	    "authentication" : {
	      "type" : "username",
	      "username" : "example-user"
	    }
	  },
	  "routingRuleName" : "example-rule",
	  "firewall" : {
	    "mode" : "AUDIT"
	  }
	}`
)

func TestRepositoryManagementServiceCloudCocoapodsGet(t *testing.T) {
	audit := FirewallModeAudit

	tests := []struct {
		name           string
		body           string
		expectFirewall *FirewallMode
	}{
		{"with a firewall mode", cloudCocoapodsProxyBody, &audit},
		{"without a firewall", `{
		  "name" : "cocoapods-proxy",
		  "format" : "cocoapods",
		  "type" : "proxy",
		  "url" : "https://nexus.example.com/repository/cocoapods-proxy",
		  "online" : true,
		  "storage" : { "strictContentTypeValidation" : true },
		  "proxy" : { "remoteUrl" : "https://upstream.example.com/cocoapods/", "contentMaxAge" : 1440, "metadataMaxAge" : 1440 },
		  "negativeCache" : { "enabled" : true, "timeToLive" : 1440 },
		  "httpClient" : { "blocked" : false, "autoBlock" : true, "authentication" : { "type" : "username", "username" : "example-user" } },
		  "routingRuleName" : "example-rule"
		}`, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var direct sonatyperepoV382.SimpleApiProxyRepository
			require.ErrorContains(t, json.Unmarshal([]byte(tc.body), &direct), "no value given for required property blobStoreName",
				"the V382 type cannot decode a Cloud body by itself")

			service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, tc.body
			})

			repo, firewallMode, httpResponse, err := service.GetCocoapodsProxyRepository(context.Background(), "cocoapods-proxy")

			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			assert.Equal(t, tc.expectFirewall, firewallMode)
			assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudCocoapodsProxyRepoPath}}, fake.received())
			require.NotNil(t, repo)
			assert.Equal(t, "cocoapods-proxy", *repo.Name)
			assert.Equal(t, "cocoapods", *repo.Format)
			assert.Equal(t, "proxy", *repo.Type)
			assert.Equal(t, "https://nexus.example.com/repository/cocoapods-proxy", *repo.Url)
			assert.True(t, repo.Online)
			assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
			assert.True(t, repo.Storage.StrictContentTypeValidation)
			assert.Nil(t, repo.Storage.WritePolicy, "proxy storage has no writePolicy on Cloud")
			assert.Equal(t, "https://upstream.example.com/cocoapods/", *repo.Proxy.RemoteUrl)
			assert.Equal(t, int32(1440), repo.Proxy.ContentMaxAge)
			assert.True(t, repo.NegativeCache.Enabled)
			assert.Equal(t, int32(1440), repo.NegativeCache.TimeToLive)
			require.NotNil(t, repo.HttpClient.Authentication)
			assert.Equal(t, "username", *repo.HttpClient.Authentication.Type)
			assert.Equal(t, "example-user", *repo.HttpClient.Authentication.Username)
			assert.Nil(t, repo.HttpClient.Authentication.Preemptive, "Cloud has no preemptive authentication here")
			assert.Equal(t, "example-rule", *repo.RoutingRuleName)
		})
	}
}

func TestRepositoryManagementServiceCloudCocoapodsGetErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, ``},
		{"server error", http.StatusInternalServerError, `{}`},
		{"body the Cloud client cannot decode", http.StatusOK, `{"name":"cocoapods-proxy"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, tc.body
			})

			repo, firewallMode, httpResponse, err := service.GetCocoapodsProxyRepository(context.Background(), "cocoapods-proxy")

			require.Error(t, err)
			assert.Nil(t, repo)
			assert.Nil(t, firewallMode)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
		})
	}
}

// TestRepositoryManagementServiceCloudCocoapodsGetNeverNamesBlobStore serves a CocoaPods proxy read
// with a storage.blobStoreName, which Cloud does not send: the blob store name must still be
// reported absent, because the Cloud API has no blob stores (see cloudReadBridge).
func TestRepositoryManagementServiceCloudCocoapodsGetNeverNamesBlobStore(t *testing.T) {
	body := strings.Replace(cloudCocoapodsProxyBody, `"storage" : {`, `"storage" : { "blobStoreName" : "default",`, 1)
	require.Contains(t, body, `"blobStoreName"`)
	service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, body
	})

	repo, _, _, err := service.GetCocoapodsProxyRepository(context.Background(), "cocoapods-proxy")

	require.NoError(t, err)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
}

func TestRepositoryManagementServiceCloudCocoapodsWrites(t *testing.T) {
	quarantine := FirewallModeQuarantine

	fromState := sonatyperepoV382.CocoapodsProxyRepositoryApiRequest{
		Name:   "cocoapods-proxy",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Proxy: sonatyperepoV382.ProxyAttributes{
			RemoteUrl:      StringPointer("https://upstream.example.com/cocoapods/"),
			ContentMaxAge:  1440,
			MetadataMaxAge: 1440,
		},
		NegativeCache: sonatyperepoV382.NegativeCacheAttributes{Enabled: true, TimeToLive: 1440},
		HttpClient: sonatyperepoV382.HttpClientAttributes{
			AutoBlock: sonatyperepoV382.PtrBool(true),
			Blocked:   sonatyperepoV382.PtrBool(false),
			Authentication: &sonatyperepoV382.HttpClientConnectionAuthenticationAttributes{
				Type:       StringPointer("username"),
				Username:   StringPointer("example-user"),
				Preemptive: sonatyperepoV382.PtrBool(true),
			},
		},
		RoutingRule: StringPointer("example-rule"),
	}
	sent := `{
		"name": "cocoapods-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://upstream.example.com/cocoapods/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"autoBlock": true, "blocked": false, "authentication": {"type": "username", "username": "example-user"}},
		"routingRuleName": "example-rule",
		"firewall": {"mode": "QUARANTINE"}
	}`
	sentWithoutFirewall := `{
		"name": "cocoapods-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://upstream.example.com/cocoapods/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"autoBlock": true, "blocked": false, "authentication": {"type": "username", "username": "example-user"}},
		"routingRuleName": "example-rule"
	}`

	tests := []struct {
		name         string
		status       int
		write        func(s *repositoryManagementServiceCloud) (*http.Response, error)
		expectMethod string
		expectPath   string
		expectBody   string
	}{
		{
			name:   "create",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateCocoapodsProxyRepository(context.Background(), fromState, &quarantine)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudCocoapodsProxyPath,
			expectBody:   sent,
		},
		{
			name:   "update",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateCocoapodsProxyRepository(context.Background(), "cocoapods-proxy", fromState, &quarantine)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudCocoapodsProxyRepoPath,
			expectBody:   sent,
		},
		{
			name:   "create without a firewall mode",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateCocoapodsProxyRepository(context.Background(), fromState, nil)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudCocoapodsProxyPath,
			expectBody:   sentWithoutFirewall,
		},
		{
			name:   "update without a firewall mode",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateCocoapodsProxyRepository(context.Background(), "cocoapods-proxy", fromState, nil)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudCocoapodsProxyRepoPath,
			expectBody:   sentWithoutFirewall,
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

		t.Run(tc.name+" rejected", func(t *testing.T) {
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

// TestRepositoryManagementServiceCloudCocoapodsRoundTrip reads a Cloud-shaped proxy repository and
// writes it straight back with the firewall mode it was read with, as an apply with no changes
// does: the routing rule and firewall mode survive, and no blob store name is added.
func TestRepositoryManagementServiceCloudCocoapodsRoundTrip(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(r cloudRequest) (int, string) {
		if r.Method == http.MethodGet {
			return http.StatusOK, cloudCocoapodsProxyBody
		}
		return http.StatusNoContent, ""
	})

	repo, firewallMode, _, err := service.GetCocoapodsProxyRepository(context.Background(), "cocoapods-proxy")
	require.NoError(t, err)
	_, err = service.UpdateCocoapodsProxyRepository(context.Background(), "cocoapods-proxy", sonatyperepoV382.CocoapodsProxyRepositoryApiRequest{
		Name:          *repo.Name,
		Online:        repo.Online,
		Storage:       repo.Storage,
		Cleanup:       repo.Cleanup,
		Proxy:         repo.Proxy,
		NegativeCache: repo.NegativeCache,
		HttpClient:    repo.HttpClient,
		Replication:   repo.Replication,
		RoutingRule:   repo.RoutingRuleName,
	}, firewallMode)
	require.NoError(t, err)

	received := fake.received()
	require.Len(t, received, 2)
	assert.Equal(t, http.MethodPut, received[1].Method)
	assert.Equal(t, cloudCocoapodsProxyRepoPath, received[1].Path)
	assert.JSONEq(t, `{
		"name": "cocoapods-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://upstream.example.com/cocoapods/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"autoBlock": true, "blocked": false, "authentication": {"type": "username", "username": "example-user"}},
		"routingRuleName": "example-rule",
		"firewall": {"mode": "AUDIT"}
	}`, received[1].Body)
}
