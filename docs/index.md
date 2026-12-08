---
layout: ""
page_title: "Provider: Sonatype Nexus Repository"
description: |-
  The Sonatype Nexus Repository provider provides resources to interact with a Sonatype Nexus Repository installation.
---

# Sonatype Nexus Repository Provider

The `sonatyperepo` provider is used to interact with resources supported by [Sonatype Nexus Repository](https://www.sonatype.com/products/sonatype-nexus-repository). 

The provider needs to be configured with the proper credentials before it can be used.

## Compatability

This Provider is tested on Sonatype Nexus Repository Manager versions that have not yet entered Extendend Maintenance. 

See [Sonatype Nexus Repository 3 Versions Status](https://help.sonatype.com/en/sonatype-nexus-repository-3-versions-status.html) for details.

Sonatype Nexus Repository must not be in read-only mode in order to use this Provider. This will be checked. 
		
Some resources and features depend on the version of Sonatype Nexus Repository you are running. See individual Data Source and Resource documentaiton for details.

## Sonatype Nexus Repository Cloud

The provider also works with Sonatype Nexus Repository Cloud. It runs in Cloud mode automatically when the host of `url` matches `*.repo.sonatype.app`, and `cloud_mode` (or `NXRM_CLOUD_MODE`) forces Cloud mode on or off. In Cloud mode, some resources and data sources are not supported and fail with a clear error, Terraform does not create users, and `storage.blob_store_name` is ignored.

> [!IMPORTANT]
> **Early Access:** support for Sonatype Nexus Repository Cloud is released as early access in v1.23.0. The resources and attributes listed as Supported are implemented, but the project does not run its acceptance tests against Sonatype Nexus Repository Cloud, so behaviour, schema and diagnostics may change in later releases as we gather feedback. Please report problems at https://github.com/sonatype-nexus-community/terraform-provider-sonatyperepo/issues.

See the **Sonatype Nexus Repository Cloud** guide for what is supported, authentication with Service Account Tokens, and troubleshooting.

## Example Usage

```terraform
# Simplest Configuration
provider "sonatyperepo" {
  url      = "https://my-sonatype-nexus-repository.tld:port"
  username = "username"
  password = "password"
}

# Using environment variables for credentials (useful for CI/CD)
# Set NXRM_SERVER_URL, NXRM_SERVER_USERNAME, and NXRM_SERVER_PASSWORD
# (or NXRM_SERVER_BEARER_TOKEN instead of NXRM_SERVER_USERNAME and NXRM_SERVER_PASSWORD)
provider "sonatyperepo" {
  # Credentials provided via environment variables
}

# Authenticate with a bearer token (for example a Service Account Token)
# instead of a username and password
provider "sonatyperepo" {
  url          = "https://my-sonatype-nexus-repository.tld:port"
  bearer_token = "token"
}

# Mix environment variables with explicit configuration
provider "sonatyperepo" {
  username = "terraform-user"
  password = "terraform-password"
  # URL provided via NXRM_SERVER_URL environment variable
}

# If you run with a base path, you can add it:
provider "sonatyperepo" {
  url           = "https://my-sonatype-nexus-repository.tld:port"
  username      = "username"
  password      = "password"
  api_base_path = "/my-custom-base/service/rest"
}

# If you access via a Load Balancer or service that strips the `Server` header
# you can provide a hint as to the version of Sonatype Nexus Repository:
provider "sonatyperepo" {
  url          = "https://my-sonatype-nexus-repository.tld:port"
  username     = "username"
  password     = "password"
  version_hint = "3.89.1-01 (PRO)"
}

# Sonatype Nexus Repository Cloud is detected automatically when the URL host matches
# *.repo.sonatype.app. Set cloud_mode to "on" or "off" only to override detection
# (this can also be set using the NXRM_CLOUD_MODE environment variable):
provider "sonatyperepo" {
  url        = "https://my-sonatype-nexus-repository.tld:port"
  username   = "username"
  password   = "password"
  cloud_mode = "off"
}
```

## Authentication

The provider authenticates every request in one of two ways:

- **Username and password** - set `username` and `password` (or `NXRM_SERVER_USERNAME` and `NXRM_SERVER_PASSWORD`). These are sent using HTTP Basic authentication. To authenticate with a Service Account Token this way, use the service account name as the username and the token as the password.
- **Bearer token** - set `bearer_token` (or `NXRM_SERVER_BEARER_TOKEN`), for example to a Service Account Token. It is sent as `Authorization: Bearer <token>`, so supply only the token itself, without the `Bearer ` prefix. This works with any Sonatype Nexus Repository server that accepts bearer tokens.

The two cannot be combined:

- If the provider block sets `bearer_token`, `NXRM_SERVER_USERNAME` and `NXRM_SERVER_PASSWORD` are ignored.
- If the provider block sets `username` or `password`, `NXRM_SERVER_BEARER_TOKEN` is ignored.
- Setting `bearer_token` together with `username` or `password` in the provider block is an error, as is setting `NXRM_SERVER_BEARER_TOKEN` together with `NXRM_SERVER_USERNAME` or `NXRM_SERVER_PASSWORD` when the provider block sets no credentials.

> [!NOTE]
> Bearer-token rate limits apply to requests that authenticate with a bearer token. See [Service Account Tokens](https://help.sonatype.com/en/service-account-tokens.html) in the Sonatype documentation.

For Sonatype Nexus Repository Cloud, see also the **Sonatype Nexus Repository Cloud** guide.

## Environment Variables

The provider supports the following environment variables for authentication and configuration. These are particularly useful for CI/CD scenarios where you don't want to store credentials in Terraform configuration files.

### Supported Environment Variables

| Environment Variable | Description | Provider Argument |
|---------------------|-------------|-------------------|
| `NXRM_SERVER_URL` | Sonatype Nexus Repository Server URL | `url` |
| `NXRM_SERVER_USERNAME` | Username for authentication | `username` |
| `NXRM_SERVER_PASSWORD` | Password for authentication | `password` |
| `NXRM_SERVER_BEARER_TOKEN` | Bearer token for authentication, instead of a username and password | `bearer_token` |
| `NXRM_CLOUD_MODE` | Sonatype Nexus Repository Cloud mode: `auto`, `on` or `off` | `cloud_mode` |

### Precedence

Environment variables are evaluated first and will be overridden if the corresponding provider argument is explicitly set in your Terraform configuration. This allows you to:

- Set defaults via environment variables
- Override specific values in your Terraform configuration when needed

See [Authentication](#authentication) for how the credential environment variables interact with the provider block.

### CI/CD Example

In your CI/CD pipeline, set environment variables:

```bash
export NXRM_SERVER_URL="https://nexus.example.com"
export NXRM_SERVER_USERNAME="${NEXUS_USERNAME}"  # from CI/CD secret
export NXRM_SERVER_PASSWORD="${NEXUS_PASSWORD}"  # from CI/CD secret
terraform plan
```

> [!TIP]
> When using environment variables for all required fields, you can leave the provider block empty or omit credentials entirely. The provider will use environment variable values automatically.

## Required Privileges

The user account used to authenticate with Sonatype Nexus Repository must have appropriate privileges. Different Terraform operations require different privilege levels.

### Provider Initialization

When the provider initializes (during any Terraform operation), it performs these checks:

1. **Writable Status Check** — Validates the NXRM instance is not in read-only mode
   - Endpoint: `GET /service/rest/v1/status/writable`
   - Privilege: Access to status API (available to authenticated users)

2. **Cluster Node Detection** — Detects if running against an HA cluster to apply synchronization delays
   - Endpoint: `GET /service/rest/v1/status/check`
   - **Required Privilege:** `nx-metrics-all`
   - Not performed in Cloud mode (see `cloud_mode`), which assumes a single node

> [!IMPORTANT]
> Outside Cloud mode, the `nx-metrics-all` privilege is required even for read-only `terraform plan` operations because the provider needs to detect cluster topology during initialization. In Cloud mode it is not needed.

### Privileges by Operation

#### terraform plan (Read-Only)

To run `terraform plan`, the user needs:
- `nx-metrics-all` — For cluster status detection (not needed in Cloud mode)
- Read privileges for each resource type being examined (e.g., `nx-repository-view-*-read`, `nx-blobstore-read`, `nx-security-read`)
- No write/edit/delete privileges required

#### terraform apply (Write Operations)

To run `terraform apply`, the user needs:
- All privileges required for `terraform plan`
- Write privileges for resources being managed (e.g., `nx-repository-view-*-edit`, `nx-blobstore-all`, `nx-security-all`)
- Administrative privileges for system-level configurations

### Creating a Read-Only Service Account

For CI/CD pipelines running `terraform plan` in pull request checks, create a dedicated service account:

**Step 1: Create Role**

Navigate to **Administration → Security → Roles → Create role**:

| Field | Value |
|-------|-------|
| Role ID | `terraform-plan-readonly` |
| Name | `Terraform Plan Read-Only` |
| Description | `Minimal privileges for terraform plan operations` |

**Step 2: Add Privileges**

Add these privileges to the role:
- `nx-metrics-all` — Required for cluster detection
- `nx-repository-view-*-read` — Read repository configurations
- `nx-blobstore-read` — Read blob store configurations
- `nx-security-read` — Read users, roles, privileges
- `nx-settings-read` — Read system settings
- `nx-routingrule-read` — Read routing rules
- `nx-contentselector-read` — Read content selectors

**Step 3: Create User**

Navigate to **Administration → Security → Users → Create user** and assign the `terraform-plan-readonly` role.

**Step 4: Use in CI/CD**

```bash
# Example: Set environment variables in your CI/CD pipeline
export NXRM_SERVER_URL="https://nexus.example.com"
export NXRM_SERVER_USERNAME="${NXRM_TERRAFORM_PLAN_USER}"  # from CI/CD secrets
export NXRM_SERVER_PASSWORD="${NXRM_TERRAFORM_PLAN_PASSWORD}"  # from CI/CD secrets

# Then run terraform plan
terraform plan
```

> [!NOTE]
> These steps are for self-hosted Sonatype Nexus Repository. On Sonatype Nexus Repository Cloud, users cannot be created with Terraform, `nx-metrics-all` is not needed, and Terraform authenticates with a Service Account Token (see [Authentication](#authentication)).

### Troubleshooting Permission Issues

#### Error: "Unable to check Sonatype Nexus Repository Cluster Node Count"

This check does not run in Cloud mode. If you see this error against Sonatype Nexus Repository Cloud, the provider is not in Cloud mode: check `url`, or set `cloud_mode` to `on`.

**Cause:** User lacks the `nx-metrics-all` privilege.

**Solution:** Add `nx-metrics-all` to the user's role:
1. Navigate to **Administration → Security → Roles**
2. Select the role assigned to your Terraform user
3. Add the `nx-metrics-all` privilege
4. Save the role

#### Error: "403 Forbidden" for specific resources

**Cause:** User lacks read (for plan) or write (for apply) privileges for that resource type.

**Solution:** Add the appropriate privilege based on the resource type:

| Resource Type | Read Privilege | Write Privileges |
|--------------|----------------|------------------|
| Repositories | `nx-repository-view-<format>-read` | `nx-repository-view-<format>-add/edit/delete` |
| Blob Stores | `nx-blobstore-read` | `nx-blobstore-all` |
| Users/Roles/Privileges | `nx-security-read` | `nx-security-all` |
| System Settings | `nx-settings-read` | `nx-settings-all` |
| Routing Rules | `nx-routingrule-read` | `nx-routingrule-all` |
| Content Selectors | `nx-contentselector-read` | `nx-contentselector-all` |

Replace `<format>` with the repository format (e.g., `maven2`, `npm`, `docker`) or use `*` for all formats.

## Running Against a High Availability (HA) Cluster

> [!NOTE]
> This section applies to self-hosted Sonatype Nexus Repository. In Cloud mode the provider does not check the cluster status and assumes a single node, so `cluster_stabilisation_delay_ms` has no effect.

When running this provider against a Sonatype Nexus Repository Manager cluster with more than one active node, configuration
changes made through the REST API (writes) are replicated to the other nodes asynchronously via internal cluster events.
If requests for a single `terraform plan`/`apply` are load balanced across multiple nodes, it is possible for a write to land
on one node while a subsequent read (used by the provider, or by Terraform itself to verify the applied state) is served by
a different node before replication has completed. This can surface as:

```
Error: Provider produced inconsistent result after apply
```

even though the change has, in fact, been applied successfully — running `terraform apply` again with no further changes
will show no diff.

### `cluster_stabilisation_delay_ms`

The provider mitigates this by waiting for `cluster_stabilisation_delay_ms` (default `10000`) after write requests before
performing follow-up reads, giving the cluster time to replicate the change to all nodes. See the
[Optional Schema](#optional) below for details on tuning this value.

### Recommended: route Terraform traffic to a single node

The most reliable way to avoid this class of issue is to ensure that all requests for a given Terraform run reach the
**same** node, rather than being round-robined across the cluster by your load balancer or ingress. This is a common
pattern for HA REST APIs that require strongly-consistent reads-after-writes (HashiCorp products handle admin/API traffic
the same way), and was confirmed to fully resolve this class of error in [#348](https://github.com/sonatype-nexus-community/terraform-provider-sonatyperepo/issues/348).

You can achieve this in a few ways, depending on your infrastructure:

- **Sticky sessions** — Configure your load balancer/ingress controller to use session affinity based on a cookie or
  source IP, so a client is consistently routed to the same backend node for the duration of a session. For example, with
  an NGINX Ingress:

  ```yaml
  metadata:
    annotations:
      nginx.ingress.kubernetes.io/affinity: "cookie"
      nginx.ingress.kubernetes.io/session-cookie-name: "nxrm-affinity"
  ```

- **Dedicated node/hostname** — Point the `url` provider argument (or the `NXRM_SERVER_URL` environment variable) at a
  single node directly, rather than the cluster-wide load-balanced endpoint, when running Terraform.
- **Single-node backend pool** — If you control the load balancer configuration, dedicate one node in the pool to handle
  API/administrative traffic (including Terraform), while the remaining nodes continue to serve UI/artifact traffic.

> [!NOTE]
> This only needs to apply to the connection used by Terraform — it has no bearing on how you load balance regular UI or
> repository traffic across the rest of your cluster.

<!-- schema generated by tfplugindocs -->
## Schema

### Optional

- `api_base_path` (String) Base Path at which the API is present - defaults to `/service/rest`. This only needs to be set if you run Sonatype Nexus Repository at a Base Path that is not `/`.
- `bearer_token` (String, Sensitive) Bearer token to authenticate with instead of `username` and `password`, for example a Service Account Token. It is sent as `Authorization: Bearer <token>`, only with requests to the host of `url` - see `url` for redirects. Supply only the token itself, without the `Bearer ` prefix. Can also be set using the `NXRM_SERVER_BEARER_TOKEN` environment variable. Cannot be used together with `username` or `password`.

> [!NOTE]
> Bearer-token rate limits apply to requests that authenticate with a bearer token - see [Service Account Tokens](https://help.sonatype.com/en/service-account-tokens.html).
- `cloud_mode` (String) Whether the provider is connecting to Sonatype Nexus Repository Cloud. One of `auto`, `on` or `off` - defaults to `auto`. Can also be set using the `NXRM_CLOUD_MODE` environment variable.

Cloud mode is decided by the first of these rules that applies:

1. `cloud_mode` in the provider configuration, if set to `on` or `off`.
2. Otherwise the `NXRM_CLOUD_MODE` environment variable, if set to `on` or `off`.
3. Otherwise automatic detection: Cloud mode is on if the host of `url` matches `*.repo.sonatype.app`.
4. Otherwise Cloud mode is off.

`off` always wins over automatic detection. `auto`, or not setting a value, moves on to the next rule.

In Cloud mode the provider uses the Sonatype Nexus Repository Cloud API. It does not read the version of Sonatype Nexus Repository from the _Server_ HTTP header, ignores `version_hint`, and does not check the cluster status. Resources and data sources that Sonatype Nexus Repository Cloud does not support fail with an error: see the Sonatype Nexus Repository Cloud guide. Cloud support is early access in v1.23.0.

> [!NOTE]
> Only set this to override automatic detection. Setting `on` for a host that does not match `*.repo.sonatype.app` produces a warning.
- `cluster_stabilisation_delay_ms` (Number) Delay after write requests to allow for multi-node Cluster events to be processed by all Nodes before read requests. Only applies when running against a cluster with >1 active node. Has no effect in Cloud mode (see `cloud_mode`), which assumes a single node.

> [!NOTE]
> Only set this if you are experiencing issues - the default value (10000) should suffice for most scenarios.
- `password` (String, Sensitive) Password for your user for Sonatype Nexus Repository Server. Can also be set using the `NXRM_SERVER_PASSWORD` environment variable. Cannot be used together with `bearer_token`.
- `url` (String) Sonatype Nexus Repository Server URL. Can also be set using the `NXRM_SERVER_URL` environment variable. A `bearer_token` is only sent to the host of this URL, on any port: a request redirected to another host, a subdomain of it included, or from `https` to `http`, is sent without it.
- `username` (String) Username for Sonatype Nexus Repository Server, requires role/permissions scoped to the resources you wish to manage. Can also be set using the `NXRM_SERVER_USERNAME` environment variable. Cannot be used together with `bearer_token`. To authenticate with a Service Account Token, set this to the service account name and `password` to the token.
- `version_hint` (String) You can set this to the full version string (e.g. "3.85.0-03 (PRO)" or "3.80.0-06 (OSS)") of Sonatype Nexus Repository that you are connecting to.

Ignored in Cloud mode (see `cloud_mode`).

> [!NOTE] 
> You can find the full version string in _Admin -> Support -> System Information_.
>				
> By default, this provider will attempt to automatically determine the version of Sonatype Nexus Repository you are connected to - but in some 
> real world cases, a Load Balancer or such may strip the HTTP Header that contians this information (the _Server_ header).

> [!TIP]
> If you receive an error such as `Plan is not supported for Sonatype Nexus Repository Manager: 0.0.0-0 (PRO=false)` then you should set 
> this attribute - otherwise, do not supply this attribute.