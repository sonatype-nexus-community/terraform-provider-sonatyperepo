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
	cloudRawGroupPath      = "/service/rest/v1/repositories/raw/group"
	cloudRawGroupRepoPath  = cloudRawGroupPath + "/example-group"
	cloudRawHostedPath     = "/service/rest/v1/repositories/raw/hosted"
	cloudRawHostedRepoPath = cloudRawHostedPath + "/example-hosted"
	cloudRawProxyPath      = "/service/rest/v1/repositories/raw/proxy"
	cloudRawProxyRepoPath  = cloudRawProxyPath + "/example-proxy"

	// Raw repositories as Sonatype Nexus Repository Cloud returns them: no storage.blobStoreName and an
	// empty raw object. The raw object is optional in Cloud's API: see the "without raw" cases.
	cloudRawGroupBody = `{
	  "name" : "example-group", "format" : "raw", "type" : "group",
	  "url" : "https://nexus.example.com/repository/example-group", "online" : true,
	  "storage" : {"strictContentTypeValidation" : false},
	  "group" : {"memberNames" : ["example-hosted"]},
	  "raw" : { }
	}`
	cloudRawHostedBody = `{
	  "name" : "example-hosted", "format" : "raw", "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/example-hosted", "online" : true,
	  "storage" : {"strictContentTypeValidation" : false, "writePolicy" : "ALLOW"},
	  "component" : {"proprietaryComponents" : false},
	  "raw" : { }
	}`
	cloudRawProxyBody = `{
	  "name" : "example-proxy", "format" : "raw", "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-proxy", "online" : true,
	  "storage" : {"strictContentTypeValidation" : false},
	  "proxy" : {"remoteUrl" : "https://downloads.example.com/", "contentMaxAge" : 1440, "metadataMaxAge" : 1440},
	  "negativeCache" : {"enabled" : true, "timeToLive" : 1440},
	  "httpClient" : {"blocked" : false, "autoBlock" : true},
	  "routingRuleName" : "example-rule",
	  "firewall" : {"mode" : "AUDIT"},
	  "raw" : { }
	}`

	// Raw requests as the model layer builds them, with every V382 raw attribute set, none of
	// which Cloud's API declares.
	v382RawGroupRequest = `{
		"name": "example-group", "online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": false},
		"group": {"memberNames": ["example-hosted"]},
		"raw": {"contentDisposition": "ATTACHMENT"}
	}`
	v382RawHostedRequest = `{
		"name": "example-hosted", "online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": false, "writePolicy": "ALLOW"},
		"component": {"proprietaryComponents": false},
		"raw": {"contentDisposition": "INLINE"}
	}`
	v382RawProxyRequest = `{
		"name": "example-proxy", "online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": false},
		"proxy": {"remoteUrl": "https://downloads.example.com/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"blocked": false, "autoBlock": true, "authentication": {"type": "username", "username": "example-user", "password": "example-password", "preemptive": true}},
		"routingRule": "example-rule",
		"raw": {"contentDisposition": "ATTACHMENT", "forwardQueryParameters": true, "excludedQueryParameters": ["token"]}
	}`

	// What the provider sends to Sonatype Nexus Repository Cloud for the requests above: an empty raw
	// object, and no blob store name, preemptive or routingRule.
	cloudRawGroupRequestBody = `{
		"name": "example-group", "online": true,
		"storage": {"strictContentTypeValidation": false},
		"group": {"memberNames": ["example-hosted"]},
		"raw": {}
	}`
	cloudRawHostedRequestBody = `{
		"name": "example-hosted", "online": true,
		"storage": {"strictContentTypeValidation": false, "writePolicy": "ALLOW"},
		"component": {"proprietaryComponents": false},
		"raw": {}
	}`
	cloudRawProxyRequestBody = `{
		"name": "example-proxy", "online": true,
		"storage": {"strictContentTypeValidation": false},
		"proxy": {"remoteUrl": "https://downloads.example.com/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"blocked": false, "autoBlock": true, "authentication": {"type": "username", "username": "example-user", "password": "example-password"}},
		"routingRuleName": "example-rule",
		"raw": {}
	}`
)

// withCloudRaw returns body, a Cloud raw repository in JSON, with raw set to raw, or with no raw
// key at all when raw is nil.
func withCloudRaw(t *testing.T, body string, raw map[string]any) string {
	t.Helper()
	var obj map[string]any
	require.NoError(t, json.Unmarshal([]byte(body), &obj))
	if raw == nil {
		delete(obj, "raw")
	} else {
		obj["raw"] = raw
	}
	b, err := json.Marshal(obj)
	require.NoError(t, err)
	return string(b)
}

// TestCloudRawBodyWithoutRawNeedsAdapter pins why the Raw Get methods fill in a missing raw before
// bridging: Cloud's API lets a raw repository leave raw out, which the V382 types reject.
func TestCloudRawBodyWithoutRawNeedsAdapter(t *testing.T) {
	var cloud sonatyperepoCloud.RawHostedApiRepository
	require.NoError(t, json.Unmarshal([]byte(withCloudRaw(t, cloudRawHostedBody, nil)), &cloud), "the Cloud client must decode its own body")

	var bridged sonatyperepoV382.RawHostedApiRepository
	err := cloudReadBridge(cloud, &bridged)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no value given for required property raw")
}

func TestRepositoryManagementServiceCloudRawReads(t *testing.T) {
	// Attributes a response might carry in raw, although Cloud's API declares none. A read decodes
	// them, as it would any other attribute Cloud's API does not declare.
	undeclared := map[string]any{"contentDisposition": "INLINE", "forwardQueryParameters": true, "excludedQueryParameters": []string{"token"}}
	undeclaredRaw := sonatyperepoV382.RawAttributes{
		ContentDisposition:      StringPointer("INLINE"),
		ForwardQueryParameters:  sonatyperepoV382.PtrBool(true),
		ExcludedQueryParameters: []string{"token"},
	}

	readGroup := func(expectRaw sonatyperepoV382.RawAttributes) func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
		return func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
			repo, httpResponse, err := s.GetRawGroupRepository(context.Background(), "example-group")
			require.NoError(t, err)
			assert.Equal(t, "example-group", repo.Name)
			assert.Equal(t, "raw", repo.Format)
			assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
			assert.Equal(t, []string{"example-hosted"}, repo.Group.MemberNames)
			assert.Equal(t, expectRaw, repo.Raw)
			return httpResponse
		}
	}
	readHosted := func(expectRaw sonatyperepoV382.RawAttributes) func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
		return func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
			repo, httpResponse, err := s.GetRawHostedRepository(context.Background(), "example-hosted")
			require.NoError(t, err)
			assert.Equal(t, "example-hosted", repo.Name)
			assert.Equal(t, "hosted", repo.Type)
			assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
			assert.Equal(t, "ALLOW", repo.Storage.WritePolicy)
			assert.False(t, *repo.Component.ProprietaryComponents)
			assert.Equal(t, expectRaw, repo.Raw)
			return httpResponse
		}
	}
	readProxy := func(expectRaw sonatyperepoV382.RawAttributes) func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
		return func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
			repo, firewallMode, httpResponse, err := s.GetRawProxyRepository(context.Background(), "example-proxy")
			require.NoError(t, err)
			assert.Equal(t, "example-proxy", repo.Name)
			assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
			assert.Equal(t, "https://downloads.example.com/", *repo.Proxy.RemoteUrl)
			assert.Nil(t, repo.HttpClient.Authentication)
			assert.Equal(t, "example-rule", *repo.RoutingRuleName)
			assert.Equal(t, expectRaw, repo.Raw)
			require.NotNil(t, firewallMode)
			assert.Equal(t, FirewallModeAudit, *firewallMode)
			return httpResponse
		}
	}

	testCloudRepositoryReads(t, []cloudRepositoryReadCase{
		{name: "group", body: cloudRawGroupBody, path: cloudRawGroupRepoPath, read: readGroup(sonatyperepoV382.RawAttributes{})},
		{name: "group without raw", body: withCloudRaw(t, cloudRawGroupBody, nil), path: cloudRawGroupRepoPath, read: readGroup(sonatyperepoV382.RawAttributes{})},
		{name: "group with undeclared raw attributes", body: withCloudRaw(t, cloudRawGroupBody, undeclared), path: cloudRawGroupRepoPath, read: readGroup(undeclaredRaw)},
		{name: "hosted", body: cloudRawHostedBody, path: cloudRawHostedRepoPath, read: readHosted(sonatyperepoV382.RawAttributes{})},
		{name: "hosted without raw", body: withCloudRaw(t, cloudRawHostedBody, nil), path: cloudRawHostedRepoPath, read: readHosted(sonatyperepoV382.RawAttributes{})},
		{name: "hosted with undeclared raw attributes", body: withCloudRaw(t, cloudRawHostedBody, undeclared), path: cloudRawHostedRepoPath, read: readHosted(undeclaredRaw)},
		{name: "proxy", body: cloudRawProxyBody, path: cloudRawProxyRepoPath, read: readProxy(sonatyperepoV382.RawAttributes{})},
		{name: "proxy without raw", body: withCloudRaw(t, cloudRawProxyBody, nil), path: cloudRawProxyRepoPath, read: readProxy(sonatyperepoV382.RawAttributes{})},
		{name: "proxy with undeclared raw attributes", body: withCloudRaw(t, cloudRawProxyBody, undeclared), path: cloudRawProxyRepoPath, read: readProxy(undeclaredRaw)},
	})
}

func TestRepositoryManagementServiceCloudRawWrites(t *testing.T) {
	testCloudRepositoryWrites(t, []cloudRepositoryWriteCase{
		{
			name: "create group",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateRawGroupRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.RawGroupRepositoryApiRequest](t, v382RawGroupRequest))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudRawGroupPath,
			expectBody:   cloudRawGroupRequestBody,
		},
		{
			name: "update group",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateRawGroupRepository(context.Background(), "example-group", v382RequestFromJSON[sonatyperepoV382.RawGroupRepositoryApiRequest](t, v382RawGroupRequest))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudRawGroupRepoPath,
			expectBody:   cloudRawGroupRequestBody,
		},
		{
			name: "create hosted",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateRawHostedRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.RawHostedRepositoryApiRequest](t, v382RawHostedRequest))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudRawHostedPath,
			expectBody:   cloudRawHostedRequestBody,
		},
		{
			name: "update hosted",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateRawHostedRepository(context.Background(), "example-hosted", v382RequestFromJSON[sonatyperepoV382.RawHostedRepositoryApiRequest](t, v382RawHostedRequest))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudRawHostedRepoPath,
			expectBody:   cloudRawHostedRequestBody,
		},
		{
			name: "update hosted without raw",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				body := v382RequestFromJSON[sonatyperepoV382.RawHostedRepositoryApiRequest](t, v382RawHostedRequest)
				body.Raw = nil
				return s.UpdateRawHostedRepository(context.Background(), "example-hosted", body)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudRawHostedRepoPath,
			expectBody:   cloudRawHostedRequestBody,
		},
		{
			name: "create proxy",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateRawProxyRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.RawProxyRepositoryApiRequest](t, v382RawProxyRequest), firewallModePointer(FirewallModeQuarantine))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudRawProxyPath,
			expectBody:   withCloudFirewallMode(t, cloudRawProxyRequestBody, FirewallModeQuarantine),
		},
		{
			name: "update proxy",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateRawProxyRepository(context.Background(), "example-proxy", v382RequestFromJSON[sonatyperepoV382.RawProxyRepositoryApiRequest](t, v382RawProxyRequest), nil)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudRawProxyRepoPath,
			expectBody:   cloudRawProxyRequestBody,
		},
	})
}

func TestRepositoryManagementServiceCloudRawReadErrors(t *testing.T) {
	testCloudRepositoryReadErrors(t, []cloudRepositoryReadErrorCase{
		{"group", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetRawGroupRepository(context.Background(), "example-group")
			return repo, nil, httpResponse, err
		}},
		{"hosted", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetRawHostedRepository(context.Background(), "example-hosted")
			return repo, nil, httpResponse, err
		}},
		{"proxy", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			return s.GetRawProxyRepository(context.Background(), "example-proxy")
		}},
	})
}
