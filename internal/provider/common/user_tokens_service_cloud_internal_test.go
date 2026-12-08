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
	cloudUserTokensPath = "/service/rest/v1/security/user-tokens"

	// cloudUserTokensBody is the user token configuration shaped like a Sonatype Nexus Repository Cloud
	// response.
	cloudUserTokensBody = `{
  "enabled" : true,
  "protectContent" : false,
  "expirationEnabled" : true,
  "expirationDays" : 30
}`
)

func TestUserTokensServiceCloudServiceStatus(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		expected sonatyperepoV382.UserTokensApiModel
	}{
		{
			name: "every field",
			body: cloudUserTokensBody,
			expected: sonatyperepoV382.UserTokensApiModel{
				Enabled:           sonatyperepoV382.PtrBool(true),
				ProtectContent:    sonatyperepoV382.PtrBool(false),
				ExpirationEnabled: sonatyperepoV382.PtrBool(true),
				ExpirationDays:    sonatyperepoV382.PtrInt32(30),
			},
		},
		{
			name: "disabled, without expiration days",
			body: `{"enabled":false,"protectContent":false,"expirationEnabled":false}`,
			expected: sonatyperepoV382.UserTokensApiModel{
				Enabled:           sonatyperepoV382.PtrBool(false),
				ProtectContent:    sonatyperepoV382.PtrBool(false),
				ExpirationEnabled: sonatyperepoV382.PtrBool(false),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, fake := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, tc.body
			})
			service := NewUserTokensServiceCloud(client)

			status, httpResponse, err := service.ServiceStatus(context.Background())

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			require.NotNil(t, status)
			assert.Equal(t, tc.expected, *status)
			assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudUserTokensPath}}, fake.received())
		})
	}
}

func TestUserTokensServiceCloudSetServiceStatus(t *testing.T) {
	tests := []struct {
		name       string
		body       sonatyperepoV382.UserTokensApiModel
		expectSent string
	}{
		{
			name: "every field",
			body: sonatyperepoV382.UserTokensApiModel{
				Enabled:           sonatyperepoV382.PtrBool(true),
				ProtectContent:    sonatyperepoV382.PtrBool(false),
				ExpirationEnabled: sonatyperepoV382.PtrBool(true),
				ExpirationDays:    sonatyperepoV382.PtrInt32(30),
			},
			expectSent: `{"enabled": true, "protectContent": false, "expirationEnabled": true, "expirationDays": 30}`,
		},
		{
			name:       "only enabled",
			body:       sonatyperepoV382.UserTokensApiModel{Enabled: sonatyperepoV382.PtrBool(false)},
			expectSent: `{"enabled": false}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, fake := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, cloudUserTokensBody
			})
			service := NewUserTokensServiceCloud(client)

			status, httpResponse, err := service.SetServiceStatus(context.Background(), tc.body)

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			require.NotNil(t, status)
			assert.True(t, *status.Enabled)
			assert.Equal(t, int32(30), *status.ExpirationDays)
			received := fake.received()
			require.Len(t, received, 1)
			assert.Equal(t, http.MethodPut, received[0].Method)
			assert.Equal(t, cloudUserTokensPath, received[0].Path)
			assert.JSONEq(t, tc.expectSent, received[0].Body)
		})
	}
}

func TestUserTokensServiceCloudErrors(t *testing.T) {
	calls := []struct {
		name string
		call func(s UserTokensService) (*sonatyperepoV382.UserTokensApiModel, *http.Response, error)
	}{
		{"service status", func(s UserTokensService) (*sonatyperepoV382.UserTokensApiModel, *http.Response, error) {
			return s.ServiceStatus(context.Background())
		}},
		{"set service status", func(s UserTokensService) (*sonatyperepoV382.UserTokensApiModel, *http.Response, error) {
			return s.SetServiceStatus(context.Background(), sonatyperepoV382.UserTokensApiModel{Enabled: sonatyperepoV382.PtrBool(true)})
		}},
	}
	responses := []struct {
		name   string
		status int
		body   string
	}{
		{"forbidden", http.StatusForbidden, `{}`},
		{"bad request", http.StatusBadRequest, `[{"id":"*","message":"invalid"}]`},
		{"server error", http.StatusInternalServerError, ``},
	}

	for _, call := range calls {
		for _, response := range responses {
			t.Run(call.name+" "+response.name, func(t *testing.T) {
				client, _ := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
					return response.status, response.body
				})

				status, httpResponse, err := call.call(NewUserTokensServiceCloud(client))

				require.Error(t, err)
				assert.Nil(t, status)
				require.NotNil(t, httpResponse)
				assert.Equal(t, response.status, httpResponse.StatusCode)
			})
		}
	}
}
