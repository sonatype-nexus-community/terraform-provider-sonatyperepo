// Create a cleanup policy for Maven repositories
resource "sonatyperepo_cleanup_policy" "maven_cleanup" {
  name   = "maven-cleanup-policy"
  format = "maven2"
  notes  = "Cleanup policy for Maven repositories"

  criteria = {
    last_blob_updated = 365
    last_downloaded   = 180
  }
}

// Create a cleanup policy for npm packages
resource "sonatyperepo_cleanup_policy" "npm_cleanup" {
  name   = "npm-cleanup-policy"
  format = "npm"

  criteria = {
    last_downloaded = 90
  }
}

// Create a cleanup policy for Docker images
resource "sonatyperepo_cleanup_policy" "docker_cleanup" {
  name   = "docker-cleanup-policy"
  format = "docker"
  notes  = "Cleanup old Docker images"

  criteria = {
    last_blob_updated = 30
    asset_regex       = ".*-snapshot"
  }
}
