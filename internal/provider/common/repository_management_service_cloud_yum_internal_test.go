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
	cloudYumGroupPath      = "/service/rest/v1/repositories/yum/group"
	cloudYumGroupRepoPath  = cloudYumGroupPath + "/example-group"
	cloudYumHostedPath     = "/service/rest/v1/repositories/yum/hosted"
	cloudYumHostedRepoPath = cloudYumHostedPath + "/example-hosted"
	cloudYumProxyPath      = "/service/rest/v1/repositories/yum/proxy"
	cloudYumProxyRepoPath  = cloudYumProxyPath + "/example-proxy"

	// Yum repositories as Sonatype Nexus Repository Cloud returns them: no storage.blobStoreName.
	cloudYumGroupBody = `{
	  "name" : "example-group", "format" : "yum", "type" : "group",
	  "url" : "https://nexus.example.com/repository/example-group", "online" : true,
	  "storage" : {"strictContentTypeValidation" : true},
	  "group" : {"memberNames" : ["example-hosted", "example-proxy"]},
	  "yumSigning" : {"keypair" : "example-keypair"}
	}`
	cloudYumHostedBody = `{
	  "name" : "example-hosted", "format" : "yum", "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/example-hosted", "online" : true,
	  "storage" : {"strictContentTypeValidation" : true, "writePolicy" : "ALLOW_ONCE"},
	  "cleanup" : {"policyNames" : ["example-policy"]},
	  "component" : {"proprietaryComponents" : false},
	  "yum" : {"repodataDepth" : 2, "deployPolicy" : "STRICT"}
	}`
	cloudYumProxyBody = `{
	  "name" : "example-proxy", "format" : "yum", "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-proxy", "online" : true,
	  "storage" : {"strictContentTypeValidation" : true},
	  "proxy" : {"remoteUrl" : "https://mirror.example.com/yum/", "contentMaxAge" : 1440, "metadataMaxAge" : 1440},
	  "negativeCache" : {"enabled" : true, "timeToLive" : 1440},
	  "httpClient" : {"blocked" : false, "autoBlock" : true, "authentication" : {"type" : "username", "username" : "example-user"}},
	  "routingRuleName" : "example-rule",
	  "firewall" : {"mode" : "QUARANTINE"},
	  "yumSigning" : {"keypair" : "example-keypair"}
	}`
	cloudYumProxyWithoutFirewallBody = `{
	  "name" : "example-proxy", "format" : "yum", "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-proxy", "online" : true,
	  "storage" : {"strictContentTypeValidation" : true},
	  "proxy" : {"remoteUrl" : "https://mirror.example.com/yum/", "contentMaxAge" : 1440, "metadataMaxAge" : 1440},
	  "negativeCache" : {"enabled" : true, "timeToLive" : 1440},
	  "httpClient" : {"blocked" : false, "autoBlock" : true}
	}`

	// Yum requests as the model layer builds them, with the blob store name, a group or proxy
	// write policy, the routing rule as routingRule and a proxy preemptive, none of which Cloud
	// takes.
	v382YumGroupRequest = `{
		"name": "example-group", "online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": true, "writePolicy": "ALLOW"},
		"group": {"memberNames": ["example-hosted", "example-proxy"]},
		"yumSigning": {"keypair": "example-keypair", "passphrase": "example-passphrase"}
	}`
	v382YumHostedRequest = `{
		"name": "example-hosted", "online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
		"cleanup": {"policyNames": ["example-policy"]},
		"component": {"proprietaryComponents": false},
		"yum": {"repodataDepth": 2, "deployPolicy": "STRICT"}
	}`
	v382YumProxyRequest = `{
		"name": "example-proxy", "online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://mirror.example.com/yum/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"blocked": false, "autoBlock": true, "authentication": {"type": "username", "username": "example-user", "password": "example-password", "preemptive": true}},
		"routingRule": "example-rule",
		"yumSigning": {"keypair": "example-keypair", "passphrase": "example-passphrase"}
	}`

	// What the provider sends to Sonatype Nexus Repository Cloud for the requests above.
	cloudYumGroupRequestBody = `{
		"name": "example-group", "online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["example-hosted", "example-proxy"]},
		"yumSigning": {"keypair": "example-keypair", "passphrase": "example-passphrase"}
	}`
	cloudYumHostedRequestBody = `{
		"name": "example-hosted", "online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
		"cleanup": {"policyNames": ["example-policy"]},
		"component": {"proprietaryComponents": false},
		"yum": {"repodataDepth": 2, "deployPolicy": "STRICT"}
	}`
	cloudYumProxyRequestBody = `{
		"name": "example-proxy", "online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://mirror.example.com/yum/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"blocked": false, "autoBlock": true, "authentication": {"type": "username", "username": "example-user", "password": "example-password"}},
		"routingRuleName": "example-rule",
		"yumSigning": {"keypair": "example-keypair", "passphrase": "example-passphrase"}
	}`
)

func TestRepositoryManagementServiceCloudYumReads(t *testing.T) {
	testCloudRepositoryReads(t, []cloudRepositoryReadCase{
		{
			name: "group",
			body: cloudYumGroupBody,
			path: cloudYumGroupRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, httpResponse, err := s.GetYumGroupRepository(context.Background(), "example-group")
				require.NoError(t, err)
				assert.Equal(t, "example-group", repo.Name)
				assert.Equal(t, "yum", repo.Format)
				assert.Equal(t, "group", repo.Type)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Equal(t, []string{"example-hosted", "example-proxy"}, repo.Group.MemberNames)
				assert.Equal(t, "example-keypair", *repo.YumSigning.Keypair)
				assert.Nil(t, repo.YumSigning.Passphrase)
				return httpResponse
			},
		},
		{
			name: "hosted",
			body: cloudYumHostedBody,
			path: cloudYumHostedRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, httpResponse, err := s.GetYumHostedRepository(context.Background(), "example-hosted")
				require.NoError(t, err)
				assert.Equal(t, "example-hosted", *repo.Name)
				assert.Equal(t, "hosted", *repo.Type)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Equal(t, "ALLOW_ONCE", repo.Storage.WritePolicy)
				assert.Equal(t, []string{"example-policy"}, repo.Cleanup.PolicyNames)
				assert.False(t, *repo.Component.ProprietaryComponents)
				assert.Equal(t, int32(2), repo.Yum.RepodataDepth)
				assert.Equal(t, "STRICT", *repo.Yum.DeployPolicy)
				return httpResponse
			},
		},
		{
			name: "proxy",
			body: cloudYumProxyBody,
			path: cloudYumProxyRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, firewallMode, httpResponse, err := s.GetYumProxyRepository(context.Background(), "example-proxy")
				require.NoError(t, err)
				assert.Equal(t, "example-proxy", repo.Name)
				assert.Equal(t, "proxy", repo.Type)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Equal(t, "https://mirror.example.com/yum/", *repo.Proxy.RemoteUrl)
				assert.Equal(t, "example-user", *repo.HttpClient.Authentication.Username)
				assert.Nil(t, repo.HttpClient.Authentication.Preemptive, "Cloud's Yum proxy has no preemptive")
				assert.Equal(t, "example-rule", *repo.RoutingRuleName)
				assert.Nil(t, repo.RoutingRule, "a read sets routingRuleName only")
				assert.Equal(t, "example-keypair", *repo.YumSigning.Keypair)
				require.NotNil(t, firewallMode)
				assert.Equal(t, FirewallModeQuarantine, *firewallMode)
				return httpResponse
			},
		},
		{
			name: "proxy without firewall",
			body: cloudYumProxyWithoutFirewallBody,
			path: cloudYumProxyRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, firewallMode, httpResponse, err := s.GetYumProxyRepository(context.Background(), "example-proxy")
				require.NoError(t, err)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Nil(t, repo.RoutingRuleName)
				assert.Nil(t, repo.YumSigning)
				assert.Nil(t, firewallMode)
				return httpResponse
			},
		},
	})
}

func TestRepositoryManagementServiceCloudYumWrites(t *testing.T) {
	testCloudRepositoryWrites(t, []cloudRepositoryWriteCase{
		{
			name: "create group",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateYumGroupRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.YumGroupRepositoryApiRequest](t, v382YumGroupRequest))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudYumGroupPath,
			expectBody:   cloudYumGroupRequestBody,
		},
		{
			name: "update group",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateYumGroupRepository(context.Background(), "example-group", v382RequestFromJSON[sonatyperepoV382.YumGroupRepositoryApiRequest](t, v382YumGroupRequest))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudYumGroupRepoPath,
			expectBody:   cloudYumGroupRequestBody,
		},
		{
			name: "create hosted",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateYumHostedRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.YumHostedRepositoryApiRequest](t, v382YumHostedRequest))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudYumHostedPath,
			expectBody:   cloudYumHostedRequestBody,
		},
		{
			name: "update hosted",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateYumHostedRepository(context.Background(), "example-hosted", v382RequestFromJSON[sonatyperepoV382.YumHostedRepositoryApiRequest](t, v382YumHostedRequest))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudYumHostedRepoPath,
			expectBody:   cloudYumHostedRequestBody,
		},
		{
			name: "create proxy",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateYumProxyRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.YumProxyRepositoryApiRequest](t, v382YumProxyRequest), firewallModePointer(FirewallModeAudit))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudYumProxyPath,
			expectBody:   withCloudFirewallMode(t, cloudYumProxyRequestBody, FirewallModeAudit),
		},
		{
			name: "update proxy",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateYumProxyRepository(context.Background(), "example-proxy", v382RequestFromJSON[sonatyperepoV382.YumProxyRepositoryApiRequest](t, v382YumProxyRequest), firewallModePointer(FirewallModeQuarantine))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudYumProxyRepoPath,
			expectBody:   withCloudFirewallMode(t, cloudYumProxyRequestBody, FirewallModeQuarantine),
		},
		{
			name: "update proxy with no firewall mode",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateYumProxyRepository(context.Background(), "example-proxy", v382RequestFromJSON[sonatyperepoV382.YumProxyRepositoryApiRequest](t, v382YumProxyRequest), nil)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudYumProxyRepoPath,
			expectBody:   cloudYumProxyRequestBody,
		},
	})
}

func TestRepositoryManagementServiceCloudYumReadErrors(t *testing.T) {
	testCloudRepositoryReadErrors(t, []cloudRepositoryReadErrorCase{
		{"group", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetYumGroupRepository(context.Background(), "example-group")
			return repo, nil, httpResponse, err
		}},
		{"hosted", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetYumHostedRepository(context.Background(), "example-hosted")
			return repo, nil, httpResponse, err
		}},
		{"proxy", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			return s.GetYumProxyRepository(context.Background(), "example-proxy")
		}},
	})
}
