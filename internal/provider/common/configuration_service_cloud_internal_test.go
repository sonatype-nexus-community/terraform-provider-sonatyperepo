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
	cloudIqPath                 = "/service/rest/v1/iq"
	cloudIqDisablePath          = cloudIqPath + "/disable"
	cloudIqVerifyConnectionPath = cloudIqPath + "/verify-connection"

	// cloudIqConnectionBody is an IQ Connection as Sonatype Nexus Repository Cloud returns it. It has no
	// authenticationType, timeoutSeconds, properties, useTrustStoreForUrl or failOpenModeEnabled.
	cloudIqConnectionBody = `{
  "enabled" : true,
  "url" : "https://firewall.example.com",
  "username" : "example-user",
  "showLink" : true,
  "hasFirewall" : true,
  "licensedSolutions" : [ {
    "id" : "firewall",
    "url" : "https://firewall.example.com/firewall"
  } ]
}`

	// cloudIqConnectionRequestBody is what the provider sends to Sonatype Nexus Repository Cloud for
	// iqConnectionFromPlan: only the fields the Cloud API accepts.
	cloudIqConnectionRequestBody = `{
		"enabled": true,
		"username": "example-user",
		"password": "example-password",
		"showLink": true
	}`
)

// iqConnectionFromPlan is the IQ Connection the model layer builds from a plan, with every V382
// field set.
var iqConnectionFromPlan = sonatyperepoV382.IqConnectionXo{
	AuthenticationType:  IQ_AUTHENTICATON_TYPE_USER,
	Enabled:             sonatyperepoV382.PtrBool(true),
	FailOpenModeEnabled: sonatyperepoV382.PtrBool(false),
	Password:            StringPointer("example-password"),
	Properties:          StringPointer(""),
	ShowLink:            sonatyperepoV382.PtrBool(true),
	TimeoutSeconds:      sonatyperepoV382.PtrInt32(IQ_DEFAULT_CONNECTION_TIMEOUT_SECONDS),
	Url:                 StringPointer("https://firewall.example.com"),
	UseTrustStoreForUrl: sonatyperepoV382.PtrBool(false),
	Username:            StringPointer("example-user"),
}

// newCloudConfigurationTestService returns a Cloud configuration adapter pointed at a fake Sonatype Nexus
// Repository Cloud server, set up as newCloudRepositoryTestService sets one up.
func newCloudConfigurationTestService(t *testing.T, respond func(r cloudRequest) (int, string)) (*configurationServiceCloud, *cloudTestServer) {
	t.Helper()
	repository, fake := newCloudRepositoryTestService(t, respond)
	return &configurationServiceCloud{client: repository.client}, fake
}

func TestNewServicesCloudConfiguration(t *testing.T) {
	client := sonatyperepoCloud.NewAPIClient(sonatyperepoCloud.NewConfiguration())

	service, ok := NewServicesCloud(client).Configuration.(*configurationServiceCloud)

	require.True(t, ok)
	assert.Same(t, client, service.client, "the Cloud adapter uses the client it was given")
}

// TestCloudIqConnectionBodyNeedsBridge pins the problem the IQ Connection bridge solves: the
// V382 type rejects a Cloud IQ Connection body because it has no authenticationType.
func TestCloudIqConnectionBodyNeedsBridge(t *testing.T) {
	var direct sonatyperepoV382.IqConnectionXo
	err := json.Unmarshal([]byte(cloudIqConnectionBody), &direct)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no value given for required property authenticationType")

	var cloud sonatyperepoCloud.MTIQTenantConnectionOutput
	require.NoError(t, json.Unmarshal([]byte(cloudIqConnectionBody), &cloud), "the Cloud client must decode its own body")
}

// assertCloudIqConnection checks iq is cloudIqConnectionBody bridged to V382, with every field
// Cloud does not have left at its zero value.
func assertCloudIqConnection(t *testing.T, iq *sonatyperepoV382.IqConnectionXo) {
	t.Helper()
	require.NotNil(t, iq)
	assert.True(t, *iq.Enabled)
	assert.Equal(t, "https://firewall.example.com", *iq.Url)
	assert.Equal(t, "example-user", *iq.Username)
	assert.True(t, *iq.ShowLink)
	assert.True(t, *iq.HasFirewall)
	assert.Equal(t, []sonatyperepoV382.LicensedSolution{{Id: "firewall", Url: "https://firewall.example.com/firewall"}}, iq.LicensedSolutions)
	assert.Equal(t, "", iq.AuthenticationType, "Cloud has no authenticationType")
	assert.Nil(t, iq.TimeoutSeconds, "Cloud has no timeoutSeconds")
	assert.Nil(t, iq.Properties, "Cloud has no properties")
	assert.Nil(t, iq.UseTrustStoreForUrl, "Cloud has no useTrustStoreForUrl")
	assert.Nil(t, iq.FailOpenModeEnabled, "Cloud has no failOpenModeEnabled")
	assert.Nil(t, iq.Password, "the response has no password")
}

func TestConfigurationServiceCloudGetIqConnectionConfiguration(t *testing.T) {
	service, fake := newCloudConfigurationTestService(t, func(_ cloudRequest) (int, string) {
		return http.StatusOK, cloudIqConnectionBody
	})

	iq, httpResponse, err := service.GetIqConnectionConfiguration(context.Background())

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, httpResponse.StatusCode)
	assertCloudIqConnection(t, iq)
	assert.Equal(t, []cloudRequest{{Method: http.MethodGet, Path: cloudIqPath}}, fake.received())
}

func TestConfigurationServiceCloudGetIqConnectionConfigurationErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, ``},
		{"server error", http.StatusInternalServerError, `{}`},
		{"body the Cloud client cannot decode", http.StatusOK, `{"enabled":"yes"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, _ := newCloudConfigurationTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, tc.body
			})

			iq, httpResponse, err := service.GetIqConnectionConfiguration(context.Background())

			require.Error(t, err)
			assert.Nil(t, iq)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
		})
	}
}

func TestConfigurationServiceCloudUpdateIqConnectionConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		check  func(t *testing.T, iq *sonatyperepoV382.IqConnectionXo)
	}{
		{
			name:   "configuration returned",
			status: http.StatusOK,
			body:   cloudIqConnectionBody,
			check:  assertCloudIqConnection,
		},
		{
			name:   "no content",
			status: http.StatusNoContent,
			body:   ``,
			check: func(t *testing.T, iq *sonatyperepoV382.IqConnectionXo) {
				assert.Nil(t, iq, "a response without a body has no configuration")
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudConfigurationTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, tc.body
			})

			iq, httpResponse, err := service.UpdateIqConnectionConfiguration(context.Background(), iqConnectionFromPlan)

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
			tc.check(t, iq)
			received := fake.received()
			require.Len(t, received, 1)
			assert.Equal(t, http.MethodPut, received[0].Method)
			assert.Equal(t, cloudIqPath, received[0].Path)
			assert.JSONEq(t, cloudIqConnectionRequestBody, received[0].Body)
		})
	}
}

func TestConfigurationServiceCloudUpdateIqConnectionConfigurationErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"rejected", http.StatusBadRequest, `[{"id":"*","message":"invalid"}]`},
		{"body the Cloud client cannot decode", http.StatusOK, `{"enabled":"yes"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, _ := newCloudConfigurationTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, tc.body
			})

			iq, httpResponse, err := service.UpdateIqConnectionConfiguration(context.Background(), iqConnectionFromPlan)

			require.Error(t, err)
			assert.Nil(t, iq)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
		})
	}
}

func TestConfigurationServiceCloudDisableIq(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		expectErr bool
	}{
		{"disabled", http.StatusNoContent, false},
		{"not found", http.StatusNotFound, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudConfigurationTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, ""
			})

			httpResponse, err := service.DisableIq(context.Background())

			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
			assert.Equal(t, []cloudRequest{{Method: http.MethodPost, Path: cloudIqDisablePath}}, fake.received())
		})
	}
}

func TestConfigurationServiceCloudVerifyIqConnection(t *testing.T) {
	tests := []struct {
		name             string
		body             string
		expectSuccess    bool
		expectReason     *string
		expectAppsCount  *int32
		expectHTTPStatus int
	}{
		{
			name:             "connected",
			body:             `{"success":true,"applicationCount":3}`,
			expectSuccess:    true,
			expectAppsCount:  sonatyperepoV382.PtrInt32(3),
			expectHTTPStatus: http.StatusOK,
		},
		{
			name:             "not connected",
			body:             `{"success":false,"reason":"Unable to connect"}`,
			expectSuccess:    false,
			expectReason:     StringPointer("Unable to connect"),
			expectHTTPStatus: http.StatusOK,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudConfigurationTestService(t, func(_ cloudRequest) (int, string) {
				return tc.expectHTTPStatus, tc.body
			})

			verification, httpResponse, err := service.VerifyIqConnection(context.Background())

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.expectHTTPStatus, httpResponse.StatusCode)
			require.NotNil(t, verification)
			require.NotNil(t, verification.Success)
			assert.Equal(t, tc.expectSuccess, *verification.Success)
			assert.Equal(t, tc.expectReason, verification.Reason)
			assert.Equal(t, tc.expectAppsCount, verification.ApplicationCount)
			assert.Equal(t, []cloudRequest{{Method: http.MethodPost, Path: cloudIqVerifyConnectionPath}}, fake.received())
		})
	}
}

func TestConfigurationServiceCloudVerifyIqConnectionErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"server error", http.StatusInternalServerError, `{}`},
		{"body the Cloud client cannot decode", http.StatusOK, `{"success":"yes"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, _ := newCloudConfigurationTestService(t, func(_ cloudRequest) (int, string) {
				return tc.status, tc.body
			})

			verification, httpResponse, err := service.VerifyIqConnection(context.Background())

			require.Error(t, err)
			assert.Nil(t, verification)
			require.NotNil(t, httpResponse)
			assert.Equal(t, tc.status, httpResponse.StatusCode)
		})
	}
}

// TestConfigurationServiceCloudEmailAndLdapUnsupported checks that every Email and LDAP method
// fails with errCloudConfigurationUnsupported, returns nothing else and sends no request, since
// the Sonatype Nexus Repository Cloud API has neither.
func TestConfigurationServiceCloudEmailAndLdapUnsupported(t *testing.T) {
	const (
		emailUnsupported = "email server configuration is not supported for Sonatype Nexus Repository Cloud"
		ldapUnsupported  = "LDAP configuration is not supported for Sonatype Nexus Repository Cloud"
	)
	ctx := context.Background()

	tests := []struct {
		name     string
		call     func(s *configurationServiceCloud) (any, *http.Response, error)
		expected string
	}{
		{"SetEmailConfiguration", func(s *configurationServiceCloud) (any, *http.Response, error) {
			httpResponse, err := s.SetEmailConfiguration(ctx, sonatyperepoV382.ApiEmailConfiguration{})
			return nil, httpResponse, err
		}, emailUnsupported},
		{"GetEmailConfiguration", func(s *configurationServiceCloud) (any, *http.Response, error) {
			return s.GetEmailConfiguration(ctx)
		}, emailUnsupported},
		{"DeleteEmailConfiguration", func(s *configurationServiceCloud) (any, *http.Response, error) {
			httpResponse, err := s.DeleteEmailConfiguration(ctx)
			return nil, httpResponse, err
		}, emailUnsupported},
		{"CreateLdapServer", func(s *configurationServiceCloud) (any, *http.Response, error) {
			httpResponse, err := s.CreateLdapServer(ctx, sonatyperepoV382.CreateLdapServerXo{})
			return nil, httpResponse, err
		}, ldapUnsupported},
		{"GetLdapServer", func(s *configurationServiceCloud) (any, *http.Response, error) {
			return s.GetLdapServer(ctx, "example-ldap")
		}, ldapUnsupported},
		{"UpdateLdapServer", func(s *configurationServiceCloud) (any, *http.Response, error) {
			httpResponse, err := s.UpdateLdapServer(ctx, "example-ldap", sonatyperepoV382.UpdateLdapServerXo{})
			return nil, httpResponse, err
		}, ldapUnsupported},
		{"DeleteLdapServer", func(s *configurationServiceCloud) (any, *http.Response, error) {
			httpResponse, err := s.DeleteLdapServer(ctx, "example-ldap")
			return nil, httpResponse, err
		}, ldapUnsupported},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, fake := newCloudConfigurationTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusOK, `{}`
			})

			result, httpResponse, err := tc.call(service)

			assert.EqualError(t, err, tc.expected)
			assert.ErrorIs(t, err, errCloudUnsupported)
			assert.Nil(t, result)
			assertCloudUnsupportedResponse(t, httpResponse)
			assert.Empty(t, fake.received(), "an unsupported method must not call the API")
		})
	}
}
