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
	cloudRolesPath = "/service/rest/v1/security/roles"
	cloudRolePath  = cloudRolesPath + "/example-role"

	// cloudRoleBody is a role shaped like a Sonatype Nexus Repository Cloud response.
	cloudRoleBody = `{
  "id" : "example-role",
  "source" : "default",
  "name" : "Example Role",
  "description" : "An example role",
  "readOnly" : false,
  "privileges" : [ "nx-repository-view-maven2-*-browse" ],
  "roles" : [ "nx-anonymous" ]
}`

	// cloudRoleListBody is a role list shaped like a Sonatype Nexus Repository Cloud response.
	cloudRoleListBody = `[ {
  "id" : "nx-admin",
  "source" : "default",
  "name" : "nx-admin",
  "description" : "Administrator Role",
  "readOnly" : true,
  "privileges" : [ "nx-all" ],
  "roles" : [ ]
}, ` + cloudRoleBody + ` ]`
)

// assertCloudExampleRole checks role holds what cloudRoleBody describes.
func assertCloudExampleRole(t *testing.T, role *sonatyperepoV382.RoleXOResponse) {
	t.Helper()
	require.NotNil(t, role)
	assert.Equal(t, "example-role", *role.Id)
	assert.Equal(t, "default", *role.Source)
	assert.Equal(t, "Example Role", *role.Name)
	assert.Equal(t, "An example role", *role.Description)
	assert.False(t, *role.ReadOnly)
	assert.Equal(t, []string{"nx-repository-view-maven2-*-browse"}, role.Privileges)
	assert.Equal(t, []string{"nx-anonymous"}, role.Roles)
}

func TestRoleServiceCloudReads(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		read       func(t *testing.T, s *roleServiceCloud) (*http.Response, error)
		expectPath string
	}{
		{
			name: "get",
			body: cloudRoleBody,
			read: func(t *testing.T, s *roleServiceCloud) (*http.Response, error) {
				role, httpResponse, err := s.GetRole(context.Background(), "example-role")
				if err == nil {
					assertCloudExampleRole(t, role)
				}
				return httpResponse, err
			},
			expectPath: cloudRolePath,
		},
		{
			name: "list",
			body: cloudRoleListBody,
			read: func(t *testing.T, s *roleServiceCloud) (*http.Response, error) {
				roles, httpResponse, err := s.GetRoles(context.Background())
				if err == nil {
					require.Len(t, roles, 2)
					assert.Equal(t, "nx-admin", *roles[0].Id)
					assert.True(t, *roles[0].ReadOnly)
					assert.Equal(t, []string{"nx-all"}, roles[0].Privileges)
					assert.Empty(t, roles[0].Roles)
					assertCloudExampleRole(t, &roles[1])
				}
				return httpResponse, err
			},
			expectPath: cloudRolesPath,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, fake := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, tc.body
			})

			httpResponse, err := tc.read(t, &roleServiceCloud{client: client})

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: tc.expectPath}}, fake.received())
		})
	}
}

func TestRoleServiceCloudWrites(t *testing.T) {
	fromState := sonatyperepoV382.RoleXORequest{
		Id:          StringPointer("example-role"),
		Name:        StringPointer("Example Role"),
		Description: StringPointer("An example role"),
		Privileges:  []string{"nx-repository-view-maven2-*-browse"},
		Roles:       []string{"nx-anonymous"},
	}
	sentForState := `{
		"id": "example-role",
		"name": "Example Role",
		"description": "An example role",
		"privileges": ["nx-repository-view-maven2-*-browse"],
		"roles": ["nx-anonymous"]
	}`

	tests := []struct {
		name         string
		status       int
		responseBody string
		write        func(t *testing.T, s *roleServiceCloud) (*http.Response, error)
		expectMethod string
		expectPath   string
		expectBody   string
	}{
		{
			name:         "create",
			status:       http.StatusOK,
			responseBody: cloudRoleBody,
			write: func(t *testing.T, s *roleServiceCloud) (*http.Response, error) {
				role, httpResponse, err := s.CreateRole(context.Background(), fromState)
				if err == nil {
					assertCloudExampleRole(t, role)
				}
				return httpResponse, err
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudRolesPath,
			expectBody:   sentForState,
		},
		{
			name:   "create with only an id and a name",
			status: http.StatusOK,
			responseBody: `{
  "id" : "minimal-role",
  "source" : "default",
  "name" : "minimal-role",
  "readOnly" : false,
  "privileges" : [ ],
  "roles" : [ ]
}`,
			write: func(t *testing.T, s *roleServiceCloud) (*http.Response, error) {
				role, httpResponse, err := s.CreateRole(context.Background(), sonatyperepoV382.RoleXORequest{
					Id:   StringPointer("minimal-role"),
					Name: StringPointer("minimal-role"),
				})
				if err == nil {
					require.NotNil(t, role)
					assert.Equal(t, "minimal-role", *role.Id)
					assert.Nil(t, role.Description)
				}
				return httpResponse, err
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudRolesPath,
			expectBody:   `{"id": "minimal-role", "name": "minimal-role"}`,
		},
		{
			name:   "update",
			status: http.StatusNoContent,
			write: func(t *testing.T, s *roleServiceCloud) (*http.Response, error) {
				return s.UpdateRole(context.Background(), "example-role", fromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudRolePath,
			expectBody:   sentForState,
		},
		{
			// Cloud's RoleXORequest requires both keys; an unset one is sent empty, as by V397.
			name:   "update without an id or a name",
			status: http.StatusNoContent,
			write: func(t *testing.T, s *roleServiceCloud) (*http.Response, error) {
				return s.UpdateRole(context.Background(), "example-role", sonatyperepoV382.RoleXORequest{})
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudRolePath,
			expectBody:   `{"id": "", "name": ""}`,
		},
		{
			name:   "delete",
			status: http.StatusNoContent,
			write: func(t *testing.T, s *roleServiceCloud) (*http.Response, error) {
				return s.DeleteRole(context.Background(), "example-role")
			},
			expectMethod: http.MethodDelete,
			expectPath:   cloudRolePath,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, fake := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return tc.status, tc.responseBody
			})

			httpResponse, err := tc.write(t, &roleServiceCloud{client: client})

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
			received := fake.received()
			require.Len(t, received, 1)
			assert.Equal(t, tc.expectMethod, received[0].Method)
			assert.Equal(t, tc.expectPath, received[0].Path)
			if tc.expectBody == "" {
				assert.Empty(t, received[0].Body)
			} else {
				assert.JSONEq(t, tc.expectBody, received[0].Body)
			}
		})
	}
}

func TestRoleServiceCloudErrors(t *testing.T) {
	body := sonatyperepoV382.RoleXORequest{Id: StringPointer("example-role"), Name: StringPointer("Example Role")}
	calls := []struct {
		name string
		call func(s *roleServiceCloud) (any, *http.Response, error)
	}{
		{"create", func(s *roleServiceCloud) (any, *http.Response, error) {
			role, httpResponse, err := s.CreateRole(context.Background(), body)
			return role, httpResponse, err
		}},
		{"get", func(s *roleServiceCloud) (any, *http.Response, error) {
			role, httpResponse, err := s.GetRole(context.Background(), "example-role")
			return role, httpResponse, err
		}},
		{"update", func(s *roleServiceCloud) (any, *http.Response, error) {
			httpResponse, err := s.UpdateRole(context.Background(), "example-role", body)
			return nil, httpResponse, err
		}},
		{"delete", func(s *roleServiceCloud) (any, *http.Response, error) {
			httpResponse, err := s.DeleteRole(context.Background(), "example-role")
			return nil, httpResponse, err
		}},
		{"list", func(s *roleServiceCloud) (any, *http.Response, error) {
			roles, httpResponse, err := s.GetRoles(context.Background())
			return roles, httpResponse, err
		}},
	}
	responses := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, ``},
		{"bad request", http.StatusBadRequest, `[{"id":"*","message":"invalid"}]`},
		{"server error", http.StatusInternalServerError, `{}`},
	}

	for _, call := range calls {
		for _, response := range responses {
			t.Run(call.name+" "+response.name, func(t *testing.T) {
				client, _ := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
					return response.status, response.body
				})

				result, httpResponse, err := call.call(&roleServiceCloud{client: client})

				require.Error(t, err)
				assert.Nil(t, result)
				require.NotNil(t, httpResponse)
				assert.Equal(t, response.status, httpResponse.StatusCode)
			})
		}
	}
}
