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

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

const (
	cloudRoutingRulesPath = "/service/rest/v1/routing-rules"
	cloudRoutingRulePath  = cloudRoutingRulesPath + "/example-rule"

	// cloudRoutingRuleBody is a routing rule as Sonatype Nexus Repository Cloud returns it, including
	// includeQueryParameters, which V382 does not have.
	cloudRoutingRuleBody = `{
  "name" : "example-rule",
  "description" : "Allow only example components",
  "mode" : "ALLOW",
  "matchers" : [ "^/com/example/.*", "^/org/example/.*" ],
  "includeQueryParameters" : false
}`

	// cloudRoutingRuleListBody is a routing rule list as Sonatype Nexus Repository Cloud returns it.
	cloudRoutingRuleListBody = `[ ` + cloudRoutingRuleBody + `, {
  "name" : "example-block",
  "description" : "",
  "mode" : "BLOCK",
  "matchers" : [ ".*/internal/.*" ],
  "includeQueryParameters" : true
} ]`

	// cloudRoutingRuleRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for the
	// routing rule in cloudRoutingRuleBody: no includeQueryParameters.
	cloudRoutingRuleRequestBody = `{
		"name": "example-rule",
		"description": "Allow only example components",
		"mode": "ALLOW",
		"matchers": ["^/com/example/.*", "^/org/example/.*"]
	}`
)

// newCloudRoutingRuleTestService returns a Cloud routing rule adapter pointed at a fake Sonatype Nexus
// Repository Cloud server, set up as newCloudRepositoryTestService sets one up.
func newCloudRoutingRuleTestService(t *testing.T, respond func(r cloudRequest) (int, string)) (*routingRuleServiceCloud, *cloudTestServer) {
	t.Helper()
	repository, fake := newCloudRepositoryTestService(t, respond)
	return &routingRuleServiceCloud{client: repository.client}, fake
}

func TestNewServicesCloudRoutingRule(t *testing.T) {
	client := sonatyperepoCloud.NewAPIClient(sonatyperepoCloud.NewConfiguration())

	service, ok := NewServicesCloud(client).RoutingRule.(*routingRuleServiceCloud)

	require.True(t, ok)
	assert.Same(t, client, service.client, "the Cloud adapter uses the client it was given")
}

func TestRoutingRuleServiceCloudGetRoutingRule(t *testing.T) {
	service, fake := newCloudRoutingRuleTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudRoutingRuleBody
	})

	rule, httpResponse, err := service.GetRoutingRule(context.Background(), "example-rule")

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.NotNil(t, rule)
	assert.Equal(t, "example-rule", *rule.Name)
	assert.Equal(t, "Allow only example components", *rule.Description)
	assert.Equal(t, "ALLOW", *rule.Mode)
	assert.Equal(t, []string{"^/com/example/.*", "^/org/example/.*"}, rule.Matchers)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudRoutingRulePath}}, fake.received())
}

func TestRoutingRuleServiceCloudGetRoutingRules(t *testing.T) {
	service, fake := newCloudRoutingRuleTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudRoutingRuleListBody
	})

	rules, httpResponse, err := service.GetRoutingRules(context.Background())

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	require.Len(t, rules, 2)
	assert.Equal(t, "example-rule", *rules[0].Name)
	assert.Equal(t, "ALLOW", *rules[0].Mode)
	assert.Equal(t, "example-block", *rules[1].Name)
	assert.Equal(t, "", *rules[1].Description)
	assert.Equal(t, "BLOCK", *rules[1].Mode)
	assert.Equal(t, []string{".*/internal/.*"}, rules[1].Matchers)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudRoutingRulesPath}}, fake.received())
}

func TestRoutingRuleServiceCloudReadErrors(t *testing.T) {
	reads := []struct {
		name string
		read func(s *routingRuleServiceCloud) (any, *http.Response, error)
	}{
		{"GetRoutingRule", func(s *routingRuleServiceCloud) (any, *http.Response, error) {
			return s.GetRoutingRule(context.Background(), "example-rule")
		}},
		{"GetRoutingRules", func(s *routingRuleServiceCloud) (any, *http.Response, error) {
			return s.GetRoutingRules(context.Background())
		}},
	}
	responses := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, ``},
		{"server error", http.StatusInternalServerError, `{}`},
		{"body the Cloud client cannot decode", http.StatusOK, `{"name":"example-rule","matchers":"not-a-list"}`},
	}

	for _, r := range reads {
		for _, tc := range responses {
			t.Run(r.name+" "+tc.name, func(t *testing.T) {
				service, _ := newCloudRoutingRuleTestService(t, func(_ cloudRequest) (int, string) {
					return tc.status, tc.body
				})

				result, httpResponse, err := r.read(service)

				require.Error(t, err)
				assert.Nil(t, result)
				require.NotNil(t, httpResponse)
				assert.Equal(t, tc.status, httpResponse.StatusCode)
			})
		}
	}
}

func TestRoutingRuleServiceCloudWrites(t *testing.T) {
	fromState := sonatyperepoV382.RoutingRuleXO{
		Name:        StringPointer("example-rule"),
		Description: StringPointer("Allow only example components"),
		Mode:        StringPointer("ALLOW"),
		Matchers:    []string{"^/com/example/.*", "^/org/example/.*"},
	}

	tests := []struct {
		name         string
		status       int
		write        func(s *routingRuleServiceCloud) (*http.Response, error)
		expectErr    bool
		expectMethod string
		expectPath   string
	}{
		{
			name:   "create",
			status: http.StatusNoContent,
			write: func(s *routingRuleServiceCloud) (*http.Response, error) {
				return s.CreateRoutingRule(context.Background(), fromState)
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudRoutingRulesPath,
		},
		{
			name:   "update",
			status: http.StatusNoContent,
			write: func(s *routingRuleServiceCloud) (*http.Response, error) {
				return s.UpdateRoutingRule(context.Background(), "example-rule", fromState)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudRoutingRulePath,
		},
		{
			name:   "create rejected",
			status: http.StatusBadRequest,
			write: func(s *routingRuleServiceCloud) (*http.Response, error) {
				return s.CreateRoutingRule(context.Background(), fromState)
			},
			expectErr:    true,
			expectMethod: http.MethodPost,
			expectPath:   cloudRoutingRulesPath,
		},
		{
			name:   "update rejected",
			status: http.StatusBadRequest,
			write: func(s *routingRuleServiceCloud) (*http.Response, error) {
				return s.UpdateRoutingRule(context.Background(), "example-rule", fromState)
			},
			expectErr:    true,
			expectMethod: http.MethodPut,
			expectPath:   cloudRoutingRulePath,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudRoutingRuleTestService(t, func(_ cloudRequest) (int, string) {
				if tc.expectErr {
					return tc.status, `[{"id":"*","message":"invalid"}]`
				}
				return tc.status, ""
			})

			httpResponse, err := tc.write(service)

			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
			received := fake.received()
			require.Len(t, received, 1)
			assert.Equal(t, tc.expectMethod, received[0].Method)
			assert.Equal(t, tc.expectPath, received[0].Path)
			assert.JSONEq(t, cloudRoutingRuleRequestBody, received[0].Body)
		})
	}
}

func TestRoutingRuleServiceCloudDeleteRoutingRule(t *testing.T) {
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
			service, fake := newCloudRoutingRuleTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, ""
			})

			httpResponse, err := service.DeleteRoutingRule(context.Background(), "example-rule")

			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
			assert.Equal(t, []cloudRequest{{Method: http.MethodDelete, Path: cloudRoutingRulePath}}, fake.received())
		})
	}
}

// TestRoutingRuleServiceCloudRoundTrip reads a Cloud-shaped routing rule and writes it straight
// back, as an apply with no changes does: what is sent must be what Cloud returned, less the
// includeQueryParameters the provider cannot manage.
func TestRoutingRuleServiceCloudRoundTrip(t *testing.T) {
	service, fake := newCloudRoutingRuleTestService(t, func(r cloudRequest) (int, string) {
		if r.Method == http.MethodGet {
			return http.StatusOK, cloudRoutingRuleBody
		}
		return http.StatusNoContent, ""
	})

	rule, _, err := service.GetRoutingRule(context.Background(), "example-rule")
	require.NoError(t, err)
	_, err = service.UpdateRoutingRule(context.Background(), "example-rule", *rule)
	require.NoError(t, err)

	received := fake.received()
	require.Len(t, received, 2)
	assert.Equal(t, http.MethodPut, received[1].Method)
	assert.Equal(t, cloudRoutingRulePath, received[1].Path)
	assert.JSONEq(t, cloudRoutingRuleRequestBody, received[1].Body)
}
