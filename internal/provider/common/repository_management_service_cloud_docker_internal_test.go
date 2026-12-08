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
	cloudDockerGroupPath      = "/service/rest/v1/repositories/docker/group"
	cloudDockerGroupRepoPath  = cloudDockerGroupPath + "/example-docker-group"
	cloudDockerHostedPath     = "/service/rest/v1/repositories/docker/hosted"
	cloudDockerHostedRepoPath = cloudDockerHostedPath + "/example-docker-hosted"
	cloudDockerProxyPath      = "/service/rest/v1/repositories/docker/proxy"
	cloudDockerProxyRepoPath  = cloudDockerProxyPath + "/example-docker-proxy"
)

// Docker repositories shaped like Sonatype Nexus Repository Cloud responses: storage has no blobStoreName
// (and, for group and proxy, no writePolicy), and docker has no forceBasicAuth.
const (
	cloudDockerGroupBody = `{
  "name" : "example-docker-group",
  "format" : "docker",
  "type" : "group",
  "url" : "https://nexus.example.com/repository/example-docker-group",
  "online" : true,
  "storage" : {
    "strictContentTypeValidation" : true
  },
  "group" : {
    "memberNames" : [ "example-docker-hosted", "example-docker-proxy" ],
    "writableMember" : "example-docker-hosted"
  },
  "docker" : {
    "v1Enabled" : false,
    "httpsPort" : 8443,
    "pathEnabled" : false
  }
}`

	cloudDockerHostedBody = `{
  "name" : "example-docker-hosted",
  "format" : "docker",
  "type" : "hosted",
  "url" : "https://nexus.example.com/repository/example-docker-hosted",
  "online" : true,
  "storage" : {
    "strictContentTypeValidation" : true,
    "writePolicy" : "ALLOW_ONCE",
    "latestPolicy" : true
  },
  "cleanup" : {
    "policyNames" : [ "example-cleanup" ]
  },
  "component" : {
    "proprietaryComponents" : false
  },
  "docker" : {
    "v1Enabled" : false,
    "httpPort" : 8082,
    "httpsPort" : 8083,
    "subdomain" : "example-docker-hosted",
    "pathEnabled" : true
  }
}`

	cloudDockerProxyBody = `{
  "name" : "example-docker-proxy",
  "format" : "docker",
  "type" : "proxy",
  "url" : "https://nexus.example.com/repository/example-docker-proxy",
  "online" : true,
  "storage" : {
    "strictContentTypeValidation" : true
  },
  "cleanup" : null,
  "proxy" : {
    "remoteUrl" : "https://registry-1.docker.io",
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
      "timeout" : 60,
      "enableCircularRedirects" : false,
      "enableCookies" : false,
      "useTrustStore" : false
    },
    "authentication" : {
      "type" : "username",
      "username" : "example-user"
    }
  },
  "routingRuleName" : "example-routing-rule",
  "replication" : {
    "preemptivePullEnabled" : false
  },
  "docker" : {
    "v1Enabled" : false,
    "pathEnabled" : true,
    "subdomain" : null
  },
  "dockerProxy" : {
    "indexType" : "HUB",
    "cacheForeignLayers" : true,
    "foreignLayerUrlWhitelist" : [ ".*" ]
  },
  "firewall" : {
    "mode" : "AUDIT"
  }
}`
)

// What the provider sends to Sonatype Nexus Repository Cloud, both for the requests the docker*FromState
// functions build and for the bodies above read back: no blobStoreName, no group or proxy
// writePolicy, no forceBasicAuth and no preemptive, with the routing rule as routingRuleName.
const (
	cloudDockerGroupRequestBody = `{
		"name": "example-docker-group",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["example-docker-hosted", "example-docker-proxy"], "writableMember": "example-docker-hosted"},
		"docker": {"v1Enabled": false, "httpsPort": 8443, "pathEnabled": false}
	}`

	cloudDockerHostedRequestBody = `{
		"name": "example-docker-hosted",
		"online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE", "latestPolicy": true},
		"cleanup": {"policyNames": ["example-cleanup"]},
		"component": {"proprietaryComponents": false},
		"docker": {"v1Enabled": false, "httpPort": 8082, "httpsPort": 8083, "subdomain": "example-docker-hosted", "pathEnabled": true}
	}`

	cloudDockerProxyRequestBody = `{
		"name": "example-docker-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://registry-1.docker.io", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {
			"blocked": false,
			"autoBlock": true,
			"connection": {"retries": 0, "timeout": 60, "enableCircularRedirects": false, "enableCookies": false, "useTrustStore": false},
			"authentication": {"type": "username", "username": "example-user"}
		},
		"routingRuleName": "example-routing-rule",
		"replication": {"preemptivePullEnabled": false},
		"docker": {"v1Enabled": false, "pathEnabled": true},
		"dockerProxy": {"indexType": "HUB", "cacheForeignLayers": true, "foreignLayerUrlWhitelist": [".*"]},
		"firewall": {"mode": "AUDIT"}
	}`
)

// dockerGroupFromState is a Docker group request with a blob store name, a storage write policy
// and force_basic_auth set, none of which Cloud takes.
func dockerGroupFromState() sonatyperepoV382.DockerGroupRepositoryApiRequest {
	return sonatyperepoV382.DockerGroupRepositoryApiRequest{
		Name:   "example-docker-group",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Group: sonatyperepoV382.GroupDeployAttributes{
			MemberNames:    []string{"example-docker-hosted", "example-docker-proxy"},
			WritableMember: StringPointer("example-docker-hosted"),
		},
		Docker: sonatyperepoV382.DockerAttributes{
			ForceBasicAuth: true,
			HttpsPort:      sonatyperepoV382.PtrInt32(8443),
			PathEnabled:    sonatyperepoV382.PtrBool(false),
			V1Enabled:      false,
		},
	}
}

// dockerHostedFromState is a Docker hosted request with a blob store name and force_basic_auth
// set, neither of which Cloud takes.
func dockerHostedFromState() sonatyperepoV382.DockerHostedRepositoryApiRequest {
	return sonatyperepoV382.DockerHostedRepositoryApiRequest{
		Name:   "example-docker-hosted",
		Online: true,
		Storage: sonatyperepoV382.DockerHostedStorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			LatestPolicy:                sonatyperepoV382.PtrBool(true),
			StrictContentTypeValidation: true,
			WritePolicy:                 "ALLOW_ONCE",
		},
		Cleanup:   &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{"example-cleanup"}},
		Component: &sonatyperepoV382.ComponentAttributes{ProprietaryComponents: sonatyperepoV382.PtrBool(false)},
		Docker: sonatyperepoV382.DockerAttributes{
			ForceBasicAuth: true,
			HttpPort:       sonatyperepoV382.PtrInt32(8082),
			HttpsPort:      sonatyperepoV382.PtrInt32(8083),
			PathEnabled:    sonatyperepoV382.PtrBool(true),
			Subdomain:      StringPointer("example-docker-hosted"),
			V1Enabled:      false,
		},
	}
}

// dockerProxyFromState is a Docker proxy request with a blob store name, a storage write policy,
// force_basic_auth and preemptive authentication set, none of which Cloud takes.
func dockerProxyFromState() sonatyperepoV382.DockerProxyRepositoryApiRequest {
	return sonatyperepoV382.DockerProxyRepositoryApiRequest{
		Name:   "example-docker-proxy",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Proxy: sonatyperepoV382.ProxyAttributes{
			ContentMaxAge:  1440,
			MetadataMaxAge: 1440,
			RemoteUrl:      StringPointer("https://registry-1.docker.io"),
		},
		NegativeCache: sonatyperepoV382.NegativeCacheAttributes{Enabled: true, TimeToLive: 1440},
		HttpClient: sonatyperepoV382.HttpClientAttributes{
			AutoBlock: sonatyperepoV382.PtrBool(true),
			Blocked:   sonatyperepoV382.PtrBool(false),
			Connection: &sonatyperepoV382.HttpClientConnectionAttributes{
				EnableCircularRedirects: sonatyperepoV382.PtrBool(false),
				EnableCookies:           sonatyperepoV382.PtrBool(false),
				Retries:                 sonatyperepoV382.PtrInt32(0),
				Timeout:                 sonatyperepoV382.PtrInt32(60),
				UseTrustStore:           sonatyperepoV382.PtrBool(false),
			},
			Authentication: &sonatyperepoV382.HttpClientConnectionAuthenticationAttributes{
				Preemptive: sonatyperepoV382.PtrBool(true),
				Type:       StringPointer("username"),
				Username:   StringPointer("example-user"),
			},
		},
		Replication: &sonatyperepoV382.ReplicationAttributes{PreemptivePullEnabled: false},
		RoutingRule: StringPointer("example-routing-rule"),
		Docker: sonatyperepoV382.DockerAttributes{
			ForceBasicAuth: true,
			PathEnabled:    sonatyperepoV382.PtrBool(true),
			V1Enabled:      false,
		},
		DockerProxy: sonatyperepoV382.DockerProxyAttributes{
			CacheForeignLayers:       sonatyperepoV382.PtrBool(true),
			ForeignLayerUrlWhitelist: []string{".*"},
			IndexType:                StringPointer(DOCKER_PROXY_INDEX_TYPE_HUB),
		},
	}
}

// dockerGroupRequestFromApi builds the request the model layer would send for repo, keeping the
// Cloud read's blob store name, as a null blob_store_name in state would.
func dockerGroupRequestFromApi(repo *sonatyperepoV382.DockerGroupApiRepository) sonatyperepoV382.DockerGroupRepositoryApiRequest {
	return sonatyperepoV382.DockerGroupRepositoryApiRequest{
		Name:    *repo.Name,
		Online:  repo.Online,
		Storage: repo.Storage,
		Group:   repo.Group,
		Docker:  repo.Docker,
	}
}

// dockerHostedRequestFromApi builds the request the model layer would send for repo, keeping the
// Cloud read's blob store name, as a null blob_store_name in state would.
func dockerHostedRequestFromApi(repo *sonatyperepoV382.DockerHostedApiRepository) sonatyperepoV382.DockerHostedRepositoryApiRequest {
	return sonatyperepoV382.DockerHostedRepositoryApiRequest{
		Name:      *repo.Name,
		Online:    repo.Online,
		Storage:   repo.Storage,
		Cleanup:   repo.Cleanup,
		Component: repo.Component,
		Docker:    repo.Docker,
	}
}

// dockerProxyRequestFromApi builds the request the model layer would send for repo, keeping the
// Cloud read's blob store name, as a null blob_store_name in state would.
func dockerProxyRequestFromApi(repo *sonatyperepoV382.DockerProxyApiRepository) sonatyperepoV382.DockerProxyRepositoryApiRequest {
	return sonatyperepoV382.DockerProxyRepositoryApiRequest{
		Name:          *repo.Name,
		Online:        repo.Online,
		Storage:       repo.Storage,
		Cleanup:       repo.Cleanup,
		Proxy:         repo.Proxy,
		NegativeCache: repo.NegativeCache,
		HttpClient:    repo.HttpClient,
		Replication:   repo.Replication,
		RoutingRule:   repo.RoutingRuleName,
		Docker:        repo.Docker,
		DockerProxy:   repo.DockerProxy,
	}
}

// TestCloudDockerBodiesNeedCloudReadBridge pins the problem cloudReadBridge solves for Docker:
// the V382 types reject each Cloud Docker body, which has no storage.blobStoreName and no
// docker.forceBasicAuth, while the Cloud client decodes it and cloudReadBridge converts it.
func TestCloudDockerBodiesNeedCloudReadBridge(t *testing.T) {
	tests := []struct {
		name  string
		body  string
		v382  func() any
		cloud func() any
	}{
		{
			name:  "group",
			body:  cloudDockerGroupBody,
			v382:  func() any { return &sonatyperepoV382.DockerGroupApiRepository{} },
			cloud: func() any { return &sonatyperepoCloud.DockerGroupApiRepository{} },
		},
		{
			name:  "hosted",
			body:  cloudDockerHostedBody,
			v382:  func() any { return &sonatyperepoV382.DockerHostedApiRepository{} },
			cloud: func() any { return &sonatyperepoCloud.DockerHostedApiRepository{} },
		},
		{
			name:  "proxy",
			body:  cloudDockerProxyBody,
			v382:  func() any { return &sonatyperepoV382.DockerProxyApiRepository{} },
			cloud: func() any { return &sonatyperepoCloud.DockerProxyApiRepository{} },
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := json.Unmarshal([]byte(tc.body), tc.v382())
			require.Error(t, err)
			assert.Contains(t, err.Error(), "no value given for required property")

			cloud := tc.cloud()
			require.NoError(t, json.Unmarshal([]byte(tc.body), cloud), "the Cloud client must decode its own body")
			require.NoError(t, cloudReadBridge(cloud, tc.v382()))
		})
	}
}

// TestCloudDockerAttributesWithoutForceBasicAuth pins the Docker-only missing field: the V382
// Docker attributes require forceBasicAuth, Cloud's have none, and cloudReadBridge leaves it false.
func TestCloudDockerAttributesWithoutForceBasicAuth(t *testing.T) {
	body := `{"v1Enabled":true,"pathEnabled":true,"subdomain":"example"}`

	var direct sonatyperepoV382.DockerAttributes
	err := json.Unmarshal([]byte(body), &direct)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no value given for required property forceBasicAuth")

	var cloud sonatyperepoCloud.DockerAttributes
	require.NoError(t, json.Unmarshal([]byte(body), &cloud))
	var bridged sonatyperepoV382.DockerAttributes
	require.NoError(t, cloudReadBridge(cloud, &bridged))
	assert.False(t, bridged.ForceBasicAuth)
	assert.True(t, bridged.V1Enabled)
	assert.True(t, *bridged.PathEnabled)
	assert.Equal(t, "example", *bridged.Subdomain)
}

func TestRepositoryManagementServiceCloudGetDockerGroupRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudDockerGroupBody
	})

	repo, httpResponse, err := service.GetDockerGroupRepository(context.Background(), "example-docker-group")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-docker-group", *repo.Name)
	assert.Equal(t, "docker", *repo.Format)
	assert.Equal(t, "group", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-docker-group", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Equal(t, []string{"example-docker-hosted", "example-docker-proxy"}, repo.Group.MemberNames)
	assert.Equal(t, "example-docker-hosted", *repo.Group.WritableMember)
	assert.False(t, repo.Docker.ForceBasicAuth, "Cloud has no forceBasicAuth")
	assert.False(t, repo.Docker.V1Enabled)
	assert.Nil(t, repo.Docker.HttpPort)
	assert.Equal(t, int32(8443), *repo.Docker.HttpsPort)
	assert.False(t, *repo.Docker.PathEnabled)
	assert.Nil(t, repo.Docker.Subdomain)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudDockerGroupRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetDockerHostedRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudDockerHostedBody
	})

	repo, httpResponse, err := service.GetDockerHostedRepository(context.Background(), "example-docker-hosted")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-docker-hosted", *repo.Name)
	assert.Equal(t, "docker", *repo.Format)
	assert.Equal(t, "hosted", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-docker-hosted", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Equal(t, "ALLOW_ONCE", repo.Storage.WritePolicy)
	assert.True(t, *repo.Storage.LatestPolicy)
	require.NotNil(t, repo.Cleanup)
	assert.Equal(t, []string{"example-cleanup"}, repo.Cleanup.PolicyNames)
	require.NotNil(t, repo.Component)
	assert.False(t, *repo.Component.ProprietaryComponents)
	assert.False(t, repo.Docker.ForceBasicAuth, "Cloud has no forceBasicAuth")
	assert.False(t, repo.Docker.V1Enabled)
	assert.Equal(t, int32(8082), *repo.Docker.HttpPort)
	assert.Equal(t, int32(8083), *repo.Docker.HttpsPort)
	assert.True(t, *repo.Docker.PathEnabled)
	assert.Equal(t, "example-docker-hosted", *repo.Docker.Subdomain)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudDockerHostedRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetDockerProxyRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudDockerProxyBody
	})

	repo, firewallMode, httpResponse, err := service.GetDockerProxyRepository(context.Background(), "example-docker-proxy")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-docker-proxy", *repo.Name)
	assert.Equal(t, "docker", *repo.Format)
	assert.Equal(t, "proxy", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-docker-proxy", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Nil(t, repo.Cleanup, "a null cleanup stays nil")
	assert.Equal(t, "https://registry-1.docker.io", *repo.Proxy.RemoteUrl)
	assert.Equal(t, int32(1440), repo.Proxy.ContentMaxAge)
	assert.Equal(t, int32(1440), repo.Proxy.MetadataMaxAge)
	assert.True(t, repo.NegativeCache.Enabled)
	assert.Equal(t, int32(1440), repo.NegativeCache.TimeToLive)
	assert.False(t, *repo.HttpClient.Blocked)
	assert.True(t, *repo.HttpClient.AutoBlock)
	require.NotNil(t, repo.HttpClient.Connection)
	assert.Equal(t, int32(60), *repo.HttpClient.Connection.Timeout)
	require.NotNil(t, repo.HttpClient.Authentication)
	assert.Equal(t, "username", *repo.HttpClient.Authentication.Type)
	assert.Equal(t, "example-user", *repo.HttpClient.Authentication.Username)
	assert.Nil(t, repo.HttpClient.Authentication.Preemptive, "Cloud has no preemptive")
	assert.Equal(t, "example-routing-rule", *repo.RoutingRuleName)
	require.NotNil(t, repo.Replication)
	assert.False(t, repo.Replication.PreemptivePullEnabled)
	assert.False(t, repo.Docker.ForceBasicAuth, "Cloud has no forceBasicAuth")
	assert.True(t, *repo.Docker.PathEnabled)
	assert.Nil(t, repo.Docker.Subdomain, "a null subdomain stays nil")
	assert.Equal(t, DOCKER_PROXY_INDEX_TYPE_HUB, *repo.DockerProxy.IndexType)
	assert.True(t, *repo.DockerProxy.CacheForeignLayers)
	assert.Equal(t, []string{".*"}, repo.DockerProxy.ForeignLayerUrlWhitelist)
	require.NotNil(t, firewallMode)
	assert.Equal(t, FirewallModeAudit, *firewallMode)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudDockerProxyRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetDockerProxyRepositoryFirewallMode(t *testing.T) {
	tests := []struct {
		name     string
		firewall any
		expected FirewallMode // "" means no mode is returned
	}{
		{"no firewall", nil, ""},
		{"firewall without a mode", map[string]any{}, ""},
		{"disabled", map[string]any{"mode": "DISABLED"}, FirewallModeDisabled},
		{"audit", map[string]any{"mode": "AUDIT"}, FirewallModeAudit},
		{"quarantine", map[string]any{"mode": "QUARANTINE"}, FirewallModeQuarantine},
		{"pccs", map[string]any{"mode": "PCCS"}, FirewallModePccs},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var body map[string]any
			require.NoError(t, json.Unmarshal([]byte(cloudDockerProxyBody), &body))
			if tc.firewall == nil {
				delete(body, "firewall")
			} else {
				body["firewall"] = tc.firewall
			}
			response, err := json.Marshal(body)
			require.NoError(t, err)
			service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, string(response)
			})

			repo, firewallMode, _, err := service.GetDockerProxyRepository(context.Background(), "example-docker-proxy")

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

func TestRepositoryManagementServiceCloudGetDockerRepositoryErrors(t *testing.T) {
	gets := []struct {
		name string
		get  func(s *repositoryManagementServiceCloud) (bool, *http.Response, error)
	}{
		{
			name: "group",
			get: func(s *repositoryManagementServiceCloud) (bool, *http.Response, error) {
				repo, httpResponse, err := s.GetDockerGroupRepository(context.Background(), "example-docker-group")
				return repo != nil, httpResponse, err
			},
		},
		{
			name: "hosted",
			get: func(s *repositoryManagementServiceCloud) (bool, *http.Response, error) {
				repo, httpResponse, err := s.GetDockerHostedRepository(context.Background(), "example-docker-hosted")
				return repo != nil, httpResponse, err
			},
		},
		{
			name: "proxy",
			get: func(s *repositoryManagementServiceCloud) (bool, *http.Response, error) {
				repo, firewallMode, httpResponse, err := s.GetDockerProxyRepository(context.Background(), "example-docker-proxy")
				return repo != nil || firewallMode != nil, httpResponse, err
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

	for _, g := range gets {
		for _, r := range responses {
			t.Run(g.name+" "+r.name, func(t *testing.T) {
				service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
					return r.status, r.body
				})

				found, httpResponse, err := g.get(service)

				require.Error(t, err)
				assert.False(t, found, "nothing but the error and the response is returned")
				require.NotNil(t, httpResponse)
				assert.Equal(t, r.status, httpResponse.StatusCode)
			})
		}
	}
}

func TestRepositoryManagementServiceCloudDockerWrites(t *testing.T) {
	firewallMode := FirewallModeAudit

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
				return s.CreateDockerGroupRepository(context.Background(), dockerGroupFromState())
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudDockerGroupPath,
			expectBody:   cloudDockerGroupRequestBody,
		},
		{
			name:   "update group",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateDockerGroupRepository(context.Background(), "example-docker-group", dockerGroupFromState())
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudDockerGroupRepoPath,
			expectBody:   cloudDockerGroupRequestBody,
		},
		{
			name:   "create hosted",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateDockerHostedRepository(context.Background(), dockerHostedFromState())
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudDockerHostedPath,
			expectBody:   cloudDockerHostedRequestBody,
		},
		{
			name:   "update hosted",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateDockerHostedRepository(context.Background(), "example-docker-hosted", dockerHostedFromState())
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudDockerHostedRepoPath,
			expectBody:   cloudDockerHostedRequestBody,
		},
		{
			name:   "create proxy",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateDockerProxyRepository(context.Background(), dockerProxyFromState(), &firewallMode)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudDockerProxyPath,
			expectBody:   cloudDockerProxyRequestBody,
		},
		{
			name:   "update proxy",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateDockerProxyRepository(context.Background(), "example-docker-proxy", dockerProxyFromState(), &firewallMode)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudDockerProxyRepoPath,
			expectBody:   cloudDockerProxyRequestBody,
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

func TestRepositoryManagementServiceCloudDockerProxyWriteFirewallMode(t *testing.T) {
	disabled, audit, quarantine, pccs := FirewallModeDisabled, FirewallModeAudit, FirewallModeQuarantine, FirewallModePccs

	modes := []struct {
		name         string
		firewallMode *FirewallMode
		expected     string // the firewall object sent, or "" if none is sent
	}{
		{"no firewall mode", nil, ""},
		{"disabled", &disabled, `{"mode":"DISABLED"}`},
		{"audit", &audit, `{"mode":"AUDIT"}`},
		{"quarantine", &quarantine, `{"mode":"QUARANTINE"}`},
		{"pccs", &pccs, `{"mode":"PCCS"}`},
	}
	writes := []struct {
		name  string
		write func(s *repositoryManagementServiceCloud, firewallMode *FirewallMode) (*http.Response, error)
	}{
		{"create", func(s *repositoryManagementServiceCloud, firewallMode *FirewallMode) (*http.Response, error) {
			return s.CreateDockerProxyRepository(context.Background(), dockerProxyFromState(), firewallMode)
		}},
		{"update", func(s *repositoryManagementServiceCloud, firewallMode *FirewallMode) (*http.Response, error) {
			return s.UpdateDockerProxyRepository(context.Background(), "example-docker-proxy", dockerProxyFromState(), firewallMode)
		}},
	}

	for _, w := range writes {
		for _, m := range modes {
			t.Run(w.name+" "+m.name, func(t *testing.T) {
				service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
					return http.StatusNoContent, ""
				})

				_, err := w.write(service, m.firewallMode)

				require.NoError(t, err)
				received := fake.received()
				require.Len(t, received, 1)
				var sent map[string]json.RawMessage
				require.NoError(t, json.Unmarshal([]byte(received[0].Body), &sent))
				firewall, ok := sent["firewall"]
				if m.expected == "" {
					assert.False(t, ok, "no firewall is sent without a firewall mode")
				} else {
					require.True(t, ok)
					assert.JSONEq(t, m.expected, string(firewall))
				}
			})
		}
	}
}

func TestRepositoryManagementServiceCloudDockerWriteErrors(t *testing.T) {
	withoutMembers := dockerGroupFromState()
	withoutMembers.Group.MemberNames = nil

	// expectMemberNames, when set, is the group.memberNames the request must carry.
	tests := []struct {
		name              string
		write             func(s *repositoryManagementServiceCloud) (*http.Response, error)
		expectMemberNames string
	}{
		{"create group rejected by the server", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateDockerGroupRepository(context.Background(), dockerGroupFromState())
		}, ""},
		{"update group rejected by the server", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateDockerGroupRepository(context.Background(), "example-docker-group", dockerGroupFromState())
		}, ""},
		{"create hosted rejected by the server", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateDockerHostedRepository(context.Background(), dockerHostedFromState())
		}, ""},
		{"update hosted rejected by the server", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateDockerHostedRepository(context.Background(), "example-docker-hosted", dockerHostedFromState())
		}, ""},
		{"create proxy rejected by the server", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateDockerProxyRepository(context.Background(), dockerProxyFromState(), nil)
		}, ""},
		{"update proxy rejected by the server", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateDockerProxyRepository(context.Background(), "example-docker-proxy", dockerProxyFromState(), nil)
		}, ""},
		{"create group without member names", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateDockerGroupRepository(context.Background(), withoutMembers)
		}, `[]`},
		{"update group without member names", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateDockerGroupRepository(context.Background(), "example-docker-group", withoutMembers)
		}, `[]`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusBadRequest, `[{"id":"*","message":"invalid"}]`
			})

			httpResponse, err := tc.write(service)

			require.Error(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusBadRequest, httpResponse.StatusCode)
			received := fake.received()
			require.Len(t, received, 1)
			if tc.expectMemberNames != "" {
				var sent struct {
					Group struct {
						MemberNames json.RawMessage `json:"memberNames"`
					} `json:"group"`
				}
				require.NoError(t, json.Unmarshal([]byte(received[0].Body), &sent))
				assert.JSONEq(t, tc.expectMemberNames, string(sent.Group.MemberNames))
			}
		})
	}
}

// TestRepositoryManagementServiceCloudDockerRoundTrip reads each Cloud-shaped Docker repository
// and writes it straight back, as an apply with no changes does: what is sent must match what
// Cloud returned, with no blob store name, write policy or forceBasicAuth added along the way.
func TestRepositoryManagementServiceCloudDockerRoundTrip(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		repoPath   string
		expectBody string
		roundTrip  func(s *repositoryManagementServiceCloud) error
	}{
		{
			name:       "group",
			body:       cloudDockerGroupBody,
			repoPath:   cloudDockerGroupRepoPath,
			expectBody: cloudDockerGroupRequestBody,
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetDockerGroupRepository(context.Background(), "example-docker-group")
				if err != nil {
					return err
				}
				_, err = s.UpdateDockerGroupRepository(context.Background(), "example-docker-group", dockerGroupRequestFromApi(repo))
				return err
			},
		},
		{
			name:       "hosted",
			body:       cloudDockerHostedBody,
			repoPath:   cloudDockerHostedRepoPath,
			expectBody: cloudDockerHostedRequestBody,
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetDockerHostedRepository(context.Background(), "example-docker-hosted")
				if err != nil {
					return err
				}
				_, err = s.UpdateDockerHostedRepository(context.Background(), "example-docker-hosted", dockerHostedRequestFromApi(repo))
				return err
			},
		},
		{
			name:       "proxy",
			body:       cloudDockerProxyBody,
			repoPath:   cloudDockerProxyRepoPath,
			expectBody: cloudDockerProxyRequestBody,
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, firewallMode, _, err := s.GetDockerProxyRepository(context.Background(), "example-docker-proxy")
				if err != nil {
					return err
				}
				_, err = s.UpdateDockerProxyRepository(context.Background(), "example-docker-proxy", dockerProxyRequestFromApi(repo), firewallMode)
				return err
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudRepositoryTestService(t, func(r cloudRequest) (int, string) {
				if r.Method == http.MethodGet {
					return http.StatusOK, tc.body
				}
				return http.StatusNoContent, ""
			})

			require.NoError(t, tc.roundTrip(service))

			received := fake.received()
			require.Len(t, received, 2)
			assert.Equal(t, http.MethodPut, received[1].Method)
			assert.Equal(t, tc.repoPath, received[1].Path)
			assert.JSONEq(t, tc.expectBody, received[1].Body)
		})
	}
}

// TestRepositoryManagementServiceCloudDockerProxyFieldsWithoutV382Equivalent reads a Docker proxy
// that has dockerProxy.ecrAuth and dockerProxy.layerDownloadTimeoutMinutes, which the V382 types
// do not have: the read succeeds without them, and writing the repository back sends neither.
func TestRepositoryManagementServiceCloudDockerProxyFieldsWithoutV382Equivalent(t *testing.T) {
	var body map[string]any
	require.NoError(t, json.Unmarshal([]byte(cloudDockerProxyBody), &body))
	dockerProxy := body["dockerProxy"].(map[string]any)
	dockerProxy["ecrAuth"] = map[string]any{"enabled": true, "awsRegion": "us-east-1", "registryId": "123456789012"}
	dockerProxy["layerDownloadTimeoutMinutes"] = 10
	response, err := json.Marshal(body)
	require.NoError(t, err)

	service, fake := newCloudRepositoryTestService(t, func(r cloudRequest) (int, string) {
		if r.Method == http.MethodGet {
			return http.StatusOK, string(response)
		}
		return http.StatusNoContent, ""
	})

	repo, firewallMode, _, err := service.GetDockerProxyRepository(context.Background(), "example-docker-proxy")
	require.NoError(t, err)
	assert.Equal(t, DOCKER_PROXY_INDEX_TYPE_HUB, *repo.DockerProxy.IndexType)
	_, err = service.UpdateDockerProxyRepository(context.Background(), "example-docker-proxy", dockerProxyRequestFromApi(repo), firewallMode)
	require.NoError(t, err)

	received := fake.received()
	require.Len(t, received, 2)
	assert.JSONEq(t, cloudDockerProxyRequestBody, received[1].Body)
}
