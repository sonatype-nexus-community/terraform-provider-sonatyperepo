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
	"fmt"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
)

// CloudMode is a value of the provider `cloud_mode` attribute or the NXRM_CLOUD_MODE environment variable.
type CloudMode string

func (cm CloudMode) String() string {
	return string(cm)
}

const (
	CLOUD_MODE_AUTO CloudMode = "auto"
	CLOUD_MODE_ON   CloudMode = "on"
	CLOUD_MODE_OFF  CloudMode = "off"
)

func AllCloudModes() []string {
	return []string{
		CLOUD_MODE_AUTO.String(),
		CLOUD_MODE_ON.String(),
		CLOUD_MODE_OFF.String(),
	}
}

const (
	// CLOUD_MODE_ENV_VAR sets Cloud mode when the provider configuration does not.
	CLOUD_MODE_ENV_VAR string = "NXRM_CLOUD_MODE"
	// CLOUD_HOST_SUFFIX is the host suffix of Sonatype Nexus Repository Cloud URLs.
	CLOUD_HOST_SUFFIX string = ".repo.sonatype.app"
)

// CloudModeSource identifies the rule that decided Cloud mode.
type CloudModeSource string

const (
	CLOUD_MODE_SOURCE_CONFIG  CloudModeSource = "config"
	CLOUD_MODE_SOURCE_ENV     CloudModeSource = "env"
	CLOUD_MODE_SOURCE_URL     CloudModeSource = "url"
	CLOUD_MODE_SOURCE_DEFAULT CloudModeSource = "default"
)

// CloudModeDecision is the outcome of ResolveCloudMode.
type CloudModeDecision struct {
	Enabled bool
	Source  CloudModeSource
}

// String describes the decision and the rule that made it, for logging.
func (d CloudModeDecision) String() string {
	mode := CLOUD_MODE_OFF
	if d.Enabled {
		mode = CLOUD_MODE_ON
	}

	switch d.Source {
	case CLOUD_MODE_SOURCE_CONFIG:
		return fmt.Sprintf("Cloud mode is %s: set by `cloud_mode` in the provider configuration", mode)
	case CLOUD_MODE_SOURCE_ENV:
		return fmt.Sprintf("Cloud mode is %s: set by the %s environment variable", mode, CLOUD_MODE_ENV_VAR)
	case CLOUD_MODE_SOURCE_URL:
		return fmt.Sprintf("Cloud mode is %s: the server URL host matches *%s", mode, CLOUD_HOST_SUFFIX)
	default:
		return fmt.Sprintf("Cloud mode is %s: the server URL host does not match *%s", mode, CLOUD_HOST_SUFFIX)
	}
}

// ResolveCloudMode decides whether the provider runs in Cloud mode. The first rule that applies wins:
//
//  1. configValue (the `cloud_mode` attribute), if "on" or "off".
//  2. envValue (the NXRM_CLOUD_MODE environment variable), if "on" or "off".
//  3. On, if the host of serverUrl matches *.repo.sonatype.app.
//  4. Off.
//
// An empty value or "auto" moves on to the next rule, so "off" always wins over the host match. A value
// that is consulted and is not "auto", "on" or "off" is an error. Forcing Cloud mode on for a host that
// does not match the Cloud domain is allowed, with a warning.
func ResolveCloudMode(configValue, envValue, serverUrl string) (CloudModeDecision, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	configMode, ok := parseCloudMode(configValue)
	if !ok {
		diags.AddAttributeError(
			path.Root("cloud_mode"),
			"Invalid Cloud mode",
			fmt.Sprintf("`cloud_mode` must be one of %s, got %q.", quotedCloudModes(), configValue),
		)
		return CloudModeDecision{}, diags
	}

	if configMode != CLOUD_MODE_AUTO {
		decision := CloudModeDecision{Enabled: configMode == CLOUD_MODE_ON, Source: CLOUD_MODE_SOURCE_CONFIG}
		if decision.Enabled && !isCloudHost(serverUrl) {
			diags.AddAttributeWarning(path.Root("cloud_mode"), cloudModeForcedSummary, cloudModeForcedDetail(decision, serverUrl))
		}
		return decision, diags
	}

	envMode, ok := parseCloudMode(envValue)
	if !ok {
		diags.AddError(
			fmt.Sprintf("Invalid %s environment variable", CLOUD_MODE_ENV_VAR),
			fmt.Sprintf("%s must be unset or one of %s, got %q.", CLOUD_MODE_ENV_VAR, quotedCloudModes(), envValue),
		)
		return CloudModeDecision{}, diags
	}

	if envMode != CLOUD_MODE_AUTO {
		decision := CloudModeDecision{Enabled: envMode == CLOUD_MODE_ON, Source: CLOUD_MODE_SOURCE_ENV}
		if decision.Enabled && !isCloudHost(serverUrl) {
			diags.AddWarning(cloudModeForcedSummary, cloudModeForcedDetail(decision, serverUrl))
		}
		return decision, diags
	}

	if isCloudHost(serverUrl) {
		return CloudModeDecision{Enabled: true, Source: CLOUD_MODE_SOURCE_URL}, diags
	}

	return CloudModeDecision{Enabled: false, Source: CLOUD_MODE_SOURCE_DEFAULT}, diags
}

// CloudModeVersion is the version that Cloud mode gives to the features and plan checks that depend on the
// version of Sonatype Nexus Repository. Sonatype Nexus Repository Cloud does not send a Server response header to
// detect a version from, and `version_hint` is ignored in Cloud mode.
//
// It is not the version Sonatype Nexus Repository Cloud runs, and it does not choose the API client: Cloud mode
// always uses the Sonatype Nexus Repository Cloud API client (see NewServicesCloud). It is new enough that proxy
// repositories set their firewall mode inline, as the Cloud repository adapters do, and it is PRO so that Pro-only
// features are not refused.
func CloudModeVersion() SystemVersion {
	return SystemVersion{Major: 3, Minor: 98, Patch: 0, Build: 0, ProVersion: true}
}

const cloudModeForcedSummary = "Cloud mode is on for a host outside Sonatype Nexus Repository Cloud"

func cloudModeForcedDetail(decision CloudModeDecision, serverUrl string) string {
	return fmt.Sprintf(
		"%s, but the server URL host %q does not match *%s. If this server is not Sonatype Nexus Repository Cloud, set it to %q or %q.",
		decision.String(), serverHost(serverUrl), CLOUD_HOST_SUFFIX, CLOUD_MODE_AUTO, CLOUD_MODE_OFF,
	)
}

// parseCloudMode maps an unset (empty) value to auto and reports whether the value is valid.
func parseCloudMode(value string) (CloudMode, bool) {
	if value == "" {
		return CLOUD_MODE_AUTO, true
	}
	for _, mode := range AllCloudModes() {
		if value == mode {
			return CloudMode(value), true
		}
	}
	return "", false
}

func quotedCloudModes() string {
	return fmt.Sprintf("%q, %q or %q", CLOUD_MODE_AUTO, CLOUD_MODE_ON, CLOUD_MODE_OFF)
}

// serverHost returns the lower-cased host of serverUrl without port or trailing dot, or "" if it cannot be parsed.
func serverHost(serverUrl string) string {
	u, err := url.Parse(serverUrl)
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
}

// isCloudHost reports whether the host of serverUrl is a subdomain of repo.sonatype.app.
func isCloudHost(serverUrl string) bool {
	host := serverHost(serverUrl)
	return len(host) > len(CLOUD_HOST_SUFFIX) && strings.HasSuffix(host, CLOUD_HOST_SUFFIX)
}
