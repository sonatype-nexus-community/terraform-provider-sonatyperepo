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
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

const (
	cloudUsersPath      = "/service/rest/v1/security/users"
	cloudUserId         = "jane.doe@example.com"
	cloudUserPath       = cloudUsersPath + "/" + cloudUserId
	cloudUserRolesPath  = cloudUserPath + "/roles"
	cloudOAuth2UserPath = "/service/rest/v1/security/oauth2/users/" + cloudUserId

	// cloudUserBody is a user shaped like a Sonatype Nexus Repository Cloud response.
	cloudUserBody = `{
  "userId" : "jane.doe@example.com",
  "firstName" : "Jane",
  "lastName" : "Doe",
  "emailAddress" : "jane.doe@example.com",
  "source" : "OAuth2",
  "status" : "active",
  "readOnly" : false,
  "roles" : [ "nx-anonymous", "example-role" ],
  "externalRoles" : [ ]
}`

	// cloudUserListBody is a user list shaped like a Sonatype Nexus Repository Cloud response. Its first user's ID contains
	// cloudUserId, so a userId search for cloudUserId matches it as well.
	cloudUserListBody = `[ {
  "userId" : "jane.doe@example.com.example.org",
  "firstName" : "Another",
  "lastName" : "User",
  "emailAddress" : null,
  "source" : "OAuth2",
  "status" : "disabled",
  "readOnly" : true,
  "roles" : [ ],
  "externalRoles" : [ "external-role" ]
}, ` + cloudUserBody + ` ]`

	// cloudUserRolesBody is a user roles response shaped like a Sonatype Nexus Repository Cloud response.
	cloudUserRolesBody = `{
  "userId" : "jane.doe@example.com",
  "roles" : [ "nx-anonymous", "example-role" ],
  "externalRoles" : [ ]
}`
)

// cloudUserRequest is one request received by the fake Sonatype Nexus Repository Cloud server of the user tests. Unlike
// cloudRequest it records the query, which carries the realm and the user ID search.
type cloudUserRequest struct {
	Method string
	Path   string
	Query  string
	Body   string
}

// newCloudUserTestService returns a Cloud users adapter pointed at a fake Sonatype Nexus Repository Cloud server that
// answers every request with status and body, and a function returning the requests the server received.
func newCloudUserTestService(t *testing.T, status int, body string) (*cloudUserServiceCloud, func() []cloudUserRequest) {
	t.Helper()

	var mu sync.Mutex
	var requests []cloudUserRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestBody, _ := io.ReadAll(r.Body)
		mu.Lock()
		requests = append(requests, cloudUserRequest{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Body: string(requestBody)})
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	configuration := sonatyperepoCloud.NewConfiguration()
	configuration.Servers = sonatyperepoCloud.ServerConfigurations{{URL: server.URL + "/service/rest"}}
	received := func() []cloudUserRequest {
		mu.Lock()
		defer mu.Unlock()
		return append([]cloudUserRequest(nil), requests...)
	}
	return &cloudUserServiceCloud{client: sonatyperepoCloud.NewAPIClient(configuration)}, received
}

// assertCloudExampleUser checks user holds what cloudUserBody describes.
func assertCloudExampleUser(t *testing.T, user *sonatyperepoV382.ApiUser) {
	t.Helper()
	require.NotNil(t, user)
	assert.Equal(t, cloudUserId, *user.UserId)
	assert.Equal(t, "Jane", *user.FirstName)
	assert.Equal(t, "Doe", *user.LastName)
	assert.Equal(t, cloudUserId, *user.EmailAddress)
	assert.Equal(t, CLOUD_USER_SOURCE_OAUTH2, *user.Source)
	assert.Equal(t, "active", user.Status)
	assert.False(t, *user.ReadOnly)
	assert.Equal(t, []string{"nx-anonymous", "example-role"}, user.Roles)
	assert.Empty(t, user.ExternalRoles)
}

// TestCloudUserRealms pins the realm that Sonatype Nexus Repository Cloud users are in, and the source the users API
// reports for it. Only the realm is accepted: the source is not a realm.
func TestCloudUserRealms(t *testing.T) {
	assert.Equal(t, []string{"OAuth2Realm"}, AllCloudUserRealms())

	tests := []struct {
		realm        string
		expectSource string
		expectKnown  bool
	}{
		{realm: "OAuth2Realm", expectSource: "OAuth2", expectKnown: true},
		{realm: "OAuth2"},
		{realm: "oauth2realm"},
		{realm: ""},
	}

	for _, tc := range tests {
		t.Run(tc.realm, func(t *testing.T) {
			source, known := CloudUserSourceForRealm(tc.realm)
			assert.Equal(t, tc.expectKnown, known)
			assert.Equal(t, tc.expectSource, source)
		})
	}
}

func TestCloudUserServiceCloudListUsers(t *testing.T) {
	s, received := newCloudUserTestService(t, http.StatusOK, cloudUserListBody)

	users, httpResponse, err := s.ListUsers(context.Background())

	require.NoError(t, err)
	require.NotNil(t, httpResponse)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.Len(t, users, 2)
	assert.Equal(t, "jane.doe@example.com.example.org", *users[0].UserId)
	assert.Nil(t, users[0].EmailAddress, "a null email address stays unset")
	assert.Equal(t, "disabled", users[0].Status)
	assert.True(t, *users[0].ReadOnly)
	assert.Empty(t, users[0].Roles)
	assert.Equal(t, []string{"external-role"}, users[0].ExternalRoles)
	assertCloudExampleUser(t, &users[1])
	assert.Equal(t, []cloudUserRequest{{Method: http.MethodGet, Path: cloudUsersPath}}, received(), "no filter is sent")
}

func TestCloudUserServiceCloudGetUser(t *testing.T) {
	tests := []struct {
		name        string
		userId      string
		body        string
		expectQuery string
		expectFound bool
	}{
		{
			name:        "exact user ID among partial matches",
			userId:      cloudUserId,
			body:        cloudUserListBody,
			expectQuery: "userId=jane.doe%40example.com",
			expectFound: true,
		},
		{
			name:        "only partial matches",
			userId:      "jane.doe",
			body:        cloudUserListBody,
			expectQuery: "userId=jane.doe",
		},
		{
			name:        "user ID in another source",
			userId:      cloudUserId,
			body:        `[ { "userId" : "jane.doe@example.com", "source" : "default", "status" : "active" } ]`,
			expectQuery: "userId=jane.doe%40example.com",
		},
		{
			name:        "no users",
			userId:      cloudUserId,
			body:        `[ ]`,
			expectQuery: "userId=jane.doe%40example.com",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, received := newCloudUserTestService(t, http.StatusOK, tc.body)

			user, httpResponse, err := s.GetUser(context.Background(), CLOUD_USER_REALM_OAUTH2, tc.userId)

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			if tc.expectFound {
				assertCloudExampleUser(t, user)
			} else {
				assert.Nil(t, user)
			}
			assert.Equal(t, []cloudUserRequest{{Method: http.MethodGet, Path: cloudUsersPath, Query: tc.expectQuery}}, received(), "only the user ID is filtered on")
		})
	}
}

func TestCloudUserServiceCloudDeleteUser(t *testing.T) {
	s, received := newCloudUserTestService(t, http.StatusNoContent, "")

	httpResponse, err := s.DeleteUser(context.Background(), CLOUD_USER_REALM_OAUTH2, cloudUserId)

	require.NoError(t, err)
	require.NotNil(t, httpResponse)
	assert.Equal(t, http.StatusNoContent, httpResponse.StatusCode)
	assert.Equal(t, []cloudUserRequest{{Method: http.MethodDelete, Path: cloudUserPath, Query: "realm=OAuth2Realm"}}, received(), "the realm is sent, not the source")
}

// TestCloudUserServiceCloudUnknownRealm checks that a realm the users API does not accept, including the source
// that the users API reports, is refused before any request is sent.
func TestCloudUserServiceCloudUnknownRealm(t *testing.T) {
	calls := []struct {
		name string
		call func(s *cloudUserServiceCloud, realm string) (any, *http.Response, error)
	}{
		{"get", func(s *cloudUserServiceCloud, realm string) (any, *http.Response, error) {
			user, httpResponse, err := s.GetUser(context.Background(), realm, cloudUserId)
			return user, httpResponse, err
		}},
		{"delete", func(s *cloudUserServiceCloud, realm string) (any, *http.Response, error) {
			httpResponse, err := s.DeleteUser(context.Background(), realm, cloudUserId)
			return nil, httpResponse, err
		}},
	}

	for _, call := range calls {
		for _, realm := range []string{CLOUD_USER_SOURCE_OAUTH2, ""} {
			t.Run(call.name+" "+realm, func(t *testing.T) {
				s, received := newCloudUserTestService(t, http.StatusOK, `[ ]`)

				result, httpResponse, err := call.call(s, realm)

				require.Error(t, err)
				assert.Contains(t, err.Error(), `expected one of ["OAuth2Realm"]`)
				assert.Nil(t, result)
				assert.Nil(t, httpResponse)
				assert.Empty(t, received())
			})
		}
	}
}

func TestCloudUserServiceCloudRoles(t *testing.T) {
	tests := []struct {
		name         string
		responseBody string
		call         func(s *cloudUserServiceCloud) ([]string, *http.Response, error)
		expectMethod string
		expectPath   string
		expectBody   string
		expectRoles  []string
	}{
		{
			name:         "get",
			responseBody: cloudUserRolesBody,
			call: func(s *cloudUserServiceCloud) ([]string, *http.Response, error) {
				return s.GetRoles(context.Background(), cloudUserId)
			},
			expectMethod: http.MethodGet,
			expectPath:   cloudUserRolesPath,
			expectRoles:  []string{"nx-anonymous", "example-role"},
		},
		{
			name:         "replace",
			responseBody: cloudUserRolesBody,
			call: func(s *cloudUserServiceCloud) ([]string, *http.Response, error) {
				return s.ReplaceRoles(context.Background(), cloudUserId, []string{"nx-anonymous", "example-role"})
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudUserRolesPath,
			expectBody:   `{"roles": ["nx-anonymous", "example-role"]}`,
			expectRoles:  []string{"nx-anonymous", "example-role"},
		},
		{
			// Cloud omits the roles key of a user without roles.
			name:         "replace with no roles",
			responseBody: `{ "userId" : "jane.doe@example.com" }`,
			call: func(s *cloudUserServiceCloud) ([]string, *http.Response, error) {
				return s.ReplaceRoles(context.Background(), cloudUserId, []string{})
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudUserRolesPath,
			expectBody:   `{"roles": []}`,
		},
		{
			name:         "replace with nil roles sends an empty list",
			responseBody: `{ "userId" : "jane.doe@example.com", "roles" : [ ] }`,
			call: func(s *cloudUserServiceCloud) ([]string, *http.Response, error) {
				return s.ReplaceRoles(context.Background(), cloudUserId, nil)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudUserRolesPath,
			expectBody:   `{"roles": []}`,
		},
		{
			name:         "add",
			responseBody: cloudUserRolesBody,
			call: func(s *cloudUserServiceCloud) ([]string, *http.Response, error) {
				return s.AddRoles(context.Background(), cloudUserId, []string{"example-role"})
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudUserRolesPath + "/add",
			expectBody:   `{"roles": ["example-role"]}`,
			expectRoles:  []string{"nx-anonymous", "example-role"},
		},
		{
			name:         "remove",
			responseBody: `{ "userId" : "jane.doe@example.com", "roles" : [ "nx-anonymous" ] }`,
			call: func(s *cloudUserServiceCloud) ([]string, *http.Response, error) {
				return s.RemoveRoles(context.Background(), cloudUserId, []string{"example-role"})
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudUserRolesPath + "/remove",
			expectBody:   `{"roles": ["example-role"]}`,
			expectRoles:  []string{"nx-anonymous"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, received := newCloudUserTestService(t, http.StatusOK, tc.responseBody)

			roles, httpResponse, err := tc.call(s)

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			if tc.expectRoles == nil {
				assert.Empty(t, roles)
			} else {
				assert.Equal(t, tc.expectRoles, roles)
			}

			requests := received()
			require.Len(t, requests, 1)
			assert.Equal(t, tc.expectMethod, requests[0].Method)
			assert.Equal(t, tc.expectPath, requests[0].Path)
			assert.Empty(t, requests[0].Query, "the user roles API takes no realm")
			if tc.expectBody == "" {
				assert.Empty(t, requests[0].Body)
			} else {
				assert.JSONEq(t, tc.expectBody, requests[0].Body)
			}
		})
	}
}

func TestCloudUserSettableStatuses(t *testing.T) {
	assert.Equal(t, []string{"active", "locked", "disabled"}, AllCloudUserSettableStatuses())
}

func TestCloudUserServiceCloudGetStatus(t *testing.T) {
	tests := []struct {
		name         string
		responseBody string
		expectStatus string
	}{
		{
			name:         "active",
			responseBody: `{ "userId" : "jane.doe@example.com", "status" : "active", "roles" : [ "nx-anonymous" ] }`,
			expectStatus: "active",
		},
		{
			name:         "locked",
			responseBody: `{ "userId" : "jane.doe@example.com", "status" : "locked", "emailAddress" : null }`,
			expectStatus: "locked",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, received := newCloudUserTestService(t, http.StatusOK, tc.responseBody)

			status, httpResponse, err := s.GetStatus(context.Background(), cloudUserId)

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			assert.Equal(t, tc.expectStatus, status)
			assert.Equal(t, []cloudUserRequest{{Method: http.MethodGet, Path: cloudOAuth2UserPath}}, received())
		})
	}
}

func TestCloudUserServiceCloudUpdateStatus(t *testing.T) {
	for _, status := range AllCloudUserSettableStatuses() {
		t.Run(status, func(t *testing.T) {
			s, received := newCloudUserTestService(t, http.StatusNoContent, "")

			httpResponse, err := s.UpdateStatus(context.Background(), cloudUserId, status)

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusNoContent, httpResponse.StatusCode)
			requests := received()
			require.Len(t, requests, 1)
			assert.Equal(t, http.MethodPut, requests[0].Method)
			assert.Equal(t, cloudOAuth2UserPath, requests[0].Path)
			assert.Empty(t, requests[0].Query)
			assert.JSONEq(t, `{"userId": "jane.doe@example.com", "status": "`+status+`"}`, requests[0].Body, "only the user ID and status are sent")
		})
	}
}

func TestCloudUserServiceCloudErrors(t *testing.T) {
	roles := []string{"example-role"}
	calls := []struct {
		name string
		call func(s *cloudUserServiceCloud) (any, *http.Response, error)
	}{
		{"list", func(s *cloudUserServiceCloud) (any, *http.Response, error) {
			users, httpResponse, err := s.ListUsers(context.Background())
			return users, httpResponse, err
		}},
		{"get", func(s *cloudUserServiceCloud) (any, *http.Response, error) {
			user, httpResponse, err := s.GetUser(context.Background(), CLOUD_USER_REALM_OAUTH2, cloudUserId)
			return user, httpResponse, err
		}},
		{"delete", func(s *cloudUserServiceCloud) (any, *http.Response, error) {
			httpResponse, err := s.DeleteUser(context.Background(), CLOUD_USER_REALM_OAUTH2, cloudUserId)
			return nil, httpResponse, err
		}},
		{"get roles", func(s *cloudUserServiceCloud) (any, *http.Response, error) {
			result, httpResponse, err := s.GetRoles(context.Background(), cloudUserId)
			return result, httpResponse, err
		}},
		{"replace roles", func(s *cloudUserServiceCloud) (any, *http.Response, error) {
			result, httpResponse, err := s.ReplaceRoles(context.Background(), cloudUserId, roles)
			return result, httpResponse, err
		}},
		{"add roles", func(s *cloudUserServiceCloud) (any, *http.Response, error) {
			result, httpResponse, err := s.AddRoles(context.Background(), cloudUserId, roles)
			return result, httpResponse, err
		}},
		{"remove roles", func(s *cloudUserServiceCloud) (any, *http.Response, error) {
			result, httpResponse, err := s.RemoveRoles(context.Background(), cloudUserId, roles)
			return result, httpResponse, err
		}},
		{"get status", func(s *cloudUserServiceCloud) (any, *http.Response, error) {
			status, httpResponse, err := s.GetStatus(context.Background(), cloudUserId)
			if status != "" {
				return status, httpResponse, err
			}
			return nil, httpResponse, err
		}},
		{"update status", func(s *cloudUserServiceCloud) (any, *http.Response, error) {
			httpResponse, err := s.UpdateStatus(context.Background(), cloudUserId, USER_STATUS_LOCKED.String())
			return nil, httpResponse, err
		}},
	}
	responses := []struct {
		name   string
		status int
		body   string
	}{
		// The user roles API answers 404 for a user who has not signed in yet.
		{"not found", http.StatusNotFound, ``},
		{"bad request", http.StatusBadRequest, `[{"id":"*","message":"invalid"}]`},
		{"server error", http.StatusInternalServerError, `{}`},
	}

	for _, call := range calls {
		for _, response := range responses {
			t.Run(call.name+" "+response.name, func(t *testing.T) {
				s, _ := newCloudUserTestService(t, response.status, response.body)

				result, httpResponse, err := call.call(s)

				require.Error(t, err)
				assert.Nil(t, result)
				require.NotNil(t, httpResponse)
				assert.Equal(t, response.status, httpResponse.StatusCode)
			})
		}
	}
}
