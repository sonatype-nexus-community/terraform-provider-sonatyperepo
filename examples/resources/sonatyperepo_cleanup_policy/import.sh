# Existing cleanup policy can be imported using its name.
#
# NOTE: Cleanup Policies require Nexus Repository PRO.
# The cleanup policy REST endpoint returns 404 Not Found on Community Edition (OSS).

# Example
terraform import sonatyperepo_cleanup_policy.maven_cleanup maven-cleanup-policy
