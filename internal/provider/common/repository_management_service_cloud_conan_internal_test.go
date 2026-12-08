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
	cloudConanGroupPath      = "/service/rest/v1/repositories/conan/group"
	cloudConanGroupRepoPath  = cloudConanGroupPath + "/example-group"
	cloudConanHostedPath     = "/service/rest/v1/repositories/conan/hosted"
	cloudConanHostedRepoPath = cloudConanHostedPath + "/example-hosted"
	cloudConanProxyPath      = "/service/rest/v1/repositories/conan/proxy"
	cloudConanProxyRepoPath  = cloudConanProxyPath + "/example-proxy"

	// cloudConanGroupBody is a Conan group repository shaped like a Sonatype Nexus Repository Cloud
	// response: storage has no blobStoreName and no writePolicy.
	cloudConanGroupBody = `{
	  "name" : "example-group",
	  "format" : "conan",
	  "type" : "group",
	  "url" : "https://nexus.example.com/repository/example-group",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "group" : {
	    "memberNames" : [ "example-hosted", "example-proxy" ],
	    "writableMember" : "example-hosted"
	  }
	}`

	// cloudConanGroupRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for the
	// Conan group repository in cloudConanGroupBody: no blobStoreName or writePolicy.
	cloudConanGroupRequestBody = `{
		"name": "example-group",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["example-hosted", "example-proxy"], "writableMember": "example-hosted"}
	}`

	// cloudConanHostedBody is a Conan hosted repository shaped like a Sonatype Nexus Repository Cloud
	// response: storage has no blobStoreName.
	cloudConanHostedBody = `{
	  "name" : "example-hosted",
	  "format" : "conan",
	  "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/example-hosted",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true,
	    "writePolicy" : "ALLOW_ONCE"
	  },
	  "cleanup" : {
	    "policyNames" : [ "example-cleanup" ]
	  },
	  "component" : {
	    "proprietaryComponents" : true
	  }
	}`

	// cloudConanHostedRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for the
	// Conan hosted repository in cloudConanHostedBody: no blobStoreName.
	cloudConanHostedRequestBody = `{
		"name": "example-hosted",
		"online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
		"cleanup": {"policyNames": ["example-cleanup"]},
		"component": {"proprietaryComponents": true}
	}`

	// cloudConanProxyBody is a Conan proxy repository shaped like a Sonatype Nexus Repository Cloud
	// response: storage has no blobStoreName, and authentication has no preemptive.
	cloudConanProxyBody = `{
	  "name" : "example-proxy",
	  "format" : "conan",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-proxy",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "cleanup" : null,
	  "proxy" : {
	    "remoteUrl" : "https://center2.conan.io",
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
	      "username" : "example-user"
	    }
	  },
	  "routingRuleName" : "example-rule",
	  "conanProxy" : {
	    "conanVersion" : "V2"
	  },
	  "firewall" : {
	    "mode" : "AUDIT"
	  }
	}`

	// cloudConanProxyRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for the
	// Conan proxy repository in cloudConanProxyBody: the routing rule as routingRuleName, the
	// firewall mode as firewall.mode, and no blobStoreName, writePolicy or preemptive.
	cloudConanProxyRequestBody = `{
		"name": "example-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://center2.conan.io", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {
			"blocked": false,
			"autoBlock": true,
			"connection": {"enableCircularRedirects": false, "enableCookies": false, "useTrustStore": false},
			"authentication": {"type": "username", "username": "example-user"}
		},
		"routingRuleName": "example-rule",
		"conanProxy": {"conanVersion": "V2"},
		"firewall": {"mode": "AUDIT"}
	}`
)

// Conan requests as the model layer builds them from state, including the fields Cloud does
// not have: a blob store name, a group and proxy writePolicy, and a proxy preemptive.
var (
	conanGroupFromState = sonatyperepoV382.ConanGroupRepositoryApiRequest{
		Name:   "example-group",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Group: sonatyperepoV382.GroupDeployAttributes{
			MemberNames:    []string{"example-hosted", "example-proxy"},
			WritableMember: StringPointer("example-hosted"),
		},
	}

	conanHostedFromState = sonatyperepoV382.ConanHostedRepositoryApiRequest{
		Name:   "example-hosted",
		Online: true,
		Storage: sonatyperepoV382.HostedStorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 "ALLOW_ONCE",
		},
		Cleanup:   &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{"example-cleanup"}},
		Component: &sonatyperepoV382.ComponentAttributes{ProprietaryComponents: sonatyperepoV382.PtrBool(true)},
	}

	conanProxyFromState = sonatyperepoV382.ConanProxyRepositoryApiRequest{
		Name:   "example-proxy",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Proxy:         sonatyperepoV382.ProxyAttributes{RemoteUrl: StringPointer("https://center2.conan.io"), ContentMaxAge: 1440, MetadataMaxAge: 1440},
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
		ConanProxy:  &sonatyperepoV382.ConanProxyAttributes{ConanVersion: StringPointer("V2")},
	}
)

// conanGroupRequestFromApi builds the request the model layer would send for repo.
func conanGroupRequestFromApi(repo *sonatyperepoV382.SimpleApiGroupDeployRepository) sonatyperepoV382.ConanGroupRepositoryApiRequest {
	return sonatyperepoV382.ConanGroupRepositoryApiRequest{
		Name:    *repo.Name,
		Online:  repo.Online,
		Storage: repo.Storage,
		Group:   repo.Group,
	}
}

// conanHostedRequestFromApi builds the request the model layer would send for repo, keeping the
// Cloud read's blob store name, as a null blob_store_name in state would.
func conanHostedRequestFromApi(repo *sonatyperepoV382.SimpleApiHostedRepository) sonatyperepoV382.ConanHostedRepositoryApiRequest {
	return sonatyperepoV382.ConanHostedRepositoryApiRequest{
		Name:      *repo.Name,
		Online:    repo.Online,
		Storage:   repo.Storage,
		Cleanup:   repo.Cleanup,
		Component: repo.Component,
	}
}

// conanProxyRequestFromApi builds the request the model layer would send for repo, reading the
// routing rule from routingRuleName as the model layer does.
func conanProxyRequestFromApi(repo *sonatyperepoV382.ConanProxyApiRepository) sonatyperepoV382.ConanProxyRepositoryApiRequest {
	return sonatyperepoV382.ConanProxyRepositoryApiRequest{
		Name:          repo.Name,
		Online:        repo.Online,
		Storage:       repo.Storage,
		Cleanup:       repo.Cleanup,
		Proxy:         repo.Proxy,
		NegativeCache: repo.NegativeCache,
		HttpClient:    repo.HttpClient,
		Replication:   repo.Replication,
		RoutingRule:   repo.RoutingRuleName,
		ConanProxy:    repo.ConanProxy,
	}
}

// TestCloudConanBodiesNeedCloudReadBridge pins the missing-field decode path: the V382 types
// reject each Cloud body because it has no storage.blobStoreName.
func TestCloudConanBodiesNeedCloudReadBridge(t *testing.T) {
	tests := []struct {
		name          string
		body          string
		v382          func() any
		cloud         func() any
		blobStoreName func(bridged any) string
	}{
		{
			name:          "group",
			body:          cloudConanGroupBody,
			v382:          func() any { return &sonatyperepoV382.SimpleApiGroupDeployRepository{} },
			cloud:         func() any { return &sonatyperepoCloud.ConanGroupApiRepository{} },
			blobStoreName: func(b any) string { return b.(*sonatyperepoV382.SimpleApiGroupDeployRepository).Storage.BlobStoreName },
		},
		{
			name:          "hosted",
			body:          cloudConanHostedBody,
			v382:          func() any { return &sonatyperepoV382.SimpleApiHostedRepository{} },
			cloud:         func() any { return &sonatyperepoCloud.ConanHostedApiRepository{} },
			blobStoreName: func(b any) string { return b.(*sonatyperepoV382.SimpleApiHostedRepository).Storage.BlobStoreName },
		},
		{
			name:          "proxy",
			body:          cloudConanProxyBody,
			v382:          func() any { return &sonatyperepoV382.ConanProxyApiRepository{} },
			cloud:         func() any { return &sonatyperepoCloud.ConanProxyApiRepository{} },
			blobStoreName: func(b any) string { return b.(*sonatyperepoV382.ConanProxyApiRepository).Storage.BlobStoreName },
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := json.Unmarshal([]byte(tc.body), tc.v382())
			require.Error(t, err)
			assert.Contains(t, err.Error(), "no value given for required property blobStoreName")

			cloud := tc.cloud()
			require.NoError(t, json.Unmarshal([]byte(tc.body), cloud), "the Cloud client must decode its own body")

			bridged := tc.v382()
			require.NoError(t, cloudReadBridge(cloud, bridged))
			assert.True(t, IsAbsentBlobStoreName(tc.blobStoreName(bridged)))
		})
	}
}

func TestRepositoryManagementServiceCloudGetConanGroupRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudConanGroupBody
	})

	repo, httpResponse, err := service.GetConanGroupRepository(context.Background(), "example-group")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-group", *repo.Name)
	assert.Equal(t, "conan", *repo.Format)
	assert.Equal(t, "group", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-group", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Equal(t, []string{"example-hosted", "example-proxy"}, repo.Group.MemberNames)
	assert.Equal(t, "example-hosted", *repo.Group.WritableMember)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudConanGroupRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetConanHostedRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudConanHostedBody
	})

	repo, httpResponse, err := service.GetConanHostedRepository(context.Background(), "example-hosted")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-hosted", *repo.Name)
	assert.Equal(t, "conan", *repo.Format)
	assert.Equal(t, "hosted", *repo.Type)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Equal(t, "ALLOW_ONCE", repo.Storage.WritePolicy)
	require.NotNil(t, repo.Cleanup)
	assert.Equal(t, []string{"example-cleanup"}, repo.Cleanup.PolicyNames)
	require.NotNil(t, repo.Component)
	assert.True(t, *repo.Component.ProprietaryComponents)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudConanHostedRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetConanProxyRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudConanProxyBody
	})

	repo, firewallMode, httpResponse, err := service.GetConanProxyRepository(context.Background(), "example-proxy")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-proxy", repo.Name)
	assert.Equal(t, "conan", repo.Format)
	assert.Equal(t, "proxy", repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-proxy", repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Nil(t, repo.Cleanup)
	assert.Equal(t, "https://center2.conan.io", *repo.Proxy.RemoteUrl)
	assert.True(t, repo.NegativeCache.Enabled)
	require.NotNil(t, repo.HttpClient.Authentication)
	assert.Equal(t, "example-user", *repo.HttpClient.Authentication.Username)
	assert.Nil(t, repo.HttpClient.Authentication.Preemptive)
	assert.Equal(t, "example-rule", *repo.RoutingRuleName)
	assert.Nil(t, repo.RoutingRule, "Cloud has only routingRuleName")
	require.NotNil(t, repo.ConanProxy)
	assert.Equal(t, "V2", *repo.ConanProxy.ConanVersion)
	require.NotNil(t, firewallMode)
	assert.Equal(t, FirewallModeAudit, *firewallMode)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudConanProxyRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetConanProxyRepositoryFirewallMode(t *testing.T) {
	tests := []struct {
		name     string
		firewall any
		expected FirewallMode // "" means no firewall mode
	}{
		{"quarantine", map[string]string{"mode": "QUARANTINE"}, FirewallModeQuarantine},
		{"disabled", map[string]string{"mode": "DISABLED"}, FirewallModeDisabled},
		{"no mode", map[string]string{}, ""},
		{"null", nil, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var body map[string]any
			require.NoError(t, json.Unmarshal([]byte(cloudConanProxyBody), &body))
			body["firewall"] = tc.firewall
			b, err := json.Marshal(body)
			require.NoError(t, err)
			service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, string(b)
			})

			repo, firewallMode, _, err := service.GetConanProxyRepository(context.Background(), "example-proxy")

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

func TestRepositoryManagementServiceCloudGetConanRepositoryErrors(t *testing.T) {
	gets := []struct {
		name string
		get  func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error)
	}{
		{"group", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetConanGroupRepository(context.Background(), "example-group")
			return repo, nil, httpResponse, err
		}},
		{"hosted", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetConanHostedRepository(context.Background(), "example-hosted")
			return repo, nil, httpResponse, err
		}},
		{"proxy", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			return s.GetConanProxyRepository(context.Background(), "example-proxy")
		}},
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

	for _, g := range gets {
		for _, r := range responses {
			t.Run(g.name+" "+r.name, func(t *testing.T) {
				service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
					return r.status, r.body
				})

				repo, firewallMode, httpResponse, err := g.get(service)

				require.Error(t, err)
				assert.Nil(t, repo)
				assert.Nil(t, firewallMode)
				require.NotNil(t, httpResponse)
				assert.Equal(t, r.status, httpResponse.StatusCode)
			})
		}
	}
}

func TestRepositoryManagementServiceCloudConanWrites(t *testing.T) {
	mode := FirewallModeAudit

	tests := []struct {
		name         string
		status       int
		write        func(s *repositoryManagementServiceCloud) (*http.Response, error)
		expectMethod string
		expectPath   string
		expectBody   string
	}{
		{
			name:   "group create",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateConanGroupRepository(context.Background(), conanGroupFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudConanGroupPath,
			expectBody:   cloudConanGroupRequestBody,
		},
		{
			name:   "group update",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateConanGroupRepository(context.Background(), "example-group", conanGroupFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudConanGroupRepoPath,
			expectBody:   cloudConanGroupRequestBody,
		},
		{
			name:   "hosted create",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateConanHostedRepository(context.Background(), conanHostedFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudConanHostedPath,
			expectBody:   cloudConanHostedRequestBody,
		},
		{
			name:   "hosted update",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateConanHostedRepository(context.Background(), "example-hosted", conanHostedFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudConanHostedRepoPath,
			expectBody:   cloudConanHostedRequestBody,
		},
		{
			name:   "proxy create",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateConanProxyRepository(context.Background(), conanProxyFromState, &mode)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudConanProxyPath,
			expectBody:   cloudConanProxyRequestBody,
		},
		{
			name:   "proxy update",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateConanProxyRepository(context.Background(), "example-proxy", conanProxyFromState, &mode)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudConanProxyRepoPath,
			expectBody:   cloudConanProxyRequestBody,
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

func TestRepositoryManagementServiceCloudConanProxyWritesWithoutFirewallMode(t *testing.T) {
	tests := []struct {
		name  string
		write func(s *repositoryManagementServiceCloud) (*http.Response, error)
	}{
		{"create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateConanProxyRepository(context.Background(), conanProxyFromState, nil)
		}},
		{"update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateConanProxyRepository(context.Background(), "example-proxy", conanProxyFromState, nil)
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
			assert.NotContains(t, received[0].Body, "firewall")
			assert.Contains(t, received[0].Body, `"routingRuleName":"example-rule"`)
		})
	}
}

func TestRepositoryManagementServiceCloudConanWriteErrors(t *testing.T) {
	tests := []struct {
		name  string
		write func(s *repositoryManagementServiceCloud) (*http.Response, error)
	}{
		{"group create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateConanGroupRepository(context.Background(), conanGroupFromState)
		}},
		{"group update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateConanGroupRepository(context.Background(), "example-group", conanGroupFromState)
		}},
		{"hosted create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateConanHostedRepository(context.Background(), conanHostedFromState)
		}},
		{"hosted update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateConanHostedRepository(context.Background(), "example-hosted", conanHostedFromState)
		}},
		{"proxy create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateConanProxyRepository(context.Background(), conanProxyFromState, nil)
		}},
		{"proxy update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateConanProxyRepository(context.Background(), "example-proxy", conanProxyFromState, nil)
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

// TestRepositoryManagementServiceCloudConanRoundTrip reads each Cloud-shaped repository and
// writes it straight back, as an apply with no changes does: what is sent must match what Cloud
// returned, with no blob store name added along the way.
func TestRepositoryManagementServiceCloudConanRoundTrip(t *testing.T) {
	tests := []struct {
		name       string
		readBody   string
		roundTrip  func(s *repositoryManagementServiceCloud) error
		expectPath string
		expectBody string
	}{
		{
			name:     "group",
			readBody: cloudConanGroupBody,
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetConanGroupRepository(context.Background(), "example-group")
				if err != nil {
					return err
				}
				_, err = s.UpdateConanGroupRepository(context.Background(), "example-group", conanGroupRequestFromApi(repo))
				return err
			},
			expectPath: cloudConanGroupRepoPath,
			expectBody: cloudConanGroupRequestBody,
		},
		{
			name:     "hosted",
			readBody: cloudConanHostedBody,
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetConanHostedRepository(context.Background(), "example-hosted")
				if err != nil {
					return err
				}
				_, err = s.UpdateConanHostedRepository(context.Background(), "example-hosted", conanHostedRequestFromApi(repo))
				return err
			},
			expectPath: cloudConanHostedRepoPath,
			expectBody: cloudConanHostedRequestBody,
		},
		{
			name:     "proxy",
			readBody: cloudConanProxyBody,
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, firewallMode, _, err := s.GetConanProxyRepository(context.Background(), "example-proxy")
				if err != nil {
					return err
				}
				_, err = s.UpdateConanProxyRepository(context.Background(), "example-proxy", conanProxyRequestFromApi(repo), firewallMode)
				return err
			},
			expectPath: cloudConanProxyRepoPath,
			expectBody: cloudConanProxyRequestBody,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudRepositoryTestService(t, func(r cloudRequest) (int, string) {
				if r.Method == http.MethodGet {
					return http.StatusOK, tc.readBody
				}
				return http.StatusNoContent, ""
			})

			require.NoError(t, tc.roundTrip(service))

			received := fake.received()
			require.Len(t, received, 2)
			assert.Equal(t, http.MethodPut, received[1].Method)
			assert.Equal(t, tc.expectPath, received[1].Path)
			assert.JSONEq(t, tc.expectBody, received[1].Body)
		})
	}
}
