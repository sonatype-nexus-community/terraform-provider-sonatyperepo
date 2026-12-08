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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

const (
	cloudAlpineGroupPath  = "/service/rest/v1/repositories/alpine/group"
	cloudAlpineHostedPath = "/service/rest/v1/repositories/alpine/hosted"
	cloudAlpineProxyPath  = "/service/rest/v1/repositories/alpine/proxy"

	// cloudAlpineGroupBody, cloudAlpineHostedBody and cloudAlpineProxyBody are Alpine repositories
	// shaped like Sonatype Nexus Repository Cloud responses: storage has no blobStoreName, group and proxy
	// storage has no writePolicy, and the proxy's httpClient.authentication has no preemptive.
	cloudAlpineGroupBody = `{
	  "name" : "alpine-group",
	  "format" : "apk",
	  "type" : "group",
	  "url" : "https://nexus.example.com/repository/alpine-group",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "group" : {
	    "memberNames" : [ "alpine-hosted", "alpine-proxy" ]
	  },
	  "alpineSigning" : {
	    "keypair" : "example-keypair"
	  }
	}`
	cloudAlpineHostedBody = `{
	  "name" : "alpine-hosted",
	  "format" : "apk",
	  "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/alpine-hosted",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true,
	    "writePolicy" : "ALLOW_ONCE"
	  },
	  "cleanup" : null,
	  "component" : {
	    "proprietaryComponents" : false
	  }
	}`
	cloudAlpineProxyBody = `{
	  "name" : "alpine-proxy",
	  "format" : "apk",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/alpine-proxy",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "cleanup" : null,
	  "proxy" : {
	    "remoteUrl" : "https://upstream.example.com/alpine/",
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
	    "authentication" : {
	      "type" : "username",
	      "username" : "example-user"
	    }
	  },
	  "routingRuleName" : "example-rule",
	  "firewall" : {
	    "mode" : "AUDIT"
	  },
	  "alpineSigning" : {
	    "keypair" : "example-keypair"
	  }
	}`
	// cloudAlpineProxyWithoutFirewallBody is an Alpine proxy repository with no firewall.
	cloudAlpineProxyWithoutFirewallBody = `{
	  "name" : "alpine-proxy",
	  "format" : "apk",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/alpine-proxy",
	  "online" : true,
	  "storage" : { "strictContentTypeValidation" : true },
	  "proxy" : { "remoteUrl" : "https://upstream.example.com/alpine/", "contentMaxAge" : 1440, "metadataMaxAge" : 1440 },
	  "negativeCache" : { "enabled" : true, "timeToLive" : 1440 },
	  "httpClient" : { "blocked" : false, "autoBlock" : true },
	  "alpineSigning" : { "keypair" : "example-keypair" }
	}`

	// cloudAlpineGroupSent is what the provider sends to Sonatype Nexus Repository Cloud for the Alpine group
	// repository in cloudAlpineGroupBody: no blobStoreName and no writePolicy.
	cloudAlpineGroupSent = `{
		"name": "alpine-group",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["alpine-hosted", "alpine-proxy"]},
		"alpineSigning": {"keypair": "example-keypair"}
	}`
)

func TestRepositoryManagementServiceCloudAlpineGet(t *testing.T) {
	audit := FirewallModeAudit

	tests := []struct {
		name           string
		body           string
		v382           any
		expectPath     string
		expectFirewall *FirewallMode
		get            func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error)
		check          func(t *testing.T, got any)
	}{
		{
			name:       "group",
			body:       cloudAlpineGroupBody,
			v382:       &sonatyperepoV382.AlpineGroupApiRepository{},
			expectPath: cloudAlpineGroupPath + "/alpine-group",
			get: func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
				repo, httpResponse, err := s.GetAlpineGroupRepository(context.Background(), "alpine-group")
				return repo, nil, httpResponse, err
			},
			check: func(t *testing.T, got any) {
				repo := got.(*sonatyperepoV382.AlpineGroupApiRepository)
				assert.Equal(t, "alpine-group", repo.Name)
				assert.Equal(t, "apk", repo.Format)
				assert.Equal(t, "group", repo.Type)
				assert.Equal(t, "https://nexus.example.com/repository/alpine-group", repo.Url)
				assert.True(t, repo.Online)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.True(t, repo.Storage.StrictContentTypeValidation)
				assert.Nil(t, repo.Storage.WritePolicy, "group storage has no writePolicy on Cloud")
				assert.Equal(t, []string{"alpine-hosted", "alpine-proxy"}, repo.Group.MemberNames)
				assert.Equal(t, "example-keypair", *repo.AlpineSigning.Keypair)
			},
		},
		{
			name:       "hosted",
			body:       cloudAlpineHostedBody,
			v382:       &sonatyperepoV382.AlpineHostedApiRepository{},
			expectPath: cloudAlpineHostedPath + "/alpine-hosted",
			get: func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
				repo, httpResponse, err := s.GetAlpineHostedRepository(context.Background(), "alpine-hosted")
				return repo, nil, httpResponse, err
			},
			check: func(t *testing.T, got any) {
				repo := got.(*sonatyperepoV382.AlpineHostedApiRepository)
				assert.Equal(t, "alpine-hosted", repo.Name)
				assert.Equal(t, "hosted", repo.Type)
				assert.True(t, repo.Online)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.True(t, repo.Storage.StrictContentTypeValidation)
				assert.Equal(t, "ALLOW_ONCE", repo.Storage.WritePolicy)
				assert.Nil(t, repo.Cleanup)
				require.NotNil(t, repo.Component)
				assert.False(t, *repo.Component.ProprietaryComponents)
				assert.Nil(t, repo.AlpineSigning)
			},
		},
		{
			name:           "proxy",
			body:           cloudAlpineProxyBody,
			v382:           &sonatyperepoV382.AlpineProxyApiRepository{},
			expectPath:     cloudAlpineProxyPath + "/alpine-proxy",
			expectFirewall: &audit,
			get: func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
				return s.GetAlpineProxyRepository(context.Background(), "alpine-proxy")
			},
			check: func(t *testing.T, got any) {
				repo := got.(*sonatyperepoV382.AlpineProxyApiRepository)
				assert.Equal(t, "alpine-proxy", repo.Name)
				assert.Equal(t, "proxy", repo.Type)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Nil(t, repo.Storage.WritePolicy, "proxy storage has no writePolicy on Cloud")
				assert.Equal(t, "https://upstream.example.com/alpine/", *repo.Proxy.RemoteUrl)
				assert.Equal(t, int32(1440), repo.Proxy.ContentMaxAge)
				assert.True(t, repo.NegativeCache.Enabled)
				assert.True(t, *repo.HttpClient.AutoBlock)
				require.NotNil(t, repo.HttpClient.Authentication)
				assert.Equal(t, "username", *repo.HttpClient.Authentication.Type)
				assert.Equal(t, "example-user", *repo.HttpClient.Authentication.Username)
				assert.Nil(t, repo.HttpClient.Authentication.Preemptive, "Cloud has no preemptive authentication here")
				assert.Equal(t, "example-rule", *repo.RoutingRuleName)
				assert.Nil(t, repo.RoutingRule, "Cloud only names the routing rule routingRuleName")
				assert.Equal(t, "example-keypair", *repo.AlpineSigning.Keypair)
			},
		},
		{
			name:       "proxy without a firewall",
			body:       cloudAlpineProxyWithoutFirewallBody,
			v382:       &sonatyperepoV382.AlpineProxyApiRepository{},
			expectPath: cloudAlpineProxyPath + "/alpine-proxy",
			get: func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
				return s.GetAlpineProxyRepository(context.Background(), "alpine-proxy")
			},
			check: func(t *testing.T, got any) {
				repo := got.(*sonatyperepoV382.AlpineProxyApiRepository)
				assert.Equal(t, "alpine-proxy", repo.Name)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Nil(t, repo.HttpClient.Authentication)
				assert.Nil(t, repo.RoutingRuleName)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorContains(t, json.Unmarshal([]byte(tc.body), tc.v382), "no value given for required property blobStoreName",
				"the V382 type cannot decode a Cloud body by itself")

			service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, tc.body
			})

			repo, firewallMode, httpResponse, err := tc.get(service)

			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			assert.Equal(t, tc.expectFirewall, firewallMode)
			assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: tc.expectPath}}, fake.received())
			tc.check(t, repo)
		})
	}
}

func TestRepositoryManagementServiceCloudAlpineGetErrors(t *testing.T) {
	gets := []struct {
		name string
		get  func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error)
	}{
		{"group", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetAlpineGroupRepository(context.Background(), "alpine-group")
			return repo, nil, httpResponse, err
		}},
		{"hosted", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetAlpineHostedRepository(context.Background(), "alpine-hosted")
			return repo, nil, httpResponse, err
		}},
		{"proxy", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			return s.GetAlpineProxyRepository(context.Background(), "alpine-proxy")
		}},
	}
	responses := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, ``},
		{"server error", http.StatusInternalServerError, `{}`},
		{"body the Cloud client cannot decode", http.StatusOK, `{"name":"alpine-example"}`},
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

// TestRepositoryManagementServiceCloudAlpineGetNeverNamesBlobStore serves each Alpine read with a
// storage.blobStoreName, which Cloud does not send: the blob store name must still be reported
// absent, because the Cloud API has no blob stores (see cloudReadBridge).
func TestRepositoryManagementServiceCloudAlpineGetNeverNamesBlobStore(t *testing.T) {
	tests := []struct {
		name string
		body string
		get  func(s *repositoryManagementServiceCloud) (string, error)
	}{
		{"group", cloudAlpineGroupBody, func(s *repositoryManagementServiceCloud) (string, error) {
			repo, _, err := s.GetAlpineGroupRepository(context.Background(), "alpine-group")
			if err != nil {
				return "", err
			}
			return repo.Storage.BlobStoreName, nil
		}},
		{"hosted", cloudAlpineHostedBody, func(s *repositoryManagementServiceCloud) (string, error) {
			repo, _, err := s.GetAlpineHostedRepository(context.Background(), "alpine-hosted")
			if err != nil {
				return "", err
			}
			return repo.Storage.BlobStoreName, nil
		}},
		{"proxy", cloudAlpineProxyBody, func(s *repositoryManagementServiceCloud) (string, error) {
			repo, _, _, err := s.GetAlpineProxyRepository(context.Background(), "alpine-proxy")
			if err != nil {
				return "", err
			}
			return repo.Storage.BlobStoreName, nil
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.Replace(tc.body, `"storage" : {`, `"storage" : { "blobStoreName" : "default",`, 1)
			require.Contains(t, body, `"blobStoreName"`)
			service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, body
			})

			blobStoreName, err := tc.get(service)

			require.NoError(t, err)
			assert.True(t, IsAbsentBlobStoreName(blobStoreName))
		})
	}
}

func TestRepositoryManagementServiceCloudAlpineWrites(t *testing.T) {
	quarantine := FirewallModeQuarantine

	groupFromState := sonatyperepoV382.AlpineGroupRepositoryApiRequest{
		Name:   "alpine-group",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Group:         sonatyperepoV382.GroupAttributes{MemberNames: []string{"alpine-hosted", "alpine-proxy"}},
		AlpineSigning: sonatyperepoV382.AlpineSigningRepositoriesAttributes{Keypair: StringPointer("example-keypair")},
	}

	// Cloud requires alpineSigning.keypair, which V382 leaves optional.
	groupWithoutKeypair := groupFromState
	groupWithoutKeypair.AlpineSigning = sonatyperepoV382.AlpineSigningRepositoriesAttributes{}
	groupWithoutKeypairSent := `{
		"name": "alpine-group",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["alpine-hosted", "alpine-proxy"]},
		"alpineSigning": {"keypair": ""}
	}`

	hostedFromState := sonatyperepoV382.AlpineHostedRepositoryApiRequest{
		Name:   "alpine-hosted",
		Online: true,
		Storage: sonatyperepoV382.HostedStorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 "ALLOW_ONCE",
		},
		Cleanup:   &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{}},
		Component: &sonatyperepoV382.ComponentAttributes{ProprietaryComponents: sonatyperepoV382.PtrBool(false)},
	}
	hostedSent := `{
		"name": "alpine-hosted",
		"online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
		"cleanup": {"policyNames": []},
		"component": {"proprietaryComponents": false}
	}`

	proxyFromState := sonatyperepoV382.AlpineProxyRepositoryApiRequest{
		Name:   "alpine-proxy",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
		},
		Proxy: sonatyperepoV382.ProxyAttributes{
			RemoteUrl:      StringPointer("https://upstream.example.com/alpine/"),
			ContentMaxAge:  1440,
			MetadataMaxAge: 1440,
		},
		NegativeCache: sonatyperepoV382.NegativeCacheAttributes{Enabled: true, TimeToLive: 1440},
		HttpClient: sonatyperepoV382.HttpClientAttributes{
			AutoBlock: sonatyperepoV382.PtrBool(true),
			Blocked:   sonatyperepoV382.PtrBool(false),
			Authentication: &sonatyperepoV382.HttpClientConnectionAuthenticationAttributes{
				Type:       StringPointer("username"),
				Username:   StringPointer("example-user"),
				Preemptive: sonatyperepoV382.PtrBool(true),
			},
		},
		RoutingRule:   StringPointer("example-rule"),
		AlpineSigning: sonatyperepoV382.AlpineSigningRepositoriesAttributes{Keypair: StringPointer("example-keypair")},
	}
	proxySent := `{
		"name": "alpine-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://upstream.example.com/alpine/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"autoBlock": true, "blocked": false, "authentication": {"type": "username", "username": "example-user"}},
		"routingRuleName": "example-rule",
		"firewall": {"mode": "QUARANTINE"},
		"alpineSigning": {"keypair": "example-keypair"}
	}`
	proxySentWithoutFirewall := `{
		"name": "alpine-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://upstream.example.com/alpine/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"autoBlock": true, "blocked": false, "authentication": {"type": "username", "username": "example-user"}},
		"routingRuleName": "example-rule",
		"alpineSigning": {"keypair": "example-keypair"}
	}`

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
				return s.CreateAlpineGroupRepository(context.Background(), groupFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudAlpineGroupPath,
			expectBody:   cloudAlpineGroupSent,
		},
		{
			name:   "update group",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateAlpineGroupRepository(context.Background(), "alpine-group", groupFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudAlpineGroupPath + "/alpine-group",
			expectBody:   cloudAlpineGroupSent,
		},
		{
			name:   "create group without a signing keypair",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateAlpineGroupRepository(context.Background(), groupWithoutKeypair)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudAlpineGroupPath,
			expectBody:   groupWithoutKeypairSent,
		},
		{
			name:   "create hosted",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateAlpineHostedRepository(context.Background(), hostedFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudAlpineHostedPath,
			expectBody:   hostedSent,
		},
		{
			name:   "update hosted",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateAlpineHostedRepository(context.Background(), "alpine-hosted", hostedFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudAlpineHostedPath + "/alpine-hosted",
			expectBody:   hostedSent,
		},
		{
			name:   "create proxy",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateAlpineProxyRepository(context.Background(), proxyFromState, &quarantine)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudAlpineProxyPath,
			expectBody:   proxySent,
		},
		{
			name:   "update proxy",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateAlpineProxyRepository(context.Background(), "alpine-proxy", proxyFromState, &quarantine)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudAlpineProxyPath + "/alpine-proxy",
			expectBody:   proxySent,
		},
		{
			name:   "create proxy without a firewall mode",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateAlpineProxyRepository(context.Background(), proxyFromState, nil)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudAlpineProxyPath,
			expectBody:   proxySentWithoutFirewall,
		},
		{
			name:   "update proxy without a firewall mode",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateAlpineProxyRepository(context.Background(), "alpine-proxy", proxyFromState, nil)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudAlpineProxyPath + "/alpine-proxy",
			expectBody:   proxySentWithoutFirewall,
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

		t.Run(tc.name+" rejected", func(t *testing.T) {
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

// TestRepositoryManagementServiceCloudAlpineRoundTrip reads each Cloud-shaped Alpine repository and
// writes it straight back, as an apply with no changes does: what is sent must match what Cloud
// returned, with no blob store name, writePolicy or preemptive added along the way, and the
// routing rule and firewall mode kept.
func TestRepositoryManagementServiceCloudAlpineRoundTrip(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		expectPath string
		roundTrip  func(s *repositoryManagementServiceCloud) error
		expectBody string
	}{
		{
			name:       "group",
			body:       cloudAlpineGroupBody,
			expectPath: cloudAlpineGroupPath + "/alpine-group",
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetAlpineGroupRepository(context.Background(), "alpine-group")
				if err != nil {
					return err
				}
				_, err = s.UpdateAlpineGroupRepository(context.Background(), repo.Name, sonatyperepoV382.AlpineGroupRepositoryApiRequest{
					Name:          repo.Name,
					Online:        repo.Online,
					Storage:       repo.Storage,
					Group:         repo.Group,
					AlpineSigning: repo.AlpineSigning,
				})
				return err
			},
			expectBody: cloudAlpineGroupSent,
		},
		{
			name:       "hosted",
			body:       cloudAlpineHostedBody,
			expectPath: cloudAlpineHostedPath + "/alpine-hosted",
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetAlpineHostedRepository(context.Background(), "alpine-hosted")
				if err != nil {
					return err
				}
				_, err = s.UpdateAlpineHostedRepository(context.Background(), repo.Name, sonatyperepoV382.AlpineHostedRepositoryApiRequest{
					Name:          repo.Name,
					Online:        repo.Online,
					Storage:       repo.Storage,
					Cleanup:       repo.Cleanup,
					Component:     repo.Component,
					AlpineSigning: repo.AlpineSigning,
				})
				return err
			},
			expectBody: `{
				"name": "alpine-hosted",
				"online": true,
				"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
				"component": {"proprietaryComponents": false}
			}`,
		},
		{
			name:       "proxy",
			body:       cloudAlpineProxyBody,
			expectPath: cloudAlpineProxyPath + "/alpine-proxy",
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, firewallMode, _, err := s.GetAlpineProxyRepository(context.Background(), "alpine-proxy")
				if err != nil {
					return err
				}
				_, err = s.UpdateAlpineProxyRepository(context.Background(), repo.Name, sonatyperepoV382.AlpineProxyRepositoryApiRequest{
					Name:          repo.Name,
					Online:        repo.Online,
					Storage:       repo.Storage,
					Cleanup:       repo.Cleanup,
					Proxy:         repo.Proxy,
					NegativeCache: repo.NegativeCache,
					HttpClient:    repo.HttpClient,
					Replication:   repo.Replication,
					RoutingRule:   repo.RoutingRuleName,
					AlpineSigning: repo.AlpineSigning,
				}, firewallMode)
				return err
			},
			expectBody: `{
				"name": "alpine-proxy",
				"online": true,
				"storage": {"strictContentTypeValidation": true},
				"proxy": {"remoteUrl": "https://upstream.example.com/alpine/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
				"negativeCache": {"enabled": true, "timeToLive": 1440},
				"httpClient": {"autoBlock": true, "blocked": false, "authentication": {"type": "username", "username": "example-user"}},
				"routingRuleName": "example-rule",
				"firewall": {"mode": "AUDIT"},
				"alpineSigning": {"keypair": "example-keypair"}
			}`,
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
			assert.Equal(t, tc.expectPath, received[1].Path)
			assert.JSONEq(t, tc.expectBody, received[1].Body)
		})
	}
}
