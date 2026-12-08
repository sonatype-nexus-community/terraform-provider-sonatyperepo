# The roles of an existing Sonatype Nexus Repository Cloud user can be imported as follows.
#
# NOTE: The identifier is <realm>/<user_id>, with the user ID exactly as Sonatype Nexus
# Repository Cloud reports it (see the sonatyperepo_cloud_users data source). The status
# is not imported: set status in the configuration to manage it from the next apply.

# Example
terraform import sonatyperepo_cloud_user_roles.jane OAuth2Realm/jane.doe@example.com
