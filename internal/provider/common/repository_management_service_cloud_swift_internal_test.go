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
	cloudSwiftGroupPath     = "/service/rest/v1/repositories/swift/group"
	cloudSwiftGroupRepoPath = cloudSwiftGroupPath + "/example-group"
	cloudSwiftProxyPath     = "/service/rest/v1/repositories/swift/proxy"
	cloudSwiftProxyRepoPath = cloudSwiftProxyPath + "/example-proxy"

	// Swift repositories as Sonatype Nexus Repository Cloud returns them: no storage.blobStoreName. The
	// proxy carries httpClient.autoBlockStatusCodes and firewall.mode, which the provider has no
	// equivalent for.
	cloudSwiftGroupBody = `{
	  "name" : "example-group", "format" : "swift", "type" : "group",
	  "url" : "https://nexus.example.com/repository/example-group", "online" : true,
	  "storage" : {"strictContentTypeValidation" : true},
	  "group" : {"memberNames" : ["example-proxy"]}
	}`
	cloudSwiftProxyBody = `{
	  "name" : "example-proxy", "format" : "swift", "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/example-proxy", "online" : true,
	  "storage" : {"strictContentTypeValidation" : true},
	  "proxy" : {"remoteUrl" : "https://swift.example.com/", "contentMaxAge" : 1440, "metadataMaxAge" : 1440},
	  "negativeCache" : {"enabled" : true, "timeToLive" : 1440},
	  "httpClient" : {"blocked" : false, "autoBlock" : true, "autoBlockStatusCodes" : [401, 403]},
	  "routingRuleName" : "example-rule",
	  "firewall" : {"mode" : "AUDIT"},
	  "swift" : {"requireAuthentication" : true}
	}`

	// Swift requests as the model layer builds them, with the blob store name, a group or proxy
	// write policy, the routing rule as routingRule and a proxy preemptive, none of which Cloud
	// takes.
	v382SwiftGroupRequest = `{
		"name": "example-group", "online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": true, "writePolicy": "ALLOW"},
		"group": {"memberNames": ["example-proxy"]}
	}`
	v382SwiftProxyRequest = `{
		"name": "example-proxy", "online": true,
		"storage": {"blobStoreName": "default", "strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://swift.example.com/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"blocked": false, "autoBlock": true, "authentication": {"type": "username", "username": "example-user", "password": "example-password", "preemptive": true}},
		"routingRule": "example-rule",
		"swift": {"requireAuthentication": true}
	}`

	// What the provider sends to Sonatype Nexus Repository Cloud for the requests above: no firewall, as
	// the interface takes no firewall mode for Swift proxy.
	cloudSwiftGroupRequestBody = `{
		"name": "example-group", "online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["example-proxy"]}
	}`
	cloudSwiftProxyRequestBody = `{
		"name": "example-proxy", "online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://swift.example.com/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"blocked": false, "autoBlock": true, "authentication": {"type": "username", "username": "example-user", "password": "example-password"}},
		"routingRuleName": "example-rule",
		"swift": {"requireAuthentication": true}
	}`
)

func TestRepositoryManagementServiceCloudSwiftReads(t *testing.T) {
	testCloudRepositoryReads(t, []cloudRepositoryReadCase{
		{
			name: "group",
			body: cloudSwiftGroupBody,
			path: cloudSwiftGroupRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, httpResponse, err := s.GetSwiftGroupRepository(context.Background(), "example-group")
				require.NoError(t, err)
				assert.Equal(t, "example-group", *repo.Name)
				assert.Equal(t, "swift", *repo.Format)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Equal(t, []string{"example-proxy"}, repo.Group.MemberNames)
				return httpResponse
			},
		},
		{
			name: "proxy",
			body: cloudSwiftProxyBody,
			path: cloudSwiftProxyRepoPath,
			read: func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response {
				repo, httpResponse, err := s.GetSwiftProxyRepository(context.Background(), "example-proxy")
				require.NoError(t, err)
				assert.Equal(t, "example-proxy", *repo.Name)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Equal(t, "https://swift.example.com/", *repo.Proxy.RemoteUrl)
				assert.True(t, *repo.HttpClient.AutoBlock)
				assert.Equal(t, "example-rule", *repo.RoutingRuleName)
				assert.True(t, *repo.Swift.RequireAuthentication)
				return httpResponse
			},
		},
	})
}

func TestRepositoryManagementServiceCloudSwiftWrites(t *testing.T) {
	testCloudRepositoryWrites(t, []cloudRepositoryWriteCase{
		{
			name: "create group",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateSwiftGroupRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.SwiftGroupRepositoryApiRequest](t, v382SwiftGroupRequest))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudSwiftGroupPath,
			expectBody:   cloudSwiftGroupRequestBody,
		},
		{
			name: "update group",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateSwiftGroupRepository(context.Background(), "example-group", v382RequestFromJSON[sonatyperepoV382.SwiftGroupRepositoryApiRequest](t, v382SwiftGroupRequest))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudSwiftGroupRepoPath,
			expectBody:   cloudSwiftGroupRequestBody,
		},
		{
			name: "create proxy",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateSwiftProxyRepository(context.Background(), v382RequestFromJSON[sonatyperepoV382.SwiftProxyRepositoryApiRequest](t, v382SwiftProxyRequest))
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudSwiftProxyPath,
			expectBody:   cloudSwiftProxyRequestBody,
		},
		{
			name: "update proxy",
			write: func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateSwiftProxyRepository(context.Background(), "example-proxy", v382RequestFromJSON[sonatyperepoV382.SwiftProxyRepositoryApiRequest](t, v382SwiftProxyRequest))
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudSwiftProxyRepoPath,
			expectBody:   cloudSwiftProxyRequestBody,
		},
	})
}

func TestRepositoryManagementServiceCloudSwiftReadErrors(t *testing.T) {
	testCloudRepositoryReadErrors(t, []cloudRepositoryReadErrorCase{
		{"group", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetSwiftGroupRepository(context.Background(), "example-group")
			return repo, nil, httpResponse, err
		}},
		{"proxy", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetSwiftProxyRepository(context.Background(), "example-proxy")
			return repo, nil, httpResponse, err
		}},
	})
}
