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
	"os"
	"strings"
	"unicode"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
)

// credentialConflict reports where both authentication styles - a bearer token, and a username
// and password - were supplied together.
type credentialConflict int

const (
	noCredentialConflict credentialConflict = iota
	// conflictInProviderBlock means bearer_token was set together with username or password.
	conflictInProviderBlock
	// conflictInEnvironment means the provider block sets no credentials, and
	// NXRM_SERVER_BEARER_TOKEN was set together with NXRM_SERVER_USERNAME or NXRM_SERVER_PASSWORD.
	conflictInEnvironment
)

// providerCredentials are the credentials the provider authenticates with: a username and
// password (HTTP Basic) or a bearer token. resolveCredentials never returns both.
type providerCredentials struct {
	username    string
	password    string
	bearerToken string
	conflict    credentialConflict
}

func (c providerCredentials) hasBasic() bool {
	return c.username != "" || c.password != ""
}

func (c providerCredentials) hasBearer() bool {
	return c.bearerToken != ""
}

// String keeps the password and bearer token out of logs and error messages, whatever formatting
// verb is used.
func (c providerCredentials) String() string {
	return fmt.Sprintf("providerCredentials{username: %q, password: %s, bearerToken: %s}",
		c.username, redactedIfSet(c.password), redactedIfSet(c.bearerToken))
}

// GoString keeps the password and bearer token out of %#v formatting.
func (c providerCredentials) GoString() string {
	return c.String()
}

func redactedIfSet(secret string) string {
	if secret == "" {
		return `""`
	}
	return redacted
}

// credentialsFromConfig returns the credentials set in the provider block. As for every other
// attribute, an empty value counts as not set.
func credentialsFromConfig(config *SonatypeRepoProviderModel) providerCredentials {
	return providerCredentials{
		username:    config.Username.ValueString(),
		password:    config.Password.ValueString(),
		bearerToken: config.BearerToken.ValueString(),
	}
}

// credentialsFromEnvironment returns the credentials set in the NXRM_SERVER_* environment variables.
func credentialsFromEnvironment() providerCredentials {
	return providerCredentials{
		username:    os.Getenv("NXRM_SERVER_USERNAME"),
		password:    os.Getenv("NXRM_SERVER_PASSWORD"),
		bearerToken: os.Getenv("NXRM_SERVER_BEARER_TOKEN"),
	}
}

// resolveCredentials chooses how the provider authenticates, from the credentials set in the
// provider block (config) and in the environment (env):
//
//   - The provider block decides first. bearer_token there selects the bearer token, and
//     NXRM_SERVER_USERNAME and NXRM_SERVER_PASSWORD are ignored. username or password there
//     selects HTTP Basic, each falling back to its environment variable as before, and
//     NXRM_SERVER_BEARER_TOKEN is ignored.
//   - Otherwise the environment decides, in the same way.
//   - Both styles in the same place is a conflict, which validateCredentials reports.
//
// Without bearer_token or NXRM_SERVER_BEARER_TOKEN, credentials resolve exactly as before.
func resolveCredentials(config, env providerCredentials) providerCredentials {
	switch {
	case config.hasBearer() && config.hasBasic():
		return providerCredentials{conflict: conflictInProviderBlock}
	case config.hasBearer():
		return providerCredentials{bearerToken: config.bearerToken}
	case config.hasBasic():
		return providerCredentials{
			username: firstNonEmpty(config.username, env.username),
			password: firstNonEmpty(config.password, env.password),
		}
	case env.hasBearer() && env.hasBasic():
		return providerCredentials{conflict: conflictInEnvironment}
	case env.hasBearer():
		return providerCredentials{bearerToken: env.bearerToken}
	default:
		return providerCredentials{username: env.username, password: env.password}
	}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// isSendableBearerToken reports whether token can be sent as-is after "Bearer " in an
// Authorization header.
func isSendableBearerToken(token string) bool {
	return strings.IndexFunc(token, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) == -1
}

// validateCredentials checks the credentials resolveCredentials chose. No message includes a
// supplied secret.
func validateCredentials(credentials providerCredentials) diag.Diagnostics {
	var diags diag.Diagnostics

	switch {
	case credentials.conflict == conflictInProviderBlock:
		diags.AddAttributeError(
			path.Root("bearer_token"),
			"Conflicting authentication settings",
			"Set either `bearer_token`, or `username` and `password`, in the provider block - not both.",
		)
	case credentials.conflict == conflictInEnvironment:
		diags.AddError(
			"Conflicting authentication environment variables",
			"The `NXRM_SERVER_BEARER_TOKEN` environment variable cannot be used together with `NXRM_SERVER_USERNAME` or `NXRM_SERVER_PASSWORD`. "+
				"Unset one of them, or choose explicitly by setting `bearer_token`, or `username` and `password`, in the provider block.",
		)
	case credentials.hasBearer():
		if !isSendableBearerToken(credentials.bearerToken) {
			diags.AddAttributeError(
				path.Root("bearer_token"),
				"Invalid bearer token",
				"The bearer token must not contain spaces, line breaks or other control characters. Supply only the token itself, without a `Bearer ` prefix.",
			)
		}
	default:
		// Only suggest a bearer token when no credentials were supplied at all.
		alternative := ""
		if !credentials.hasBasic() {
			alternative = " Alternatively, authenticate with a bearer token by setting the `bearer_token` attribute or the `NXRM_SERVER_BEARER_TOKEN` environment variable."
		}

		if len(credentials.username) == 0 {
			diags.AddAttributeError(
				path.Root("username"),
				"Username not supplied",
				"The provider cannot be configured without a username. Set the `username` attribute in the provider block or set the `NXRM_SERVER_USERNAME` environment variable."+alternative,
			)
		}

		if len(credentials.password) == 0 {
			diags.AddAttributeError(
				path.Root("password"),
				"Password not supplied",
				"The provider cannot be configured without a password. Set the `password` attribute in the provider block or set the `NXRM_SERVER_PASSWORD` environment variable."+alternative,
			)
		}
	}

	return diags
}
