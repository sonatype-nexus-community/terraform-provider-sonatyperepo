data "sonatyperepo_cloud_user" "jane" {
  realm   = "OAuth2Realm"
  user_id = "jane.doe@example.com"
}

output "jane_roles" {
  value = data.sonatyperepo_cloud_user.jane.roles
}
