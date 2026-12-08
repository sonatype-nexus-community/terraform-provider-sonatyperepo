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
	cloudCargoGroupPath  = "/service/rest/v1/repositories/cargo/group"
	cloudCargoHostedPath = "/service/rest/v1/repositories/cargo/hosted"
	cloudCargoProxyPath  = "/service/rest/v1/repositories/cargo/proxy"

	// cloudCargoGroupBody, cloudCargoHostedBody and cloudCargoProxyBody are Cargo repositories
	// shaped like Sonatype Nexus Repository Cloud responses: storage has no blobStoreName, group and proxy
	// storage has no writePolicy, and the proxy's httpClient.authentication has no preemptive. The
	// hosted repository's cargo.requireAuthentication has no V382 equivalent.
	cloudCargoGroupBody = `{
	  "name" : "cargo-group",
	  "format" : "cargo",
	  "type" : "group",
	  "url" : "https://nexus.example.com/repository/cargo-group",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "group" : {
	    "memberNames" : [ "cargo-hosted", "cargo-proxy" ]
	  },
	  "cargo" : {
	    "requireAuthentication" : true
	  }
	}`
	cloudCargoHostedBody = `{
	  "name" : "cargo-hosted",
	  "format" : "cargo",
	  "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/cargo-hosted",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true,
	    "writePolicy" : "ALLOW_ONCE"
	  },
	  "cleanup" : null,
	  "component" : {
	    "proprietaryComponents" : false
	  },
	  "cargo" : {
	    "requireAuthentication" : true
	  }
	}`
	cloudCargoProxyBody = `{
	  "name" : "cargo-proxy",
	  "format" : "cargo",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/cargo-proxy",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "cleanup" : null,
	  "proxy" : {
	    "remoteUrl" : "https://upstream.example.com/crates/",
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
	    "mode" : "QUARANTINE"
	  },
	  "cargo" : {
	    "requireAuthentication" : false
	  }
	}`
	// cloudCargoProxyWithoutFirewallModeBody is a Cargo proxy repository whose firewall has no mode.
	cloudCargoProxyWithoutFirewallModeBody = `{
	  "name" : "cargo-proxy",
	  "format" : "cargo",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/cargo-proxy",
	  "online" : true,
	  "storage" : { "strictContentTypeValidation" : true },
	  "proxy" : { "remoteUrl" : "https://upstream.example.com/crates/", "contentMaxAge" : 1440, "metadataMaxAge" : 1440 },
	  "negativeCache" : { "enabled" : true, "timeToLive" : 1440 },
	  "httpClient" : { "blocked" : false, "autoBlock" : true },
	  "firewall" : { }
	}`
)

func TestRepositoryManagementServiceCloudCargoGet(t *testing.T) {
	quarantine := FirewallModeQuarantine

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
			body:       cloudCargoGroupBody,
			v382:       &sonatyperepoV382.CargoGroupApiRepository{},
			expectPath: cloudCargoGroupPath + "/cargo-group",
			get: func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
				repo, httpResponse, err := s.GetCargoGroupRepository(context.Background(), "cargo-group")
				return repo, nil, httpResponse, err
			},
			check: func(t *testing.T, got any) {
				repo := got.(*sonatyperepoV382.CargoGroupApiRepository)
				assert.Equal(t, "cargo-group", *repo.Name)
				assert.Equal(t, "cargo", *repo.Format)
				assert.Equal(t, "group", *repo.Type)
				assert.Equal(t, "https://nexus.example.com/repository/cargo-group", *repo.Url)
				assert.True(t, repo.Online)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.True(t, repo.Storage.StrictContentTypeValidation)
				assert.Nil(t, repo.Storage.WritePolicy, "group storage has no writePolicy on Cloud")
				assert.Equal(t, []string{"cargo-hosted", "cargo-proxy"}, repo.Group.MemberNames)
				require.NotNil(t, repo.Cargo)
				assert.True(t, *repo.Cargo.RequireAuthentication)
			},
		},
		{
			name:       "hosted",
			body:       cloudCargoHostedBody,
			v382:       &sonatyperepoV382.SimpleApiHostedRepository{},
			expectPath: cloudCargoHostedPath + "/cargo-hosted",
			get: func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
				repo, httpResponse, err := s.GetCargoHostedRepository(context.Background(), "cargo-hosted")
				return repo, nil, httpResponse, err
			},
			check: func(t *testing.T, got any) {
				repo := got.(*sonatyperepoV382.SimpleApiHostedRepository)
				assert.Equal(t, "cargo-hosted", *repo.Name)
				assert.Equal(t, "hosted", *repo.Type)
				assert.True(t, repo.Online)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.True(t, repo.Storage.StrictContentTypeValidation)
				assert.Equal(t, "ALLOW_ONCE", repo.Storage.WritePolicy)
				assert.Nil(t, repo.Cleanup)
				require.NotNil(t, repo.Component)
				assert.False(t, *repo.Component.ProprietaryComponents)
			},
		},
		{
			name:           "proxy",
			body:           cloudCargoProxyBody,
			v382:           &sonatyperepoV382.CargoProxyApiRepository{},
			expectPath:     cloudCargoProxyPath + "/cargo-proxy",
			expectFirewall: &quarantine,
			get: func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
				return s.GetCargoProxyRepository(context.Background(), "cargo-proxy")
			},
			check: func(t *testing.T, got any) {
				repo := got.(*sonatyperepoV382.CargoProxyApiRepository)
				assert.Equal(t, "cargo-proxy", *repo.Name)
				assert.Equal(t, "proxy", *repo.Type)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Nil(t, repo.Storage.WritePolicy, "proxy storage has no writePolicy on Cloud")
				assert.Equal(t, "https://upstream.example.com/crates/", *repo.Proxy.RemoteUrl)
				assert.True(t, repo.NegativeCache.Enabled)
				require.NotNil(t, repo.HttpClient.Authentication)
				assert.Equal(t, "example-user", *repo.HttpClient.Authentication.Username)
				assert.Nil(t, repo.HttpClient.Authentication.Preemptive, "Cloud has no preemptive authentication here")
				assert.Equal(t, "example-rule", *repo.RoutingRuleName)
				require.NotNil(t, repo.Cargo)
				assert.False(t, *repo.Cargo.RequireAuthentication)
			},
		},
		{
			name:       "proxy with a firewall but no mode",
			body:       cloudCargoProxyWithoutFirewallModeBody,
			v382:       &sonatyperepoV382.CargoProxyApiRepository{},
			expectPath: cloudCargoProxyPath + "/cargo-proxy",
			get: func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
				return s.GetCargoProxyRepository(context.Background(), "cargo-proxy")
			},
			check: func(t *testing.T, got any) {
				repo := got.(*sonatyperepoV382.CargoProxyApiRepository)
				assert.Equal(t, "cargo-proxy", *repo.Name)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Nil(t, repo.Cargo)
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

func TestRepositoryManagementServiceCloudCargoGetErrors(t *testing.T) {
	gets := []struct {
		name string
		get  func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error)
	}{
		{"group", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetCargoGroupRepository(context.Background(), "cargo-group")
			return repo, nil, httpResponse, err
		}},
		{"hosted", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			repo, httpResponse, err := s.GetCargoHostedRepository(context.Background(), "cargo-hosted")
			return repo, nil, httpResponse, err
		}},
		{"proxy", func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error) {
			return s.GetCargoProxyRepository(context.Background(), "cargo-proxy")
		}},
	}
	responses := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, ``},
		{"server error", http.StatusInternalServerError, `{}`},
		{"body the Cloud client cannot decode", http.StatusOK, `{"name":"cargo-example"}`},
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

// TestRepositoryManagementServiceCloudCargoGetNeverNamesBlobStore serves each Cargo read with a
// storage.blobStoreName, which Cloud does not send: the blob store name must still be reported
// absent, because the Cloud API has no blob stores (see cloudReadBridge).
func TestRepositoryManagementServiceCloudCargoGetNeverNamesBlobStore(t *testing.T) {
	tests := []struct {
		name string
		body string
		get  func(s *repositoryManagementServiceCloud) (string, error)
	}{
		{"group", cloudCargoGroupBody, func(s *repositoryManagementServiceCloud) (string, error) {
			repo, _, err := s.GetCargoGroupRepository(context.Background(), "cargo-group")
			if err != nil {
				return "", err
			}
			return repo.Storage.BlobStoreName, nil
		}},
		{"hosted", cloudCargoHostedBody, func(s *repositoryManagementServiceCloud) (string, error) {
			repo, _, err := s.GetCargoHostedRepository(context.Background(), "cargo-hosted")
			if err != nil {
				return "", err
			}
			return repo.Storage.BlobStoreName, nil
		}},
		{"proxy", cloudCargoProxyBody, func(s *repositoryManagementServiceCloud) (string, error) {
			repo, _, _, err := s.GetCargoProxyRepository(context.Background(), "cargo-proxy")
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

func TestRepositoryManagementServiceCloudCargoWrites(t *testing.T) {
	audit := FirewallModeAudit

	groupFromState := sonatyperepoV382.CargoGroupRepositoryApiRequest{
		Name:   "cargo-group",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Group: sonatyperepoV382.GroupAttributes{MemberNames: []string{"cargo-hosted", "cargo-proxy"}},
		Cargo: &sonatyperepoV382.CargoAttributes{RequireAuthentication: sonatyperepoV382.PtrBool(true)},
	}
	groupSent := `{
		"name": "cargo-group",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["cargo-hosted", "cargo-proxy"]},
		"cargo": {"requireAuthentication": true}
	}`

	hostedFromState := sonatyperepoV382.CargoHostedRepositoryApiRequest{
		Name:   "cargo-hosted",
		Online: true,
		Storage: sonatyperepoV382.HostedStorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 "ALLOW_ONCE",
		},
		Component: &sonatyperepoV382.ComponentAttributes{ProprietaryComponents: sonatyperepoV382.PtrBool(false)},
	}
	hostedSent := `{
		"name": "cargo-hosted",
		"online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
		"component": {"proprietaryComponents": false}
	}`

	proxyFromState := sonatyperepoV382.CargoProxyRepositoryApiRequest{
		Name:   "cargo-proxy",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
		},
		Proxy: sonatyperepoV382.ProxyAttributes{
			RemoteUrl:      StringPointer("https://upstream.example.com/crates/"),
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
		RoutingRule: StringPointer("example-rule"),
		Cargo:       &sonatyperepoV382.CargoAttributes{RequireAuthentication: sonatyperepoV382.PtrBool(false)},
	}
	proxySent := `{
		"name": "cargo-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://upstream.example.com/crates/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"autoBlock": true, "blocked": false, "authentication": {"type": "username", "username": "example-user"}},
		"routingRuleName": "example-rule",
		"firewall": {"mode": "AUDIT"},
		"cargo": {"requireAuthentication": false}
	}`
	proxySentWithoutFirewall := `{
		"name": "cargo-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://upstream.example.com/crates/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"autoBlock": true, "blocked": false, "authentication": {"type": "username", "username": "example-user"}},
		"routingRuleName": "example-rule",
		"cargo": {"requireAuthentication": false}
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
				return s.CreateCargoGroupRepository(context.Background(), groupFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudCargoGroupPath,
			expectBody:   groupSent,
		},
		{
			name:   "update group",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateCargoGroupRepository(context.Background(), "cargo-group", groupFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudCargoGroupPath + "/cargo-group",
			expectBody:   groupSent,
		},
		{
			name:   "create hosted",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateCargoHostedRepository(context.Background(), hostedFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudCargoHostedPath,
			expectBody:   hostedSent,
		},
		{
			name:   "update hosted",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateCargoHostedRepository(context.Background(), "cargo-hosted", hostedFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudCargoHostedPath + "/cargo-hosted",
			expectBody:   hostedSent,
		},
		{
			name:   "create proxy",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateCargoProxyRepository(context.Background(), proxyFromState, &audit)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudCargoProxyPath,
			expectBody:   proxySent,
		},
		{
			name:   "update proxy",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateCargoProxyRepository(context.Background(), "cargo-proxy", proxyFromState, &audit)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudCargoProxyPath + "/cargo-proxy",
			expectBody:   proxySent,
		},
		{
			name:   "create proxy without a firewall mode",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateCargoProxyRepository(context.Background(), proxyFromState, nil)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudCargoProxyPath,
			expectBody:   proxySentWithoutFirewall,
		},
		{
			name:   "update proxy without a firewall mode",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateCargoProxyRepository(context.Background(), "cargo-proxy", proxyFromState, nil)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudCargoProxyPath + "/cargo-proxy",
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

// TestRepositoryManagementServiceCloudCargoRoundTrip reads each Cloud-shaped Cargo repository and
// writes it straight back, as an apply with no changes does: what is sent must match what Cloud
// returned, with no blob store name, writePolicy or preemptive added along the way, and the
// routing rule and firewall mode kept. The hosted repository's cargo.requireAuthentication has no
// V382 equivalent, so it is not sent back.
func TestRepositoryManagementServiceCloudCargoRoundTrip(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		expectPath string
		roundTrip  func(s *repositoryManagementServiceCloud) error
		expectBody string
	}{
		{
			name:       "group",
			body:       cloudCargoGroupBody,
			expectPath: cloudCargoGroupPath + "/cargo-group",
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetCargoGroupRepository(context.Background(), "cargo-group")
				if err != nil {
					return err
				}
				_, err = s.UpdateCargoGroupRepository(context.Background(), *repo.Name, sonatyperepoV382.CargoGroupRepositoryApiRequest{
					Name:    *repo.Name,
					Online:  repo.Online,
					Storage: repo.Storage,
					Group:   repo.Group,
					Cargo:   repo.Cargo,
				})
				return err
			},
			expectBody: `{
				"name": "cargo-group",
				"online": true,
				"storage": {"strictContentTypeValidation": true},
				"group": {"memberNames": ["cargo-hosted", "cargo-proxy"]},
				"cargo": {"requireAuthentication": true}
			}`,
		},
		{
			name:       "hosted",
			body:       cloudCargoHostedBody,
			expectPath: cloudCargoHostedPath + "/cargo-hosted",
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetCargoHostedRepository(context.Background(), "cargo-hosted")
				if err != nil {
					return err
				}
				_, err = s.UpdateCargoHostedRepository(context.Background(), *repo.Name, sonatyperepoV382.CargoHostedRepositoryApiRequest{
					Name:      *repo.Name,
					Online:    repo.Online,
					Storage:   repo.Storage,
					Cleanup:   repo.Cleanup,
					Component: repo.Component,
				})
				return err
			},
			expectBody: `{
				"name": "cargo-hosted",
				"online": true,
				"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
				"component": {"proprietaryComponents": false}
			}`,
		},
		{
			name:       "proxy",
			body:       cloudCargoProxyBody,
			expectPath: cloudCargoProxyPath + "/cargo-proxy",
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, firewallMode, _, err := s.GetCargoProxyRepository(context.Background(), "cargo-proxy")
				if err != nil {
					return err
				}
				_, err = s.UpdateCargoProxyRepository(context.Background(), *repo.Name, sonatyperepoV382.CargoProxyRepositoryApiRequest{
					Name:          *repo.Name,
					Online:        repo.Online,
					Storage:       repo.Storage,
					Cleanup:       repo.Cleanup,
					Proxy:         repo.Proxy,
					NegativeCache: repo.NegativeCache,
					HttpClient:    repo.HttpClient,
					Replication:   repo.Replication,
					RoutingRule:   repo.RoutingRuleName,
					Cargo:         repo.Cargo,
				}, firewallMode)
				return err
			},
			expectBody: `{
				"name": "cargo-proxy",
				"online": true,
				"storage": {"strictContentTypeValidation": true},
				"proxy": {"remoteUrl": "https://upstream.example.com/crates/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
				"negativeCache": {"enabled": true, "timeToLive": 1440},
				"httpClient": {"autoBlock": true, "blocked": false, "authentication": {"type": "username", "username": "example-user"}},
				"routingRuleName": "example-rule",
				"firewall": {"mode": "QUARANTINE"},
				"cargo": {"requireAuthentication": false}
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
