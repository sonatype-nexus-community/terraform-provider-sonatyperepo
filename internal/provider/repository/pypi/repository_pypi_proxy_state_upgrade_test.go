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

package pypi_test

import (
	"fmt"
	utils_test "terraform-provider-sonatyperepo/internal/provider/utils"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// GH-592: a PyPI Proxy Repository created by a provider release before `pypi` was added to the
// schema (v1.23.x and earlier) has no `pypi` in its state. Upgrading must not fail with
// "Value Conversion Error ... Path: pypi", and must settle to the default Remote Index Path with no
// perpetual diff. This does not depend on the NXRM version.
func TestAccRepositoryPyPiProxyUpgradeFromStateWithoutPypi(t *testing.T) {
	repoName := fmt.Sprintf("pypi-proxy-upg-%s", acctest.RandStringFromCharSet(10, acctest.CharSetAlphaNum))
	config := pypiProxyConfig(repoName, 1440, "")

	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				// Step 1: create with the last release that has no `pypi` attribute
				ExternalProviders: map[string]resource.ExternalProvider{
					"sonatyperepo": {
						Source:            "sonatype-nexus-community/sonatyperepo",
						VersionConstraint: "1.23.0",
					},
				},
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePypiProxyName, "name", repoName),
					resource.TestCheckNoResourceAttr(resourcePypiProxyName, "pypi.remote_index_path"),
				),
			},
			{
				// Step 2: apply with the current provider over the old state; it must be at the default
				ProtoV6ProviderFactories: utils_test.TestAccProtoV6ProviderFactories,
				Config:                   config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePypiProxyName, attrRemoteIndexPath, "/simple"),
				),
			},
			{
				ProtoV6ProviderFactories: utils_test.TestAccProtoV6ProviderFactories,
				Config:                   config,
				PlanOnly:                 true,
			},
		},
	})
}
