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
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

const cloudPrivilegesPath = "/service/rest/v1/security/privileges"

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
			service := &privilegeServiceCloud{client: client}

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
			service := &privilegeServiceCloud{client: client}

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
