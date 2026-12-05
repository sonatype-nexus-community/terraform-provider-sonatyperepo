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

package system_test

import (
	"terraform-provider-sonatyperepo/internal/provider/common"
	"terraform-provider-sonatyperepo/internal/provider/testutil"
	utils_test "terraform-provider-sonatyperepo/internal/provider/utils"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

const (
	resourceNameLdap1 = "sonatyperepo_system_config_ldap_connection.ldap1"
	resourceNameLdap2 = "sonatyperepo_system_config_ldap_connection.ldap2"
)

func TestAccSystemConfigLdapResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: utils_test.TestAccProtoV6ProviderFactories,
		PreCheck: func() {
			// Broken in NXRM 3.88.x - NXRM 3.89.0 (NEXUS-50487)
			testutil.SkipIfNxrmVersionInRange(t, &common.SystemVersion{
				Major: 3,
				Minor: 88,
				Patch: 0,
			}, &common.SystemVersion{
				Major: 3,
				Minor: 89,
				Patch: 0,
				Build: 99,
			})
		},
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: utils_test.ProviderConfig + `
resource "sonatyperepo_system_config_ldap_connection" "ldap1" {
  name = "Test LDAP Connection"
  protocol = "LDAP"
  hostname = "ldap.somewhere.tld"
  port = 389
  auth_scheme = "NONE"
  search_base = "something e"
  user_object_class = "inetOrgPerson"
  user_id_attribute = "uid"
  user_real_name_attribute = "name"
  user_email_name_attribute = "mail"
  connection_timeout = 999
}				`,
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify
					resource.TestCheckResourceAttrSet(resourceNameLdap1, "id"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "name", "Test LDAP Connection"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "protocol", common.PROTOCOL_LDAP),
					resource.TestCheckResourceAttr(resourceNameLdap1, "hostname", "ldap.somewhere.tld"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "port", "389"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "auth_scheme", common.AUTH_SCHEME_NONE),
					resource.TestCheckResourceAttr(resourceNameLdap1, "search_base", "something e"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "user_object_class", "inetOrgPerson"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "user_id_attribute", "uid"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "user_real_name_attribute", "name"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "user_email_name_attribute", "mail"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "connection_timeout", "999"),
				),
			},
			// Update
			{
				Config: utils_test.ProviderConfig + `
			resource "sonatyperepo_system_config_ldap_connection" "ldap1" {
			  name = "Test LDAP Connection"
			  protocol = "LDAPS"
			  hostname = "ldap.somewhere.tld"
			  port     = 636
			  auth_scheme = "NONE"
			  connection_retry_delay = 60
			  connection_timeout     = 10
			  nexus_trust_store_enabled = true
			  map_ldap_groups_to_roles = true
			  search_base   = "a-base"
			  group_subtree = false
			  group_type    = "DYNAMIC"
			  user_base_dn                 = "ou=people"
			  user_email_name_attribute = "mail"
			  user_id_attribute            = "uid"
			  user_ldap_filter             = "(|(mail=@example.com)(uid=dom))"
			  user_member_of_attribute     = "memberOf"
			  user_object_class            = "inetOrgPerson"
			  user_password_attribute      = "password"
			  user_real_name_attribute     = "cn"
			  user_subtree                 = false
			}				`,
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify
					resource.TestCheckResourceAttrSet(resourceNameLdap1, "id"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "name", "Test LDAP Connection"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "protocol", common.PROTOCOL_LDAPS),
					resource.TestCheckResourceAttr(resourceNameLdap1, "hostname", "ldap.somewhere.tld"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "port", "636"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "auth_scheme", common.AUTH_SCHEME_NONE),
					resource.TestCheckResourceAttr(resourceNameLdap1, "connection_retry_delay", "60"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "connection_timeout", "10"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "nexus_trust_store_enabled", "true"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "map_ldap_groups_to_roles", "true"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "search_base", "a-base"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "group_subtree", "false"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "group_type", common.LDAP_GROUP_MAPPING_DYNAMIC),
					resource.TestCheckResourceAttr(resourceNameLdap1, "user_base_dn", "ou=people"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "user_email_name_attribute", "mail"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "user_id_attribute", "uid"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "user_ldap_filter", "(|(mail=@example.com)(uid=dom))"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "user_member_of_attribute", "memberOf"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "user_object_class", "inetOrgPerson"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "user_password_attribute", "password"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "user_real_name_attribute", "cn"),
					resource.TestCheckResourceAttr(resourceNameLdap1, "user_subtree", "false"),
				),
			},
			// Create second LDAP connection with Auth
			{
				Config: utils_test.ProviderConfig + `
resource "sonatyperepo_system_config_ldap_connection" "ldap2" {
  # Connection settings
  auth_scheme               = "SIMPLE"
  auth_username             = "user1"
  auth_password             = "pass1"
  connection_retry_delay    = 1
  connection_timeout        = 3
  group_type                = "DYNAMIC"
  hostname                  = "ldap.server.tld"
  max_connection_attempts   = 3
  name                      = "Second LDAP Connection"
  port                      = 636
  protocol                  = "LDAPS"
  search_base               = "dc=server,dc=tld"
  nexus_trust_store_enabled = false

  # User settings
  user_base_dn              = "OU=NexusUsers"
  user_subtree              = true
  user_object_class         = "user"
  user_ldap_filter          = "(&(objectCategory=Person)(sAMAccountName=*))"
  user_id_attribute         = "sAMAccountName"
  user_real_name_attribute  = "cn"
  user_email_name_attribute = "mail"
  user_member_of_attribute  = "memberOf"

  # Group settings
  map_ldap_groups_to_roles  = true
}		`,
				Check: resource.ComposeAggregateTestCheckFunc(
					// Verify
					resource.TestCheckResourceAttrSet(resourceNameLdap2, "id"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "name", "Second LDAP Connection"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "protocol", common.PROTOCOL_LDAPS),
					resource.TestCheckResourceAttr(resourceNameLdap2, "hostname", "ldap.server.tld"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "port", "636"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "auth_scheme", common.AUTH_SCHEME_SIMPLE),
					resource.TestCheckResourceAttr(resourceNameLdap2, "auth_username", "user1"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "auth_password", "pass1"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "connection_retry_delay", "1"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "connection_timeout", "3"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "max_connection_attempts", "3"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "nexus_trust_store_enabled", "false"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "map_ldap_groups_to_roles", "true"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "search_base", "dc=server,dc=tld"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "group_type", common.LDAP_GROUP_MAPPING_DYNAMIC),
					resource.TestCheckResourceAttr(resourceNameLdap2, "user_base_dn", "OU=NexusUsers"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "user_email_name_attribute", "mail"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "user_id_attribute", "sAMAccountName"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "user_ldap_filter", "(&(objectCategory=Person)(sAMAccountName=*))"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "user_member_of_attribute", "memberOf"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "user_object_class", "user"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "user_real_name_attribute", "cn"),
					resource.TestCheckResourceAttr(resourceNameLdap2, "user_subtree", "true"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

// TestAccSystemConfigLdapResource_SimpleAuthIdempotency tests that LDAP connections with
// auth_scheme = SIMPLE and auth_realm = "" do not show perpetual drift.
// See: https://github.com/sonatype-nexus-community/terraform-provider-sonatyperepo/issues/550
func TestAccSystemConfigLdapResource_SimpleAuthIdempotency(t *testing.T) {
	resourceName := "sonatyperepo_system_config_ldap_connection.ldap_simple"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: utils_test.TestAccProtoV6ProviderFactories,
		PreCheck: func() {
			// Broken in NXRM 3.88.x - NXRM 3.89.0 (NEXUS-50487)
			testutil.SkipIfNxrmVersionInRange(t, &common.SystemVersion{
				Major: 3,
				Minor: 88,
				Patch: 0,
			}, &common.SystemVersion{
				Major: 3,
				Minor: 89,
				Patch: 0,
				Build: 99,
			})
		},
		Steps: []resource.TestStep{
			// Create with SIMPLE auth scheme and auth_realm = ""
			// This reproduces the bug from issue #550 where auth_realm is only sent
			// to NXRM when auth_scheme is DIGEST_MD5 or CRAM_MD5. For other schemes,
			// NXRM returns nothing, provider maps to null, but config has "" => drift.
			{
				Config: utils_test.ProviderConfig + `
resource "sonatyperepo_system_config_ldap_connection" "ldap_simple" {
  name                      = "Test LDAP Simple Auth"
  protocol                  = "LDAP"
  hostname                  = "ldap.example.local"
  port                      = 389
  search_base               = "dc=example,dc=local"
  auth_scheme               = "SIMPLE"
  auth_username             = "cn=admin,dc=example,dc=local"
  auth_password             = "testpassword"
  auth_realm                = ""  // This should not cause drift for SIMPLE auth
  user_object_class         = "inetOrgPerson"
  user_id_attribute         = "uid"
  user_real_name_attribute  = "cn"
  user_email_name_attribute = "mail"
  connection_timeout        = 30
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceName, "id"),
					resource.TestCheckResourceAttr(resourceName, "auth_scheme", common.AUTH_SCHEME_SIMPLE),
					resource.TestCheckResourceAttr(resourceName, "auth_realm", ""),
				),
			},
			// Import test - verify import works using connection name
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateId:           "Test LDAP Simple Auth",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"auth_password", "auth_realm", "last_updated"}, // write-only, not-sent for SIMPLE auth, not set during import
			},
			// After import, apply the same config again to verify no unexpected drift
			// This tests the real-world scenario: import existing LDAP, then plan with config
			{
				Config: utils_test.ProviderConfig + `
resource "sonatyperepo_system_config_ldap_connection" "ldap_simple" {
  name                      = "Test LDAP Simple Auth"
  protocol                  = "LDAP"
  hostname                  = "ldap.example.local"
  port                      = 389
  search_base               = "dc=example,dc=local"
  auth_scheme               = "SIMPLE"
  auth_username             = "cn=admin,dc=example,dc=local"
  auth_password             = "testpassword"
  auth_realm                = ""  // After import this was null, first apply reconciles
  user_object_class         = "inetOrgPerson"
  user_id_attribute         = "uid"
  user_real_name_attribute  = "cn"
  user_email_name_attribute = "mail"
  connection_timeout        = 30
}`,
			},
			// After the reconciliation apply above, verify subsequent plans are empty (true idempotency)
			{
				Config: utils_test.ProviderConfig + `
resource "sonatyperepo_system_config_ldap_connection" "ldap_simple" {
  name                      = "Test LDAP Simple Auth"
  protocol                  = "LDAP"
  hostname                  = "ldap.example.local"
  port                      = 389
  search_base               = "dc=example,dc=local"
  auth_scheme               = "SIMPLE"
  auth_username             = "cn=admin,dc=example,dc=local"
  auth_password             = "testpassword"
  auth_realm                = ""  // Should now be in sync with state
  user_object_class         = "inetOrgPerson"
  user_id_attribute         = "uid"
  user_real_name_attribute  = "cn"
  user_email_name_attribute = "mail"
  connection_timeout        = 30
}`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

// TestAccSystemConfigLdapResource_LdapProtocolIdempotency tests that LDAP connections with
// protocol = LDAP (not LDAPS) and nexus_trust_store_enabled = false do not show drift.
// UseTrustStore is only sent when protocol is LDAPS.
func TestAccSystemConfigLdapResource_LdapProtocolIdempotency(t *testing.T) {
	resourceName := "sonatyperepo_system_config_ldap_connection.ldap_plain"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: utils_test.TestAccProtoV6ProviderFactories,
		PreCheck: func() {
			testutil.SkipIfNxrmVersionInRange(t, &common.SystemVersion{
				Major: 3,
				Minor: 88,
				Patch: 0,
			}, &common.SystemVersion{
				Major: 3,
				Minor: 89,
				Patch: 0,
				Build: 99,
			})
		},
		Steps: []resource.TestStep{
			{
				Config: utils_test.ProviderConfig + `
resource "sonatyperepo_system_config_ldap_connection" "ldap_plain" {
  name                        = "Test LDAP Plain Protocol"
  protocol                    = "LDAP"
  nexus_trust_store_enabled   = false  // Not sent to API for LDAP protocol
  hostname                    = "ldap.example.local"
  port                        = 389
  search_base                 = "dc=example,dc=local"
  auth_scheme                 = "NONE"
  user_object_class           = "inetOrgPerson"
  user_id_attribute           = "uid"
  user_real_name_attribute    = "cn"
  user_email_name_attribute   = "mail"
  connection_timeout          = 30
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(resourceName, "id"),
					resource.TestCheckResourceAttr(resourceName, "protocol", common.PROTOCOL_LDAP),
					resource.TestCheckResourceAttr(resourceName, "nexus_trust_store_enabled", "false"),
				),
			},
		},
	})
}
