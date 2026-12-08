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
	cloudContentSelectorsPath = "/service/rest/v1/security/content-selectors"
	cloudContentSelectorPath  = cloudContentSelectorsPath + "/example-selector"

	// cloudContentSelectorBody is a content selector shaped like a Sonatype Nexus Repository Cloud response.
	cloudContentSelectorBody = `{
  "name" : "example-selector",
  "type" : "csel",
  "description" : "An example content selector",
  "expression" : "format == \"maven2\" and path =^ \"/org/example/\""
}`

	cloudContentSelectorExpression = `format == "maven2" and path =^ "/org/example/"`
)

// assertCloudExampleContentSelector checks selector holds what cloudContentSelectorBody describes.
func assertCloudExampleContentSelector(t *testing.T, selector *sonatyperepoV382.ContentSelectorApiResponse) {
	t.Helper()
	require.NotNil(t, selector)
	assert.Equal(t, "example-selector", *selector.Name)
	assert.Equal(t, "csel", *selector.Type)
	assert.Equal(t, "An example content selector", *selector.Description)
	assert.Equal(t, cloudContentSelectorExpression, *selector.Expression)
}

func TestContentSelectorServiceCloudReads(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		read       func(t *testing.T, s *contentSelectorServiceCloud) (*http.Response, error)
		expectPath string
	}{
		{
			name: "get",
			body: cloudContentSelectorBody,
			read: func(t *testing.T, s *contentSelectorServiceCloud) (*http.Response, error) {
				selector, httpResponse, err := s.GetContentSelector(context.Background(), "example-selector")
				if err == nil {
					assertCloudExampleContentSelector(t, selector)
				}
				return httpResponse, err
			},
			expectPath: cloudContentSelectorPath,
		},
		{
			name: "get without a description",
			body: `{"name":"example-selector","type":"csel","expression":"format == \"npm\""}`,
			read: func(t *testing.T, s *contentSelectorServiceCloud) (*http.Response, error) {
				selector, httpResponse, err := s.GetContentSelector(context.Background(), "example-selector")
				if err == nil {
					require.NotNil(t, selector)
					assert.Nil(t, selector.Description)
					assert.Equal(t, `format == "npm"`, *selector.Expression)
				}
				return httpResponse, err
			},
			expectPath: cloudContentSelectorPath,
		},
		{
			name: "list",
			body: `[ ` + cloudContentSelectorBody + `, {"name":"other-selector","type":"csel","expression":"format == \"npm\""} ]`,
			read: func(t *testing.T, s *contentSelectorServiceCloud) (*http.Response, error) {
				selectors, httpResponse, err := s.GetContentSelectors(context.Background())
				if err == nil {
					require.Len(t, selectors, 2)
					assertCloudExampleContentSelector(t, &selectors[0])
					assert.Equal(t, "other-selector", *selectors[1].Name)
				}
				return httpResponse, err
			},
			expectPath: cloudContentSelectorsPath,
		},
		{
			name: "empty list",
			body: `[ ]`,
			read: func(t *testing.T, s *contentSelectorServiceCloud) (*http.Response, error) {
				selectors, httpResponse, err := s.GetContentSelectors(context.Background())
				if err == nil {
					assert.Empty(t, selectors)
				}
				return httpResponse, err
			},
			expectPath: cloudContentSelectorsPath,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, fake := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, tc.body
			})

			httpResponse, err := tc.read(t, &contentSelectorServiceCloud{client: client})

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: tc.expectPath}}, fake.received())
		})
	}
}

func TestContentSelectorServiceCloudWrites(t *testing.T) {
	tests := []struct {
		name         string
		write        func(s *contentSelectorServiceCloud) (*http.Response, error)
		status       int
		expectMethod string
		expectPath   string
		expectBody   string
	}{
		{
			name: "create",
			write: func(s *contentSelectorServiceCloud) (*http.Response, error) {
				return s.CreateContentSelector(context.Background(), sonatyperepoV382.ContentSelectorApiCreateRequest{
					Name:        StringPointer("example-selector"),
					Description: StringPointer("An example content selector"),
					Expression:  StringPointer(cloudContentSelectorExpression),
				})
			},
			status:       http.StatusNoContent,
			expectMethod: http.MethodPost,
			expectPath:   cloudContentSelectorsPath,
			expectBody: `{
				"name": "example-selector",
				"description": "An example content selector",
				"expression": "format == \"maven2\" and path =^ \"/org/example/\""
			}`,
		},
		{
			name: "create without a description",
			write: func(s *contentSelectorServiceCloud) (*http.Response, error) {
				return s.CreateContentSelector(context.Background(), sonatyperepoV382.ContentSelectorApiCreateRequest{
					Name:       StringPointer("example-selector"),
					Expression: StringPointer(`format == "npm"`),
				})
			},
			status:       http.StatusNoContent,
			expectMethod: http.MethodPost,
			expectPath:   cloudContentSelectorsPath,
			expectBody:   `{"name": "example-selector", "expression": "format == \"npm\""}`,
		},
		{
			name: "update",
			write: func(s *contentSelectorServiceCloud) (*http.Response, error) {
				return s.UpdateContentSelector(context.Background(), "example-selector", sonatyperepoV382.ContentSelectorApiUpdateRequest{
					Description: StringPointer("A changed description"),
					Expression:  StringPointer(`format == "npm"`),
				})
			},
			status:       http.StatusNoContent,
			expectMethod: http.MethodPut,
			expectPath:   cloudContentSelectorPath,
			expectBody:   `{"description": "A changed description", "expression": "format == \"npm\""}`,
		},
		{
			// Cloud's update request requires the key; an unset one is sent empty, as by V397.
			name: "update without an expression",
			write: func(s *contentSelectorServiceCloud) (*http.Response, error) {
				return s.UpdateContentSelector(context.Background(), "example-selector", sonatyperepoV382.ContentSelectorApiUpdateRequest{})
			},
			status:       http.StatusNoContent,
			expectMethod: http.MethodPut,
			expectPath:   cloudContentSelectorPath,
			expectBody:   `{"expression": ""}`,
		},
		{
			name: "delete",
			write: func(s *contentSelectorServiceCloud) (*http.Response, error) {
				return s.DeleteContentSelector(context.Background(), "example-selector")
			},
			status:       http.StatusNoContent,
			expectMethod: http.MethodDelete,
			expectPath:   cloudContentSelectorPath,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, fake := newCloudSecurityTestClient(t, func(_ cloudRequest) (int, string) {
				return tc.status, ""
			})

			httpResponse, err := tc.write(&contentSelectorServiceCloud{client: client})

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

// TestContentSelectorServiceCloudRoundTrip reads a Cloud-shaped content selector and writes it
// straight back, as an apply with no changes does: what is sent must match what Cloud returned.
func TestContentSelectorServiceCloudRoundTrip(t *testing.T) {
	client, fake := newCloudSecurityTestClient(t, func(r cloudRequest) (int, string) {
		if r.Method == http.MethodGet {
			return http.StatusOK, cloudContentSelectorBody
		}
		return http.StatusNoContent, ""
	})
	service := &contentSelectorServiceCloud{client: client}

	selector, _, err := service.GetContentSelector(context.Background(), "example-selector")
	require.NoError(t, err)
	_, err = service.UpdateContentSelector(context.Background(), "example-selector", sonatyperepoV382.ContentSelectorApiUpdateRequest{
		Description: selector.Description,
		Expression:  selector.Expression,
	})
	require.NoError(t, err)

	received := fake.received()
	require.Len(t, received, 2)
	assert.Equal(t, http.MethodPut, received[1].Method)
	assert.JSONEq(t, `{
		"description": "An example content selector",
		"expression": "format == \"maven2\" and path =^ \"/org/example/\""
	}`, received[1].Body)
}

func TestContentSelectorServiceCloudErrors(t *testing.T) {
	calls := []struct {
		name string
		call func(s *contentSelectorServiceCloud) (any, *http.Response, error)
	}{
		{"create", func(s *contentSelectorServiceCloud) (any, *http.Response, error) {
			httpResponse, err := s.CreateContentSelector(context.Background(), sonatyperepoV382.ContentSelectorApiCreateRequest{
				Name:       StringPointer("example-selector"),
				Expression: StringPointer(`format == "npm"`),
			})
			return nil, httpResponse, err
		}},
		{"get", func(s *contentSelectorServiceCloud) (any, *http.Response, error) {
			selector, httpResponse, err := s.GetContentSelector(context.Background(), "example-selector")
			return selector, httpResponse, err
		}},
		{"update", func(s *contentSelectorServiceCloud) (any, *http.Response, error) {
			httpResponse, err := s.UpdateContentSelector(context.Background(), "example-selector", sonatyperepoV382.ContentSelectorApiUpdateRequest{
				Expression: StringPointer(`format == "npm"`),
			})
			return nil, httpResponse, err
		}},
		{"delete", func(s *contentSelectorServiceCloud) (any, *http.Response, error) {
			httpResponse, err := s.DeleteContentSelector(context.Background(), "example-selector")
			return nil, httpResponse, err
		}},
		{"list", func(s *contentSelectorServiceCloud) (any, *http.Response, error) {
			selectors, httpResponse, err := s.GetContentSelectors(context.Background())
			return selectors, httpResponse, err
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

				result, httpResponse, err := call.call(&contentSelectorServiceCloud{client: client})

				require.Error(t, err)
				assert.Nil(t, result)
				require.NotNil(t, httpResponse)
				assert.Equal(t, response.status, httpResponse.StatusCode)
			})
		}
	}
}
