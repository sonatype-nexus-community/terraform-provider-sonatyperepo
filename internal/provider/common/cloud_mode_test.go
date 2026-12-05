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

package common_test

import (
	"fmt"
	"testing"

	"terraform-provider-sonatyperepo/internal/provider/common"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/stretchr/testify/assert"

	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
	sonatyperepoV395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"
	sonatyperepoV397 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v397"
)

const (
	cloudUrl  = "https://example.repo.sonatype.app"
	onPremUrl = "https://nexus.example.com:8443"
)

// TestResolveCloudMode covers the full precedence matrix: provider configuration, then
// NXRM_CLOUD_MODE, then the URL host, then off.
func TestResolveCloudMode(t *testing.T) {
	testCases := map[string]struct {
		config           string
		env              string
		url              string
		expectedEnabled  bool
		expectedSource   common.CloudModeSource
		expectedErrors   int
		expectedWarnings int
	}{
		// Nothing set: the URL host decides
		"unset, Cloud host":   {url: cloudUrl, expectedEnabled: true, expectedSource: common.CLOUD_MODE_SOURCE_URL},
		"unset, on-prem host": {url: onPremUrl, expectedEnabled: false, expectedSource: common.CLOUD_MODE_SOURCE_DEFAULT},
		"auto everywhere, Cloud host": {
			config: "auto", env: "auto", url: cloudUrl, expectedEnabled: true, expectedSource: common.CLOUD_MODE_SOURCE_URL,
		},
		"auto everywhere, on-prem host": {
			config: "auto", env: "auto", url: onPremUrl, expectedEnabled: false, expectedSource: common.CLOUD_MODE_SOURCE_DEFAULT,
		},

		// Provider configuration
		"config on, Cloud host": {config: "on", url: cloudUrl, expectedEnabled: true, expectedSource: common.CLOUD_MODE_SOURCE_CONFIG},
		"config on, on-prem host warns": {
			config: "on", url: onPremUrl, expectedEnabled: true, expectedSource: common.CLOUD_MODE_SOURCE_CONFIG, expectedWarnings: 1,
		},
		"config off wins over Cloud host": {
			config: "off", url: cloudUrl, expectedEnabled: false, expectedSource: common.CLOUD_MODE_SOURCE_CONFIG,
		},
		"config off, on-prem host": {config: "off", url: onPremUrl, expectedEnabled: false, expectedSource: common.CLOUD_MODE_SOURCE_CONFIG},

		// Environment variable
		"env on, Cloud host": {env: "on", url: cloudUrl, expectedEnabled: true, expectedSource: common.CLOUD_MODE_SOURCE_ENV},
		"env on, on-prem host warns": {
			env: "on", url: onPremUrl, expectedEnabled: true, expectedSource: common.CLOUD_MODE_SOURCE_ENV, expectedWarnings: 1,
		},
		"env off wins over Cloud host": {env: "off", url: cloudUrl, expectedEnabled: false, expectedSource: common.CLOUD_MODE_SOURCE_ENV},
		"config auto falls through to env on": {
			config: "auto", env: "on", url: cloudUrl, expectedEnabled: true, expectedSource: common.CLOUD_MODE_SOURCE_ENV,
		},
		"config auto falls through to env off": {
			config: "auto", env: "off", url: cloudUrl, expectedEnabled: false, expectedSource: common.CLOUD_MODE_SOURCE_ENV,
		},

		// Provider configuration versus environment variable
		"config off wins over env on": {
			config: "off", env: "on", url: cloudUrl, expectedEnabled: false, expectedSource: common.CLOUD_MODE_SOURCE_CONFIG,
		},
		"config on wins over env off": {
			config: "on", env: "off", url: cloudUrl, expectedEnabled: true, expectedSource: common.CLOUD_MODE_SOURCE_CONFIG,
		},

		// Invalid values
		"invalid config":           {config: "yes", url: cloudUrl, expectedErrors: 1},
		"config is case sensitive": {config: "ON", url: cloudUrl, expectedErrors: 1},
		"invalid env":              {env: "true", url: cloudUrl, expectedErrors: 1},
		"env is case sensitive":    {env: "Off", url: onPremUrl, expectedErrors: 1},
		"invalid env with config auto": {
			config: "auto", env: "enabled", url: onPremUrl, expectedErrors: 1,
		},
		"invalid env is not consulted when config decides": {
			config: "off", env: "enabled", url: cloudUrl, expectedEnabled: false, expectedSource: common.CLOUD_MODE_SOURCE_CONFIG,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			decision, diags := common.ResolveCloudMode(tc.config, tc.env, tc.url)

			assert.Equal(t, tc.expectedErrors, diags.ErrorsCount(), "%v", diags)
			assert.Equal(t, tc.expectedWarnings, diags.WarningsCount(), "%v", diags)
			if tc.expectedErrors > 0 {
				assert.False(t, decision.Enabled, "an invalid value must not turn Cloud mode on")
				return
			}
			assert.Equal(t, tc.expectedEnabled, decision.Enabled)
			assert.Equal(t, tc.expectedSource, decision.Source)
		})
	}
}

// TestResolveCloudModeHostMatching checks which server URLs automatic detection treats as Cloud.
func TestResolveCloudModeHostMatching(t *testing.T) {
	testCases := map[string]struct {
		url      string
		expected bool
	}{
		"tenant host":                      {url: "https://example.repo.sonatype.app", expected: true},
		"tenant host with path":            {url: "https://example.repo.sonatype.app/", expected: true},
		"tenant host with port":            {url: "https://example.repo.sonatype.app:443", expected: true},
		"upper case host":                  {url: "HTTPS://EXAMPLE.REPO.SONATYPE.APP", expected: true},
		"fully qualified with dot":         {url: "https://example.repo.sonatype.app./", expected: true},
		"nested subdomain":                 {url: "https://a.example.repo.sonatype.app", expected: true},
		"bare Cloud domain":                {url: "https://repo.sonatype.app", expected: false},
		"suffix without separating dot":    {url: "https://examplerepo.sonatype.app", expected: false},
		"Cloud domain inside another host": {url: "https://example.repo.sonatype.app.example.com", expected: false},
		"Cloud domain in the path":         {url: "https://nexus.example.com/example.repo.sonatype.app", expected: false},
		"Cloud domain in the user info":    {url: "https://example.repo.sonatype.app@nexus.example.com", expected: false},
		"on-prem host":                     {url: "http://localhost:8081", expected: false},
		"no scheme":                        {url: "example.repo.sonatype.app", expected: false},
		"unparseable":                      {url: "https://example.repo.sonatype.app:port", expected: false},
		"empty":                            {url: "", expected: false},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			decision, diags := common.ResolveCloudMode("", "", tc.url)

			assert.False(t, diags.HasError(), "%v", diags)
			assert.Equal(t, tc.expected, decision.Enabled)
		})
	}
}

// TestResolveCloudModeDiagnostics checks the invalid value and forced-on diagnostics point at the
// setting the user needs to change.
func TestResolveCloudModeDiagnostics(t *testing.T) {
	t.Run("invalid config is reported on the attribute", func(t *testing.T) {
		_, diags := common.ResolveCloudMode("yes", "", cloudUrl)

		assert.Equal(t, 1, diags.ErrorsCount())
		assert.Contains(t, diags[0].Detail(), `"yes"`)
		assert.Contains(t, diags[0].Detail(), `"auto", "on" or "off"`)
		withPath, ok := diags[0].(diag.DiagnosticWithPath)
		assert.True(t, ok, "expected an attribute diagnostic")
		if ok {
			assert.Equal(t, path.Root("cloud_mode"), withPath.Path())
		}
	})

	t.Run("invalid env names the environment variable", func(t *testing.T) {
		_, diags := common.ResolveCloudMode("", "true", cloudUrl)

		assert.Equal(t, 1, diags.ErrorsCount())
		assert.Contains(t, diags[0].Summary(), common.CLOUD_MODE_ENV_VAR)
		assert.Contains(t, diags[0].Detail(), `"true"`)
	})

	t.Run("forced on names the host but not credentials in the URL", func(t *testing.T) {
		_, diags := common.ResolveCloudMode("on", "", "https://user:secret@nexus.example.com:8443/nexus")

		assert.Equal(t, 1, diags.WarningsCount())
		assert.Contains(t, diags[0].Detail(), `"nexus.example.com"`)
		assert.NotContains(t, diags[0].Detail(), "secret")
		_, ok := diags[0].(diag.DiagnosticWithPath)
		assert.True(t, ok, "expected an attribute diagnostic when forced by the provider configuration")
	})
}

func TestCloudModeDecisionString(t *testing.T) {
	testCases := map[string]struct {
		decision common.CloudModeDecision
		expected string
	}{
		"config": {
			decision: common.CloudModeDecision{Enabled: false, Source: common.CLOUD_MODE_SOURCE_CONFIG},
			expected: "Cloud mode is off: set by `cloud_mode` in the provider configuration",
		},
		"env": {
			decision: common.CloudModeDecision{Enabled: true, Source: common.CLOUD_MODE_SOURCE_ENV},
			expected: "Cloud mode is on: set by the NXRM_CLOUD_MODE environment variable",
		},
		"url": {
			decision: common.CloudModeDecision{Enabled: true, Source: common.CLOUD_MODE_SOURCE_URL},
			expected: "Cloud mode is on: the server URL host matches *.repo.sonatype.app",
		},
		"default": {
			decision: common.CloudModeDecision{Enabled: false, Source: common.CLOUD_MODE_SOURCE_DEFAULT},
			expected: "Cloud mode is off: the server URL host does not match *.repo.sonatype.app",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tc.decision.String())
		})
	}
}

// TestCloudModeVersionSelectsNewestClientGeneration guards the Cloud mode version seam: until a
// dedicated Cloud client exists it must select the newest client generation. Update the expected
// generation here when NewServices gains a newer one.
func TestCloudModeVersionSelectsNewestClientGeneration(t *testing.T) {
	version := common.CloudModeVersion()
	svc := common.NewServices(
		version,
		sonatyperepoV382.NewAPIClient(sonatyperepoV382.NewConfiguration()),
		sonatyperepoV395.NewAPIClient(sonatyperepoV395.NewConfiguration()),
		sonatyperepoV397.NewAPIClient(sonatyperepoV397.NewConfiguration()),
	)

	assert.True(t, version.ProVersion)
	assert.False(t, version.OlderThan(3, 79, 1, 0), "must not trigger the old version warning")
	for name, impl := range map[string]any{
		"Repository":           svc.Repository,
		"Status":               svc.Status,
		"OAuth2":               svc.OAuth2,
		"ServiceAccountTokens": svc.ServiceAccountTokens,
	} {
		assert.Contains(t, fmt.Sprintf("%T", impl), "V397", "%s service", name)
	}
}
