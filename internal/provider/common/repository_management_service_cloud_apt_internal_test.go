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
	cloudAptHostedPath = "/service/rest/v1/repositories/apt/hosted"
	cloudAptProxyPath  = "/service/rest/v1/repositories/apt/proxy"

	// cloudAptHostedBody and cloudAptProxyBody are APT repositories shaped like Nexus Repository
	// Cloud responses: storage has no blobStoreName, proxy storage has no writePolicy, and the
	// proxy's httpClient.authentication has no preemptive. The proxy's firewall is not read.
	cloudAptHostedBody = `{
	  "name" : "apt-hosted",
	  "format" : "apt",
	  "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/apt-hosted",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true,
	    "writePolicy" : "ALLOW"
	  },
	  "cleanup" : {
	    "policyNames" : [ "example-policy" ]
	  },
	  "component" : {
	    "proprietaryComponents" : false
	  },
	  "apt" : {
	    "distribution" : "bionic"
	  },
	  "aptSigning" : {
	    "keypair" : "example-keypair"
	  }
	}`
	cloudAptProxyBody = `{
	  "name" : "apt-proxy",
	  "format" : "apt",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/apt-proxy",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "cleanup" : null,
	  "proxy" : {
	    "remoteUrl" : "https://upstream.example.com/ubuntu/",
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
	  "apt" : {
	    "distribution" : "bionic",
	    "flat" : false
	  }
	}`
)

func TestRepositoryManagementServiceCloudAptGet(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		v382       any
		expectPath string
		get        func(s *repositoryManagementServiceCloud) (any, *http.Response, error)
		check      func(t *testing.T, got any)
	}{
		{
			name:       "hosted",
			body:       cloudAptHostedBody,
			v382:       &sonatyperepoV382.AptHostedApiRepository{},
			expectPath: cloudAptHostedPath + "/apt-hosted",
			get: func(s *repositoryManagementServiceCloud) (any, *http.Response, error) {
				return s.GetAptHostedRepository(context.Background(), "apt-hosted")
			},
			check: func(t *testing.T, got any) {
				repo := got.(*sonatyperepoV382.AptHostedApiRepository)
				assert.Equal(t, "apt-hosted", *repo.Name)
				assert.Equal(t, "apt", *repo.Format)
				assert.Equal(t, "hosted", *repo.Type)
				assert.Equal(t, "https://nexus.example.com/repository/apt-hosted", *repo.Url)
				assert.True(t, repo.Online)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.True(t, repo.Storage.StrictContentTypeValidation)
				assert.Equal(t, "ALLOW", repo.Storage.WritePolicy)
				require.NotNil(t, repo.Cleanup)
				assert.Equal(t, []string{"example-policy"}, repo.Cleanup.PolicyNames)
				assert.Equal(t, "bionic", repo.Apt.Distribution)
				assert.Equal(t, "example-keypair", *repo.AptSigning.Keypair)
			},
		},
		{
			name:       "proxy",
			body:       cloudAptProxyBody,
			v382:       &sonatyperepoV382.AptProxyApiRepository{},
			expectPath: cloudAptProxyPath + "/apt-proxy",
			get: func(s *repositoryManagementServiceCloud) (any, *http.Response, error) {
				return s.GetAptProxyRepository(context.Background(), "apt-proxy")
			},
			check: func(t *testing.T, got any) {
				repo := got.(*sonatyperepoV382.AptProxyApiRepository)
				assert.Equal(t, "apt-proxy", *repo.Name)
				assert.Equal(t, "proxy", *repo.Type)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Nil(t, repo.Storage.WritePolicy, "proxy storage has no writePolicy on Cloud")
				assert.Equal(t, "https://upstream.example.com/ubuntu/", *repo.Proxy.RemoteUrl)
				assert.True(t, repo.NegativeCache.Enabled)
				require.NotNil(t, repo.HttpClient.Authentication)
				assert.Equal(t, "example-user", *repo.HttpClient.Authentication.Username)
				assert.Nil(t, repo.HttpClient.Authentication.Preemptive, "Cloud has no preemptive authentication here")
				assert.Equal(t, "example-rule", *repo.RoutingRuleName)
				assert.Equal(t, "bionic", *repo.Apt.Distribution)
				assert.False(t, repo.Apt.Flat)
				assert.Nil(t, repo.AptSigning)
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

			repo, httpResponse, err := tc.get(service)

			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: tc.expectPath}}, fake.received())
			tc.check(t, repo)
		})
	}
}

func TestRepositoryManagementServiceCloudAptGetErrors(t *testing.T) {
	gets := []struct {
		name string
		get  func(s *repositoryManagementServiceCloud) (any, *http.Response, error)
	}{
		{"hosted", func(s *repositoryManagementServiceCloud) (any, *http.Response, error) {
			return s.GetAptHostedRepository(context.Background(), "apt-hosted")
		}},
		{"proxy", func(s *repositoryManagementServiceCloud) (any, *http.Response, error) {
			return s.GetAptProxyRepository(context.Background(), "apt-proxy")
		}},
	}
	responses := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, ``},
		{"server error", http.StatusInternalServerError, `{}`},
		{"body the Cloud client cannot decode", http.StatusOK, `{"name":"apt-example"}`},
	}

	for _, g := range gets {
		for _, r := range responses {
			t.Run(g.name+" "+r.name, func(t *testing.T) {
				service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
					return r.status, r.body
				})

				repo, httpResponse, err := g.get(service)

				require.Error(t, err)
				assert.Nil(t, repo)
				require.NotNil(t, httpResponse)
				assert.Equal(t, r.status, httpResponse.StatusCode)
			})
		}
	}
}

// TestRepositoryManagementServiceCloudAptGetNeverNamesBlobStore serves each APT read with a
// storage.blobStoreName, which Cloud does not send: the blob store name must still be reported
// absent, because the Cloud API has no blob stores (see cloudReadBridge).
func TestRepositoryManagementServiceCloudAptGetNeverNamesBlobStore(t *testing.T) {
	tests := []struct {
		name string
		body string
		get  func(s *repositoryManagementServiceCloud) (string, error)
	}{
		{"hosted", cloudAptHostedBody, func(s *repositoryManagementServiceCloud) (string, error) {
			repo, _, err := s.GetAptHostedRepository(context.Background(), "apt-hosted")
			if err != nil {
				return "", err
			}
			return repo.Storage.BlobStoreName, nil
		}},
		{"proxy", cloudAptProxyBody, func(s *repositoryManagementServiceCloud) (string, error) {
			repo, _, err := s.GetAptProxyRepository(context.Background(), "apt-proxy")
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

func TestRepositoryManagementServiceCloudAptWrites(t *testing.T) {
	hostedFromState := sonatyperepoV382.AptHostedRepositoryApiRequest{
		Name:   "apt-hosted",
		Online: true,
		Storage: sonatyperepoV382.HostedStorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 "ALLOW",
		},
		Cleanup:    &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{"example-policy"}},
		Component:  &sonatyperepoV382.ComponentAttributes{ProprietaryComponents: sonatyperepoV382.PtrBool(false)},
		Apt:        sonatyperepoV382.AptHostedRepositoriesAttributes{Distribution: "bionic"},
		AptSigning: sonatyperepoV382.AptSigningRepositoriesAttributes{Keypair: StringPointer("example-keypair")},
	}
	hostedSent := `{
		"name": "apt-hosted",
		"online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW"},
		"cleanup": {"policyNames": ["example-policy"]},
		"component": {"proprietaryComponents": false},
		"apt": {"distribution": "bionic"},
		"aptSigning": {"keypair": "example-keypair"}
	}`

	proxyFromState := sonatyperepoV382.AptProxyRepositoryApiRequest{
		Name:   "apt-proxy",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
		},
		Proxy: sonatyperepoV382.ProxyAttributes{
			RemoteUrl:      StringPointer("https://upstream.example.com/ubuntu/"),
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
		Apt:         sonatyperepoV382.AptProxyRepositoriesAttributes{Distribution: StringPointer("bionic"), Flat: false},
	}
	proxySent := `{
		"name": "apt-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://upstream.example.com/ubuntu/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"autoBlock": true, "blocked": false, "authentication": {"type": "username", "username": "example-user"}},
		"routingRuleName": "example-rule",
		"apt": {"distribution": "bionic", "flat": false}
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
			name:   "create hosted",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateAptHostedRepository(context.Background(), hostedFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudAptHostedPath,
			expectBody:   hostedSent,
		},
		{
			name:   "update hosted",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateAptHostedRepository(context.Background(), "apt-hosted", hostedFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudAptHostedPath + "/apt-hosted",
			expectBody:   hostedSent,
		},
		{
			name:   "create proxy",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateAptProxyRepository(context.Background(), proxyFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudAptProxyPath,
			expectBody:   proxySent,
		},
		{
			name:   "update proxy",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateAptProxyRepository(context.Background(), "apt-proxy", proxyFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudAptProxyPath + "/apt-proxy",
			expectBody:   proxySent,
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

// TestRepositoryManagementServiceCloudAptRoundTrip reads each Cloud-shaped APT repository and writes
// it straight back, as an apply with no changes does: what is sent must match what Cloud returned,
// with no blob store name, writePolicy or preemptive added along the way, and the routing rule
// kept. The proxy's firewall is not managed, so it is not sent back.
func TestRepositoryManagementServiceCloudAptRoundTrip(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		expectPath string
		roundTrip  func(s *repositoryManagementServiceCloud) error
		expectBody string
	}{
		{
			name:       "hosted",
			body:       cloudAptHostedBody,
			expectPath: cloudAptHostedPath + "/apt-hosted",
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetAptHostedRepository(context.Background(), "apt-hosted")
				if err != nil {
					return err
				}
				_, err = s.UpdateAptHostedRepository(context.Background(), *repo.Name, sonatyperepoV382.AptHostedRepositoryApiRequest{
					Name:       *repo.Name,
					Online:     repo.Online,
					Storage:    repo.Storage,
					Cleanup:    repo.Cleanup,
					Component:  repo.Component,
					Apt:        repo.Apt,
					AptSigning: repo.AptSigning,
				})
				return err
			},
			expectBody: `{
				"name": "apt-hosted",
				"online": true,
				"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW"},
				"cleanup": {"policyNames": ["example-policy"]},
				"component": {"proprietaryComponents": false},
				"apt": {"distribution": "bionic"},
				"aptSigning": {"keypair": "example-keypair"}
			}`,
		},
		{
			name:       "proxy",
			body:       cloudAptProxyBody,
			expectPath: cloudAptProxyPath + "/apt-proxy",
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetAptProxyRepository(context.Background(), "apt-proxy")
				if err != nil {
					return err
				}
				_, err = s.UpdateAptProxyRepository(context.Background(), *repo.Name, sonatyperepoV382.AptProxyRepositoryApiRequest{
					Name:          *repo.Name,
					Online:        repo.Online,
					Storage:       repo.Storage,
					Cleanup:       repo.Cleanup,
					Proxy:         repo.Proxy,
					NegativeCache: repo.NegativeCache,
					HttpClient:    repo.HttpClient,
					Replication:   repo.Replication,
					RoutingRule:   repo.RoutingRuleName,
					Apt:           repo.Apt,
					AptSigning:    repo.AptSigning,
				})
				return err
			},
			expectBody: `{
				"name": "apt-proxy",
				"online": true,
				"storage": {"strictContentTypeValidation": true},
				"proxy": {"remoteUrl": "https://upstream.example.com/ubuntu/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
				"negativeCache": {"enabled": true, "timeToLive": 1440},
				"httpClient": {"autoBlock": true, "blocked": false, "authentication": {"type": "username", "username": "example-user"}},
				"routingRuleName": "example-rule",
				"apt": {"distribution": "bionic", "flat": false}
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
