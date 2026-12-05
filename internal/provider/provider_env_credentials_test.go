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

package provider_test

import (
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"terraform-provider-sonatyperepo/internal/provider"
)

// TestAccProviderCredentialsFromEnvVars verifies that the provider can be configured
// using only environment variables (NXRM_SERVER_URL, NXRM_SERVER_USERNAME, NXRM_SERVER_PASSWORD)
// without requiring the attributes in the provider block.
//
// This is a regression test for GH-548: previously, url/username/password were marked
// Required in the schema, so Terraform prompted for them before the provider's Configure
// method ran, and the environment-variable fallback was never reached.
func TestAccProviderCredentialsFromEnvVars(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// Ensure the environment variables are set for the live NXRM instance at localhost:8398
	requiredEnvVars := []string{"NXRM_SERVER_URL", "NXRM_SERVER_USERNAME", "NXRM_SERVER_PASSWORD"}
	for _, envVar := range requiredEnvVars {
		if os.Getenv(envVar) == "" {
			t.Fatalf("%s must be set for this acceptance test", envVar)
		}
	}

	// ProtoV6ProviderFactoriesEmptyConfig uses the provider factory with an empty provider block
	// (no url/username/password attributes), proving the env vars work.
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"sonatyperepo": providerserver.NewProtocol6WithError(provider.New("test")()),
		},
		Steps: []resource.TestStep{
			{
				// Provider block is empty - credentials come from NXRM_SERVER_* env vars
				Config: `
provider "sonatyperepo" {}
data "sonatyperepo_repositories" "test" {}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.sonatyperepo_repositories.test", "repositories.#"),
				),
			},
		},
	})
}

// TestAccProviderUrlFromEnvVar verifies that url can be supplied via NXRM_SERVER_URL
// alone (without being in the provider block).
func TestAccProviderUrlFromEnvVar(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	if os.Getenv("NXRM_SERVER_URL") == "" {
		t.Fatalf("NXRM_SERVER_URL must be set for this acceptance test")
	}
	if os.Getenv("NXRM_SERVER_USERNAME") == "" {
		t.Fatalf("NXRM_SERVER_USERNAME must be set for this acceptance test")
	}
	if os.Getenv("NXRM_SERVER_PASSWORD") == "" {
		t.Fatalf("NXRM_SERVER_PASSWORD must be set for this acceptance test")
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"sonatyperepo": providerserver.NewProtocol6WithError(provider.New("test")()),
		},
		Steps: []resource.TestStep{
			{
				// url is omitted, provided via NXRM_SERVER_URL env var
				Config: `
provider "sonatyperepo" {
  username = "admin"
  password = "admin123"
}
data "sonatyperepo_repositories" "test" {}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.sonatyperepo_repositories.test", "repositories.#"),
				),
			},
		},
	})
}

// TestAccProviderMissingCredentialsError verifies that when credentials are neither
// in the provider block nor in environment variables, a clear error is returned.
func TestAccProviderMissingCredentialsError(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// Save original values and whether they were set
	origUrl, origUrlSet := os.LookupEnv("NXRM_SERVER_URL")
	origUsername, origUsernameSet := os.LookupEnv("NXRM_SERVER_USERNAME")
	origPassword, origPasswordSet := os.LookupEnv("NXRM_SERVER_PASSWORD")

	// Clear the env vars to force an error
	os.Unsetenv("NXRM_SERVER_URL")
	os.Unsetenv("NXRM_SERVER_USERNAME")
	os.Unsetenv("NXRM_SERVER_PASSWORD")

	// Restore original state after test
	defer func() {
		if origUrlSet {
			os.Setenv("NXRM_SERVER_URL", origUrl)
		} else {
			os.Unsetenv("NXRM_SERVER_URL")
		}
		if origUsernameSet {
			os.Setenv("NXRM_SERVER_USERNAME", origUsername)
		} else {
			os.Unsetenv("NXRM_SERVER_USERNAME")
		}
		if origPasswordSet {
			os.Setenv("NXRM_SERVER_PASSWORD", origPassword)
		} else {
			os.Unsetenv("NXRM_SERVER_PASSWORD")
		}
	}()

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"sonatyperepo": providerserver.NewProtocol6WithError(provider.New("test")()),
		},
		Steps: []resource.TestStep{
			{
				// Empty provider block and no env vars -> should error about missing URL
				Config: `
provider "sonatyperepo" {}
data "sonatyperepo_repositories" "test" {}
`,
				ExpectError: regexp.MustCompile(`Missing Sonatype Nexus Repository Server URL`),
			},
		},
	})
}
