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
	cloudGoGroupPath      = "/service/rest/v1/repositories/go/group"
	cloudGoGroupRepoPath  = cloudGoGroupPath + "/example-group"
	cloudGoHostedPath     = "/service/rest/v1/repositories/go/hosted"
	cloudGoHostedRepoPath = cloudGoHostedPath + "/example-hosted"
	cloudGoProxyPath      = "/service/rest/v1/repositories/go/proxy"
	cloudGoProxyRepoPath  = cloudGoProxyPath + "/example-proxy"

	// cloudGoGroupBody is a Go group repository shaped like a Sonatype Nexus Repository Cloud response:
	// storage has no blobStoreName and no writePolicy.
	cloudGoGroupBody = `{
	  "name" : "example-group",
	  "format" : "go",
	  "type" : "group",
	  "url" : "https://nexus.example.com/repository/example-group",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "group" : {
	    "memberNames" : [ "example-hosted", "example-proxy" ]
	  }
	}`

	// cloudGoGroupRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for the Go
	// group repository in cloudGoGroupBody: no blobStoreName or writePolicy.
	cloudGoGroupRequestBody = `{
		"name": "example-group",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["example-hosted", "example-proxy"]}
	}`

	// cloudGoHostedBody is a Go hosted repository shaped like a Sonatype Nexus Repository Cloud response:
	// storage has no blobStoreName.
	cloudGoHostedBody = `{
	  "name" : "example-hosted",
	  "format" : "go",
	  "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/example-hosted",
	  "online" : false,
	  "storage" : {
	    "strictContentTypeValidation" : false,
	    "writePolicy" : "DENY"
	  },
	  "cleanup" : null,
	  "component" : {
	    "proprietaryComponents" : false
	  }
	}`

	// cloudGoHostedRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for the Go
	// hosted repository in cloudGoHostedBody: no blobStoreName.
	cloudGoHostedRequestBody = `{
		"name": "example-hosted",
		"online": false,
		"storage": {"strictContentTypeValidation": false, "writePolicy": "DENY"},
		"component": {"proprietaryComponents": false}
	}`

	// cloudGoProxyBody is a Go proxy repository shaped like a Sonatype Nexus Repository Cloud response:
	// storage has no blobStoreName, and authentication has no preemptive.
	cloudGoProxyBody = `{
	  "name" : "example-proxy",
	  "format" : "go",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-proxy",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "cleanup" : {
	    "policyNames" : [ "example-cleanup" ]
	  },
	  "proxy" : {
	    "remoteUrl" : "https://proxy.golang.org",
	    "contentMaxAge" : 1440,
	    "metadataMaxAge" : 60
	  },
	  "negativeCache" : {
	    "enabled" : false,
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
	  "replication" : {
	    "preemptivePullEnabled" : false
	  },
	  "firewall" : {
	    "mode" : "PCCS"
	  }
	}`

	// cloudGoProxyRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for the Go
	// proxy repository in cloudGoProxyBody: the routing rule as routingRuleName, the firewall
	// mode as firewall.mode, and no blobStoreName, writePolicy or preemptive.
	cloudGoProxyRequestBody = `{
		"name": "example-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"cleanup": {"policyNames": ["example-cleanup"]},
		"proxy": {"remoteUrl": "https://proxy.golang.org", "contentMaxAge": 1440, "metadataMaxAge": 60},
		"negativeCache": {"enabled": false, "timeToLive": 1440},
		"httpClient": {
			"blocked": false,
			"autoBlock": true,
			"connection": {"enableCircularRedirects": false, "enableCookies": false, "useTrustStore": false},
			"authentication": {"type": "username", "username": "example-user"}
		},
		"routingRuleName": "example-rule",
		"replication": {"preemptivePullEnabled": false},
		"firewall": {"mode": "PCCS"}
	}`
)

// Go requests as the model layer builds them from state, including the fields Cloud does not
// have: a blob store name, a group and proxy writePolicy, and a proxy preemptive.
var (
	goGroupFromState = sonatyperepoV382.GolangGroupRepositoryApiRequest{
		Name:   "example-group",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Group: sonatyperepoV382.GroupAttributes{MemberNames: []string{"example-hosted", "example-proxy"}},
	}

	goHostedFromState = sonatyperepoV382.GolangHostedRepositoryApiRequest{
		Name:   "example-hosted",
		Online: false,
		Storage: sonatyperepoV382.HostedStorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: false,
			WritePolicy:                 "DENY",
		},
		Component: &sonatyperepoV382.ComponentAttributes{ProprietaryComponents: sonatyperepoV382.PtrBool(false)},
	}

	goProxyFromState = sonatyperepoV382.GolangProxyRepositoryApiRequest{
		Name:   "example-proxy",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Cleanup:       &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{"example-cleanup"}},
		Proxy:         sonatyperepoV382.ProxyAttributes{RemoteUrl: StringPointer("https://proxy.golang.org"), ContentMaxAge: 1440, MetadataMaxAge: 60},
		NegativeCache: sonatyperepoV382.NegativeCacheAttributes{Enabled: false, TimeToLive: 1440},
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
		Replication: &sonatyperepoV382.ReplicationAttributes{PreemptivePullEnabled: false},
		RoutingRule: StringPointer("example-rule"),
	}
)

// goGroupRequestFromApi builds the request the model layer would send for repo.
func goGroupRequestFromApi(repo *sonatyperepoV382.SimpleApiGroupRepository) sonatyperepoV382.GolangGroupRepositoryApiRequest {
	return sonatyperepoV382.GolangGroupRepositoryApiRequest{
		Name:    *repo.Name,
		Online:  repo.Online,
		Storage: repo.Storage,
		Group:   repo.Group,
	}
}

// goHostedRequestFromApi builds the request the model layer would send for repo, keeping the
// Cloud read's blob store name, as a null blob_store_name in state would.
func goHostedRequestFromApi(repo *sonatyperepoV382.SimpleApiHostedRepository) sonatyperepoV382.GolangHostedRepositoryApiRequest {
	return sonatyperepoV382.GolangHostedRepositoryApiRequest{
		Name:      *repo.Name,
		Online:    repo.Online,
		Storage:   repo.Storage,
		Cleanup:   repo.Cleanup,
		Component: repo.Component,
	}
}

// goProxyRequestFromApi builds the request the model layer would send for repo, reading the
// routing rule from routingRuleName as the model layer does.
func goProxyRequestFromApi(repo *sonatyperepoV382.SimpleApiProxyRepository) sonatyperepoV382.GolangProxyRepositoryApiRequest {
	return sonatyperepoV382.GolangProxyRepositoryApiRequest{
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

// TestCloudGoBodiesNeedCloudReadBridge pins the missing-field decode path: the V382 types reject
// each Cloud body because it has no storage.blobStoreName.
func TestCloudGoBodiesNeedCloudReadBridge(t *testing.T) {
	tests := []struct {
		name          string
		body          string
		v382          func() any
		cloud         func() any
		blobStoreName func(bridged any) string
	}{
		{
			name:          "group",
			body:          cloudGoGroupBody,
			v382:          func() any { return &sonatyperepoV382.SimpleApiGroupRepository{} },
			cloud:         func() any { return &sonatyperepoCloud.GolangGroupApiRepository{} },
			blobStoreName: func(b any) string { return b.(*sonatyperepoV382.SimpleApiGroupRepository).Storage.BlobStoreName },
		},
		{
			name:          "hosted",
			body:          cloudGoHostedBody,
			v382:          func() any { return &sonatyperepoV382.SimpleApiHostedRepository{} },
			cloud:         func() any { return &sonatyperepoCloud.GolangHostedApiRepository{} },
			blobStoreName: func(b any) string { return b.(*sonatyperepoV382.SimpleApiHostedRepository).Storage.BlobStoreName },
		},
		{
			name:          "proxy",
			body:          cloudGoProxyBody,
			v382:          func() any { return &sonatyperepoV382.SimpleApiProxyRepository{} },
			cloud:         func() any { return &sonatyperepoCloud.GolangProxyApiRepository{} },
			blobStoreName: func(b any) string { return b.(*sonatyperepoV382.SimpleApiProxyRepository).Storage.BlobStoreName },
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

func TestRepositoryManagementServiceCloudGetGoGroupRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudGoGroupBody
	})

	repo, httpResponse, err := service.GetGoGroupRepository(context.Background(), "example-group")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-group", *repo.Name)
	assert.Equal(t, "go", *repo.Format)
	assert.Equal(t, "group", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-group", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Equal(t, []string{"example-hosted", "example-proxy"}, repo.Group.MemberNames)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudGoGroupRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetGoHostedRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudGoHostedBody
	})

	repo, httpResponse, err := service.GetGoHostedRepository(context.Background(), "example-hosted")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-hosted", *repo.Name)
	assert.Equal(t, "go", *repo.Format)
	assert.Equal(t, "hosted", *repo.Type)
	assert.False(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.False(t, repo.Storage.StrictContentTypeValidation)
	assert.Equal(t, "DENY", repo.Storage.WritePolicy)
	assert.Nil(t, repo.Cleanup)
	require.NotNil(t, repo.Component)
	assert.False(t, *repo.Component.ProprietaryComponents)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudGoHostedRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetGoProxyRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudGoProxyBody
	})

	repo, firewallMode, httpResponse, err := service.GetGoProxyRepository(context.Background(), "example-proxy")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-proxy", *repo.Name)
	assert.Equal(t, "go", *repo.Format)
	assert.Equal(t, "proxy", *repo.Type)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.Nil(t, repo.Storage.WritePolicy)
	require.NotNil(t, repo.Cleanup)
	assert.Equal(t, []string{"example-cleanup"}, repo.Cleanup.PolicyNames)
	assert.Equal(t, "https://proxy.golang.org", *repo.Proxy.RemoteUrl)
	assert.Equal(t, int32(60), repo.Proxy.MetadataMaxAge)
	assert.False(t, repo.NegativeCache.Enabled)
	require.NotNil(t, repo.HttpClient.Authentication)
	assert.Equal(t, "example-user", *repo.HttpClient.Authentication.Username)
	assert.Nil(t, repo.HttpClient.Authentication.Preemptive)
	assert.Equal(t, "example-rule", *repo.RoutingRuleName)
	require.NotNil(t, repo.Replication)
	assert.False(t, repo.Replication.PreemptivePullEnabled)
	require.NotNil(t, firewallMode)
	assert.Equal(t, FirewallModePccs, *firewallMode)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudGoProxyRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetGoProxyRepositoryFirewallMode(t *testing.T) {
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
			require.NoError(t, json.Unmarshal([]byte(cloudGoProxyBody), &body))
			body["firewall"] = tc.firewall
			b, err := json.Marshal(body)
			require.NoError(t, err)
			service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, string(b)
			})

			repo, firewallMode, _, err := service.GetGoProxyRepository(context.Background(), "example-proxy")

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

func TestRepositoryManagementServiceCloudGetGoRepositoryErrors(t *testing.T) {
	gets := []struct {
		name string
		get  func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error)
	}{
		{"group", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetGoGroupRepository(context.Background(), "example-group")
			return repo, nil, httpResponse, err
		}},
		{"hosted", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetGoHostedRepository(context.Background(), "example-hosted")
			return repo, nil, httpResponse, err
		}},
		{"proxy", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			return s.GetGoProxyRepository(context.Background(), "example-proxy")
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

func TestRepositoryManagementServiceCloudGoWrites(t *testing.T) {
	mode := FirewallModePccs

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
				return s.CreateGoGroupRepository(context.Background(), goGroupFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudGoGroupPath,
			expectBody:   cloudGoGroupRequestBody,
		},
		{
			name:   "group update",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateGoGroupRepository(context.Background(), "example-group", goGroupFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudGoGroupRepoPath,
			expectBody:   cloudGoGroupRequestBody,
		},
		{
			name:   "hosted create",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateGoHostedRepository(context.Background(), goHostedFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudGoHostedPath,
			expectBody:   cloudGoHostedRequestBody,
		},
		{
			name:   "hosted update",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateGoHostedRepository(context.Background(), "example-hosted", goHostedFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudGoHostedRepoPath,
			expectBody:   cloudGoHostedRequestBody,
		},
		{
			name:   "proxy create",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateGoProxyRepository(context.Background(), goProxyFromState, &mode)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudGoProxyPath,
			expectBody:   cloudGoProxyRequestBody,
		},
		{
			name:   "proxy update",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateGoProxyRepository(context.Background(), "example-proxy", goProxyFromState, &mode)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudGoProxyRepoPath,
			expectBody:   cloudGoProxyRequestBody,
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

func TestRepositoryManagementServiceCloudGoProxyWritesWithoutFirewallMode(t *testing.T) {
	tests := []struct {
		name  string
		write func(s *repositoryManagementServiceCloud) (*http.Response, error)
	}{
		{"create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateGoProxyRepository(context.Background(), goProxyFromState, nil)
		}},
		{"update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateGoProxyRepository(context.Background(), "example-proxy", goProxyFromState, nil)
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

func TestRepositoryManagementServiceCloudGoWriteErrors(t *testing.T) {
	tests := []struct {
		name  string
		write func(s *repositoryManagementServiceCloud) (*http.Response, error)
	}{
		{"group create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateGoGroupRepository(context.Background(), goGroupFromState)
		}},
		{"group update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateGoGroupRepository(context.Background(), "example-group", goGroupFromState)
		}},
		{"hosted create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateGoHostedRepository(context.Background(), goHostedFromState)
		}},
		{"hosted update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateGoHostedRepository(context.Background(), "example-hosted", goHostedFromState)
		}},
		{"proxy create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateGoProxyRepository(context.Background(), goProxyFromState, nil)
		}},
		{"proxy update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateGoProxyRepository(context.Background(), "example-proxy", goProxyFromState, nil)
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

// TestRepositoryManagementServiceCloudGoRoundTrip reads each Cloud-shaped repository and writes
// it straight back, as an apply with no changes does: what is sent must match what Cloud
// returned, with no blob store name added along the way.
func TestRepositoryManagementServiceCloudGoRoundTrip(t *testing.T) {
	tests := []struct {
		name       string
		readBody   string
		roundTrip  func(s *repositoryManagementServiceCloud) error
		expectPath string
		expectBody string
	}{
		{
			name:     "group",
			readBody: cloudGoGroupBody,
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetGoGroupRepository(context.Background(), "example-group")
				if err != nil {
					return err
				}
				_, err = s.UpdateGoGroupRepository(context.Background(), "example-group", goGroupRequestFromApi(repo))
				return err
			},
			expectPath: cloudGoGroupRepoPath,
			expectBody: cloudGoGroupRequestBody,
		},
		{
			name:     "hosted",
			readBody: cloudGoHostedBody,
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetGoHostedRepository(context.Background(), "example-hosted")
				if err != nil {
					return err
				}
				_, err = s.UpdateGoHostedRepository(context.Background(), "example-hosted", goHostedRequestFromApi(repo))
				return err
			},
			expectPath: cloudGoHostedRepoPath,
			expectBody: cloudGoHostedRequestBody,
		},
		{
			name:     "proxy",
			readBody: cloudGoProxyBody,
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, firewallMode, _, err := s.GetGoProxyRepository(context.Background(), "example-proxy")
				if err != nil {
					return err
				}
				_, err = s.UpdateGoProxyRepository(context.Background(), "example-proxy", goProxyRequestFromApi(repo), firewallMode)
				return err
			},
			expectPath: cloudGoProxyRepoPath,
			expectBody: cloudGoProxyRequestBody,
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
