data "sonatyperepo_cloud_users" "all" {}

output "users" {
  value = data.sonatyperepo_cloud_users.all.users
}
