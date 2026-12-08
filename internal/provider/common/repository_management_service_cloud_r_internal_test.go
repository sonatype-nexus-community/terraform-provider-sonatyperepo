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
	cloudRGroupPath      = "/service/rest/v1/repositories/r/group"
	cloudRGroupRepoPath  = cloudRGroupPath + "/example-group"
	cloudRHostedPath     = "/service/rest/v1/repositories/r/hosted"
	cloudRHostedRepoPath = cloudRHostedPath + "/example-hosted"
	cloudRProxyPath      = "/service/rest/v1/repositories/r/proxy"
	cloudRProxyRepoPath  = cloudRProxyPath + "/example-proxy"

	// R repositories as Sonatype Nexus Repository Cloud returns them: no storage.blobStoreName.
	cloudRGroupBody = `{
	  "name" : "example-group", "format" : "r", "type" : "group",
	  "url" : "https://nexus.example.com/repository/example-group", "online" : true,
	  "storage" : {"strictContentTypeValidation" : true},
	  "group" : {"memberNames" : ["example-hosted", "example-proxy"]}
	}`
	cloudRHostedBody = `{
	  "name" : "example-hosted", "format" : "r", "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/example-hosted", "online" : true,
	  "storage" : {"strictContentTypeValidation" : true, "writePolicy" : "ALLOW_ONCE"},
	  "cleanup" : {"policyNames" : ["example-policy"]},
	  "component" : {"proprietaryComponents" : true}
	}`
	cloudRProxyBody = `{
	  "name" : "example-proxy", "format" : "r", "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-proxy", "online" : true,
	  "storage" : {"strictContentTypeValidation" : true},
	  "proxy" : {"remoteUrl" : "https://cran.example.com/", "contentMaxAge" : 1440, "metadataMaxAge" : 1440},
	  "negativeCache" : {"enabled" : true, "timeToLive" : 1440},
	  "httpClient" : {"blocked" : false, "autoBlock" : true, "authentication" : {"type" : "username", "username" : "example-user"}},
	  "routingRuleName" : "example-rule",
	  "firewall" : {"mode" : "AUDIT"}
	}`

	// R requests as the model layer builds them, with the blob store name, a group or proxy
	// write policy, the routing rule as routingRule and a proxy preemptive, none of which Cloud
	// takes.
	v382RGroupRequest = `{
		"name": "example-group", "online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": true, "writePolicy": "ALLOW"},
		"group": {"memberNames": ["example-hosted", "example-proxy"]}
	}`
	v382RHostedRequest = `{
		"name": "example-hosted", "online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
		"cleanup": {"policyNames": ["example-policy"]},
		"component": {"proprietaryComponents": true}
	}`
	v382RProxyRequest = `{
		"name": "example-proxy", "online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://cran.example.com/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"blocked": false, "autoBlock": true, "authentication": {"type": "username", "username": "example-user", "password": "example-password", "preemptive": true}},
		"routingRule": "example-rule"
	}`

	// What the provider sends to Sonatype Nexus Repository Cloud for the requests above.
	cloudRGroupRequestBody = `{
		"name": "example-group", "online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["example-hosted", "example-proxy"]}
	}`
	cloudRHostedRequestBody = `{
		"name": "example-hosted", "online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
		"cleanup": {"policyNames": ["example-policy"]},
		"component": {"proprietaryComponents": true}
	}`
	cloudRProxyRequestBody = `{
		"name": "example-proxy", "online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://cran.example.com/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"blocked": false, "autoBlock": true, "authentication": {"type": "username", "username": "example-user", "password": "example-password"}},
		"routingRuleName": "example-rule"
	}`
)

func TestRepositoryManagementServiceCloudRReads(t *testing.T) {
	testCloudRepositoryReads(t, []cloudRepositoryReadCase{
		{
			name: "group",
			body: cloudRGroupBody,
			path: cloudRGroupRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, httpResponse, err := s.GetRGroupRepository(context.Background(), "example-group")
				require.NoError(t, err)
				assert.Equal(t, "example-group", *repo.Name)
				assert.Equal(t, "r", *repo.Format)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Equal(t, []string{"example-hosted", "example-proxy"}, repo.Group.MemberNames)
				return httpResponse
			},
		},
		{
			name: "hosted",
			body: cloudRHostedBody,
			path: cloudRHostedRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, httpResponse, err := s.GetRHostedRepository(context.Background(), "example-hosted")
				require.NoError(t, err)
				assert.Equal(t, "example-hosted", *repo.Name)
				assert.Equal(t, "hosted", *repo.Type)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Equal(t, "ALLOW_ONCE", repo.Storage.WritePolicy)
				assert.Equal(t, []string{"example-policy"}, repo.Cleanup.PolicyNames)
				assert.True(t, *repo.Component.ProprietaryComponents)
				return httpResponse
			},
		},
		{
			name: "proxy",
			body: cloudRProxyBody,
			path: cloudRProxyRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, firewallMode, httpResponse, err := s.GetRProxyRepository(context.Background(), "example-proxy")
				require.NoError(t, err)
				assert.Equal(t, "example-proxy", *repo.Name)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Equal(t, "https://cran.example.com/", *repo.Proxy.RemoteUrl)
				assert.Equal(t, "example-user", *repo.HttpClient.Authentication.Username)
				assert.Nil(t, repo.HttpClient.Authentication.Preemptive, "Cloud's R proxy has no preemptive")
				assert.Equal(t, "example-rule", *repo.RoutingRuleName)
				require.NotNil(t, firewallMode)
				assert.Equal(t, FirewallModeAudit, *firewallMode)
				return httpResponse
			},
		},
	})
}

func TestRepositoryManagementServiceCloudRWrites(t *testing.T) {
	testCloudRepositoryWrites(t, []cloudRepositoryWriteCase{
		{
			name: "create group",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateRGroupRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.RGroupRepositoryApiRequest](t, v382RGroupRequest))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudRGroupPath,
			expectBody:   cloudRGroupRequestBody,
		},
		{
			name: "update group",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateRGroupRepository(context.Background(), "example-group", v382RequestFromJSON[sonatyperepoV382.RGroupRepositoryApiRequest](t, v382RGroupRequest))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudRGroupRepoPath,
			expectBody:   cloudRGroupRequestBody,
		},
		{
			name: "create hosted",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateRHostedRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.RHostedRepositoryApiRequest](t, v382RHostedRequest))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudRHostedPath,
			expectBody:   cloudRHostedRequestBody,
		},
		{
			name: "update hosted",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateRHostedRepository(context.Background(), "example-hosted", v382RequestFromJSON[sonatyperepoV382.RHostedRepositoryApiRequest](t, v382RHostedRequest))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudRHostedRepoPath,
			expectBody:   cloudRHostedRequestBody,
		},
		{
			name: "create proxy",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateRProxyRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.RProxyRepositoryApiRequest](t, v382RProxyRequest), firewallModePointer(FirewallModeQuarantine))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudRProxyPath,
			expectBody:   withCloudFirewallMode(t, cloudRProxyRequestBody, FirewallModeQuarantine),
		},
		{
			name: "update proxy",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateRProxyRepository(context.Background(), "example-proxy", v382RequestFromJSON[sonatyperepoV382.RProxyRepositoryApiRequest](t, v382RProxyRequest), nil)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudRProxyRepoPath,
			expectBody:   cloudRProxyRequestBody,
		},
	})
}

func TestRepositoryManagementServiceCloudRReadErrors(t *testing.T) {
	testCloudRepositoryReadErrors(t, []cloudRepositoryReadErrorCase{
		{"group", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetRGroupRepository(context.Background(), "example-group")
			return repo, nil, httpResponse, err
		}},
		{"hosted", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetRHostedRepository(context.Background(), "example-hosted")
			return repo, nil, httpResponse, err
		}},
		{"proxy", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			return s.GetRProxyRepository(context.Background(), "example-proxy")
		}},
	})
}
