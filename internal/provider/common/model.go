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
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
	sharederr "github.com/sonatype-nexus-community/terraform-provider-shared/errors"
)

type SonatypeDataSourceData struct {
	Auth                          sonatyperepo.BasicAuth
	BaseUrl                       string
	Client                        *sonatyperepo.APIClient
	CloudMode                     bool
	ClusterSynchronisationDelayMs int32
	NodeCount                     int32
	NxrmVersion                   SystemVersion
	NxrmWritable                  bool
	Services                      Services
}

// AuthContext returns a new context with authentication set up for API calls
func (r *SonatypeDataSourceData) AuthContext(ctx context.Context) context.Context {
	return WithAuth(ctx, r.Auth)
}

// IsCloud reports whether the provider runs in Sonatype Nexus Repository Cloud mode (see ResolveCloudMode).
func (r *SonatypeDataSourceData) IsCloud() bool {
	return r.CloudMode
}

func (p *SonatypeDataSourceData) ClusterNodeCount(ctx context.Context, respDiags *diag.Diagnostics) {
	// Sonatype Nexus Repository Cloud does not offer the cluster status check, so it is not called
	// and a single node is assumed.
	if p.IsCloud() {
		p.NodeCount = 1
		tflog.Info(ctx, "Cloud mode: skipping the Sonatype Nexus Repository Cluster Node Count check and assuming a single node")
		return
	}

	// This runs during provider bootstrap, before NxrmVersion is known and before
	// Services exists, so it must call the bootstrap (V382) client directly.
	apiResponse, httpResponse, err := p.Client.StatusAPI.GetClusterSystemStatusChecks(p.AuthContext(ctx)).Execute()

	if err != nil {
		sharederr.HandleAPIError(
			"Unable to check Sonatype Nexus Repository Cluster Node Count",
			&err,
			httpResponse,
			respDiags,
		)
		return
	}

	if httpResponse.StatusCode != http.StatusOK {
		sharederr.HandleAPIWarning(
			"Unexpected response checking Sonatype Nexus Repository Cluster Node Count - assuming a single node",
			&err,
			httpResponse,
			respDiags,
		)
		p.NodeCount = 1
		return
	}

	p.NodeCount = int32(len(apiResponse))
	tflog.Info(ctx, fmt.Sprintf("Determined Sonatype Nexus Repository Cluster to have %d Nodes", p.NodeCount))
}

// CheckWritableAndGetVersion is the start-up check outside Cloud mode; Cloud mode uses CheckWritableCloud.
func (p *SonatypeDataSourceData) CheckWritableAndGetVersion(ctx context.Context, respDiags *diag.Diagnostics, versionHint *string) {
	// This runs during provider bootstrap, before NxrmVersion is known and before
	// Services exists, so it must call the bootstrap (V382) client directly.
	httpResponse, err := p.Client.StatusAPI.IsWritable(ctx).Execute()
	if err != nil {
		sharederr.HandleAPIError(
			"Sonatype Nexus Repository is not writable or contactable",
			&err,
			httpResponse,
			respDiags,
		)
		return
	}

	if httpResponse.StatusCode == http.StatusOK {
		p.NxrmWritable = true
		var nxrmVersion SystemVersion

		if versionHint != nil {
			nxrmVersion = ParseServerHeaderToVersion(*versionHint)
			tflog.Debug(ctx, fmt.Sprintf("Version Hint: %s", nxrmVersion.String()))
		} else {
			nxrmVersion = ParseServerHeaderToVersion(httpResponse.Header.Get("server"))
			tflog.Debug(ctx, fmt.Sprintf("Server Header: %s", nxrmVersion.String()))
		}
		p.NxrmVersion = nxrmVersion
	}

	tflog.Info(ctx, fmt.Sprintf("Determined Sonatype Nexus Repository to be version %s", p.NxrmVersion.String()))
}

// CheckWritableCloud is the start-up check for Cloud mode, in place of CheckWritableAndGetVersion. It sends the
// writable check through the Sonatype Nexus Repository Cloud status service (Services.Status), so the Cloud services
// must be set first, and, like the on-prem check, without the request context's Basic credentials. The version is
// not read from the response: Cloud mode always uses CloudModeVersion.
func (p *SonatypeDataSourceData) CheckWritableCloud(ctx context.Context, respDiags *diag.Diagnostics) {
	p.NxrmVersion = CloudModeVersion()

	httpResponse, err := p.Services.Status.IsWritable(ctx)
	if err != nil {
		sharederr.HandleAPIError(
			"Sonatype Nexus Repository is not writable or contactable",
			&err,
			httpResponse,
			respDiags,
		)
		return
	}

	if httpResponse.StatusCode == http.StatusOK {
		p.NxrmWritable = true
	}

	tflog.Info(ctx, "Cloud mode: using the Sonatype Nexus Repository Cloud API")
}

func GetStringAsInt8(s string) *int8 {
	i64, err := strconv.ParseInt(s, 10, 8)
	if err != nil {
		return nil
	}
	i8 := int8(i64)
	return &i8
}

func FindAllGroups(re *regexp.Regexp, s string) map[string]string {
	matches := re.FindStringSubmatch(s)
	subnames := re.SubexpNames()
	if matches == nil || len(matches) != len(subnames) {
		return nil
	}

	matchMap := map[string]string{}
	for i := 1; i < len(matches); i++ {
		matchMap[subnames[i]] = matches[i]
	}
	return matchMap
}

var nxrmServerVersionExp = regexp.MustCompile(`^NEXUS\/(?P<MAJOR>\d+)\.(?P<MINOR>\d+)\.(?P<PATCH>\d+)\-(?P<BUILD>\d+)\s+\((?P<EDITION>\w+)\)$`)

type SystemVersion struct {
	Major      int8
	Minor      int8
	Patch      int8
	Build      int8
	ProVersion bool
}

func (s *SystemVersion) NewerThan(major, minor, patch, build int) bool {
	if s.Major > int8(major) {
		return true
	} else if s.Major == int8(major) {
		if s.Minor > int8(minor) {
			return true
		} else if s.Minor == int8(minor) {
			if s.Patch > int8(patch) {
				return true
			} else if s.Patch == int8(patch) {
				return s.Build > int8(build)
			}
		}
	}
	return false
}

func (s *SystemVersion) OlderThan(major, minor, patch, build int) bool {
	return !s.NewerThan(major, minor, patch, build)
}

func (s *SystemVersion) SemVerString() string {
	return fmt.Sprintf("%d.%d.%d-%d", s.Major, s.Minor, s.Patch, s.Build)
}

func (s *SystemVersion) String() string {
	return fmt.Sprintf("%d.%d.%d-%d (PRO=%t)", s.Major, s.Minor, s.Patch, s.Build, s.ProVersion)
}

func (s *SystemVersion) RequiresLowerCaseRepostioryNameDocker() bool {
	return s.NewerThan(3, 89, 0, 0)
}

func (s *SystemVersion) SupportsCapabilities() bool {
	return s.NewerThan(3, 84, 0, 0)
}

func (s *SystemVersion) SupportsInlineFirewall() bool {
	return s.NewerThan(3, 94, 0, 0)
}

// SupportsPypiRemoteIndexPath reports whether PyPI proxy Repositories have a Remote Index Path
// (`pypi.suffix`), which was introduced in NXRM 3.97.0 (GH-590).
func (s *SystemVersion) SupportsPypiRemoteIndexPath() bool {
	return s.NewerThan(3, 96, 127, 127)
}

// FirewallMode represents the inline `firewall.mode` value supported by NXRM 3.94+
// proxy repository APIs, replacing the separate Capability-based firewall configuration.
type FirewallMode string

const (
	FirewallModeDisabled   FirewallMode = "DISABLED"
	FirewallModeAudit      FirewallMode = "AUDIT"
	FirewallModeQuarantine FirewallMode = "QUARANTINE"
	FirewallModePccs       FirewallMode = "PCCS"
)

func ParseServerHeaderToVersion(headerStr string) SystemVersion {
	match := FindAllGroups(nxrmServerVersionExp, strings.ToUpper(headerStr))
	sysVersion := SystemVersion{}
	for k, v := range match {
		switch k {
		case "MAJOR":
			sysVersion.Major = *GetStringAsInt8(v)
		case "MINOR":
			sysVersion.Minor = *GetStringAsInt8(v)
		case "PATCH":
			sysVersion.Patch = *GetStringAsInt8(v)
		case "BUILD":
			sysVersion.Build = *GetStringAsInt8(v)
		case "EDITION":
			if strings.TrimSpace(v) == "PRO" {
				sysVersion.ProVersion = true
			} else {
				sysVersion.ProVersion = false
			}
		}
	}
	return sysVersion
}
