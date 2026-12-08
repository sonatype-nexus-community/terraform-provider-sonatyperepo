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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

const (
	cloudCapabilitiesPath = "/service/rest/v1/capabilities"
	cloudCapabilityId     = "a1b2c3d4e5f60718"
	cloudCapabilityPath   = cloudCapabilitiesPath + "/" + cloudCapabilityId

	// cloudCapabilityBody is a capability shaped like a Sonatype Nexus Repository Cloud Capabilities API
	// response, including the read-only fields (typeName, active, error, description, state,
	// stateDescription, status) and a field neither client generation declares (extra), which
	// must be dropped.
	cloudCapabilityBody = `{
  "id" : "a1b2c3d4e5f60718",
  "type" : "firewall.audit",
  "typeName" : "Firewall Audit and Quarantine",
  "notes" : "Audit maven-central",
  "enabled" : true,
  "active" : true,
  "error" : false,
  "description" : "Repository: maven-central",
  "state" : "active",
  "stateDescription" : "Active",
  "status" : "Firewall is enabled",
  "properties" : {
    "repository" : "maven-central",
    "quarantine" : "true"
  },
  "tags" : {
    "Repository" : "maven-central"
  },
  "extra" : "not in any client generation"
}`

	// cloudCapabilityListBody is a capability list as the Sonatype Nexus Repository Cloud Capabilities
	// API returns it: a JSON array.
	cloudCapabilityListBody = `[ ` + cloudCapabilityBody + `, {
  "id" : "0f1e2d3c4b5a6978",
  "type" : "webhook.global",
  "typeName" : "Webhook: Global",
  "enabled" : false,
  "active" : false,
  "error" : false,
  "properties" : {
    "names" : "repository",
    "url" : "https://hooks.example.com/nexus"
  }
} ]`

	// cloudCapabilityRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// cloudCapabilityRequest.
	cloudCapabilityRequestBody = `{
		"type": "firewall.audit",
		"notes": "Audit maven-central",
		"enabled": true,
		"properties": {"repository": "maven-central", "quarantine": "true"}
	}`
)

// cloudCapabilityRequest is the V382-shaped request the capability resources build for
// cloudCapabilityBody.
func cloudCapabilityRequest() sonatyperepoV382.CapabilityDTO {
	return sonatyperepoV382.CapabilityDTO{
		Type:       CAPABILITY_TYPE_FIREWALL_AUDIT_QUARANTINE.StringPointer(),
		Notes:      StringPointer("Audit maven-central"),
		Enabled:    sonatyperepoV382.PtrBool(true),
		Properties: &map[string]string{"repository": "maven-central", "quarantine": "true"},
	}
}

// newCloudCapabilityTestService returns a Cloud capability adapter pointed at the fake Sonatype Nexus
// Repository Cloud server of newCloudRepositoryTestService.
func newCloudCapabilityTestService(t *testing.T, respond func(r cloudRequest) (int, string)) (*capabilityServiceCloud, *cloudTestServer) {
	t.Helper()
	repository, fake := newCloudRepositoryTestService(t, respond)
	return &capabilityServiceCloud{client: repository.client}, fake
}

// assertCloudCapability checks capability is cloudCapabilityBody in the V382 shape.
func assertCloudCapability(t *testing.T, capability *sonatyperepoV382.CapabilityDTO) {
	t.Helper()
	require.NotNil(t, capability)
	assert.Equal(t, cloudCapabilityId, *capability.Id)
	assert.Equal(t, CAPABILITY_TYPE_FIREWALL_AUDIT_QUARANTINE.String(), *capability.Type)
	assert.Equal(t, "Firewall Audit and Quarantine", *capability.TypeName)
	assert.Equal(t, "Audit maven-central", *capability.Notes)
	assert.True(t, *capability.Enabled)
	assert.True(t, *capability.Active)
	assert.False(t, *capability.Error)
	assert.Equal(t, "Repository: maven-central", *capability.Description)
	assert.Equal(t, "active", *capability.State)
	assert.Equal(t, "Active", *capability.StateDescription)
	assert.Equal(t, "Firewall is enabled", *capability.Status)
	assert.Equal(t, &map[string]string{"repository": "maven-central", "quarantine": "true"}, capability.Properties)
	assert.Equal(t, &map[string]string{"Repository": "maven-central"}, capability.Tags)
}

// TestCloudCapabilityBodyDecodes pins that the Cloud client decodes its own capability body,
// keeping the field it does not declare aside, and that the bridge to V382 drops that field.
func TestCloudCapabilityBodyDecodes(t *testing.T) {
	var cloud sonatyperepoCloud.CapabilityDTO
	require.NoError(t, json.Unmarshal([]byte(cloudCapabilityBody), &cloud))
	assert.Equal(t, map[string]any{"extra": "not in any client generation"}, cloud.AdditionalProperties)

	var bridged sonatyperepoV382.CapabilityDTO
	require.NoError(t, jsonBridge(cloud, &bridged))
	assertCloudCapability(t, &bridged)
	sent, err := json.Marshal(bridged)
	require.NoError(t, err)
	assert.NotContains(t, string(sent), "extra")
}

func TestCapabilityServiceCloudList(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		expectTypes []string
	}{
		{"capabilities", cloudCapabilityListBody, []string{CAPABILITY_TYPE_FIREWALL_AUDIT_QUARANTINE.String(), CAPABILITY_TYPE_WEBHOOK_GLOBAL.String()}},
		{"no capabilities", `[ ]`, []string{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudCapabilityTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, tc.body
			})

			capabilities, httpResponse, err := service.List(context.Background())

			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
			types := make([]string, 0, len(capabilities))
			for _, capability := range capabilities {
				types = append(types, *capability.Type)
			}
			assert.Equal(t, tc.expectTypes, types)
			assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudCapabilitiesPath}}, fake.received())
		})
	}

	t.Run("capabilities are mapped", func(t *testing.T) {
		service, _ := newCloudCapabilityTestService(t, func(_ cloudRequest) (int, string) {
			return http.StatusOK, cloudCapabilityListBody
		})

		capabilities, _, err := service.List(context.Background())

		require.NoError(t, err)
		require.Len(t, capabilities, 2)
		assertCloudCapability(t, &capabilities[0])
		assert.Equal(t, "0f1e2d3c4b5a6978", *capabilities[1].Id)
		assert.False(t, *capabilities[1].Enabled)
		assert.Nil(t, capabilities[1].Notes)
		assert.Equal(t, &map[string]string{"names": "repository", "url": "https://hooks.example.com/nexus"}, capabilities[1].Properties)
	})
}

func TestCapabilityServiceCloudWrites(t *testing.T) {
	update := cloudCapabilityRequest()
	update.Id = StringPointer(cloudCapabilityId)

	tests := []struct {
		name         string
		status       int
		response     string
		write        func(t *testing.T, s *capabilityServiceCloud) (*http.Response, error)
		expectMethod string
		expectPath   string
		expectBody   string
	}{
		{
			name:     "create",
			status:   http.StatusOK,
			response: cloudCapabilityBody,
			write: func(t *testing.T, s *capabilityServiceCloud) (*http.Response, error) {
				capability, httpResponse, err := s.Create(context.Background(), cloudCapabilityRequest())
				if err == nil {
					assertCloudCapability(t, capability)
				}
				return httpResponse, err
			},
			expectMethod: http.MethodPost,
			expectPath:   cloudCapabilitiesPath,
			expectBody:   cloudCapabilityRequestBody,
		},
		{
			name:   "update",
			status: http.StatusNoContent,
			write: func(_ *testing.T, s *capabilityServiceCloud) (*http.Response, error) {
				return s.Update(context.Background(), cloudCapabilityId, update)
			},
			expectMethod: http.MethodPut,
			expectPath:   cloudCapabilityPath,
			expectBody: `{
				"id": "a1b2c3d4e5f60718",
				"type": "firewall.audit",
				"notes": "Audit maven-central",
				"enabled": true,
				"properties": {"repository": "maven-central", "quarantine": "true"}
			}`,
		},
		{
			name:   "delete",
			status: http.StatusNoContent,
			write: func(_ *testing.T, s *capabilityServiceCloud) (*http.Response, error) {
				return s.Delete(context.Background(), cloudCapabilityId)
			},
			expectMethod: http.MethodDelete,
			expectPath:   cloudCapabilityPath,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudCapabilityTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, tc.response
			})

			httpResponse, err := tc.write(t, service)

			require.NoError(t, err)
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

// TestCapabilityServiceCloudErrors checks every method hands back the error and the HTTP response,
// and nothing else, when the Cloud API refuses the call or answers with a body the Cloud client
// cannot decode.
func TestCapabilityServiceCloudErrors(t *testing.T) {
	noDelays(t)

	calls := map[string]func(s *capabilityServiceCloud) (any, *http.Response, error){
		"Create": func(s *capabilityServiceCloud) (any, *http.Response, error) {
			return s.Create(context.Background(), cloudCapabilityRequest())
		},
		"Update": func(s *capabilityServiceCloud) (any, *http.Response, error) {
			httpResponse, err := s.Update(context.Background(), cloudCapabilityId, cloudCapabilityRequest())
			return nil, httpResponse, err
		},
		"Delete": func(s *capabilityServiceCloud) (any, *http.Response, error) {
			httpResponse, err := s.Delete(context.Background(), cloudCapabilityId)
			return nil, httpResponse, err
		},
		"List": func(s *capabilityServiceCloud) (any, *http.Response, error) {
			return s.List(context.Background())
		},
	}

	tests := []struct {
		name    string
		status  int
		body    string
		methods []string
	}{
		{"not found", http.StatusNotFound, ``, []string{"Update", "Delete"}},
		{"bad request", http.StatusBadRequest, `[{"id":"*","message":"invalid"}]`, []string{"Create", "Update"}},
		{"forbidden", http.StatusForbidden, `{}`, []string{"Create", "Update", "Delete", "List"}},
		{"server error", http.StatusInternalServerError, `{}`, []string{"Create", "Update", "Delete", "List"}},
		{"body the Cloud client cannot decode", http.StatusOK, `{"id":1}`, []string{"Create", "List"}},
	}

	for _, tc := range tests {
		for _, method := range tc.methods {
			t.Run(tc.name+"/"+method, func(t *testing.T) {
				service, _ := newCloudCapabilityTestService(t, func(_ cloudRequest) (int, string) {
					return tc.status, tc.body
				})

				result, httpResponse, err := calls[method](service)

				require.Error(t, err)
				assert.Nil(t, result)
				require.NotNil(t, httpResponse)
				assert.Equal(t, tc.status, httpResponse.StatusCode)
			})
		}
	}
}

// TestCapabilityServiceCloudRoundTrip reads a Cloud-shaped capability and writes it straight back,
// as an update with no changes does: only fields the Cloud API declares are sent.
func TestCapabilityServiceCloudRoundTrip(t *testing.T) {
	service, fake := newCloudCapabilityTestService(t, func(r cloudRequest) (int, string) {
		if r.Method == http.MethodGet {
			return http.StatusOK, cloudCapabilityListBody
		}
		return http.StatusNoContent, ""
	})

	capabilities, _, err := service.List(context.Background())
	require.NoError(t, err)
	require.NotEmpty(t, capabilities)
	_, err = service.Update(context.Background(), cloudCapabilityId, capabilities[0])
	require.NoError(t, err)

	received := fake.received()
	require.Len(t, received, 2)
	var sent map[string]any
	require.NoError(t, json.Unmarshal([]byte(received[1].Body), &sent))
	assert.NotContains(t, sent, "extra", "a field the Cloud API does not declare is not sent back")
	assert.Equal(t, cloudCapabilityId, sent["id"])
	assert.Equal(t, CAPABILITY_TYPE_FIREWALL_AUDIT_QUARANTINE.String(), sent["type"])
	assert.Equal(t, map[string]any{"repository": "maven-central", "quarantine": "true"}, sent["properties"])
}
