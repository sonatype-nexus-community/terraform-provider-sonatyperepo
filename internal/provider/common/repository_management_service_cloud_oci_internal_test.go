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
	cloudOciGroupPath      = "/service/rest/v1/repositories/oci/group"
	cloudOciGroupRepoPath  = cloudOciGroupPath + "/example-oci-group"
	cloudOciHostedPath     = "/service/rest/v1/repositories/oci/hosted"
	cloudOciHostedRepoPath = cloudOciHostedPath + "/example-oci-hosted"
	cloudOciProxyPath      = "/service/rest/v1/repositories/oci/proxy"
	cloudOciProxyRepoPath  = cloudOciProxyPath + "/example-oci-proxy"
)

// OCI repositories shaped like Sonatype Nexus Repository Cloud responses: storage has no blobStoreName
// (and, for group and proxy, no writePolicy). Unlike Docker, oci keeps forceBasicAuth.
const (
	cloudOciGroupBody = `{
  "name" : "example-oci-group",
  "format" : "oci",
  "type" : "group",
  "url" : "https://nexus.example.com/repository/example-oci-group",
  "online" : true,
  "storage" : {
    "strictContentTypeValidation" : true
  },
  "group" : {
    "memberNames" : [ "example-oci-hosted", "example-oci-proxy" ],
    "writableMember" : "example-oci-hosted"
  },
  "oci" : {
    "forceBasicAuth" : true,
    "v1Enabled" : false,
    "httpPort" : 8085,
    "pathEnabled" : true
  },
  "cosign" : {
    "enforcement" : "NONE"
  }
}`

	cloudOciHostedBody = `{
  "name" : "example-oci-hosted",
  "format" : "oci",
  "type" : "hosted",
  "url" : "https://nexus.example.com/repository/example-oci-hosted",
  "online" : true,
  "storage" : {
    "strictContentTypeValidation" : true,
    "writePolicy" : "ALLOW_ONCE",
    "latestPolicy" : false
  },
  "cleanup" : null,
  "component" : {
    "proprietaryComponents" : true
  },
  "oci" : {
    "forceBasicAuth" : false,
    "v1Enabled" : true,
    "httpsPort" : 8086,
    "subdomain" : "example-oci-hosted",
    "pathEnabled" : false
  },
  "cosign" : {
    "enforcement" : "NONE"
  }
}`

	cloudOciProxyBody = `{
  "name" : "example-oci-proxy",
  "format" : "oci",
  "type" : "proxy",
  "url" : "https://nexus.example.com/repository/example-oci-proxy",
  "online" : true,
  "storage" : {
    "strictContentTypeValidation" : true
  },
  "cleanup" : {
    "policyNames" : [ "example-cleanup" ]
  },
  "proxy" : {
    "remoteUrl" : "https://ghcr.io",
    "contentMaxAge" : 1440,
    "metadataMaxAge" : 60,
    "preserveEncodedCharacters" : false
  },
  "negativeCache" : {
    "enabled" : false,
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
  "routingRuleName" : "example-routing-rule",
  "replication" : {
    "preemptivePullEnabled" : true,
    "assetPathRegex" : "^/v2/.*"
  },
  "oci" : {
    "forceBasicAuth" : true,
    "v1Enabled" : false,
    "pathEnabled" : true,
    "subdomain" : null
  },
  "ociProxy" : {
    "indexType" : "REGISTRY",
    "cacheForeignLayers" : true,
    "foreignLayerUrlWhitelist" : [ ".*" ]
  },
  "cosign" : {
    "enforcement" : "KEYLESS",
    "identityRegex" : "^https://github.com/example/.*$",
    "issuerRegex" : "^https://token.actions.githubusercontent.com$"
  },
  "firewall" : {
    "mode" : "QUARANTINE"
  }
}`
)

// What the provider sends to Sonatype Nexus Repository Cloud, both for the requests the oci*FromState
// functions build and for the bodies above read back: no blobStoreName, no group or proxy
// writePolicy and no preemptive, with the routing rule as both routingRule and routingRuleName.
const (
	cloudOciGroupRequestBody = `{
		"name": "example-oci-group",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["example-oci-hosted", "example-oci-proxy"], "writableMember": "example-oci-hosted"},
		"oci": {"forceBasicAuth": true, "v1Enabled": false, "httpPort": 8085, "pathEnabled": true},
		"cosign": {"enforcement": "NONE"}
	}`

	cloudOciHostedRequestBody = `{
		"name": "example-oci-hosted",
		"online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE", "latestPolicy": false},
		"component": {"proprietaryComponents": true},
		"oci": {"forceBasicAuth": false, "v1Enabled": true, "httpsPort": 8086, "subdomain": "example-oci-hosted", "pathEnabled": false},
		"cosign": {"enforcement": "NONE"}
	}`

	cloudOciProxyRequestBody = `{
		"name": "example-oci-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"cleanup": {"policyNames": ["example-cleanup"]},
		"proxy": {"remoteUrl": "https://ghcr.io", "contentMaxAge": 1440, "metadataMaxAge": 60, "preserveEncodedCharacters": false},
		"negativeCache": {"enabled": false, "timeToLive": 1440},
		"httpClient": {"blocked": false, "autoBlock": true, "authentication": {"type": "username", "username": "example-user"}},
		"routingRule": "example-routing-rule",
		"routingRuleName": "example-routing-rule",
		"replication": {"preemptivePullEnabled": true, "assetPathRegex": "^/v2/.*"},
		"oci": {"forceBasicAuth": true, "v1Enabled": false, "pathEnabled": true},
		"ociProxy": {"indexType": "REGISTRY", "cacheForeignLayers": true, "foreignLayerUrlWhitelist": [".*"]},
		"cosign": {
			"enforcement": "KEYLESS",
			"identityRegex": "^https://github.com/example/.*$",
			"issuerRegex": "^https://token.actions.githubusercontent.com$"
		},
		"firewall": {"mode": "QUARANTINE"}
	}`
)

// ociGroupFromState is an OCI group request with a blob store name and a storage write policy
// set, neither of which Cloud takes.
func ociGroupFromState() OciGroupRepositoryApiRequest {
	return OciGroupRepositoryApiRequest{
		Name:   "example-oci-group",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Group: sonatyperepoV382.GroupDeployAttributes{
			MemberNames:    []string{"example-oci-hosted", "example-oci-proxy"},
			WritableMember: StringPointer("example-oci-hosted"),
		},
		Oci: OciAttributes{
			ForceBasicAuth: true,
			HttpPort:       sonatyperepoV382.PtrInt32(8085),
			PathEnabled:    sonatyperepoV382.PtrBool(true),
			V1Enabled:      false,
		},
		Cosign: &OciCosignConfiguration{Enforcement: OCI_COSIGN_ENFORCEMENT_NONE},
	}
}

// ociHostedFromState is an OCI hosted request with a blob store name set, which Cloud does not
// take.
func ociHostedFromState() OciHostedRepositoryApiRequest {
	return OciHostedRepositoryApiRequest{
		Name:   "example-oci-hosted",
		Online: true,
		Storage: sonatyperepoV382.DockerHostedStorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			LatestPolicy:                sonatyperepoV382.PtrBool(false),
			StrictContentTypeValidation: true,
			WritePolicy:                 "ALLOW_ONCE",
		},
		Component: &sonatyperepoV382.ComponentAttributes{ProprietaryComponents: sonatyperepoV382.PtrBool(true)},
		Oci: OciAttributes{
			ForceBasicAuth: false,
			HttpsPort:      sonatyperepoV382.PtrInt32(8086),
			PathEnabled:    sonatyperepoV382.PtrBool(false),
			Subdomain:      StringPointer("example-oci-hosted"),
			V1Enabled:      true,
		},
		Cosign: &OciCosignConfiguration{Enforcement: OCI_COSIGN_ENFORCEMENT_NONE},
	}
}

// ociProxyFromState is an OCI proxy request with a blob store name, a storage write policy and
// preemptive authentication set, none of which Cloud takes.
func ociProxyFromState() OciProxyRepositoryApiRequest {
	return OciProxyRepositoryApiRequest{
		Name:   "example-oci-proxy",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Cleanup: &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{"example-cleanup"}},
		Proxy: sonatyperepoV382.ProxyAttributes{
			ContentMaxAge:             1440,
			MetadataMaxAge:            60,
			PreserveEncodedCharacters: sonatyperepoV382.PtrBool(false),
			RemoteUrl:                 StringPointer("https://ghcr.io"),
		},
		NegativeCache: sonatyperepoV382.NegativeCacheAttributes{Enabled: false, TimeToLive: 1440},
		HttpClient: sonatyperepoV382.HttpClientAttributes{
			AutoBlock: sonatyperepoV382.PtrBool(true),
			Blocked:   sonatyperepoV382.PtrBool(false),
			Authentication: &sonatyperepoV382.HttpClientConnectionAuthenticationAttributes{
				Preemptive: sonatyperepoV382.PtrBool(true),
				Type:       StringPointer("username"),
				Username:   StringPointer("example-user"),
			},
		},
		Replication: &sonatyperepoV382.ReplicationAttributes{
			AssetPathRegex:        StringPointer("^/v2/.*"),
			PreemptivePullEnabled: true,
		},
		RoutingRule: StringPointer("example-routing-rule"),
		Oci: OciAttributes{
			ForceBasicAuth: true,
			PathEnabled:    sonatyperepoV382.PtrBool(true),
			V1Enabled:      false,
		},
		OciProxy: &OciProxyAttributes{
			CacheForeignLayers:       sonatyperepoV382.PtrBool(true),
			ForeignLayerUrlWhitelist: []string{".*"},
			IndexType:                StringPointer(OCI_PROXY_INDEX_TYPE_REGISTRY),
		},
		Cosign: &OciCosignConfiguration{
			Enforcement:   OCI_COSIGN_ENFORCEMENT_KEYLESS,
			IdentityRegex: StringPointer("^https://github.com/example/.*$"),
			IssuerRegex:   StringPointer("^https://token.actions.githubusercontent.com$"),
		},
	}
}

// ociGroupRequestFromApi builds the request the model layer would send for repo, keeping the
// Cloud read's blob store name, as a null blob_store_name in state would.
func ociGroupRequestFromApi(repo *OciGroupApiRepository) OciGroupRepositoryApiRequest {
	return OciGroupRepositoryApiRequest{
		Name:    *repo.Name,
		Online:  repo.Online,
		Storage: repo.Storage,
		Group:   repo.Group,
		Oci:     repo.Oci,
		Cosign:  repo.Cosign,
	}
}

// ociHostedRequestFromApi builds the request the model layer would send for repo, keeping the
// Cloud read's blob store name, as a null blob_store_name in state would.
func ociHostedRequestFromApi(repo *OciHostedApiRepository) OciHostedRepositoryApiRequest {
	return OciHostedRepositoryApiRequest{
		Name:      *repo.Name,
		Online:    repo.Online,
		Storage:   repo.Storage,
		Cleanup:   repo.Cleanup,
		Component: repo.Component,
		Oci:       repo.Oci,
		Cosign:    repo.Cosign,
	}
}

// ociProxyRequestFromApi builds the request the model layer would send for repo, keeping the
// Cloud read's blob store name, as a null blob_store_name in state would.
func ociProxyRequestFromApi(repo *OciProxyApiRepository) OciProxyRepositoryApiRequest {
	return OciProxyRepositoryApiRequest{
		Name:          *repo.Name,
		Online:        repo.Online,
		Storage:       repo.Storage,
		Cleanup:       repo.Cleanup,
		Proxy:         repo.Proxy,
		NegativeCache: repo.NegativeCache,
		HttpClient:    repo.HttpClient,
		Replication:   repo.Replication,
		RoutingRule:   repo.RoutingRuleName,
		Oci:           repo.Oci,
		OciProxy:      repo.OciProxy,
		Cosign:        repo.Cosign,
	}
}

// TestCloudOciBodiesNeedCloudReadBridge pins the problem cloudReadBridge solves for OCI: the
// local OCI types, built from V382 storage types, reject each Cloud OCI body because it has no
// storage.blobStoreName, while the Cloud client decodes it and cloudReadBridge converts it.
func TestCloudOciBodiesNeedCloudReadBridge(t *testing.T) {
	tests := []struct {
		name  string
		body  string
		local func() any
		cloud func() any
	}{
		{
			name:  "group",
			body:  cloudOciGroupBody,
			local: func() any { return &OciGroupApiRepository{} },
			cloud: func() any { return &sonatyperepoCloud.OciGroupApiRepository{} },
		},
		{
			name:  "hosted",
			body:  cloudOciHostedBody,
			local: func() any { return &OciHostedApiRepository{} },
			cloud: func() any { return &sonatyperepoCloud.OciHostedApiRepository{} },
		},
		{
			name:  "proxy",
			body:  cloudOciProxyBody,
			local: func() any { return &OciProxyApiRepository{} },
			cloud: func() any { return &sonatyperepoCloud.OciProxyApiRepository{} },
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := json.Unmarshal([]byte(tc.body), tc.local())
			require.Error(t, err)
			assert.Contains(t, err.Error(), "no value given for required property blobStoreName")

			cloud := tc.cloud()
			require.NoError(t, json.Unmarshal([]byte(tc.body), cloud), "the Cloud client must decode its own body")
			require.NoError(t, cloudReadBridge(cloud, tc.local()))
		})
	}
}

func TestRepositoryManagementServiceCloudGetOciGroupRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudOciGroupBody
	})

	repo, httpResponse, err := service.GetOciGroupRepository(context.Background(), "example-oci-group")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-oci-group", *repo.Name)
	assert.Equal(t, "oci", *repo.Format)
	assert.Equal(t, "group", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-oci-group", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	assert.Equal(t, []string{"example-oci-hosted", "example-oci-proxy"}, repo.Group.MemberNames)
	assert.Equal(t, "example-oci-hosted", *repo.Group.WritableMember)
	assert.True(t, repo.Oci.ForceBasicAuth)
	assert.False(t, repo.Oci.V1Enabled)
	assert.Equal(t, int32(8085), *repo.Oci.HttpPort)
	assert.Nil(t, repo.Oci.HttpsPort)
	assert.True(t, *repo.Oci.PathEnabled)
	assert.Nil(t, repo.Oci.Subdomain)
	require.NotNil(t, repo.Cosign)
	assert.Equal(t, OCI_COSIGN_ENFORCEMENT_NONE, repo.Cosign.Enforcement)
	assert.Nil(t, repo.Cosign.IdentityRegex)
	assert.Nil(t, repo.Cosign.IssuerRegex)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudOciGroupRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetOciHostedRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudOciHostedBody
	})

	repo, httpResponse, err := service.GetOciHostedRepository(context.Background(), "example-oci-hosted")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-oci-hosted", *repo.Name)
	assert.Equal(t, "oci", *repo.Format)
	assert.Equal(t, "hosted", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-oci-hosted", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Equal(t, "ALLOW_ONCE", repo.Storage.WritePolicy)
	assert.False(t, *repo.Storage.LatestPolicy)
	assert.Nil(t, repo.Cleanup, "a null cleanup stays nil")
	require.NotNil(t, repo.Component)
	assert.True(t, *repo.Component.ProprietaryComponents)
	assert.False(t, repo.Oci.ForceBasicAuth)
	assert.True(t, repo.Oci.V1Enabled)
	assert.Nil(t, repo.Oci.HttpPort)
	assert.Equal(t, int32(8086), *repo.Oci.HttpsPort)
	assert.False(t, *repo.Oci.PathEnabled)
	assert.Equal(t, "example-oci-hosted", *repo.Oci.Subdomain)
	require.NotNil(t, repo.Cosign)
	assert.Equal(t, OCI_COSIGN_ENFORCEMENT_NONE, repo.Cosign.Enforcement)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudOciHostedRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetOciProxyRepository(t *testing.T) {
	service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudOciProxyBody
	})

	repo, firewallMode, httpResponse, err := service.GetOciProxyRepository(context.Background(), "example-oci-proxy")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, repo)
	assert.Equal(t, "example-oci-proxy", *repo.Name)
	assert.Equal(t, "oci", *repo.Format)
	assert.Equal(t, "proxy", *repo.Type)
	assert.Equal(t, "https://nexus.example.com/repository/example-oci-proxy", *repo.Url)
	assert.True(t, repo.Online)
	assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
	assert.True(t, repo.Storage.StrictContentTypeValidation)
	assert.Nil(t, repo.Storage.WritePolicy)
	require.NotNil(t, repo.Cleanup)
	assert.Equal(t, []string{"example-cleanup"}, repo.Cleanup.PolicyNames)
	assert.Equal(t, "https://ghcr.io", *repo.Proxy.RemoteUrl)
	assert.Equal(t, int32(1440), repo.Proxy.ContentMaxAge)
	assert.Equal(t, int32(60), repo.Proxy.MetadataMaxAge)
	assert.False(t, *repo.Proxy.PreserveEncodedCharacters)
	assert.False(t, repo.NegativeCache.Enabled)
	assert.Equal(t, int32(1440), repo.NegativeCache.TimeToLive)
	assert.False(t, *repo.HttpClient.Blocked)
	assert.True(t, *repo.HttpClient.AutoBlock)
	assert.Nil(t, repo.HttpClient.Connection)
	require.NotNil(t, repo.HttpClient.Authentication)
	assert.Equal(t, "username", *repo.HttpClient.Authentication.Type)
	assert.Equal(t, "example-user", *repo.HttpClient.Authentication.Username)
	assert.Nil(t, repo.HttpClient.Authentication.Preemptive, "Cloud has no preemptive")
	assert.Equal(t, "example-routing-rule", *repo.RoutingRuleName)
	require.NotNil(t, repo.Replication)
	assert.True(t, repo.Replication.PreemptivePullEnabled)
	assert.Equal(t, "^/v2/.*", *repo.Replication.AssetPathRegex)
	assert.True(t, repo.Oci.ForceBasicAuth)
	assert.False(t, repo.Oci.V1Enabled)
	assert.True(t, *repo.Oci.PathEnabled)
	assert.Nil(t, repo.Oci.Subdomain, "a null subdomain stays nil")
	require.NotNil(t, repo.OciProxy)
	assert.Equal(t, OCI_PROXY_INDEX_TYPE_REGISTRY, *repo.OciProxy.IndexType)
	assert.Nil(t, repo.OciProxy.IndexUrl)
	assert.True(t, *repo.OciProxy.CacheForeignLayers)
	assert.Equal(t, []string{".*"}, repo.OciProxy.ForeignLayerUrlWhitelist)
	require.NotNil(t, repo.Cosign)
	assert.Equal(t, OCI_COSIGN_ENFORCEMENT_KEYLESS, repo.Cosign.Enforcement)
	assert.Equal(t, "^https://github.com/example/.*$", *repo.Cosign.IdentityRegex)
	assert.Equal(t, "^https://token.actions.githubusercontent.com$", *repo.Cosign.IssuerRegex)
	require.NotNil(t, firewallMode)
	assert.Equal(t, FirewallModeQuarantine, *firewallMode)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudOciProxyRepoPath}}, fake.received())
}

func TestRepositoryManagementServiceCloudGetOciProxyRepositoryFirewallMode(t *testing.T) {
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
			require.NoError(t, json.Unmarshal([]byte(cloudOciProxyBody), &body))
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

			repo, firewallMode, _, err := service.GetOciProxyRepository(context.Background(), "example-oci-proxy")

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

func TestRepositoryManagementServiceCloudGetOciRepositoryErrors(t *testing.T) {
	gets := []struct {
		name string
		get  func(s *repositoryManagementServiceCloud) (bool, *http.Response, error)
	}{
		{
			name: "group",
			get: func(s *repositoryManagementServiceCloud) (bool, *http.Response, error) {
				repo, httpResponse, err := s.GetOciGroupRepository(context.Background(), "example-oci-group")
				return repo != nil, httpResponse, err
			},
		},
		{
			name: "hosted",
			get: func(s *repositoryManagementServiceCloud) (bool, *http.Response, error) {
				repo, httpResponse, err := s.GetOciHostedRepository(context.Background(), "example-oci-hosted")
				return repo != nil, httpResponse, err
			},
		},
		{
			name: "proxy",
			get: func(s *repositoryManagementServiceCloud) (bool, *http.Response, error) {
				repo, firewallMode, httpResponse, err := s.GetOciProxyRepository(context.Background(), "example-oci-proxy")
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

func TestRepositoryManagementServiceCloudOciWrites(t *testing.T) {
	firewallMode := FirewallModeQuarantine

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
				return s.CreateOciGroupRepository(context.Background(), ociGroupFromState())
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudOciGroupPath,
			expectBody:   cloudOciGroupRequestBody,
		},
		{
			name:   "update group",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateOciGroupRepository(context.Background(), "example-oci-group", ociGroupFromState())
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudOciGroupRepoPath,
			expectBody:   cloudOciGroupRequestBody,
		},
		{
			name:   "create hosted",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateOciHostedRepository(context.Background(), ociHostedFromState())
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudOciHostedPath,
			expectBody:   cloudOciHostedRequestBody,
		},
		{
			name:   "update hosted",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateOciHostedRepository(context.Background(), "example-oci-hosted", ociHostedFromState())
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudOciHostedRepoPath,
			expectBody:   cloudOciHostedRequestBody,
		},
		{
			name:   "create proxy",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateOciProxyRepository(context.Background(), ociProxyFromState(), &firewallMode)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudOciProxyPath,
			expectBody:   cloudOciProxyRequestBody,
		},
		{
			name:   "update proxy",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateOciProxyRepository(context.Background(), "example-oci-proxy", ociProxyFromState(), &firewallMode)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudOciProxyRepoPath,
			expectBody:   cloudOciProxyRequestBody,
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

// TestRepositoryManagementServiceCloudOciCosignWrites checks that each cosign setting, including
// OCI proxy enforcement, reaches Cloud as set, and that no cosign is sent when none is set.
func TestRepositoryManagementServiceCloudOciCosignWrites(t *testing.T) {
	cosigns := []struct {
		name     string
		cosign   *OciCosignConfiguration
		expected string // the cosign object sent, or "" if none is sent
	}{
		{"no cosign", nil, ""},
		{"enforcement none", &OciCosignConfiguration{Enforcement: OCI_COSIGN_ENFORCEMENT_NONE}, `{"enforcement":"NONE"}`},
		{"enforcement keyless", &OciCosignConfiguration{
			Enforcement:   OCI_COSIGN_ENFORCEMENT_KEYLESS,
			IdentityRegex: StringPointer("^example-identity$"),
			IssuerRegex:   StringPointer("^example-issuer$"),
		}, `{"enforcement":"KEYLESS","identityRegex":"^example-identity$","issuerRegex":"^example-issuer$"}`},
	}
	writes := []struct {
		name  string
		write func(s *repositoryManagementServiceCloud, cosign *OciCosignConfiguration) (*http.Response, error)
	}{
		{"create group", func(s *repositoryManagementServiceCloud, cosign *OciCosignConfiguration) (*http.Response, error) {
			body := ociGroupFromState()
			body.Cosign = cosign
			return s.CreateOciGroupRepository(context.Background(), body)
		}},
		{"update group", func(s *repositoryManagementServiceCloud, cosign *OciCosignConfiguration) (*http.Response, error) {
			body := ociGroupFromState()
			body.Cosign = cosign
			return s.UpdateOciGroupRepository(context.Background(), "example-oci-group", body)
		}},
		{"create hosted", func(s *repositoryManagementServiceCloud, cosign *OciCosignConfiguration) (*http.Response, error) {
			body := ociHostedFromState()
			body.Cosign = cosign
			return s.CreateOciHostedRepository(context.Background(), body)
		}},
		{"update hosted", func(s *repositoryManagementServiceCloud, cosign *OciCosignConfiguration) (*http.Response, error) {
			body := ociHostedFromState()
			body.Cosign = cosign
			return s.UpdateOciHostedRepository(context.Background(), "example-oci-hosted", body)
		}},
		{"create proxy", func(s *repositoryManagementServiceCloud, cosign *OciCosignConfiguration) (*http.Response, error) {
			body := ociProxyFromState()
			body.Cosign = cosign
			return s.CreateOciProxyRepository(context.Background(), body, nil)
		}},
		{"update proxy", func(s *repositoryManagementServiceCloud, cosign *OciCosignConfiguration) (*http.Response, error) {
			body := ociProxyFromState()
			body.Cosign = cosign
			return s.UpdateOciProxyRepository(context.Background(), "example-oci-proxy", body, nil)
		}},
	}

	for _, w := range writes {
		for _, c := range cosigns {
			t.Run(w.name+" "+c.name, func(t *testing.T) {
				service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
					return http.StatusNoContent, ""
				})

				_, err := w.write(service, c.cosign)

				require.NoError(t, err)
				received := fake.received()
				require.Len(t, received, 1)
				var sent map[string]json.RawMessage
				require.NoError(t, json.Unmarshal([]byte(received[0].Body), &sent))
				cosign, ok := sent["cosign"]
				if c.expected == "" {
					assert.False(t, ok, "no cosign is sent when none is set")
				} else {
					require.True(t, ok)
					assert.JSONEq(t, c.expected, string(cosign))
				}
			})
		}
	}
}

func TestRepositoryManagementServiceCloudOciProxyWriteFirewallMode(t *testing.T) {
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
			return s.CreateOciProxyRepository(context.Background(), ociProxyFromState(), firewallMode)
		}},
		{"update", func(s *repositoryManagementServiceCloud, firewallMode *FirewallMode) (*http.Response, error) {
			return s.UpdateOciProxyRepository(context.Background(), "example-oci-proxy", ociProxyFromState(), firewallMode)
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

func TestRepositoryManagementServiceCloudOciWriteErrors(t *testing.T) {
	withoutMembers := ociGroupFromState()
	withoutMembers.Group.MemberNames = nil

	// expectMemberNames, when set, is the group.memberNames the request must carry.
	tests := []struct {
		name              string
		write             func(s *repositoryManagementServiceCloud) (*http.Response, error)
		expectMemberNames string
	}{
		{"create group rejected by the server", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateOciGroupRepository(context.Background(), ociGroupFromState())
		}, ""},
		{"update group rejected by the server", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateOciGroupRepository(context.Background(), "example-oci-group", ociGroupFromState())
		}, ""},
		{"create hosted rejected by the server", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateOciHostedRepository(context.Background(), ociHostedFromState())
		}, ""},
		{"update hosted rejected by the server", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateOciHostedRepository(context.Background(), "example-oci-hosted", ociHostedFromState())
		}, ""},
		{"create proxy rejected by the server", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateOciProxyRepository(context.Background(), ociProxyFromState(), nil)
		}, ""},
		{"update proxy rejected by the server", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateOciProxyRepository(context.Background(), "example-oci-proxy", ociProxyFromState(), nil)
		}, ""},
		{"create group without member names", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.CreateOciGroupRepository(context.Background(), withoutMembers)
		}, `[]`},
		{"update group without member names", func(s *repositoryManagementServiceCloud) (*http.Response, error) {
			return s.UpdateOciGroupRepository(context.Background(), "example-oci-group", withoutMembers)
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

// TestRepositoryManagementServiceCloudOciRoundTrip reads each Cloud-shaped OCI repository and
// writes it straight back, as an apply with no changes does: what is sent must match what Cloud
// returned, with no blob store name or write policy added along the way.
func TestRepositoryManagementServiceCloudOciRoundTrip(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		repoPath   string
		expectBody string
		roundTrip  func(s *repositoryManagementServiceCloud) error
	}{
		{
			name:       "group",
			body:       cloudOciGroupBody,
			repoPath:   cloudOciGroupRepoPath,
			expectBody: cloudOciGroupRequestBody,
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetOciGroupRepository(context.Background(), "example-oci-group")
				if err != nil {
					return err
				}
				_, err = s.UpdateOciGroupRepository(context.Background(), "example-oci-group", ociGroupRequestFromApi(repo))
				return err
			},
		},
		{
			name:       "hosted",
			body:       cloudOciHostedBody,
			repoPath:   cloudOciHostedRepoPath,
			expectBody: cloudOciHostedRequestBody,
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetOciHostedRepository(context.Background(), "example-oci-hosted")
				if err != nil {
					return err
				}
				_, err = s.UpdateOciHostedRepository(context.Background(), "example-oci-hosted", ociHostedRequestFromApi(repo))
				return err
			},
		},
		{
			name:       "proxy",
			body:       cloudOciProxyBody,
			repoPath:   cloudOciProxyRepoPath,
			expectBody: cloudOciProxyRequestBody,
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, firewallMode, _, err := s.GetOciProxyRepository(context.Background(), "example-oci-proxy")
				if err != nil {
					return err
				}
				_, err = s.UpdateOciProxyRepository(context.Background(), "example-oci-proxy", ociProxyRequestFromApi(repo), firewallMode)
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
