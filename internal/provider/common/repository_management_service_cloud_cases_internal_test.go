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
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cloudRepositoryReadCase is one Get call on the Cloud adapter against a fake Nexus Repository
// Cloud server that answers 200 with body. read makes the call, checks what it returned and
// hands back the HTTP response.
type cloudRepositoryReadCase struct {
	name string
	body string
	path string
	read func(t *testing.T, s *repositoryManagementServiceCloud) *http.Response
}

// testCloudRepositoryReads runs each read case and checks it sent exactly one GET to its path.
func testCloudRepositoryReads(t *testing.T, tests []cloudRepositoryReadCase) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, tc.body
			})

			httpResponse := tc.read(t, service)

			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: tc.path}}, fake.received())
		})
	}
}

// cloudRepositoryWriteCase is one Create (POST) or Update (PUT) call on the Cloud adapter; the
// fake server answers 201 to a POST and 204 to a PUT. The request it sends must match expectBody.
type cloudRepositoryWriteCase struct {
	name         string
	write        func(t *testing.T, s *repositoryManagementServiceCloud) (*http.Response, error)
	expectMethod string
	expectPath   string
	expectBody   string
}

// testCloudRepositoryWrites runs each write case and checks the one request it sent.
func testCloudRepositoryWrites(t *testing.T, tests []cloudRepositoryWriteCase) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			status := http.StatusNoContent
			if tc.expectMethod == http.MethodPost {
				status = http.StatusCreated
			}
			service, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return status, ""
			})

			httpResponse, err := tc.write(t, service)

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, status, httpResponse.StatusCode)
			received := fake.received()
			require.Len(t, received, 1)
			assert.Equal(t, tc.expectMethod, received[0].Method)
			assert.Equal(t, tc.expectPath, received[0].Path)
			assert.JSONEq(t, tc.expectBody, received[0].Body)
		})
	}
}

// cloudRepositoryReadErrorCase is one Get call on the Cloud adapter that must fail; read returns
// what the call returned, with the repository as any and a nil firewall mode for a Get that has
// none.
type cloudRepositoryReadErrorCase struct {
	name string
	read func(s *repositoryManagementServiceCloud) (any, *FirewallMode, *http.Response, error)
}

// testCloudRepositoryReadErrors runs each case against a server that answers 200 with a body the
// Cloud client cannot decode: the call must fail, return no repository or firewall mode, and hand
// back the response.
func testCloudRepositoryReadErrors(t *testing.T, tests []cloudRepositoryReadErrorCase) {
	t.Helper()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, _ := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, `{"name":"example"}`
			})

			repo, firewallMode, httpResponse, err := tc.read(service)

			require.Error(t, err)
			assert.Nil(t, repo)
			assert.Nil(t, firewallMode)
			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
		})
	}
}

// withCloudFirewallMode returns body, a Cloud proxy request in JSON, with firewall.mode set to mode.
func withCloudFirewallMode(t *testing.T, body string, mode FirewallMode) string {
	t.Helper()
	var obj map[string]any
	require.NoError(t, json.Unmarshal([]byte(body), &obj))
	obj["firewall"] = map[string]any{"mode": string(mode)}
	b, err := json.Marshal(obj)
	require.NoError(t, err)
	return string(b)
}

// v382RequestFromJSON decodes a V382 request from JSON, as the model layer would build it.
func v382RequestFromJSON[T any](t *testing.T, body string) T {
	t.Helper()
	var request T
	require.NoError(t, json.Unmarshal([]byte(body), &request))
	return request
}

// firewallModePointer returns a pointer to mode.
func firewallModePointer(mode FirewallMode) *FirewallMode {
	return &mode
}
