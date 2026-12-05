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

package provider

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-log/tflogtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"terraform-provider-sonatyperepo/internal/provider/common"
)

// configureRequest builds a ConfigureRequest for the provider block values, leaving every other
// attribute null.
func configureRequest(t *testing.T, p *SonatypeRepoProvider, values map[string]string) provider.ConfigureRequest {
	t.Helper()
	ctx := context.Background()
	schemaResp := &provider.SchemaResponse{}
	p.Schema(ctx, provider.SchemaRequest{}, schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError())

	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	require.True(t, ok)
	attributes := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		var value any
		if v, set := values[name]; set {
			value = v
		}
		attributes[name] = tftypes.NewValue(attributeType, value)
	}

	return provider.ConfigureRequest{
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, attributes)},
	}
}

// setCredentialEnvironment sets every NXRM_SERVER_* credential variable and NXRM_CLOUD_MODE, to ""
// (not set) unless given in env, so the developer's own environment cannot affect the test.
func setCredentialEnvironment(t *testing.T, env map[string]string) {
	t.Helper()
	for _, key := range []string{"NXRM_SERVER_URL", "NXRM_SERVER_USERNAME", "NXRM_SERVER_PASSWORD", "NXRM_SERVER_BEARER_TOKEN", common.CLOUD_MODE_ENV_VAR} {
		t.Setenv(key, env[key])
	}
}

// nexusFixture answers the provider's start-up checks like a Sonatype Nexus Repository of the
// given version, and every other request with 200.
func nexusFixture(serverHeader string) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Server", serverHeader)
		if strings.HasSuffix(req.URL.Path, "/status/check/cluster") {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[]`))
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

// cloudFixture answers like Sonatype Nexus Repository Cloud: no Server header and no cluster
// status check, and every other request with 200.
func cloudFixture() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		if strings.HasSuffix(req.URL.Path, "/status/check/cluster") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

// TestConfigureAuthenticatesEveryRequest configures the provider against a fixture server and
// then sends a request through the bootstrap (V382) client and through the domain services of
// the client generation chosen for the server version - as resources do - checking the
// Authorization header of every request and that no secret is logged. In Cloud mode the cluster
// status check is not sent, so the server receives one request fewer.
func TestConfigureAuthenticatesEveryRequest(t *testing.T) {
	wantBasic := "Basic " + base64.StdEncoding.EncodeToString([]byte(testBasicUsername+":"+testBasicPassword))
	// The start-up writable check is sent without the request context's Basic credentials, the
	// cluster check and later requests with them.
	wantBasicSequence := []string{noAuthorization, wantBasic, wantBasic, wantBasic}
	wantBearerSequence := []string{wantBearerAuthorization, wantBearerAuthorization, wantBearerAuthorization, wantBearerAuthorization}
	wantCloudBasicSequence := []string{noAuthorization, wantBasic, wantBasic}
	wantCloudBearerSequence := []string{wantBearerAuthorization, wantBearerAuthorization, wantBearerAuthorization}

	cases := map[string]struct {
		serverHeader string
		cloud        bool
		block        map[string]string
		env          map[string]string
		want         []string
	}{
		"bearer token in the provider block, V382 client generation": {
			serverHeader: "Nexus/3.93.0-01 (PRO)",
			block:        map[string]string{"bearer_token": testBearerToken},
			want:         wantBearerSequence,
		},
		"bearer token in the provider block, V395 client generation": {
			serverHeader: "Nexus/3.95.0-01 (PRO)",
			block:        map[string]string{"bearer_token": testBearerToken},
			want:         wantBearerSequence,
		},
		"bearer token in the provider block, V397 client generation": {
			serverHeader: "Nexus/3.98.0-01 (PRO)",
			block:        map[string]string{"bearer_token": testBearerToken},
			want:         wantBearerSequence,
		},
		"bearer token from NXRM_SERVER_BEARER_TOKEN": {
			serverHeader: "Nexus/3.98.0-01 (PRO)",
			env:          map[string]string{"NXRM_SERVER_BEARER_TOKEN": testBearerToken},
			want:         wantBearerSequence,
		},
		"bearer token in the provider block with username and password in the environment": {
			serverHeader: "Nexus/3.98.0-01 (PRO)",
			block:        map[string]string{"bearer_token": testBearerToken},
			env:          map[string]string{"NXRM_SERVER_USERNAME": envUsername, "NXRM_SERVER_PASSWORD": envPassword},
			want:         wantBearerSequence,
		},
		"username and password in the provider block": {
			serverHeader: "Nexus/3.98.0-01 (PRO)",
			block:        map[string]string{"username": testBasicUsername, "password": testBasicPassword},
			want:         wantBasicSequence,
		},
		"username and password in the provider block with a bearer token in the environment": {
			serverHeader: "Nexus/3.95.0-01 (PRO)",
			block:        map[string]string{"username": testBasicUsername, "password": testBasicPassword},
			env:          map[string]string{"NXRM_SERVER_BEARER_TOKEN": testBearerToken},
			want:         wantBasicSequence,
		},
		"username and password from the environment": {
			serverHeader: "Nexus/3.93.0-01 (PRO)",
			env:          map[string]string{"NXRM_SERVER_USERNAME": testBasicUsername, "NXRM_SERVER_PASSWORD": testBasicPassword},
			want:         wantBasicSequence,
		},
		"cloud_mode on with a bearer token in the provider block": {
			cloud: true,
			block: map[string]string{"cloud_mode": "on", "bearer_token": testBearerToken},
			want:  wantCloudBearerSequence,
		},
		"NXRM_CLOUD_MODE on with a bearer token from NXRM_SERVER_BEARER_TOKEN": {
			cloud: true,
			env:   map[string]string{common.CLOUD_MODE_ENV_VAR: "on", "NXRM_SERVER_BEARER_TOKEN": testBearerToken},
			want:  wantCloudBearerSequence,
		},
		"cloud_mode on with a bearer token in the provider block and username and password in the environment": {
			cloud: true,
			block: map[string]string{"cloud_mode": "on", "bearer_token": testBearerToken},
			env:   map[string]string{"NXRM_SERVER_USERNAME": envUsername, "NXRM_SERVER_PASSWORD": envPassword},
			want:  wantCloudBearerSequence,
		},
		"cloud_mode on with username and password in the provider block": {
			cloud: true,
			block: map[string]string{"cloud_mode": "on", "username": testBasicUsername, "password": testBasicPassword},
			want:  wantCloudBasicSequence,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			handler := nexusFixture(tc.serverHeader)
			if tc.cloud {
				handler = cloudFixture()
			}
			server := newAuthorizationRecorder(t, handler)
			setCredentialEnvironment(t, tc.env)
			block := map[string]string{"url": server.URL}
			for k, v := range tc.block {
				block[k] = v
			}
			var logs bytes.Buffer
			ctx := tflogtest.RootLogger(context.Background(), &logs)
			p := &SonatypeRepoProvider{version: "test"}
			resp := &provider.ConfigureResponse{}

			p.Configure(ctx, configureRequest(t, p, block), resp)

			require.False(t, resp.Diagnostics.HasError(), "unexpected errors: %v", diagnosticSummaries(resp.Diagnostics))
			ds, ok := resp.ResourceData.(common.SonatypeDataSourceData)
			require.True(t, ok)
			assert.Equal(t, tc.cloud, ds.IsCloud())
			_, err := ds.Client.StatusAPI.IsWritable(ds.AuthContext(ctx)).Execute()
			require.NoError(t, err)
			_, err = ds.Services.Status.IsWritable(ds.AuthContext(ctx))
			require.NoError(t, err)

			assert.Equal(t, tc.want, server.authorizations(), "one entry per request the server received")
			require.NotEmpty(t, logs.String(), "the provider logs while it is configured")
			assert.NotContains(t, logs.String(), testBearerToken)
			assert.NotContains(t, logs.String(), testBasicPassword)
		})
	}
}

// TestConfigureDoesNotRevealTheBearerToken checks that neither the diagnostics nor the logs of a
// failed configuration repeat the bearer token.
func TestConfigureDoesNotRevealTheBearerToken(t *testing.T) {
	cases := map[string]struct {
		handler     http.HandlerFunc
		bearerToken string
		username    string
	}{
		"the server rejects the token": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"message":"Unauthorized"}`))
			},
			bearerToken: testBearerToken,
		},
		"the token cannot be sent in a header": {
			handler:     nexusFixture("Nexus/3.98.0-01 (PRO)"),
			bearerToken: testBearerToken + "\r\n",
		},
		"the token is supplied together with a username": {
			handler:     nexusFixture("Nexus/3.98.0-01 (PRO)"),
			bearerToken: testBearerToken,
			username:    testBasicUsername,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			server := newAuthorizationRecorder(t, tc.handler)
			setCredentialEnvironment(t, nil)
			block := map[string]string{"url": server.URL, "bearer_token": tc.bearerToken}
			if tc.username != "" {
				block["username"] = tc.username
			}
			var logs bytes.Buffer
			ctx := tflogtest.RootLogger(context.Background(), &logs)
			p := &SonatypeRepoProvider{version: "test"}
			resp := &provider.ConfigureResponse{}

			p.Configure(ctx, configureRequest(t, p, block), resp)

			require.True(t, resp.Diagnostics.HasError())
			assertNoSecretInDiagnostics(t, resp.Diagnostics, testBearerToken)
			assert.NotContains(t, logs.String(), testBearerToken)
		})
	}
}
