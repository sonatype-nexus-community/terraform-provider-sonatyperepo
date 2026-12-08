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
	cloudRubygemsGroupPath      = "/service/rest/v1/repositories/rubygems/group"
	cloudRubygemsGroupRepoPath  = cloudRubygemsGroupPath + "/example-group"
	cloudRubygemsHostedPath     = "/service/rest/v1/repositories/rubygems/hosted"
	cloudRubygemsHostedRepoPath = cloudRubygemsHostedPath + "/example-hosted"
	cloudRubygemsProxyPath      = "/service/rest/v1/repositories/rubygems/proxy"
	cloudRubygemsProxyRepoPath  = cloudRubygemsProxyPath + "/example-proxy"

	// RubyGems repositories as Sonatype Nexus Repository Cloud returns them: no storage.blobStoreName.
	cloudRubygemsGroupBody = `{
	  "name" : "example-group", "format" : "rubygems", "type" : "group",
	  "url" : "https://nexus.example.com/repository/example-group", "online" : true,
	  "storage" : {"strictContentTypeValidation" : true},
	  "group" : {"memberNames" : ["example-hosted"]}
	}`
	cloudRubygemsHostedBody = `{
	  "name" : "example-hosted", "format" : "rubygems", "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/example-hosted", "online" : false,
	  "storage" : {"strictContentTypeValidation" : false, "writePolicy" : "ALLOW"},
	  "component" : {"proprietaryComponents" : false}
	}`
	cloudRubygemsProxyBody = `{
	  "name" : "example-proxy", "format" : "rubygems", "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-proxy", "online" : true,
	  "storage" : {"strictContentTypeValidation" : true},
	  "proxy" : {"remoteUrl" : "https://rubygems.example.com/", "contentMaxAge" : 1440, "metadataMaxAge" : 60},
	  "negativeCache" : {"enabled" : false, "timeToLive" : 1440},
	  "httpClient" : {"blocked" : true, "autoBlock" : false},
	  "firewall" : {"mode" : "DISABLED"}
	}`

	// RubyGems requests as the model layer builds them, with the blob store name, a group or
	// proxy write policy, the routing rule as routingRule and a proxy preemptive, none of which
	// Cloud takes.
	v382RubygemsGroupRequest = `{
		"name": "example-group", "online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": true},
		"group": {"memberNames": ["example-hosted"]}
	}`
	v382RubygemsHostedRequest = `{
		"name": "example-hosted", "online": false,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": false, "writePolicy": "ALLOW"},
		"component": {"proprietaryComponents": false}
	}`
	v382RubygemsProxyRequest = `{
		"name": "example-proxy", "online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": true, "writePolicy": "ALLOW"},
		"proxy": {"remoteUrl": "https://rubygems.example.com/", "contentMaxAge": 1440, "metadataMaxAge": 60},
		"negativeCache": {"enabled": false, "timeToLive": 1440},
		"httpClient": {"blocked": true, "autoBlock": false, "authentication": {"type": "username", "username": "example-user", "password": "example-password", "preemptive": false}},
		"routingRule": "example-rule"
	}`

	// What the provider sends to Sonatype Nexus Repository Cloud for the requests above.
	cloudRubygemsGroupRequestBody = `{
		"name": "example-group", "online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["example-hosted"]}
	}`
	cloudRubygemsHostedRequestBody = `{
		"name": "example-hosted", "online": false,
		"storage": {"strictContentTypeValidation": false, "writePolicy": "ALLOW"},
		"component": {"proprietaryComponents": false}
	}`
	cloudRubygemsProxyRequestBody = `{
		"name": "example-proxy", "online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://rubygems.example.com/", "contentMaxAge": 1440, "metadataMaxAge": 60},
		"negativeCache": {"enabled": false, "timeToLive": 1440},
		"httpClient": {"blocked": true, "autoBlock": false, "authentication": {"type": "username", "username": "example-user", "password": "example-password"}},
		"routingRuleName": "example-rule"
	}`
)

func TestRepositoryManagementServiceCloudRubygemsReads(t *testing.T) {
	testCloudRepositoryReads(t, []cloudRepositoryReadCase{
		{
			name: "group",
			body: cloudRubygemsGroupBody,
			path: cloudRubygemsGroupRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, httpResponse, err := s.GetRubygemsGroupRepository(context.Background(), "example-group")
				require.NoError(t, err)
				assert.Equal(t, "example-group", *repo.Name)
				assert.Equal(t, "rubygems", *repo.Format)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Equal(t, []string{"example-hosted"}, repo.Group.MemberNames)
				return httpResponse
			},
		},
		{
			name: "hosted",
			body: cloudRubygemsHostedBody,
			path: cloudRubygemsHostedRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, httpResponse, err := s.GetRubygemsHostedRepository(context.Background(), "example-hosted")
				require.NoError(t, err)
				assert.Equal(t, "example-hosted", *repo.Name)
				assert.False(t, repo.Online)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Equal(t, "ALLOW", repo.Storage.WritePolicy)
				assert.Nil(t, repo.Cleanup)
				assert.False(t, *repo.Component.ProprietaryComponents)
				return httpResponse
			},
		},
		{
			name: "proxy",
			body: cloudRubygemsProxyBody,
			path: cloudRubygemsProxyRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, firewallMode, httpResponse, err := s.GetRubygemsProxyRepository(context.Background(), "example-proxy")
				require.NoError(t, err)
				assert.Equal(t, "example-proxy", *repo.Name)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Equal(t, int32(60), repo.Proxy.MetadataMaxAge)
				assert.False(t, repo.NegativeCache.Enabled)
				assert.True(t, *repo.HttpClient.Blocked)
				assert.Nil(t, repo.HttpClient.Authentication)
				assert.Nil(t, repo.RoutingRuleName)
				require.NotNil(t, firewallMode)
				assert.Equal(t, FirewallModeDisabled, *firewallMode)
				return httpResponse
			},
		},
	})
}

func TestRepositoryManagementServiceCloudRubygemsWrites(t *testing.T) {
	testCloudRepositoryWrites(t, []cloudRepositoryWriteCase{
		{
			name: "create group",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateRubygemsGroupRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.RubyGemsGroupRepositoryApiRequest](t, v382RubygemsGroupRequest))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudRubygemsGroupPath,
			expectBody:   cloudRubygemsGroupRequestBody,
		},
		{
			name: "update group",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateRubygemsGroupRepository(context.Background(), "example-group", v382RequestFromJSON[sonatyperepoV382.RubyGemsGroupRepositoryApiRequest](t, v382RubygemsGroupRequest))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudRubygemsGroupRepoPath,
			expectBody:   cloudRubygemsGroupRequestBody,
		},
		{
			name: "create hosted",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateRubygemsHostedRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.RubyGemsHostedRepositoryApiRequest](t, v382RubygemsHostedRequest))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudRubygemsHostedPath,
			expectBody:   cloudRubygemsHostedRequestBody,
		},
		{
			name: "update hosted",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateRubygemsHostedRepository(context.Background(), "example-hosted", v382RequestFromJSON[sonatyperepoV382.RubyGemsHostedRepositoryApiRequest](t, v382RubygemsHostedRequest))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudRubygemsHostedRepoPath,
			expectBody:   cloudRubygemsHostedRequestBody,
		},
		{
			name: "create proxy",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateRubygemsProxyRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.RubyGemsProxyRepositoryApiRequest](t, v382RubygemsProxyRequest), nil)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudRubygemsProxyPath,
			expectBody:   cloudRubygemsProxyRequestBody,
		},
		{
			name: "update proxy",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateRubygemsProxyRepository(context.Background(), "example-proxy", v382RequestFromJSON[sonatyperepoV382.RubyGemsProxyRepositoryApiRequest](t, v382RubygemsProxyRequest), firewallModePointer(FirewallModeAudit))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudRubygemsProxyRepoPath,
			expectBody:   withCloudFirewallMode(t, cloudRubygemsProxyRequestBody, FirewallModeAudit),
		},
	})
}

func TestRepositoryManagementServiceCloudRubygemsReadErrors(t *testing.T) {
	testCloudRepositoryReadErrors(t, []cloudRepositoryReadErrorCase{
		{"group", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetRubygemsGroupRepository(context.Background(), "example-group")
			return repo, nil, httpResponse, err
		}},
		{"hosted", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetRubygemsHostedRepository(context.Background(), "example-hosted")
			return repo, nil, httpResponse, err
		}},
		{"proxy", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			return s.GetRubygemsProxyRepository(context.Background(), "example-proxy")
		}},
	})
}
