# Example: LDAP connection with no authentication
resource "sonatyperepo_system_config_ldap_connection" "anonymous" {
  name                      = "Anonymous LDAP"
  protocol                  = "LDAP"
  hostname                  = "ldap.example.com"
  port                      = 389
  search_base               = "dc=example,dc=com"
  auth_scheme               = "NONE"
  user_object_class         = "inetOrgPerson"
  user_id_attribute         = "uid"
  user_real_name_attribute  = "cn"
  user_email_name_attribute = "mail"
}

# Example: LDAP connection with SIMPLE authentication
resource "sonatyperepo_system_config_ldap_connection" "simple_auth" {
  name                      = "Simple Auth LDAP"
  protocol                  = "LDAP"
  hostname                  = "ldap.example.com"
  port                      = 389
  search_base               = "dc=example,dc=com"
  auth_scheme               = "SIMPLE"
  auth_username             = "cn=admin,dc=example,dc=com"
  auth_password             = "secret"
  user_object_class         = "inetOrgPerson"
  user_id_attribute         = "uid"
  user_real_name_attribute  = "cn"
  user_email_name_attribute = "mail"
}

# Example: LDAPS with LDAP groups mapped to roles (DYNAMIC)
resource "sonatyperepo_system_config_ldap_connection" "ldaps_dynamic" {
  name                      = "LDAPS with Dynamic Groups"
  protocol                  = "LDAPS"
  nexus_trust_store_enabled = true
  hostname                  = "ldaps.example.com"
  port                      = 636
  search_base               = "dc=example,dc=com"
  auth_scheme               = "SIMPLE"
  auth_username             = "cn=admin,dc=example,dc=com"
  auth_password             = "secret"
  user_object_class         = "inetOrgPerson"
  user_id_attribute         = "uid"
  user_real_name_attribute  = "cn"
  user_email_name_attribute = "mail"
  user_base_dn              = "ou=users"
  user_subtree              = true
  map_ldap_groups_to_roles  = true
  group_type                = "DYNAMIC"
  user_member_of_attribute  = "memberOf"
}

# Example: LDAP connection with DIGEST_MD5 authentication (uses auth_realm)
resource "sonatyperepo_system_config_ldap_connection" "digest_md5" {
  name                      = "Digest MD5 LDAP"
  protocol                  = "LDAP"
  hostname                  = "ldap.example.com"
  port                      = 389
  search_base               = "dc=example,dc=com"
  auth_scheme               = "DIGEST_MD5"
  auth_username             = "admin"
  auth_password             = "secret"
  auth_realm                = "example.com"
  user_object_class         = "inetOrgPerson"
  user_id_attribute         = "uid"
  user_real_name_attribute  = "cn"
  user_email_name_attribute = "mail"
}
