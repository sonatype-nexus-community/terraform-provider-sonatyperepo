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
	cloudAnsibleGalaxyGroupPath  = "/service/rest/v1/repositories/ansiblegalaxy/group"
	cloudAnsibleGalaxyHostedPath = "/service/rest/v1/repositories/ansiblegalaxy/hosted"
	cloudAnsibleGalaxyProxyPath  = "/service/rest/v1/repositories/ansiblegalaxy/proxy"

	// cloudAnsibleGalaxyGroupBody, cloudAnsibleGalaxyHostedBody and cloudAnsibleGalaxyProxyBody are
	// Ansible Galaxy repositories shaped like Sonatype Nexus Repository Cloud responses: storage has no
	// blobStoreName, group and proxy storage has no writePolicy, and the proxy's
	// httpClient.authentication has no preemptive. The proxy's firewall is not read.
	cloudAnsibleGalaxyGroupBody = `{
	  "name" : "ansible-group",
	  "format" : "ansiblegalaxy",
	  "type" : "group",
	  "url" : "https://nexus.example.com/repository/ansible-group",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "group" : {
	    "memberNames" : [ "ansible-hosted", "ansible-proxy" ]
	  }
	}`
	cloudAnsibleGalaxyHostedBody = `{
	  "name" : "ansible-hosted",
	  "format" : "ansiblegalaxy",
	  "type" : "hosted",
	  "url" : "https://nexus.example.com/repository/ansible-hosted",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true,
	    "writePolicy" : "ALLOW_ONCE"
	  },
	  "cleanup" : null,
	  "component" : {
	    "proprietaryComponents" : true
	  }
	}`
	cloudAnsibleGalaxyProxyBody = `{
	  "name" : "ansible-proxy",
	  "format" : "ansiblegalaxy",
	  "type" : "proxy",
	  "url" : "https://nexus.example.com/repository/ansible-proxy",
	  "online" : true,
	  "storage" : {
	    "strictContentTypeValidation" : true
	  },
	  "cleanup" : null,
	  "proxy" : {
	    "remoteUrl" : "https://upstream.example.com/ansible/",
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
	  }
	}`
)

func TestRepositoryManagementServiceCloudAnsibleGalaxyGet(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		v382       any
		expectPath string
		get        func(s *repositoryManagementServiceCloud) (any, *http.Response, error)
		check      func(t *testing.T, got any)
	}{
		{
			name:       "group",
			body:       cloudAnsibleGalaxyGroupBody,
			v382:       &sonatyperepoV382.AnsibleGalaxyGroupApiRepository{},
			expectPath: cloudAnsibleGalaxyGroupPath + "/ansible-group",
			get: func(s *repositoryManagementServiceCloud) (any, *http.Response, error) {
				return s.GetAnsiblegalaxyGroupRepository(context.Background(), "ansible-group")
			},
			check: func(t *testing.T, got any) {
				repo := got.(*sonatyperepoV382.AnsibleGalaxyGroupApiRepository)
				assert.Equal(t, "ansible-group", *repo.Name)
				assert.Equal(t, "ansiblegalaxy", *repo.Format)
				assert.Equal(t, "group", *repo.Type)
				assert.Equal(t, "https://nexus.example.com/repository/ansible-group", *repo.Url)
				assert.True(t, repo.Online)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.True(t, repo.Storage.StrictContentTypeValidation)
				assert.Nil(t, repo.Storage.WritePolicy, "group storage has no writePolicy on Cloud")
				assert.Equal(t, []string{"ansible-hosted", "ansible-proxy"}, repo.Group.MemberNames)
			},
		},
		{
			name:       "hosted",
			body:       cloudAnsibleGalaxyHostedBody,
			v382:       &sonatyperepoV382.AnsibleGalaxyHostedApiRepository{},
			expectPath: cloudAnsibleGalaxyHostedPath + "/ansible-hosted",
			get: func(s *repositoryManagementServiceCloud) (any, *http.Response, error) {
				return s.GetAnsiblegalaxyHostedRepository(context.Background(), "ansible-hosted")
			},
			check: func(t *testing.T, got any) {
				repo := got.(*sonatyperepoV382.AnsibleGalaxyHostedApiRepository)
				assert.Equal(t, "ansible-hosted", *repo.Name)
				assert.Equal(t, "hosted", *repo.Type)
				assert.True(t, repo.Online)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.True(t, repo.Storage.StrictContentTypeValidation)
				assert.Equal(t, "ALLOW_ONCE", repo.Storage.WritePolicy)
				assert.Nil(t, repo.Cleanup)
				require.NotNil(t, repo.Component)
				assert.True(t, *repo.Component.ProprietaryComponents)
			},
		},
		{
			name:       "proxy",
			body:       cloudAnsibleGalaxyProxyBody,
			v382:       &sonatyperepoV382.AnsibleGalaxyProxyApiRepository{},
			expectPath: cloudAnsibleGalaxyProxyPath + "/ansible-proxy",
			get: func(s *repositoryManagementServiceCloud) (any, *http.Response, error) {
				return s.GetAnsiblegalaxyProxyRepository(context.Background(), "ansible-proxy")
			},
			check: func(t *testing.T, got any) {
				repo := got.(*sonatyperepoV382.AnsibleGalaxyProxyApiRepository)
				assert.Equal(t, "ansible-proxy", *repo.Name)
				assert.Equal(t, "proxy", *repo.Type)
				assert.True(t, IsAbsentBlobStoreName(repo.Storage.BlobStoreName))
				assert.Nil(t, repo.Storage.WritePolicy, "proxy storage has no writePolicy on Cloud")
				assert.Equal(t, "https://upstream.example.com/ansible/", *repo.Proxy.RemoteUrl)
				assert.Equal(t, int32(1440), repo.Proxy.MetadataMaxAge)
				assert.True(t, repo.NegativeCache.Enabled)
				assert.False(t, *repo.HttpClient.Blocked)
				require.NotNil(t, repo.HttpClient.Authentication)
				assert.Equal(t, "example-user", *repo.HttpClient.Authentication.Username)
				assert.Nil(t, repo.HttpClient.Authentication.Preemptive, "Cloud has no preemptive authentication here")
				assert.Equal(t, "example-rule", *repo.RoutingRuleName)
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

func TestRepositoryManagementServiceCloudAnsibleGalaxyGetErrors(t *testing.T) {
	gets := []struct {
		name string
		get  func(s *repositoryManagementServiceCloud) (any, *http.Response, error)
	}{
		{"group", func(s *repositoryManagementServiceCloud) (any, *http.Response, error) {
			return s.GetAnsiblegalaxyGroupRepository(context.Background(), "ansible-group")
		}},
		{"hosted", func(s *repositoryManagementServiceCloud) (any, *http.Response, error) {
			return s.GetAnsiblegalaxyHostedRepository(context.Background(), "ansible-hosted")
		}},
		{"proxy", func(s *repositoryManagementServiceCloud) (any, *http.Response, error) {
			return s.GetAnsiblegalaxyProxyRepository(context.Background(), "ansible-proxy")
		}},
	}
	responses := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, ``},
		{"server error", http.StatusInternalServerError, `{}`},
		{"body the Cloud client cannot decode", http.StatusOK, `{"name":"ansible-example"}`},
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

// TestRepositoryManagementServiceCloudAnsibleGalaxyGetNeverNamesBlobStore serves each Ansible Galaxy
// read with a storage.blobStoreName, which Cloud does not send: the blob store name must still be
// reported absent, because the Cloud API has no blob stores (see cloudReadBridge).
func TestRepositoryManagementServiceCloudAnsibleGalaxyGetNeverNamesBlobStore(t *testing.T) {
	tests := []struct {
		name string
		body string
		get  func(s *repositoryManagementServiceCloud) (string, error)
	}{
		{"group", cloudAnsibleGalaxyGroupBody, func(s *repositoryManagementServiceCloud) (string, error) {
			repo, _, err := s.GetAnsiblegalaxyGroupRepository(context.Background(), "ansible-group")
			if err != nil {
				return "", err
			}
			return repo.Storage.BlobStoreName, nil
		}},
		{"hosted", cloudAnsibleGalaxyHostedBody, func(s *repositoryManagementServiceCloud) (string, error) {
			repo, _, err := s.GetAnsiblegalaxyHostedRepository(context.Background(), "ansible-hosted")
			if err != nil {
				return "", err
			}
			return repo.Storage.BlobStoreName, nil
		}},
		{"proxy", cloudAnsibleGalaxyProxyBody, func(s *repositoryManagementServiceCloud) (string, error) {
			repo, _, err := s.GetAnsiblegalaxyProxyRepository(context.Background(), "ansible-proxy")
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

func TestRepositoryManagementServiceCloudAnsibleGalaxyWrites(t *testing.T) {
	groupFromState := sonatyperepoV382.AnsibleGalaxyGroupRepositoryApiRequest{
		Name:   "ansible-group",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 StringPointer("ALLOW"),
		},
		Group: sonatyperepoV382.GroupAttributes{MemberNames: []string{"ansible-hosted", "ansible-proxy"}},
	}
	groupSent := `{
		"name": "ansible-group",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"group": {"memberNames": ["ansible-hosted", "ansible-proxy"]}
	}`

	hostedFromState := sonatyperepoV382.AnsibleGalaxyHostedRepositoryApiRequest{
		Name:   "ansible-hosted",
		Online: true,
		Storage: sonatyperepoV382.HostedStorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
			WritePolicy:                 "ALLOW_ONCE",
		},
		Cleanup:   &sonatyperepoV382.CleanupPolicyAttributes{PolicyNames: []string{"example-policy"}},
		Component: &sonatyperepoV382.ComponentAttributes{ProprietaryComponents: sonatyperepoV382.PtrBool(true)},
	}
	hostedSent := `{
		"name": "ansible-hosted",
		"online": true,
		"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
		"cleanup": {"policyNames": ["example-policy"]},
		"component": {"proprietaryComponents": true}
	}`

	proxyFromState := sonatyperepoV382.AnsibleGalaxyProxyRepositoryApiRequest{
		Name:   "ansible-proxy",
		Online: true,
		Storage: sonatyperepoV382.StorageAttributes{
			BlobStoreName:               DEFAULT_BLOB_STORE_NAME,
			StrictContentTypeValidation: true,
		},
		Proxy: sonatyperepoV382.ProxyAttributes{
			RemoteUrl:      StringPointer("https://upstream.example.com/ansible/"),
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
	}
	proxySent := `{
		"name": "ansible-proxy",
		"online": true,
		"storage": {"strictContentTypeValidation": true},
		"proxy": {"remoteUrl": "https://upstream.example.com/ansible/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
		"negativeCache": {"enabled": true, "timeToLive": 1440},
		"httpClient": {"autoBlock": true, "blocked": false, "authentication": {"type": "username", "username": "example-user"}},
		"routingRuleName": "example-rule"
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
				return s.CreateAnsiblegalaxyGroupRepository(context.Background(), groupFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudAnsibleGalaxyGroupPath,
			expectBody:   groupSent,
		},
		{
			name:   "update group",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateAnsiblegalaxyGroupRepository(context.Background(), "ansible-group", groupFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudAnsibleGalaxyGroupPath + "/ansible-group",
			expectBody:   groupSent,
		},
		{
			name:   "create hosted",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateAnsiblegalaxyHostedRepository(context.Background(), hostedFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudAnsibleGalaxyHostedPath,
			expectBody:   hostedSent,
		},
		{
			name:   "update hosted",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateAnsiblegalaxyHostedRepository(context.Background(), "ansible-hosted", hostedFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudAnsibleGalaxyHostedPath + "/ansible-hosted",
			expectBody:   hostedSent,
		},
		{
			name:   "create proxy",
			status: http.StatusCreated,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.CreateAnsiblegalaxyProxyRepository(context.Background(), proxyFromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudAnsibleGalaxyProxyPath,
			expectBody:   proxySent,
		},
		{
			name:   "update proxy",
			status: http.StatusNoContent,
			write: func(s *repositoryManagementServiceCloud) (*http.Response, error) {
				return s.UpdateAnsiblegalaxyProxyRepository(context.Background(), "ansible-proxy", proxyFromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudAnsibleGalaxyProxyPath + "/ansible-proxy",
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

// TestRepositoryManagementServiceCloudAnsibleGalaxyRoundTrip reads each Cloud-shaped Ansible Galaxy
// repository and writes it straight back, as an apply with no changes does: what is sent must
// match what Cloud returned, with no blob store name, writePolicy or preemptive added along the
// way, and the routing rule kept. The proxy's firewall is not managed, so it is not sent back.
func TestRepositoryManagementServiceCloudAnsibleGalaxyRoundTrip(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		expectPath string
		roundTrip  func(s *repositoryManagementServiceCloud) error
		expectBody string
	}{
		{
			name:       "group",
			body:       cloudAnsibleGalaxyGroupBody,
			expectPath: cloudAnsibleGalaxyGroupPath + "/ansible-group",
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetAnsiblegalaxyGroupRepository(context.Background(), "ansible-group")
				if err != nil {
					return err
				}
				_, err = s.UpdateAnsiblegalaxyGroupRepository(context.Background(), *repo.Name, sonatyperepoV382.AnsibleGalaxyGroupRepositoryApiRequest{
					Name:    *repo.Name,
					Online:  repo.Online,
					Storage: repo.Storage,
					Group:   repo.Group,
				})
				return err
			},
			expectBody: `{
				"name": "ansible-group",
				"online": true,
				"storage": {"strictContentTypeValidation": true},
				"group": {"memberNames": ["ansible-hosted", "ansible-proxy"]}
			}`,
		},
		{
			name:       "hosted",
			body:       cloudAnsibleGalaxyHostedBody,
			expectPath: cloudAnsibleGalaxyHostedPath + "/ansible-hosted",
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetAnsiblegalaxyHostedRepository(context.Background(), "ansible-hosted")
				if err != nil {
					return err
				}
				_, err = s.UpdateAnsiblegalaxyHostedRepository(context.Background(), *repo.Name, sonatyperepoV382.AnsibleGalaxyHostedRepositoryApiRequest{
					Name:      *repo.Name,
					Online:    repo.Online,
					Storage:   repo.Storage,
					Cleanup:   repo.Cleanup,
					Component: repo.Component,
				})
				return err
			},
			expectBody: `{
				"name": "ansible-hosted",
				"online": true,
				"storage": {"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"},
				"component": {"proprietaryComponents": true}
			}`,
		},
		{
			name:       "proxy",
			body:       cloudAnsibleGalaxyProxyBody,
			expectPath: cloudAnsibleGalaxyProxyPath + "/ansible-proxy",
			roundTrip: func(s *repositoryManagementServiceCloud) error {
				repo, _, err := s.GetAnsiblegalaxyProxyRepository(context.Background(), "ansible-proxy")
				if err != nil {
					return err
				}
				_, err = s.UpdateAnsiblegalaxyProxyRepository(context.Background(), *repo.Name, sonatyperepoV382.AnsibleGalaxyProxyRepositoryApiRequest{
					Name:          *repo.Name,
					Online:        repo.Online,
					Storage:       repo.Storage,
					Cleanup:       repo.Cleanup,
					Proxy:         repo.Proxy,
					NegativeCache: repo.NegativeCache,
					HttpClient:    repo.HttpClient,
					Replication:   repo.Replication,
					RoutingRule:   repo.RoutingRuleName,
				})
				return err
			},
			expectBody: `{
				"name": "ansible-proxy",
				"online": true,
				"storage": {"strictContentTypeValidation": true},
				"proxy": {"remoteUrl": "https://upstream.example.com/ansible/", "contentMaxAge": 1440, "metadataMaxAge": 1440},
				"negativeCache": {"enabled": true, "timeToLive": 1440},
				"httpClient": {"autoBlock": true, "blocked": false, "authentication": {"type": "username", "username": "example-user"}},
				"routingRuleName": "example-rule"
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
