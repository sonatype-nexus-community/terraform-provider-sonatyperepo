# Existing LDAP connection can be imported using the connection name.
#
# NOTE:
# - auth_password is write-only and not returned by the API. After import, it will be null.
#   Run `terraform apply` to reconcile if your configuration sets it.
# - auth_realm is only stored for DIGEST_MD5 and CRAM_MD5 auth schemes. For other schemes
#   (NONE, SIMPLE), it will be null after import. If your configuration sets auth_realm = "",
#   run `terraform apply` to reconcile - subsequent plans will be clean.
# - nexus_trust_store_enabled is only stored for the LDAPS protocol. For LDAP, it will be null
#   after import. If your configuration sets it, run `terraform apply` to reconcile.

# Example
terraform import sonatyperepo_system_config_ldap_connection.my_ldap "My LDAP Connection"
