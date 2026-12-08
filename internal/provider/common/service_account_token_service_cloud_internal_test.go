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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sonatyperepoV397 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v397"
)

const (
	cloudServiceAccountTokensPath = "/service/rest/v1/security/service-account-tokens"

	// cloudServiceAccountTokenCreatedBody is a create response shaped like a Nexus Repository
	// Cloud response. The token value is a placeholder.
	cloudServiceAccountTokenCreatedBody = `{
  "id" : "5f0c7a52-8a43-4c0e-9d0b-2f6f3c1e9a10",
  "name" : "example-service-account",
  "token" : "example-token-value",
  "expiresAt" : "2027-01-04T12:00:00Z"
}`

	// cloudServiceAccountTokenListBody is a service account token list as a JSON array.
	cloudServiceAccountTokenListBody = `[ {
  "id" : "5f0c7a52-8a43-4c0e-9d0b-2f6f3c1e9a10",
  "name" : "example-service-account",
  "description" : "An example service account",
  "roleId" : "nx-anonymous",
  "createdBy" : "example-user",
  "createdAt" : "2026-12-05T12:00:00Z",
  "expiresAt" : "2027-01-04T12:00:00Z",
  "lastUsedAt" : "2026-12-05T13:00:00Z"
}, {
  "id" : "9b1d2e3f-4a5b-4c6d-8e7f-0a1b2c3d4e5f",
  "name" : "other-service-account",
  "roleId" : "nx-anonymous",
  "createdBy" : "example-user",
  "createdAt" : "2026-12-05T12:30:00Z"
} ]`
)

func TestServiceAccountTokenServiceCloudCreate(t *testing.T) {
	tests := []struct {
		name       string
		body       sonatyperepoV397.ServiceAccountCreateXO
		expectSent string
	}{
		{
			name: "every field",
			body: sonatyperepoV397.ServiceAccountCreateXO{
				Name:           "example-service-account",
				RoleId:         "nx-anonymous",
				Description:    StringPointer("An example service account"),
				ExpirationDays: sonatyperepoV397.PtrInt32(30),
			},
			expectSent: `{
				"name": "example-service-account",
				"roleId": "nx-anonymous",
				"description": "An example service account",
				"expirationDays": 30
			}`,
		},
		{
			// Unset optional fields must be omitted, not sent as null.
			name: "only the required fields",
			body: sonatyperepoV397.ServiceAccountCreateXO{
				Name:   "example-service-account",
				RoleId: "nx-anonymous",
			},
			expectSent: `{"name": "example-service-account", "roleId": "nx-anonymous"}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, fake := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, cloudServiceAccountTokenCreatedBody
			})
			service := NewServiceAccountTokenServiceCloud(client)

			created, httpResponse, err := service.CreateServiceAccountToken(context.Background(), tc.body)

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			require.NotNil(t, created)
			assert.Equal(t, "5f0c7a52-8a43-4c0e-9d0b-2f6f3c1e9a10", *created.Id)
			assert.Equal(t, "example-service-account", *created.Name)
			assert.Equal(t, "example-token-value", *created.Token)
			require.NotNil(t, created.ExpiresAt)
			assert.True(t, time.Date(2027, time.January, 4, 12, 0, 0, 0, time.UTC).Equal(*created.ExpiresAt))
			received := fake.received()
			require.Len(t, received, 1)
			assert.Equal(t, http.MethodPost, received[0].Method)
			assert.Equal(t, cloudServiceAccountTokensPath, received[0].Path)
			assert.JSONEq(t, tc.expectSent, received[0].Body)
		})
	}
}

func TestServiceAccountTokenServiceCloudList(t *testing.T) {
	tests := []struct {
		name  string
		body  string
		check func(t *testing.T, tokens []sonatyperepoV397.ServiceAccountXO)
	}{
		{
			name: "array",
			body: cloudServiceAccountTokenListBody,
			check: func(t *testing.T, tokens []sonatyperepoV397.ServiceAccountXO) {
				require.Len(t, tokens, 2)
				assert.Equal(t, "5f0c7a52-8a43-4c0e-9d0b-2f6f3c1e9a10", *tokens[0].Id)
				assert.Equal(t, "example-service-account", *tokens[0].Name)
				assert.Equal(t, "An example service account", *tokens[0].Description)
				assert.Equal(t, "nx-anonymous", *tokens[0].RoleId)
				assert.Equal(t, "example-user", *tokens[0].CreatedBy)
				require.NotNil(t, tokens[0].ExpiresAt)
				assert.Equal(t, 2027, tokens[0].ExpiresAt.Year())
				require.NotNil(t, tokens[0].LastUsedAt)
				assert.Equal(t, "other-service-account", *tokens[1].Name)
				assert.Nil(t, tokens[1].Description)
				assert.Nil(t, tokens[1].ExpiresAt, "a token that never expires has no expiresAt")
			},
		},
		{
			name: "empty array",
			body: `[ ]`,
			check: func(t *testing.T, tokens []sonatyperepoV397.ServiceAccountXO) {
				assert.Empty(t, tokens)
			},
		},
		{
			name: "single object, as the API specification describes",
			body: `{"id":"5f0c7a52-8a43-4c0e-9d0b-2f6f3c1e9a10","name":"example-service-account","roleId":"nx-anonymous"}`,
			check: func(t *testing.T, tokens []sonatyperepoV397.ServiceAccountXO) {
				require.Len(t, tokens, 1)
				assert.Equal(t, "example-service-account", *tokens[0].Name)
			},
		},
		{
			name: "empty body",
			body: ``,
			check: func(t *testing.T, tokens []sonatyperepoV397.ServiceAccountXO) {
				assert.Empty(t, tokens)
			},
		},
		{
			name: "a property V397 does not declare is ignored",
			body: `[{"id":"5f0c7a52-8a43-4c0e-9d0b-2f6f3c1e9a10","name":"example-service-account","notInV397":true}]`,
			check: func(t *testing.T, tokens []sonatyperepoV397.ServiceAccountXO) {
				require.Len(t, tokens, 1)
				assert.Equal(t, "example-service-account", *tokens[0].Name)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, fake := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, tc.body
			})
			service := NewServiceAccountTokenServiceCloud(client)

			tokens, httpResponse, err := service.ListServiceAccountTokens(context.Background())

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			tc.check(t, tokens)
			assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudServiceAccountTokensPath}}, fake.received())

			body, readErr := io.ReadAll(httpResponse.Body)
			require.NoError(t, readErr)
			assert.Equal(t, tc.body, string(body), "the response body stays readable")
		})
	}
}

// TestCloudServiceAccountTokenListNeedsBodyDecode pins why ListServiceAccountTokens decodes the
// body itself: the Cloud client declares the list as a single object and fails on an array.
func TestCloudServiceAccountTokenListNeedsBodyDecode(t *testing.T) {
	client, _ := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudServiceAccountTokenListBody
	})

	_, httpResponse, err := client.SecurityManagementServiceAccountTokensAPI.ListSecurityServiceAccountTokens(context.Background()).Execute()

	require.Error(t, err)
	require.NotNil(t, httpResponse)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
}

func TestServiceAccountTokenServiceCloudListErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"forbidden", http.StatusForbidden, `{"id":"*","message":"forbidden"}`},
		{"server error", http.StatusInternalServerError, ``},
		{"not JSON", http.StatusOK, `<html>nope</html>`},
		{"malformed array", http.StatusOK, `[{"id":`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return tc.status, tc.body
			})
			service := NewServiceAccountTokenServiceCloud(client)

			tokens, httpResponse, err := service.ListServiceAccountTokens(context.Background())

			require.Error(t, err)
			assert.Nil(t, tokens)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
		})
	}
}

func TestServiceAccountTokenServiceCloudDelete(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		expectErr bool
	}{
		{"deleted", http.StatusNoContent, false},
		{"not found", http.StatusNotFound, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, fake := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return tc.status, ""
			})
			service := NewServiceAccountTokenServiceCloud(client)

			httpResponse, err := service.DeleteServiceAccountToken(context.Background(), "5f0c7a52-8a43-4c0e-9d0b-2f6f3c1e9a10")

			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
			assert.Equal(t, []cloudRequest{{
				Method: http.MethodDelete,
				Path:   cloudServiceAccountTokensPath + "/5f0c7a52-8a43-4c0e-9d0b-2f6f3c1e9a10",
			}}, fake.received())
		})
	}
}

func TestServiceAccountTokenServiceCloudCreateErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"bad request", http.StatusBadRequest, `[{"id":"*","message":"invalid"}]`},
		{"forbidden", http.StatusForbidden, `{}`},
		{"server error", http.StatusInternalServerError, ``},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return tc.status, tc.body
			})
			service := NewServiceAccountTokenServiceCloud(client)

			created, httpResponse, err := service.CreateServiceAccountToken(context.Background(), sonatyperepoV397.ServiceAccountCreateXO{
				Name:   "example-service-account",
				RoleId: "nx-anonymous",
			})

			require.Error(t, err)
			assert.Nil(t, created)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
		})
	}
}
