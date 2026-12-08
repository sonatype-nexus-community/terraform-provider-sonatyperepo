# A role to assign to the user
resource "sonatyperepo_role" "developers" {
  id          = "developers"
  name        = "developers"
  description = "Developers"
  privileges  = ["nx-repository-view-*-*-read"]
}

# Manage the roles of an existing Sonatype Nexus Repository Cloud user. The user is
# invited outside Terraform, through the Sonatype Nexus Repository Cloud UI or API, and
# must have signed in at least once before Terraform can manage their roles.
#
# The roles are authoritative: applying this replaces every role the user has,
# including roles assigned outside Terraform. Destroying it removes every role
# from the user, but does not delete the user.
#
# status is optional: when set, Terraform also manages the status of the user.
resource "sonatyperepo_cloud_user_roles" "jane" {
  realm   = "OAuth2Realm"
  user_id = "jane.doe@example.com"
  roles = [
    "nx-anonymous",
    sonatyperepo_role.developers.id,
  ]
  status = "active"
}
