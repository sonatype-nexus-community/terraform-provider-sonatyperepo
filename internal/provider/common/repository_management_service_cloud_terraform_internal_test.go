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
	cloudTerraformGroupPath      = "/service/rest/v1/repositories/terraform/group"
	cloudTerraformGroupRepoPath  = cloudTerraformGroupPath + "/example-group"
	cloudTerraformHostedPath     = "/service/rest/v1/repositories/terraform/hosted"
	cloudTerraformHostedRepoPath = cloudTerraformHostedPath + "/example-hosted"
	cloudTerraformProxyPath      = "/service/rest/v1/repositories/terraform/proxy"
	cloudTerraformProxyRepoPath  = cloudTerraformProxyPath + "/example-proxy"

	// Terraform repositories as Sonatype Nexus Repository Cloud returns them: no storage.blobStoreName and
	// no hosted component attributes. The proxy carries firewall.mode, which the interface has no
	// equivalent for on Terraform proxy.
	cloudTerraformGroupBody = `{
	  "name" : "example-group", "format" : "terraform", "type" : "group",
	  "url" : "https://nexus.example.com/repository/example-group", "online" : true,
	  "storage" : {"strictContentTypeValidation" : true},
	  "group" : {"memberNames" : ["example-hosted", "example-proxy"]},
	  "terraform" : {"requireAuthentication" : true}
	}`
	cloudTerraformGroupWithoutTerraformBody = `{
	  "name" : "example-group", "format" : "terraform", "type" : "group",
	  "url" : "https://nexus.example.com/repository/example-group", "online" : true,
	  "storage" : {"strictContentTypeValidation" : true},
	  "group" : {"memberNames" : ["example-hosted", "example-proxy"]}
	}`
	cloudTerraformHostedBody = `{
	  "name" : "example-hosted", "format" : "terraform", "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/example-hosted", "online" : true,
	  "storage" : {"strictContentTypeValidation" : true, "writePolicy" : "ALLOW_ONCE"},
	  "cleanup" : {"policyNames" : ["example-policy"]},
	  "terraformSigning" : {"keypair" : "example-keypair"}
	}`
	cloudTerraformProxyBody = `{
	  "name" : "example-proxy", "format" : "terraform", "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-proxy", "online" : true,
	  "storage" : {"strictContentTypeValidation" : true},
	  "proxy" : {"remoteUrl" : "https://registry.example.com/", "contentMaxAge" : 1440, "metadataMaxAge" : 1440},
	  "negativeCache" : {"enabled" : true, "timeToLive" : 1440},
	  "httpClient" : {"blocked" : false, "autoBlock" : true, "authentication" : {"type" : "username", "username" : "example-user", "preemptive" : true}},
	  "routingRuleName" : "example-rule",
	  "firewall" : {"mode" : "AUDIT"},
	  "terraform" : {"requireAuthentication" : true}
	}`
	cloudTerraformProxyWithoutHttpClientBody = `{
	  "name" : "example-proxy", "format" : "terraform", "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-proxy", "online" : true,
	  "storage" : {"strictContentTypeValidation" : true},
	  "proxy" : {"remoteUrl" : "https://registry.example.com/", "contentMaxAge" : 1440, "metadataMaxAge" : 1440},
	  "negativeCache" : {"enabled" : true, "timeToLive" : 1440}
	}`

	// Terraform requests as the model layer builds them, with the blob store name, a group or
	// proxy write policy, hosted component attributes and the routing rule as routingRule, none of
	// which Cloud takes.
	v382TerraformGroupRequest = `{
		"name": "example-group", "online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": true, "writePolicy": "ALLOW"},
		"group": {"memberNames": ["example-hosted", "example-proxy"]},
		"terraform": {"requireAuthentication": true}
	}`
	v382TerraformHostedRequest = `{
		"name": "example-hosted", "online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
		"cleanup": {"policyNames": ["example-policy"]},
		"component": {"proprietaryComponents": true},
		"terraformSigning": {"keypair": "example-keypair", "passphrase": "example-passphrase"}
	}`
	v382TerraformProxyRequest = `{
		"name": "example-proxy", "online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://registry.example.com/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"blocked": false, "autoBlock": true, "authentication": {"type": "username", "username": "example-user", "password": "example-password", "preemptive": true}},
		"routingRule": "example-rule"
	}`

	// What the provider sends to Sonatype Nexus Repository Cloud for the requests above: preemptive is
	// kept, as Cloud's Terraform proxy supports it, and no firewall or terraform attributes are
	// sent for a proxy.
	cloudTerraformGroupRequestBody = `{
		"name": "example-group", "online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["example-hosted", "example-proxy"]},
		"terraform": {"requireAuthentication": true}
	}`
	cloudTerraformHostedRequestBody = `{
		"name": "example-hosted", "online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
		"cleanup": {"policyNames": ["example-policy"]},
		"terraformSigning": {"keypair": "example-keypair", "passphrase": "example-passphrase"}
	}`
	cloudTerraformProxyRequestBody = `{
		"name": "example-proxy", "online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://registry.example.com/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"blocked": false, "autoBlock": true, "authentication": {"type": "username", "username": "example-user", "password": "example-password", "preemptive": true}},
		"routingRuleName": "example-rule"
	}`
)

// TestCloudTerraformBodiesNeedAdapter pins why the Terraform group and proxy Get methods fill in
// attributes Cloud's API lets a response leave out: the Cloud client decodes such a body, but the
// V382 types reject it.
func TestCloudTerraformBodiesNeedAdapter(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		cloud       func() any
		v382        func() any
		expectError string
	}{
		{
			name:        "group without terraform",
			body:        cloudTerraformGroupWithoutTerraformBody,
			cloud:       func() any { return &sonatyperepoCloud.TerraformGroupApiRepository{} },
			v382:        func() any { return &sonatyperepoV382.TerraformGroupApiRepository{} },
			expectError: "no value given for required property terraform",
		},
		{
			name:        "proxy without httpClient",
			body:        cloudTerraformProxyWithoutHttpClientBody,
			cloud:       func() any { return &sonatyperepoCloud.TerraformProxyApiRepository{} },
			v382:        func() any { return &sonatyperepoV382.TerraformProxyApiRepository{} },
			expectError: "no value given for required property httpClient",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cloud := tc.cloud()
			require.NoError(t, json.Unmarshal([]byte(tc.body), cloud), "the Cloud client must decode its own body")

			err := cloudReadBridge(cloud, tc.v382())
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.expectError)
		})
	}
}

func TestRepositoryManagementServiceCloudTerraformReads(t *testing.T) {
	readGroup := func(expectRequireAuthentication *bool) func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
		return func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
			repo, httpResponse, err := s.GetTerraformGroupRepository(context.Background(), "example-group")
			require.NoError(t, err)
			assert.Equal(t, "example-group", *repo.Name)
			assert.Equal(t, "terraform", *repo.Format)
			assert.Equal(t, "group", *repo.Type)
			assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
			assert.True(t, repo.Storage.StrictContentTypeValidation)
			assert.Equal(t, []string{"example-hosted", "example-proxy"}, repo.Group.MemberNames)
			assert.Equal(t, expectRequireAuthentication, repo.Terraform.RequireAuthentication)
			return httpResponse
		}
	}

	testCloudRepositoryReads(t, []cloudRepositoryReadCase{
		{name: "group", body: cloudTerraformGroupBody, path: cloudTerraformGroupRepoPath, read: readGroup(sonatyperepoV382.PtrBool(true))},
		{name: "group without terraform", body: cloudTerraformGroupWithoutTerraformBody, path: cloudTerraformGroupRepoPath, read: readGroup(nil)},
		{
			name: "hosted",
			body: cloudTerraformHostedBody,
			path: cloudTerraformHostedRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, httpResponse, err := s.GetTerraformHostedRepository(context.Background(), "example-hosted")
				require.NoError(t, err)
				assert.Equal(t, "example-hosted", repo.Name)
				assert.Equal(t, "terraform", *repo.Format)
				assert.Equal(t, "hosted", *repo.Type)
				assert.Equal(t, "https://nexus.example.com/repository/example-hosted", *repo.Url)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Equal(t, "ALLOW_ONCE", repo.Storage.WritePolicy)
				assert.Equal(t, []string{"example-policy"}, repo.Cleanup.PolicyNames)
				assert.Nil(t, repo.Component, "Cloud's Terraform hosted repository has no component attributes")
				assert.Equal(t, "example-keypair", repo.TerraformSigning.Keypair)
				assert.Nil(t, repo.TerraformSigning.Passphrase)
				return httpResponse
			},
		},
		{
			name: "proxy",
			body: cloudTerraformProxyBody,
			path: cloudTerraformProxyRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, httpResponse, err := s.GetTerraformProxyRepository(context.Background(), "example-proxy")
				require.NoError(t, err)
				assert.Equal(t, "example-proxy", *repo.Name)
				assert.Equal(t, "proxy", *repo.Type)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Equal(t, "https://registry.example.com/", *repo.Proxy.RemoteUrl)
				assert.True(t, *repo.HttpClient.AutoBlock)
				assert.Equal(t, "example-user", *repo.HttpClient.Authentication.Username)
				assert.True(t, *repo.HttpClient.Authentication.Preemptive)
				assert.Equal(t, "example-rule", *repo.RoutingRuleName)
				require.NotNil(t, repo.Terraform)
				assert.True(t, *repo.Terraform.RequireAuthentication)
				return httpResponse
			},
		},
		{
			name: "proxy without httpClient",
			body: cloudTerraformProxyWithoutHttpClientBody,
			path: cloudTerraformProxyRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, httpResponse, err := s.GetTerraformProxyRepository(context.Background(), "example-proxy")
				require.NoError(t, err)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Equal(t, sonatyperepoV382.HttpClientAttributes{}, repo.HttpClient)
				assert.Nil(t, repo.RoutingRuleName)
				assert.Nil(t, repo.Terraform)
				return httpResponse
			},
		},
	})
}

func TestRepositoryManagementServiceCloudTerraformWrites(t *testing.T) {
	testCloudRepositoryWrites(t, []cloudRepositoryWriteCase{
		{
			name: "create group",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateTerraformGroupRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.TerraformGroupRepositoryApiRequest](t, v382TerraformGroupRequest))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudTerraformGroupPath,
			expectBody:   cloudTerraformGroupRequestBody,
		},
		{
			name: "update group",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateTerraformGroupRepository(context.Background(), "example-group", v382RequestFromJSON[sonatyperepoV382.TerraformGroupRepositoryApiRequest](t, v382TerraformGroupRequest))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudTerraformGroupRepoPath,
			expectBody:   cloudTerraformGroupRequestBody,
		},
		{
			name: "create hosted",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateTerraformHostedRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.TerraformHostedRepositoryApiRequest](t, v382TerraformHostedRequest))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudTerraformHostedPath,
			expectBody:   cloudTerraformHostedRequestBody,
		},
		{
			name: "update hosted",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateTerraformHostedRepository(context.Background(), "example-hosted", v382RequestFromJSON[sonatyperepoV382.TerraformHostedRepositoryApiRequest](t, v382TerraformHostedRequest))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudTerraformHostedRepoPath,
			expectBody:   cloudTerraformHostedRequestBody,
		},
		{
			name: "create proxy",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateTerraformProxyRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.TerraformProxyRepositoryApiRequest](t, v382TerraformProxyRequest))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudTerraformProxyPath,
			expectBody:   cloudTerraformProxyRequestBody,
		},
		{
			name: "update proxy",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateTerraformProxyRepository(context.Background(), "example-proxy", v382RequestFromJSON[sonatyperepoV382.TerraformProxyRepositoryApiRequest](t, v382TerraformProxyRequest))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudTerraformProxyRepoPath,
			expectBody:   cloudTerraformProxyRequestBody,
		},
	})
}

func TestRepositoryManagementServiceCloudTerraformReadErrors(t *testing.T) {
	testCloudRepositoryReadErrors(t, []cloudRepositoryReadErrorCase{
		{"group", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetTerraformGroupRepository(context.Background(), "example-group")
			return repo, nil, httpResponse, err
		}},
		{"hosted", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetTerraformHostedRepository(context.Background(), "example-hosted")
			return repo, nil, httpResponse, err
		}},
		{"proxy", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetTerraformProxyRepository(context.Background(), "example-proxy")
			return repo, nil, httpResponse, err
		}},
	})
}
