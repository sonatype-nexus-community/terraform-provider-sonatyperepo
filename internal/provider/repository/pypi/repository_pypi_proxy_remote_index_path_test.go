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
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"terraform-provider-sonatyperepo/internal/provider/common"
	"terraform-provider-sonatyperepo/internal/provider/testutil"
	utils_test "terraform-provider-sonatyperepo/internal/provider/utils"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// GH-590: the PyPI "Remote Index Path" (REST: pypi.suffix, NXRM 3.97.0+) must be configurable,
// read back (so out-of-band changes show as drift) and preserved across updates.

const (
	attrRemoteIndexPath = "pypi.remote_index_path"
	pytorchRemoteUrl    = "https://download.pytorch.org/whl"
)

func skipIfNoPypiSuffix(t *testing.T) {
	t.Helper()
	// pypi.suffix was introduced in NXRM 3.97.0
	testutil.SkipIfNxrmVersionInRange(t,
		&common.SystemVersion{Major: 3, Minor: 0, Patch: 0},
		&common.SystemVersion{Major: 3, Minor: 96, Patch: 99},
	)
}

func pypiProxyConfig(repoName string, contentMaxAge int, pypiBlock string) string {
	return fmt.Sprintf(utils_test.ProviderConfig+`
resource "%s" "repo" {
  name = "%s"
  online = true
  storage = {
    blob_store_name = "default"
    strict_content_type_validation = true
  }
  proxy = {
    remote_url = "%s"
    content_max_age = %d
    metadata_max_age = 1440
  }
  negative_cache = {
    enabled = true
    time_to_live = 1440
  }
  http_client = {
    blocked = false
    auto_block = true
  }
%s
}
`, resourceTypePypiProxy, repoName, pytorchRemoteUrl, contentMaxAge, pypiBlock)
}

func TestAccRepositoryPyPiProxyRemoteIndexPathCreateAndUpdate(t *testing.T) {
	skipIfNoPypiSuffix(t)
	repoName := fmt.Sprintf("pypi-proxy-rip-%s", acctest.RandStringFromCharSet(10, acctest.CharSetAlphaNum))
	withCpu := `  pypi = {
    remote_index_path = "/cpu"
  }`

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: utils_test.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create with a non-default Remote Index Path: it must be sent and read back
			{
				Config: pypiProxyConfig(repoName, 1440, withCpu),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePypiProxyName, attrRemoteIndexPath, "/cpu"),
					checkStoredPypiSuffix(t, repoName, "/cpu"),
				),
			},
			// Update an unrelated attribute: the Remote Index Path must NOT be reset to /simple
			{
				Config: pypiProxyConfig(repoName, 1441, withCpu),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePypiProxyName, "proxy.content_max_age", "1441"),
					resource.TestCheckResourceAttr(resourcePypiProxyName, attrRemoteIndexPath, "/cpu"),
					checkStoredPypiSuffix(t, repoName, "/cpu"),
				),
			},
			// Change the Remote Index Path itself
			{
				Config: pypiProxyConfig(repoName, 1441, `  pypi = {
    remote_index_path = "/cu126"
  }`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePypiProxyName, attrRemoteIndexPath, "/cu126"),
					checkStoredPypiSuffix(t, repoName, "/cu126"),
				),
			},
			// Import
			{
				ResourceName:                         resourcePypiProxyName,
				ImportState:                          true,
				ImportStateId:                        repoName,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "name",
				ImportStateVerifyIgnore:              []string{"last_updated"},
			},
		},
	})
}

func TestAccRepositoryPyPiProxyRemoteIndexPathDefault(t *testing.T) {
	skipIfNoPypiSuffix(t)
	repoName := fmt.Sprintf("pypi-proxy-rip-def-%s", acctest.RandStringFromCharSet(10, acctest.CharSetAlphaNum))

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: utils_test.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Not configured: NXRM stores /simple, which must be reflected without a perpetual diff
			{
				Config: pypiProxyConfig(repoName, 1440, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePypiProxyName, attrRemoteIndexPath, "/simple"),
					checkStoredPypiSuffix(t, repoName, "/simple"),
				),
			},
			{
				Config:   pypiProxyConfig(repoName, 1440, ""),
				PlanOnly: true,
			},
		},
	})
}

func TestAccRepositoryPyPiProxyRemoteIndexPathDrift(t *testing.T) {
	skipIfNoPypiSuffix(t)
	repoName := fmt.Sprintf("pypi-proxy-rip-drift-%s", acctest.RandStringFromCharSet(10, acctest.CharSetAlphaNum))
	withCpu := `  pypi = {
    remote_index_path = "/cpu"
  }`

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: utils_test.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: pypiProxyConfig(repoName, 1440, withCpu),
				Check:  resource.TestCheckResourceAttr(resourcePypiProxyName, attrRemoteIndexPath, "/cpu"),
			},
			// Changed out of band (UI / REST): the next plan must show drift
			{
				PreConfig:          func() { setStoredPypiSuffix(t, repoName, "/cu126") },
				Config:             pypiProxyConfig(repoName, 1440, withCpu),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			// ...and applying puts it back
			{
				Config: pypiProxyConfig(repoName, 1440, withCpu),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourcePypiProxyName, attrRemoteIndexPath, "/cpu"),
					checkStoredPypiSuffix(t, repoName, "/cpu"),
				),
			},
		},
	})
}

// Raw REST helpers - the provider cannot be used to observe or set the value out of band.

func pypiProxyRestUrl(repoName string) (url, username, password string) {
	baseUrl := strings.TrimRight(os.Getenv("NXRM_SERVER_URL"), "/")
	return fmt.Sprintf("%s/service/rest/v1/repositories/pypi/proxy/%s", baseUrl, repoName),
		os.Getenv("NXRM_SERVER_USERNAME"), os.Getenv("NXRM_SERVER_PASSWORD")
}

func getRawPypiProxy(t *testing.T, repoName string) map[string]interface{} {
	t.Helper()
	url, username, password := pypiProxyRestUrl(repoName)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("failed to build GET request for %q: %v", url, err)
	}
	req.SetBasicAuth(username, password)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to GET %q: %v", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read response from GET %q: %v", url, err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status GET %q: %d - %s", url, resp.StatusCode, string(body))
	}
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatalf("failed to unmarshal response from GET %q: %v", url, err)
	}
	return result
}

func setStoredPypiSuffix(t *testing.T, repoName, suffix string) {
	t.Helper()
	url, username, password := pypiProxyRestUrl(repoName)
	current := getRawPypiProxy(t, repoName)
	current["pypi"] = map[string]interface{}{"suffix": suffix}

	payload, err := json.Marshal(current)
	if err != nil {
		t.Fatalf("failed to marshal request body for PUT %q: %v", url, err)
	}
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("failed to build PUT request for %q: %v", url, err)
	}
	req.SetBasicAuth(username, password)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to PUT %q: %v", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusNoContent {
		respBody, _ := io.ReadAll(resp.Body)
		t.Fatalf("unexpected status PUT %q: %d - %s", url, resp.StatusCode, string(respBody))
	}
}

// checkStoredPypiSuffix asserts what NXRM itself holds, independent of Terraform state.
func checkStoredPypiSuffix(t *testing.T, repoName, expected string) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		pypi, _ := getRawPypiProxy(t, repoName)["pypi"].(map[string]interface{})
		if actual, _ := pypi["suffix"].(string); actual != expected {
			return fmt.Errorf("NXRM holds pypi.suffix %q for %q, expected %q", actual, repoName, expected)
		}
		return nil
	}
}
