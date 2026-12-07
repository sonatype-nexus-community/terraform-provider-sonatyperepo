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
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

const (
	cloudPrivilegesPath = "/service/rest/v1/security/privileges"
	cloudPrivilegePath  = cloudPrivilegesPath + "/example-privilege"
)

// cloudPrivilegeListBody is a privilege list shaped like a Nexus Repository Cloud response, with
// one privilege of each type Cloud can create.
const cloudPrivilegeListBody = `[ {
  "type" : "wildcard",
  "name" : "nx-all",
  "description" : "All permissions",
  "readOnly" : true,
  "pattern" : "nexus:*"
}, {
  "type" : "application",
  "name" : "example-application",
  "description" : "Example application privilege",
  "readOnly" : false,
  "domain" : "users",
  "actions" : [ "READ" ]
}, {
  "type" : "repository-view",
  "name" : "example-repository-view",
  "description" : "Example repository view privilege",
  "readOnly" : false,
  "format" : "maven2",
  "repository" : "example-hosted",
  "actions" : [ "BROWSE", "READ" ]
}, {
  "type" : "repository-admin",
  "name" : "example-repository-admin",
  "description" : "Example repository admin privilege",
  "readOnly" : false,
  "format" : "*",
  "repository" : "*",
  "actions" : [ "ALL" ]
}, {
  "type" : "repository-content-selector",
  "name" : "example-content-selector",
  "description" : "Example content selector privilege",
  "readOnly" : false,
  "format" : "maven2",
  "repository" : "example-hosted",
  "contentSelector" : "example-selector",
  "actions" : [ "READ" ]
} ]`

// newCloudSecurityTestClient returns a Nexus Repository Cloud API client pointed at a fake Cloud
// server (see newCloudRepositoryTestService), for the security service adapter tests.
func newCloudSecurityTestClient(t *testing.T, respond func(r cloudRequest) (int, string)) (*sonatyperepoCloud.APIClient, *cloudTestServer) {
	t.Helper()
	repository, fake := newCloudRepositoryTestService(t, respond)
	return repository.client, fake
}

// TestNewServicesCloudSecurityAdaptersUseClient checks that every security service adapter
// returned by NewServicesCloud calls the Cloud client it was given.
func TestNewServicesCloudSecurityAdaptersUseClient(t *testing.T) {
	client := sonatyperepoCloud.NewAPIClient(sonatyperepoCloud.NewConfiguration())
	services := NewServicesCloud(client)

	tests := []struct {
		name    string
		service any
	}{
		{"Privilege", services.Privilege},
		{"ContentSelector", services.ContentSelector},
		{"Role", services.Role},
		{"UserTokens", services.UserTokens},
		{"ServiceAccountTokens", services.ServiceAccountTokens},
		{"CloudUsers", services.CloudUsers},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.NotNil(t, tc.service)
			field := reflect.ValueOf(tc.service).Elem().FieldByName("client")
			require.True(t, field.IsValid(), "the adapter has a client field")
			assert.Equal(t, reflect.ValueOf(client).Pointer(), field.Pointer())
		})
	}
}

func TestPrivilegeServiceCloudGetAllPrivileges(t *testing.T) {
	tests := []struct {
		name  string
		body  string
		check func(t *testing.T, privileges []sonatyperepoV382.ApiPrivilegeRequest)
	}{
		{
			name: "one privilege of each type",
			body: cloudPrivilegeListBody,
			check: func(t *testing.T, privileges []sonatyperepoV382.ApiPrivilegeRequest) {
				require.Len(t, privileges, 5)

				assert.Equal(t, "nx-all", privileges[0].Name)
				assert.Equal(t, "wildcard", privileges[0].Type)
				assert.Equal(t, "nexus:*", *privileges[0].Pattern)
				assert.True(t, *privileges[0].ReadOnly)

				assert.Equal(t, "application", privileges[1].Type)
				assert.Equal(t, "users", *privileges[1].Domain)
				assert.Equal(t, []string{"READ"}, privileges[1].Actions)
				assert.False(t, *privileges[1].ReadOnly)

				assert.Equal(t, "repository-view", privileges[2].Type)
				assert.Equal(t, "maven2", *privileges[2].Format)
				assert.Equal(t, "example-hosted", *privileges[2].Repository)
				assert.Equal(t, []string{"BROWSE", "READ"}, privileges[2].Actions)

				assert.Equal(t, "repository-admin", privileges[3].Type)
				assert.Equal(t, "*", *privileges[3].Repository)

				assert.Equal(t, "repository-content-selector", privileges[4].Type)
				assert.Equal(t, "example-selector", *privileges[4].ContentSelector)
				assert.Nil(t, privileges[4].ScriptName)
				assert.Nil(t, privileges[4].Pattern)
			},
		},
		{
			name: "empty list",
			body: `[ ]`,
			check: func(t *testing.T, privileges []sonatyperepoV382.ApiPrivilegeRequest) {
				assert.Empty(t, privileges)
			},
		},
		{
			// The V382 type rejects unknown properties; the bridge must drop them.
			name: "a property V382 does not declare is dropped",
			body: `[{"type":"wildcard","name":"nx-all","pattern":"nexus:*","notInV382":"x"}]`,
			check: func(t *testing.T, privileges []sonatyperepoV382.ApiPrivilegeRequest) {
				require.Len(t, privileges, 1)
				assert.Equal(t, "nx-all", privileges[0].Name)
				assert.Equal(t, "nexus:*", *privileges[0].Pattern)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, fake := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, tc.body
			})
			service := newPrivilegeServiceCloud(client)

			privileges, httpResponse, err := service.GetAllPrivileges(context.Background())

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			tc.check(t, privileges)
			assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudPrivilegesPath}}, fake.received())
		})
	}
}

func TestPrivilegeServiceCloudGetAllPrivilegesErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"forbidden", http.StatusForbidden, `{}`},
		{"server error", http.StatusInternalServerError, ``},
		{"body the Cloud client cannot decode", http.StatusOK, `[{"name":"no-type"}]`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return tc.status, tc.body
			})
			service := newPrivilegeServiceCloud(client)

			privileges, httpResponse, err := service.GetAllPrivileges(context.Background())

			require.Error(t, err)
			assert.Nil(t, privileges)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
		})
	}
}

// TestCloudPrivilegeWithUnknownPropertyNeedsBridge pins why GetAllPrivileges bridges rather than
// re-decoding Cloud's JSON directly: the V382 type rejects a property it does not declare,
// which the Cloud type keeps and writes back out.
func TestCloudPrivilegeWithUnknownPropertyNeedsBridge(t *testing.T) {
	var cloud sonatyperepoCloud.ApiPrivilegeRequest
	require.NoError(t, json.Unmarshal([]byte(`{"type":"wildcard","name":"nx-all","notInV382":"x"}`), &cloud))
	marshalled, err := json.Marshal(cloud)
	require.NoError(t, err)

	var direct sonatyperepoV382.ApiPrivilegeRequest
	require.Error(t, json.Unmarshal(marshalled, &direct))

	var bridged sonatyperepoV382.ApiPrivilegeRequest
	require.NoError(t, jsonBridge(cloud, &bridged))
	assert.Equal(t, "nx-all", bridged.Name)
}

func TestPrivilegeServiceCloudGetPrivilege(t *testing.T) {
	tests := []struct {
		name  string
		body  string
		check func(t *testing.T, privilege *sonatyperepoV382.ApiPrivilegeRequest)
	}{
		{
			name: "application",
			body: `{"type":"application","name":"example-privilege","description":"Example privilege","readOnly":false,"domain":"users","actions":["READ"]}`,
			check: func(t *testing.T, privilege *sonatyperepoV382.ApiPrivilegeRequest) {
				assert.Equal(t, "application", privilege.Type)
				assert.Equal(t, "users", *privilege.Domain)
				assert.Equal(t, []string{"READ"}, privilege.Actions)
			},
		},
		{
			name: "repository-admin",
			body: `{"type":"repository-admin","name":"example-privilege","description":"Example privilege","readOnly":false,"format":"*","repository":"*","actions":["ALL"]}`,
			check: func(t *testing.T, privilege *sonatyperepoV382.ApiPrivilegeRequest) {
				assert.Equal(t, "repository-admin", privilege.Type)
				assert.Equal(t, "*", *privilege.Format)
				assert.Equal(t, "*", *privilege.Repository)
				assert.Equal(t, []string{"ALL"}, privilege.Actions)
			},
		},
		{
			name: "repository-content-selector",
			body: `{"type":"repository-content-selector","name":"example-privilege","description":"Example privilege","readOnly":false,"format":"maven2","repository":"example-hosted","contentSelector":"example-selector","actions":["READ"]}`,
			check: func(t *testing.T, privilege *sonatyperepoV382.ApiPrivilegeRequest) {
				assert.Equal(t, "repository-content-selector", privilege.Type)
				assert.Equal(t, "maven2", *privilege.Format)
				assert.Equal(t, "example-hosted", *privilege.Repository)
				assert.Equal(t, "example-selector", *privilege.ContentSelector)
				assert.Equal(t, []string{"READ"}, privilege.Actions)
			},
		},
		{
			name: "repository-view",
			body: `{"type":"repository-view","name":"example-privilege","description":"Example privilege","readOnly":false,"format":"maven2","repository":"example-hosted","actions":["BROWSE","READ"]}`,
			check: func(t *testing.T, privilege *sonatyperepoV382.ApiPrivilegeRequest) {
				assert.Equal(t, "repository-view", privilege.Type)
				assert.Equal(t, "maven2", *privilege.Format)
				assert.Equal(t, "example-hosted", *privilege.Repository)
				assert.Equal(t, []string{"BROWSE", "READ"}, privilege.Actions)
				assert.Nil(t, privilege.ContentSelector)
			},
		},
		{
			name: "wildcard",
			body: `{"type":"wildcard","name":"example-privilege","description":"Example privilege","readOnly":false,"pattern":"nexus:repository-view:*"}`,
			check: func(t *testing.T, privilege *sonatyperepoV382.ApiPrivilegeRequest) {
				assert.Equal(t, "wildcard", privilege.Type)
				assert.Equal(t, "nexus:repository-view:*", *privilege.Pattern)
				assert.Empty(t, privilege.Actions)
			},
		},
		{
			// The V382 type rejects unknown properties; the bridge must drop them.
			name: "a property V382 does not declare is dropped",
			body: `{"type":"wildcard","name":"example-privilege","description":"Example privilege","readOnly":false,"pattern":"nexus:*","notInV382":"x"}`,
			check: func(t *testing.T, privilege *sonatyperepoV382.ApiPrivilegeRequest) {
				assert.Equal(t, "nexus:*", *privilege.Pattern)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, fake := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, tc.body
			})

			privilege, httpResponse, err := newPrivilegeServiceCloud(client).GetPrivilege(context.Background(), "example-privilege")

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			require.NotNil(t, privilege)
			assert.Equal(t, "example-privilege", privilege.Name)
			assert.Equal(t, "Example privilege", *privilege.Description)
			assert.False(t, *privilege.ReadOnly)
			tc.check(t, privilege)
			assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudPrivilegePath}}, fake.received())
		})
	}
}

func TestPrivilegeServiceCloudGetPrivilegeErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, ``},
		{"forbidden", http.StatusForbidden, `{}`},
		{"server error", http.StatusInternalServerError, ``},
		{"body the Cloud client cannot decode", http.StatusOK, `{"name":"no-type"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return tc.status, tc.body
			})

			privilege, httpResponse, err := newPrivilegeServiceCloud(client).GetPrivilege(context.Background(), "example-privilege")

			require.Error(t, err)
			assert.Nil(t, privilege)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
		})
	}
}

// cloudPrivilegeWrite is one PrivilegeService write operation, with the request the Cloud adapter
// is expected to send for it.
type cloudPrivilegeWrite struct {
	name         string
	write        func(s *privilegeServiceCloud) (*http.Response, error)
	expectMethod string
	expectPath   string
	expectBody   string
}

// cloudPrivilegeWrites returns every write operation of the Cloud PrivilegeService adapter, each
// with a request body as the privilege resources build it.
func cloudPrivilegeWrites() []cloudPrivilegeWrite {
	ctx := context.Background()
	name := StringPointer("example-privilege")
	description := StringPointer("Example privilege")

	application := sonatyperepoV382.ApiPrivilegeApplicationRequest{Name: name, Description: description, Domain: StringPointer("users"), Actions: []string{"READ"}}
	applicationJSON := `{"name":"example-privilege","description":"Example privilege","domain":"users","actions":["READ"]}`
	admin := sonatyperepoV382.ApiPrivilegeRepositoryAdminRequest{Name: name, Description: description, Format: StringPointer("*"), Repository: StringPointer("*"), Actions: []string{"ALL"}}
	adminJSON := `{"name":"example-privilege","description":"Example privilege","format":"*","repository":"*","actions":["ALL"]}`
	contentSelector := sonatyperepoV382.ApiPrivilegeRepositoryContentSelectorRequest{
		Name: name, Description: description, Format: StringPointer("maven2"), Repository: StringPointer("example-hosted"),
		ContentSelector: StringPointer("example-selector"), Actions: []string{"READ"},
	}
	contentSelectorJSON := `{"name":"example-privilege","description":"Example privilege","format":"maven2","repository":"example-hosted","contentSelector":"example-selector","actions":["READ"]}`
	view := sonatyperepoV382.ApiPrivilegeRepositoryViewRequest{Name: name, Description: description, Format: StringPointer("maven2"), Repository: StringPointer("example-hosted"), Actions: []string{"BROWSE", "READ"}}
	viewJSON := `{"name":"example-privilege","description":"Example privilege","format":"maven2","repository":"example-hosted","actions":["BROWSE","READ"]}`
	wildcard := sonatyperepoV382.ApiPrivilegeWildcardRequest{Name: name, Description: description, Pattern: StringPointer("nexus:repository-view:*")}
	wildcardJSON := `{"name":"example-privilege","description":"Example privilege","pattern":"nexus:repository-view:*"}`

	return []cloudPrivilegeWrite{
		{
			name: "create application",
			write: func(s *privilegeServiceCloud) (*http.Response, error) {
				return s.CreateApplicationPrivilege(ctx, application)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudPrivilegesPath + "/application",
			expectBody:   applicationJSON,
		},
		{
			name: "update application",
			write: func(s *privilegeServiceCloud) (*http.Response, error) {
				return s.UpdateApplicationPrivilege(ctx, "example-privilege", application)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudPrivilegesPath + "/application/example-privilege",
			expectBody:   applicationJSON,
		},
		{
			name: "create repository-admin",
			write: func(s *privilegeServiceCloud) (*http.Response, error) {
				return s.CreateRepositoryAdminPrivilege(ctx, admin)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudPrivilegesPath + "/repository-admin",
			expectBody:   adminJSON,
		},
		{
			name: "update repository-admin",
			write: func(s *privilegeServiceCloud) (*http.Response, error) {
				return s.UpdateRepositoryAdminPrivilege(ctx, "example-privilege", admin)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudPrivilegesPath + "/repository-admin/example-privilege",
			expectBody:   adminJSON,
		},
		{
			name: "create repository-content-selector",
			write: func(s *privilegeServiceCloud) (*http.Response, error) {
				return s.CreateRepositoryContentSelectorPrivilege(ctx, contentSelector)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudPrivilegesPath + "/repository-content-selector",
			expectBody:   contentSelectorJSON,
		},
		{
			name: "update repository-content-selector",
			write: func(s *privilegeServiceCloud) (*http.Response, error) {
				return s.UpdateRepositoryContentSelectorPrivilege(ctx, "example-privilege", contentSelector)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudPrivilegesPath + "/repository-content-selector/example-privilege",
			expectBody:   contentSelectorJSON,
		},
		{
			name: "create repository-view",
			write: func(s *privilegeServiceCloud) (*http.Response, error) {
				return s.CreateRepositoryViewPrivilege(ctx, view)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudPrivilegesPath + "/repository-view",
			expectBody:   viewJSON,
		},
		{
			name: "update repository-view",
			write: func(s *privilegeServiceCloud) (*http.Response, error) {
				return s.UpdateRepositoryViewPrivilege(ctx, "example-privilege", view)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudPrivilegesPath + "/repository-view/example-privilege",
			expectBody:   viewJSON,
		},
		{
			name: "create wildcard",
			write: func(s *privilegeServiceCloud) (*http.Response, error) {
				return s.CreateWildcardPrivilege(ctx, wildcard)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudPrivilegesPath + "/wildcard",
			expectBody:   wildcardJSON,
		},
		{
			name: "update wildcard",
			write: func(s *privilegeServiceCloud) (*http.Response, error) {
				return s.UpdateWildcardPrivilege(ctx, "example-privilege", wildcard)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudPrivilegesPath + "/wildcard/example-privilege",
			expectBody:   wildcardJSON,
		},
		{
			name: "delete",
			write: func(s *privilegeServiceCloud) (*http.Response, error) {
				return s.DeletePrivilege(ctx, "example-privilege")
			},
			expectMethod: http.MethodDelete,
			expectPath:   cloudPrivilegePath,
		},
	}
}

func TestPrivilegeServiceCloudWrites(t *testing.T) {
	for _, tc := range cloudPrivilegeWrites() {
		t.Run(tc.name, func(t *testing.T) {
			status := http.StatusNoContent
			if tc.expectMethod == http.MethodPost {
				status = http.StatusCreated
			}
			client, fake := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return status, ``
			})

			httpResponse, err := tc.write(newPrivilegeServiceCloud(client))

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, status, httpResponse.StatusCode)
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

// TestPrivilegeServiceCloudWritesUnsetValues checks that a value V382 leaves unset is still sent
// with the key the Cloud request type requires.
func TestPrivilegeServiceCloudWritesUnsetValues(t *testing.T) {
	ctx := context.Background()
	name := StringPointer("example-privilege")

	tests := []struct {
		name       string
		write      func(s *privilegeServiceCloud) (*http.Response, error)
		expectBody string
	}{
		{
			name: "application",
			write: func(s *privilegeServiceCloud) (*http.Response, error) {
				return s.CreateApplicationPrivilege(ctx, sonatyperepoV382.ApiPrivilegeApplicationRequest{Name: name, Actions: []string{}})
			},
			expectBody: `{"name":"example-privilege","domain":"","actions":[]}`,
		},
		{
			name: "repository-admin",
			write: func(s *privilegeServiceCloud) (*http.Response, error) {
				return s.CreateRepositoryAdminPrivilege(ctx, sonatyperepoV382.ApiPrivilegeRepositoryAdminRequest{Name: name})
			},
			expectBody: `{"name":"example-privilege","format":"","repository":"","actions":[]}`,
		},
		{
			name: "repository-content-selector",
			write: func(s *privilegeServiceCloud) (*http.Response, error) {
				return s.CreateRepositoryContentSelectorPrivilege(ctx, sonatyperepoV382.ApiPrivilegeRepositoryContentSelectorRequest{Name: name})
			},
			expectBody: `{"name":"example-privilege","format":"","repository":"","contentSelector":"","actions":[]}`,
		},
		{
			name: "repository-view",
			write: func(s *privilegeServiceCloud) (*http.Response, error) {
				return s.CreateRepositoryViewPrivilege(ctx, sonatyperepoV382.ApiPrivilegeRepositoryViewRequest{Name: name})
			},
			expectBody: `{"name":"example-privilege","format":"","repository":"","actions":[]}`,
		},
		{
			name: "wildcard",
			write: func(s *privilegeServiceCloud) (*http.Response, error) {
				return s.CreateWildcardPrivilege(ctx, sonatyperepoV382.ApiPrivilegeWildcardRequest{Name: name})
			},
			expectBody: `{"name":"example-privilege","pattern":""}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, fake := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return http.StatusCreated, ``
			})

			_, err := tc.write(newPrivilegeServiceCloud(client))

			require.NoError(t, err)
			received := fake.received()
			require.Len(t, received, 1)
			assert.JSONEq(t, tc.expectBody, received[0].Body)
		})
	}
}

func TestPrivilegeServiceCloudWriteErrors(t *testing.T) {
	responses := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, ``},
		{"bad request", http.StatusBadRequest, `[{"id":"*","message":"invalid"}]`},
		{"server error", http.StatusInternalServerError, `{}`},
	}

	for _, write := range cloudPrivilegeWrites() {
		for _, response := range responses {
			t.Run(write.name+" "+response.name, func(t *testing.T) {
				client, _ := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
					return response.status, response.body
				})

				httpResponse, err := write.write(newPrivilegeServiceCloud(client))

				require.Error(t, err)
				require.NotNil(t, httpResponse)
				assert.Equal(t, response.status, httpResponse.StatusCode)
			})
		}
	}
}

// TestPrivilegeServiceCloudScriptPrivilegesUnsupported checks that the script privilege operations
// fail without sending a request, as Nexus Repository Cloud has no script privileges, and keep the
// contract of every unsupported method: an error wrapping errCloudUnsupported and a non-nil
// response that no caller mistakes for "not found".
func TestPrivilegeServiceCloudScriptPrivilegesUnsupported(t *testing.T) {
	body := sonatyperepoV382.ApiPrivilegeScriptRequest{
		Name:       StringPointer("example-privilege"),
		ScriptName: StringPointer("example-script"),
		Actions:    []string{"RUN"},
	}
	tests := []struct {
		name  string
		write func(s *privilegeServiceCloud) (*http.Response, error)
	}{
		{"create", func(s *privilegeServiceCloud) (*http.Response, error) {
			return s.CreateScriptPrivilege(context.Background(), body)
		}},
		{"update", func(s *privilegeServiceCloud) (*http.Response, error) {
			return s.UpdateScriptPrivilege(context.Background(), "example-privilege", body)
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, fake := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return http.StatusCreated, ``
			})

			httpResponse, err := tc.write(newPrivilegeServiceCloud(client))

			require.Error(t, err)
			assert.True(t, errors.Is(err, errCloudUnsupported))
			assert.EqualError(t, err, "script privileges are not supported on Nexus Repository Cloud: "+cloudNotSupportedScriptPrivilege.Reason)
			assertCloudUnsupportedResponse(t, httpResponse)
			assert.Empty(t, fake.received(), "no request is sent")
		})
	}
}
