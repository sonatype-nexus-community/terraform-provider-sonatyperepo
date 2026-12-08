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
	cloudHelmGroupPath      = "/service/rest/v1/repositories/helm/group"
	cloudHelmGroupRepoPath  = cloudHelmGroupPath + "/example-group"
	cloudHelmHostedPath     = "/service/rest/v1/repositories/helm/hosted"
	cloudHelmHostedRepoPath = cloudHelmHostedPath + "/example-hosted"
	cloudHelmProxyPath      = "/service/rest/v1/repositories/helm/proxy"
	cloudHelmProxyRepoPath  = cloudHelmProxyPath + "/example-proxy"

	// cloudHelmGroupBody is a Helm group repository shaped like a Sonatype Nexus Repository Cloud
	// response: storage has no blobStoreName and no writePolicy.
	cloudHelmGroupBody = `{
	  "name" : "example-group",
	  "format" : "helm",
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

	// cloudHelmGroupRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for the Helm
	// group repository in cloudHelmGroupBody: no blobStoreName or writePolicy.
	cloudHelmGroupRequestBody = `{
		"name": "example-group",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["example-hosted", "example-proxy"]}
	}`

	// cloudHelmHostedBody is a Helm hosted repository shaped like a Sonatype Nexus Repository Cloud
	// response: storage has no blobStoreName.
	cloudHelmHostedBody = `{
	  "name" : "example-hosted",
	  "format" : "helm",
	  "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/example-hosted",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true,
	    "writePolicy" : "ALLOW"
	  },
	  "cleanup" : {
	    "policyNames" : [ "example-cleanup" ]
	  },
	  "component" : {
	    "proprietaryComponents" : false
	  }
	}`

	// cloudHelmHostedRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for the
	// Helm hosted repository in cloudHelmHostedBody: no blobStoreName.
	cloudHelmHostedRequestBody = `{
		"name": "example-hosted",
		"online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW"},
		"cleanup": {"policyNames": ["example-cleanup"]},
		"component": {"proprietaryComponents": false}
	}`

	// cloudHelmProxyBody is a Helm proxy repository shaped like a Sonatype Nexus Repository Cloud
	// response: storage has no blobStoreName, authentication has no preemptive, and it has a
	// firewall.mode, which the Helm proxy methods do not carry.
	cloudHelmProxyBody = `{
	  "name" : "example-proxy",
	  "format" : "helm",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-proxy",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "cleanup" : null,
	  "proxy" : {
	    "remoteUrl" : "https://charts.helm.sh/stable",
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
	  "firewall" : {
	    "mode" : "AUDIT"
	  }
	}`

	// cloudHelmProxyRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for the Helm
	// proxy repository in cloudHelmProxyBody: the routing rule as routingRuleName, and no
	// blobStoreName, writePolicy, preemptive or firewall.
	cloudHelmProxyRequestBody = `{
		"name": "example-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://charts.helm.sh/stable", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {
			"blocked": false,
			"autoBlock": true,
			"connection": {"enableCircularRedirects": false, "enableCookies": false, "useTrustStore": false},
			"authentication": {"type": "username", "username": "example-user"}
		},
		"routingRuleName": "example-rule"
	}`
)

// Helm requests as the model layer builds them from state, including the fields Cloud does not
// have: a blob store name, a group and proxy writePolicy, and a proxy preemptive.
var (
	helmGroupFromState = sonatyperepoV382.HelmGroupRepositoryApiRequest{
		Name:   "example-group",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Group: sonatyperepoV382.GroupAttributes{MemberNames: []string{"example-hosted", "example-proxy"}},
	}

	helmHostedFromState = sonatyperepoV382.HelmHostedRepositoryApiRequest{
		Name:   "example-hosted",
		Online: true,
		Storage: sonatyperepoV382.HostedStorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 "ALLOW",
		},
		Cleanup:   &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{"example-cleanup"}},
		Component: &sonatyperepoV382.ComponentAttributes{ProprietaryComponents: sonatyperepoV382.PtrBool(false)},
	}

	helmProxyFromState = sonatyperepoV382.HelmProxyRepositoryApiRequest{
		Name:   "example-proxy",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Proxy:         sonatyperepoV382.ProxyAttributes{RemoteUrl: StringPointer("https://charts.helm.sh/stable"), ContentMaxAge: 1440, MetadataMaxAge: 1440},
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
)

// helmGroupRequestFromApi builds the request the model layer would send for repo.
func helmGroupRequestFromApi(repo *sonatyperepoV382.SimpleApiGroupRepository) sonatyperepoV382.HelmGroupRepositoryApiRequest {
	return sonatyperepoV382.HelmGroupRepositoryApiRequest{
		Name:    *repo.Name,
		Online:  repo.Online,
		Storage: repo.Storage,
		Group:   repo.Group,
	}
}

// helmHostedRequestFromApi builds the request the model layer would send for repo, keeping the
// Cloud read's blob store name, as a null blob_store_name in state would.
func helmHostedRequestFromApi(repo *sonatyperepoV382.SimpleApiHostedRepository) sonatyperepoV382.HelmHostedRepositoryApiRequest {
	return sonatyperepoV382.HelmHostedRepositoryApiRequest{
		Name:      *repo.Name,
		Online:    repo.Online,
		Storage:   repo.Storage,
		Cleanup:   repo.Cleanup,
		Component: repo.Component,
	}
}

// helmProxyRequestFromApi builds the request the model layer would send for repo, reading the
// routing rule from routingRuleName as the model layer does.
func helmProxyRequestFromApi(repo *sonatyperepoV382.SimpleApiProxyRepository) sonatyperepoV382.HelmProxyRepositoryApiRequest {
	return sonatyperepoV382.HelmProxyRepositoryApiRequest{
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

// TestCloudHelmBodiesNeedCloudReadBridge pins the missing-field decode path: the V382 types
// reject each Cloud body because it has no storage.blobStoreName.
func TestCloudHelmBodiesNeedCloudReadBridge(t *testing.T) {
	tests := []struct {
		name          string
		body          string
		v382          func() any
		cloud         func() any
		blobStoreName func(bridged any) string
	}{
		{
			name:          "group",
			body:          cloudHelmGroupBody,
			v382:          func() any { return &sonatyperepoV382.SimpleApiGroupRepository{} },
			cloud:         func() any { return &sonatyperepoCloud.HelmGroupApiRepository{} },
			blobStoreName: func(b any) string { return b.(*sonatyperepoV382.SimpleApiGroupRepository).Storage.BlobStoreName },
		},
		{
			name:          "hosted",
			body:          cloudHelmHostedBody,
			v382:          func() any { return &sonatyperepoV382.SimpleApiHostedRepository{} },
			cloud:         func() any { return &sonatyperepoCloud.HelmHostedApiRepository{} },
			blobStoreName: func(b any) string { return b.(*sonatyperepoV382.SimpleApiHostedRepository).Storage.BlobStoreName },
		},
		{
			name:          "proxy",
			body:          cloudHelmProxyBody,
			v382:          func() any { return &sonatyperepoV382.SimpleApiProxyRepository{} },
			cloud:         func() any { return &sonatyperepoCloud.HelmProxyApiRepository{} },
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

func TestRepositoryManagementServiceCloudGetHelmGroupRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudHelmGroupBody
	})

	repo, httpResponse, err := service.GetHelmGroupRepository(context.Background(), "example-group")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-group", *repo.Name)
	assert.Equal(t, "helm", *repo.Format)
	assert.Equal(t, "group", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-group", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Equal(t, []string{"example-hosted", "example-proxy"}, repo.Group.MemberNames)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudHelmGroupRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetHelmHostedRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudHelmHostedBody
	})

	repo, httpResponse, err := service.GetHelmHostedRepository(context.Background(), "example-hosted")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-hosted", *repo.Name)
	assert.Equal(t, "helm", *repo.Format)
	assert.Equal(t, "hosted", *repo.Type)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Equal(t, "ALLOW", repo.Storage.WritePolicy)
	require.NotNil(t, repo.Cleanup)
	assert.Equal(t, []string{"example-cleanup"}, repo.Cleanup.PolicyNames)
	require.NotNil(t, repo.Component)
	assert.False(t, *repo.Component.ProprietaryComponents)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudHelmHostedRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetHelmProxyRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudHelmProxyBody
	})

	repo, httpResponse, err := service.GetHelmProxyRepository(context.Background(), "example-proxy")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-proxy", *repo.Name)
	assert.Equal(t, "helm", *repo.Format)
	assert.Equal(t, "proxy", *repo.Type)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Nil(t, repo.Cleanup)
	assert.Equal(t, "https://charts.helm.sh/stable", *repo.Proxy.RemoteUrl)
	assert.True(t, repo.NegativeCache.Enabled)
	require.NotNil(t, repo.HttpClient.Authentication)
	assert.Equal(t, "example-user", *repo.HttpClient.Authentication.Username)
	assert.Nil(t, repo.HttpClient.Authentication.Preemptive)
	assert.Equal(t, "example-rule", *repo.RoutingRuleName)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudHelmProxyRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetHelmRepositoryErrors(t *testing.T) {
	gets := []struct {
		name string
		get  func(s *repositoryManagementServiceCloud) (any, *http.Response, error)
	}{
		{"group", func(s *repositoryManagementServiceCloud) (any, *http.Response, error) {
			return s.GetHelmGroupRepository(context.Background(), "example-group")
		}},
		{"hosted", func(s *repositoryManagementServiceCloud) (any, *http.Response, error) {
			return s.GetHelmHostedRepository(context.Background(), "example-hosted")
		}},
		{"proxy", func(s *repositoryManagementServiceCloud) (any, *http.Response, error) {
			return s.GetHelmProxyRepository(context.Background(), "example-proxy")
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

				repo, httpResponse, err := g.get(service)

				require.Error(t, err)
				assert.Nil(t, repo)
				require.NotNil(t, httpResponse)
				assert.Equal(t, r.status, httpResponse.StatusCode)
			})
		}
	}
}

func TestRepositoryManagementServiceCloudHelmWrites(t *testing.T) {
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
				return s.CreateHelmGroupRepository(context.Background(), helmGroupFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudHelmGroupPath,
			expectBody:   cloudHelmGroupRequestBody,
		},
		{
			name:   "group update",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateHelmGroupRepository(context.Background(), "example-group", helmGroupFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudHelmGroupRepoPath,
			expectBody:   cloudHelmGroupRequestBody,
		},
		{
			name:   "hosted create",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateHelmHostedRepository(context.Background(), helmHostedFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudHelmHostedPath,
			expectBody:   cloudHelmHostedRequestBody,
		},
		{
			name:   "hosted update",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateHelmHostedRepository(context.Background(), "example-hosted", helmHostedFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudHelmHostedRepoPath,
			expectBody:   cloudHelmHostedRequestBody,
		},
		{
			name:   "proxy create",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateHelmProxyRepository(context.Background(), helmProxyFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudHelmProxyPath,
			expectBody:   cloudHelmProxyRequestBody,
		},
		{
			name:   "proxy update",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateHelmProxyRepository(context.Background(), "example-proxy", helmProxyFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudHelmProxyRepoPath,
			expectBody:   cloudHelmProxyRequestBody,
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

func TestRepositoryManagementServiceCloudHelmWriteErrors(t *testing.T) {
	tests := []struct {
		name  string
		write func(s *repositoryManagementServiceCloud) (*http.Response, error)
	}{
		{"group create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateHelmGroupRepository(context.Background(), helmGroupFromState)
		}},
		{"group update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateHelmGroupRepository(context.Background(), "example-group", helmGroupFromState)
		}},
		{"hosted create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateHelmHostedRepository(context.Background(), helmHostedFromState)
		}},
		{"hosted update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateHelmHostedRepository(context.Background(), "example-hosted", helmHostedFromState)
		}},
		{"proxy create", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateHelmProxyRepository(context.Background(), helmProxyFromState)
		}},
		{"proxy update", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateHelmProxyRepository(context.Background(), "example-proxy", helmProxyFromState)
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

// TestRepositoryManagementServiceCloudHelmRoundTrip reads each Cloud-shaped repository and
// writes it straight back, as an apply with no changes does: what is sent must match what Cloud
// returned, with no blob store name added along the way. A Helm proxy's firewall.mode is read
// but not carried, because the Helm proxy methods have no *FirewallMode, so it is not sent back.
func TestRepositoryManagementServiceCloudHelmRoundTrip(t *testing.T) {
	tests := []struct {
		name       string
		readBody   string
		roundTrip  func(s *repositoryManagementServiceCloud) error
		expectPath string
		expectBody string
	}{
		{
			name:     "group",
			readBody: cloudHelmGroupBody,
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetHelmGroupRepository(context.Background(), "example-group")
				if err != nil {
					return err
				}
				_, err = s.UpdateHelmGroupRepository(context.Background(), "example-group", helmGroupRequestFromApi(repo))
				return err
			},
			expectPath: cloudHelmGroupRepoPath,
			expectBody: cloudHelmGroupRequestBody,
		},
		{
			name:     "hosted",
			readBody: cloudHelmHostedBody,
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetHelmHostedRepository(context.Background(), "example-hosted")
				if err != nil {
					return err
				}
				_, err = s.UpdateHelmHostedRepository(context.Background(), "example-hosted", helmHostedRequestFromApi(repo))
				return err
			},
			expectPath: cloudHelmHostedRepoPath,
			expectBody: cloudHelmHostedRequestBody,
		},
		{
			name:     "proxy",
			readBody: cloudHelmProxyBody,
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetHelmProxyRepository(context.Background(), "example-proxy")
				if err != nil {
					return err
				}
				_, err = s.UpdateHelmProxyRepository(context.Background(), "example-proxy", helmProxyRequestFromApi(repo))
				return err
			},
			expectPath: cloudHelmProxyRepoPath,
			expectBody: cloudHelmProxyRequestBody,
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
