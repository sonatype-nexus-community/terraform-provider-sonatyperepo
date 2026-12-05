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
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
)

const (
	envBearerToken = "env-bearer-token-value"
	envUsername    = "env-user"
	envPassword    = "env-password"
)

// diagnosticSummaries returns the summary of every diagnostic, in order.
func diagnosticSummaries(diags diag.Diagnostics) []string {
	summaries := []string{}
	for _, d := range diags {
		summaries = append(summaries, d.Summary())
	}
	return summaries
}

// assertNoSecretInDiagnostics fails if any diagnostic repeats one of secrets.
func assertNoSecretInDiagnostics(t *testing.T, diags diag.Diagnostics, secrets ...string) {
	t.Helper()
	for _, d := range diags {
		for _, secret := range secrets {
			if secret == "" {
				continue
			}
			assert.NotContains(t, d.Summary(), secret)
			assert.NotContains(t, d.Detail(), secret)
		}
	}
}

func TestResolveAndValidateCredentials(t *testing.T) {
	cases := map[string]struct {
		config     providerCredentials
		env        providerCredentials
		want       providerCredentials
		wantErrors []string
	}{
		// HTTP Basic, unchanged from before bearer tokens were supported
		"username and password in the provider block": {
			config: providerCredentials{username: testBasicUsername, password: testBasicPassword},
			want:   providerCredentials{username: testBasicUsername, password: testBasicPassword},
		},
		"username and password from the environment": {
			env:  providerCredentials{username: envUsername, password: envPassword},
			want: providerCredentials{username: envUsername, password: envPassword},
		},
		"username in the provider block and password from the environment": {
			config: providerCredentials{username: testBasicUsername},
			env:    providerCredentials{password: envPassword},
			want:   providerCredentials{username: testBasicUsername, password: envPassword},
		},
		"the provider block overrides environment username and password": {
			config: providerCredentials{username: testBasicUsername, password: testBasicPassword},
			env:    providerCredentials{username: envUsername, password: envPassword},
			want:   providerCredentials{username: testBasicUsername, password: testBasicPassword},
		},

		// Bearer token
		"bearer token in the provider block": {
			config: providerCredentials{bearerToken: testBearerToken},
			want:   providerCredentials{bearerToken: testBearerToken},
		},
		"bearer token from the environment": {
			env:  providerCredentials{bearerToken: envBearerToken},
			want: providerCredentials{bearerToken: envBearerToken},
		},
		"the provider block bearer token overrides the environment bearer token": {
			config: providerCredentials{bearerToken: testBearerToken},
			env:    providerCredentials{bearerToken: envBearerToken},
			want:   providerCredentials{bearerToken: testBearerToken},
		},

		// A style chosen in the provider block wins over the other style in the environment
		"bearer token in the provider block ignores environment username and password": {
			config: providerCredentials{bearerToken: testBearerToken},
			env:    providerCredentials{username: envUsername, password: envPassword},
			want:   providerCredentials{bearerToken: testBearerToken},
		},
		"username and password in the provider block ignore an environment bearer token": {
			config: providerCredentials{username: testBasicUsername, password: testBasicPassword},
			env:    providerCredentials{bearerToken: envBearerToken},
			want:   providerCredentials{username: testBasicUsername, password: testBasicPassword},
		},
		"username in the provider block ignores an environment bearer token and keeps the environment password": {
			config: providerCredentials{username: testBasicUsername},
			env:    providerCredentials{password: envPassword, bearerToken: envBearerToken},
			want:   providerCredentials{username: testBasicUsername, password: envPassword},
		},

		// Both styles in the same place
		"bearer token and username in the provider block conflict": {
			config:     providerCredentials{username: testBasicUsername, bearerToken: testBearerToken},
			want:       providerCredentials{conflict: conflictInProviderBlock},
			wantErrors: []string{"Conflicting authentication settings"},
		},
		"bearer token and password in the provider block conflict": {
			config:     providerCredentials{password: testBasicPassword, bearerToken: testBearerToken},
			want:       providerCredentials{conflict: conflictInProviderBlock},
			wantErrors: []string{"Conflicting authentication settings"},
		},
		"bearer token, username and password in the provider block conflict, whatever the environment holds": {
			config:     providerCredentials{username: testBasicUsername, password: testBasicPassword, bearerToken: testBearerToken},
			env:        providerCredentials{username: envUsername, password: envPassword, bearerToken: envBearerToken},
			want:       providerCredentials{conflict: conflictInProviderBlock},
			wantErrors: []string{"Conflicting authentication settings"},
		},
		"bearer token, username and password in the environment conflict": {
			env:        providerCredentials{username: envUsername, password: envPassword, bearerToken: envBearerToken},
			want:       providerCredentials{conflict: conflictInEnvironment},
			wantErrors: []string{"Conflicting authentication environment variables"},
		},
		"bearer token and username in the environment conflict": {
			env:        providerCredentials{username: envUsername, bearerToken: envBearerToken},
			want:       providerCredentials{conflict: conflictInEnvironment},
			wantErrors: []string{"Conflicting authentication environment variables"},
		},

		// Missing or unusable credentials
		"no credentials anywhere": {
			want:       providerCredentials{conflict: noCredentialConflict},
			wantErrors: []string{"Username not supplied", "Password not supplied"},
		},
		"username without a password": {
			config:     providerCredentials{username: testBasicUsername},
			want:       providerCredentials{username: testBasicUsername},
			wantErrors: []string{"Password not supplied"},
		},
		"bearer token with a Bearer prefix": {
			config:     providerCredentials{bearerToken: "Bearer " + testBearerToken},
			want:       providerCredentials{bearerToken: "Bearer " + testBearerToken},
			wantErrors: []string{"Invalid bearer token"},
		},
		"bearer token with a trailing line break": {
			env:        providerCredentials{bearerToken: envBearerToken + "\n"},
			want:       providerCredentials{bearerToken: envBearerToken + "\n"},
			wantErrors: []string{"Invalid bearer token"},
		},
		"bearer token with a control character": {
			config:     providerCredentials{bearerToken: testBearerToken + "\x00"},
			want:       providerCredentials{bearerToken: testBearerToken + "\x00"},
			wantErrors: []string{"Invalid bearer token"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := resolveCredentials(tc.config, tc.env)
			diags := validateCredentials(got)

			assert.Equal(t, tc.want, got)
			assert.False(t, got.hasBasic() && got.hasBearer(), "never both authentication styles")
			if tc.wantErrors == nil {
				assert.False(t, diags.HasError(), "unexpected errors: %v", diagnosticSummaries(diags))
			} else {
				assert.Equal(t, tc.wantErrors, diagnosticSummaries(diags))
			}
			assertNoSecretInDiagnostics(t, diags,
				tc.config.password, tc.config.bearerToken, tc.env.password, tc.env.bearerToken)
		})
	}
}

func TestMissingCredentialsSuggestBearerTokenOnlyWhenNothingIsSupplied(t *testing.T) {
	cases := map[string]struct {
		credentials    providerCredentials
		wantSuggestion bool
	}{
		"no credentials at all":      {credentials: providerCredentials{}, wantSuggestion: true},
		"a username but no password": {credentials: providerCredentials{username: testBasicUsername}, wantSuggestion: false},
		"a password but no username": {credentials: providerCredentials{password: testBasicPassword}, wantSuggestion: false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			diags := validateCredentials(tc.credentials)

			assert.NotEmpty(t, diags)
			for _, d := range diags {
				if tc.wantSuggestion {
					assert.Contains(t, d.Detail(), "NXRM_SERVER_BEARER_TOKEN")
				} else {
					assert.NotContains(t, d.Detail(), "bearer")
				}
			}
		})
	}
}

func TestCredentialsFromConfig(t *testing.T) {
	cases := map[string]struct {
		config SonatypeRepoProviderModel
		want   providerCredentials
	}{
		"null values are not set": {
			config: SonatypeRepoProviderModel{Username: types.StringNull(), Password: types.StringNull(), BearerToken: types.StringNull()},
			want:   providerCredentials{},
		},
		"empty values are not set": {
			config: SonatypeRepoProviderModel{Username: types.StringValue(""), Password: types.StringValue(""), BearerToken: types.StringValue("")},
			want:   providerCredentials{},
		},
		"username and password": {
			config: SonatypeRepoProviderModel{Username: types.StringValue(testBasicUsername), Password: types.StringValue(testBasicPassword), BearerToken: types.StringNull()},
			want:   providerCredentials{username: testBasicUsername, password: testBasicPassword},
		},
		"bearer token": {
			config: SonatypeRepoProviderModel{Username: types.StringNull(), Password: types.StringNull(), BearerToken: types.StringValue(testBearerToken)},
			want:   providerCredentials{bearerToken: testBearerToken},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, credentialsFromConfig(&tc.config))
		})
	}
}

func TestCredentialsFromEnvironment(t *testing.T) {
	cases := map[string]struct {
		env  map[string]string
		want providerCredentials
	}{
		"nothing set": {
			env:  map[string]string{},
			want: providerCredentials{},
		},
		"username and password": {
			env:  map[string]string{"NXRM_SERVER_USERNAME": envUsername, "NXRM_SERVER_PASSWORD": envPassword},
			want: providerCredentials{username: envUsername, password: envPassword},
		},
		"bearer token": {
			env:  map[string]string{"NXRM_SERVER_BEARER_TOKEN": envBearerToken},
			want: providerCredentials{bearerToken: envBearerToken},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			for _, key := range []string{"NXRM_SERVER_USERNAME", "NXRM_SERVER_PASSWORD", "NXRM_SERVER_BEARER_TOKEN"} {
				t.Setenv(key, tc.env[key])
			}

			assert.Equal(t, tc.want, credentialsFromEnvironment())
		})
	}
}

func TestValidateConfigRejectsUnknownBearerToken(t *testing.T) {
	cases := map[string]struct {
		bearerToken types.String
		wantErrors  []string
	}{
		"unknown bearer token": {bearerToken: types.StringUnknown(), wantErrors: []string{"Bearer token is unknown"}},
		"known bearer token":   {bearerToken: types.StringValue(testBearerToken), wantErrors: []string{}},
		"no bearer token":      {bearerToken: types.StringNull(), wantErrors: []string{}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			config := SonatypeRepoProviderModel{
				Url:         types.StringValue("https://nexus.example.com"),
				Username:    types.StringNull(),
				Password:    types.StringNull(),
				BearerToken: tc.bearerToken,
			}
			resp := &provider.ConfigureResponse{}

			(&SonatypeRepoProvider{}).validateConfig(resp, config.Url.ValueString(), providerCredentials{bearerToken: testBearerToken}, &config)

			assert.Equal(t, tc.wantErrors, diagnosticSummaries(resp.Diagnostics))
		})
	}
}

func TestProviderCredentialsAreRedactedWhenFormatted(t *testing.T) {
	values := map[string]providerCredentials{
		"username and password": {username: testBasicUsername, password: testBasicPassword},
		"bearer token":          {bearerToken: testBearerToken},
	}
	for name, credentials := range values {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
			t.Run(name+" formatted with "+verb, func(t *testing.T) {
				formatted := fmt.Sprintf(verb, credentials)
				formattedPointer := fmt.Sprintf(verb, &credentials)

				for _, f := range []string{formatted, formattedPointer} {
					assert.NotContains(t, f, testBasicPassword)
					assert.NotContains(t, f, testBearerToken)
					assert.Contains(t, f, redacted)
				}
			})
		}
	}
}
