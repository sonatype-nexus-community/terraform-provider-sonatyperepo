---
page_title: "Sonatype Nexus Repository Cloud"
subcategory: ""
description: |-
  Use the provider with Sonatype Nexus Repository Cloud: what is supported, how Cloud mode is chosen, authentication, repositories, users, version handling and troubleshooting.
---

# Sonatype Nexus Repository Cloud

- [Overview](#overview)
- [Supported and Not Supported](#supported-and-not-supported)
  - [Resources](#resources)
  - [Data Sources](#data-sources)
  - [Task Types](#task-types)
- [How Cloud Mode Is Chosen](#how-cloud-mode-is-chosen)
  - [Forcing Cloud Mode On or Off](#forcing-cloud-mode-on-or-off)
- [Authentication](#authentication)
  - [Basic Authentication](#basic-authentication)
  - [Bearer Token Authentication](#bearer-token-authentication)
- [Repositories](#repositories)
  - [Blob Store Name](#blob-store-name)
  - [Attributes Ignored on Nexus Repository Cloud](#attributes-ignored-on-nexus-repository-cloud)
- [Users](#users)
  - [Managing the Roles of a User](#managing-the-roles-of-a-user)
  - [Reading Users](#reading-users)
- [Version Handling](#version-handling)
- [Troubleshooting](#troubleshooting)
  - [The Provider Is Not in Cloud Mode](#the-provider-is-not-in-cloud-mode)
  - [Not Supported on Nexus Repository Cloud](#not-supported-on-nexus-repository-cloud)
  - [Only Supported on Nexus Repository Cloud](#only-supported-on-nexus-repository-cloud)
  - [Ignored on Nexus Repository Cloud](#ignored-on-nexus-repository-cloud)
  - [Missing Blob Store Name](#missing-blob-store-name)
  - [Nexus Repository Cloud User Not Found](#nexus-repository-cloud-user-not-found)
  - [Other Messages](#other-messages)

## Overview

The `sonatyperepo` provider works with Sonatype Nexus Repository Cloud as well as with self-hosted Sonatype Nexus Repository. When it connects to Nexus Repository Cloud, the provider runs in **Cloud mode**. In Cloud mode:

- The provider uses the Nexus Repository Cloud REST API, through its own Nexus Repository Cloud API client.
- Resources and data sources that Nexus Repository Cloud does not support fail with a clear error (see [Supported and Not Supported](#supported-and-not-supported)).
- Every repository format and type is supported. `storage.blob_store_name` and a few format-specific attributes are ignored, with a warning (see [Repositories](#repositories)).
- Terraform does not create users. It manages the roles of users who already exist (see [Users](#users)).
- The provider does not detect the version of Nexus Repository and does not check the cluster status (see [Version Handling](#version-handling)).

The provider turns Cloud mode on automatically when the host of `url` matches `*.repo.sonatype.app`, and you can force it on or off (see [How Cloud Mode Is Chosen](#how-cloud-mode-is-chosen)).

> [!IMPORTANT]
> Nexus Repository Cloud is not covered by the provider's CI acceptance tests, which run against self-hosted Sonatype Nexus Repository. The classification below follows what the Nexus Repository Cloud REST API offers. If something behaves differently from this guide, please [raise an issue](https://github.com/sonatype-nexus-community/terraform-provider-sonatyperepo/issues).

## Supported and Not Supported

The tables below list every resource and data source of the provider. They are generated from the Nexus Repository Cloud support registry in the provider, which also produces the errors described here.

- **Supported**: in Cloud mode, the provider manages it through the Nexus Repository Cloud REST API.
- **Supported (only on Nexus Repository Cloud)**: available only in Cloud mode. Outside Cloud mode it fails with the error _Only supported on Nexus Repository Cloud_.
- **Not supported**: in Cloud mode it fails with the error _Not supported on Nexus Repository Cloud_, which names the type and the reason. A resource fails when Terraform plans it, before anything is applied, and a plan that destroys it is not refused. A data source fails when it is read, before any request is sent.
- **Not supported (create and update)**: in Cloud mode, a plan that creates or updates the resource fails. A plan that leaves an existing resource unchanged, or destroys it, is not refused.

The documentation page of each Not supported resource and data source also carries a _Not available on Nexus Repository Cloud_ note. Outside Cloud mode, the classification has no effect: every resource and data source except the Cloud-only ones works as before.

### Resources

| Resource | Nexus Repository Cloud | Details |
|---|---|---|
| `sonatyperepo_blob_store_acs` | **Not supported** | Its REST API has no blob store endpoints. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_blob_store_file` | **Not supported** | Its REST API has no blob store endpoints. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_blob_store_gcs` | **Not supported** | Its REST API has no blob store endpoints. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_blob_store_group` | **Not supported** | Its REST API has no blob store endpoints. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_blob_store_s3` | **Not supported** | Its REST API has no blob store endpoints. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_capability_audit` | Supported |  |
| `sonatyperepo_capability_base_url` | Supported |  |
| `sonatyperepo_capability_custom_s3_regions` | Supported |  |
| `sonatyperepo_capability_default_role` | Supported |  |
| `sonatyperepo_capability_firewall_audit_and_quarantine` | Supported |  |
| `sonatyperepo_capability_healthcheck` | Supported |  |
| `sonatyperepo_capability_outreach_management` | Supported |  |
| `sonatyperepo_capability_rut_auth` | Supported |  |
| `sonatyperepo_capability_storage_settings` | Supported |  |
| `sonatyperepo_capability_ui_branding` | Supported |  |
| `sonatyperepo_capability_ui_settings` | Supported |  |
| `sonatyperepo_capability_webhook_global` | Supported |  |
| `sonatyperepo_capability_webhook_repository` | Supported |  |
| `sonatyperepo_cleanup_policy` | Supported |  |
| `sonatyperepo_cloud_user_roles` | Supported (only on Nexus Repository Cloud) | Outside Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_content_selector` | Supported |  |
| `sonatyperepo_privilege_application` | Supported |  |
| `sonatyperepo_privilege_repository_admin` | Supported |  |
| `sonatyperepo_privilege_repository_content_selector` | Supported |  |
| `sonatyperepo_privilege_repository_view` | Supported |  |
| `sonatyperepo_privilege_script` | **Not supported** | Its REST API has no script privilege endpoints. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_privilege_wildcard` | Supported |  |
| `sonatyperepo_repository_alpine_group` | Supported |  |
| `sonatyperepo_repository_alpine_hosted` | Supported |  |
| `sonatyperepo_repository_alpine_proxy` | Supported |  |
| `sonatyperepo_repository_ansiblegalaxy_group` | Supported |  |
| `sonatyperepo_repository_ansiblegalaxy_hosted` | Supported |  |
| `sonatyperepo_repository_ansiblegalaxy_proxy` | Supported |  |
| `sonatyperepo_repository_apt_hosted` | Supported |  |
| `sonatyperepo_repository_apt_proxy` | Supported |  |
| `sonatyperepo_repository_cargo_group` | Supported |  |
| `sonatyperepo_repository_cargo_hosted` | Supported |  |
| `sonatyperepo_repository_cargo_proxy` | Supported |  |
| `sonatyperepo_repository_cocoapods_proxy` | Supported |  |
| `sonatyperepo_repository_composer_proxy` | Supported |  |
| `sonatyperepo_repository_conan_group` | Supported |  |
| `sonatyperepo_repository_conan_hosted` | Supported |  |
| `sonatyperepo_repository_conan_proxy` | Supported |  |
| `sonatyperepo_repository_conda_proxy` | Supported |  |
| `sonatyperepo_repository_docker_group` | Supported |  |
| `sonatyperepo_repository_docker_hosted` | Supported |  |
| `sonatyperepo_repository_docker_proxy` | Supported |  |
| `sonatyperepo_repository_gitlfs_hosted` | Supported |  |
| `sonatyperepo_repository_go_group` | Supported |  |
| `sonatyperepo_repository_go_hosted` | Supported |  |
| `sonatyperepo_repository_go_proxy` | Supported |  |
| `sonatyperepo_repository_helm_group` | Supported |  |
| `sonatyperepo_repository_helm_hosted` | Supported |  |
| `sonatyperepo_repository_helm_proxy` | Supported |  |
| `sonatyperepo_repository_huggingface_proxy` | Supported |  |
| `sonatyperepo_repository_maven2_group` | Supported |  |
| `sonatyperepo_repository_maven2_hosted` | Supported |  |
| `sonatyperepo_repository_maven2_proxy` | Supported |  |
| `sonatyperepo_repository_maven_group` | Supported |  |
| `sonatyperepo_repository_maven_hosted` | Supported |  |
| `sonatyperepo_repository_maven_proxy` | Supported |  |
| `sonatyperepo_repository_npm_group` | Supported |  |
| `sonatyperepo_repository_npm_hosted` | Supported |  |
| `sonatyperepo_repository_npm_proxy` | Supported |  |
| `sonatyperepo_repository_nuget_group` | Supported |  |
| `sonatyperepo_repository_nuget_hosted` | Supported |  |
| `sonatyperepo_repository_nuget_proxy` | Supported |  |
| `sonatyperepo_repository_oci_group` | Supported |  |
| `sonatyperepo_repository_oci_hosted` | Supported |  |
| `sonatyperepo_repository_oci_proxy` | Supported |  |
| `sonatyperepo_repository_p2_proxy` | Supported |  |
| `sonatyperepo_repository_pub_group` | Supported |  |
| `sonatyperepo_repository_pub_hosted` | Supported |  |
| `sonatyperepo_repository_pub_proxy` | Supported |  |
| `sonatyperepo_repository_pypi_group` | Supported |  |
| `sonatyperepo_repository_pypi_hosted` | Supported |  |
| `sonatyperepo_repository_pypi_proxy` | Supported |  |
| `sonatyperepo_repository_r_group` | Supported |  |
| `sonatyperepo_repository_r_hosted` | Supported |  |
| `sonatyperepo_repository_r_proxy` | Supported |  |
| `sonatyperepo_repository_raw_group` | Supported |  |
| `sonatyperepo_repository_raw_hosted` | Supported |  |
| `sonatyperepo_repository_raw_proxy` | Supported |  |
| `sonatyperepo_repository_ruby_gems_group` | Supported |  |
| `sonatyperepo_repository_ruby_gems_hosted` | Supported |  |
| `sonatyperepo_repository_ruby_gems_proxy` | Supported |  |
| `sonatyperepo_repository_rubygems_group` | Supported |  |
| `sonatyperepo_repository_rubygems_hosted` | Supported |  |
| `sonatyperepo_repository_rubygems_proxy` | Supported |  |
| `sonatyperepo_repository_swift_group` | Supported |  |
| `sonatyperepo_repository_swift_proxy` | Supported |  |
| `sonatyperepo_repository_terraform_group` | Supported |  |
| `sonatyperepo_repository_terraform_hosted` | Supported |  |
| `sonatyperepo_repository_terraform_proxy` | Supported |  |
| `sonatyperepo_repository_yum_group` | Supported |  |
| `sonatyperepo_repository_yum_hosted` | Supported |  |
| `sonatyperepo_repository_yum_proxy` | Supported |  |
| `sonatyperepo_role` | Supported |  |
| `sonatyperepo_routing_rule` | Supported |  |
| `sonatyperepo_security_oauth2` | **Not supported** | Its REST API has no OAuth2 configuration endpoint. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_security_realms` | **Not supported** | Its REST API has no security realm endpoints. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_security_saml` | **Not supported** | Its REST API has no SAML endpoints. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_security_service_account_token` | Supported |  |
| `sonatyperepo_security_ssl_truststore` | **Not supported** | Its REST API has no SSL truststore endpoints. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_security_ssrf_protection` | **Not supported** | Its REST API has no SSRF protection endpoint. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_security_user_tokens` | Supported |  |
| `sonatyperepo_system_anonymous_access` | **Not supported** | Its REST API has no anonymous access endpoint. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_system_config_http` | **Not supported** | Its REST API has no HTTP settings endpoint. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_system_config_ldap_connection` | **Not supported** | Its REST API has no LDAP endpoints. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_system_config_mail` | **Not supported** | Its REST API has no email server endpoints. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_system_config_product_license` | **Not supported** | Its REST API has no product license endpoints. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_system_iq_connection` | Supported |  |
| `sonatyperepo_task_blobstore_compact` | **Not supported** | Its REST API does not offer the blobstore.compact task type. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_task_license_expiration_notification` | **Not supported** | Its REST API does not offer the license.expiration.notification task type. In Cloud mode, a plan with this resource in the configuration fails. |
| `sonatyperepo_task_malware_remediator` | Supported |  |
| `sonatyperepo_task_repair_create_browse_nodes` | Supported |  |
| `sonatyperepo_task_repository_docker_gc` | Supported |  |
| `sonatyperepo_task_repository_docker_upload_purge` | Supported |  |
| `sonatyperepo_task_repository_maven_remove_snapshots` | Supported |  |
| `sonatyperepo_task_repository_purge_unused` | Supported |  |
| `sonatyperepo_user` | **Not supported** (create and update) | Its REST API cannot create or update users. In Cloud mode, a plan that creates or updates this resource fails. |

### Data Sources

| Data Source | Nexus Repository Cloud | Details |
|---|---|---|
| `sonatyperepo_blob_store_acs` | **Not supported** | Its REST API has no blob store endpoints. In Cloud mode, reading this data source fails. |
| `sonatyperepo_blob_store_file` | **Not supported** | Its REST API has no blob store endpoints. In Cloud mode, reading this data source fails. |
| `sonatyperepo_blob_store_group` | **Not supported** | Its REST API has no blob store endpoints. In Cloud mode, reading this data source fails. |
| `sonatyperepo_blob_store_s3` | **Not supported** | Its REST API has no blob store endpoints. In Cloud mode, reading this data source fails. |
| `sonatyperepo_blob_stores` | **Not supported** | Its REST API has no blob store endpoints. In Cloud mode, reading this data source fails. |
| `sonatyperepo_capabilities` | Supported |  |
| `sonatyperepo_cloud_user` | Supported (only on Nexus Repository Cloud) | Outside Cloud mode, reading this data source fails. |
| `sonatyperepo_cloud_users` | Supported (only on Nexus Repository Cloud) | Outside Cloud mode, reading this data source fails. |
| `sonatyperepo_content_selector` | Supported |  |
| `sonatyperepo_content_selectors` | Supported |  |
| `sonatyperepo_privileges` | Supported |  |
| `sonatyperepo_repositories` | Supported |  |
| `sonatyperepo_roles` | Supported |  |
| `sonatyperepo_routing_rule` | Supported |  |
| `sonatyperepo_routing_rules` | Supported |  |
| `sonatyperepo_security_user_tokens` | Supported |  |
| `sonatyperepo_task` | Supported |  |
| `sonatyperepo_tasks` | Supported |  |
| `sonatyperepo_users` | Supported |  |

### Task Types

Nexus Repository Cloud does not offer the Task types below. A Task resource has the classification of the Task type it manages (see [Resources](#resources)).

- `blobstore.compact`
- `blobstore.delete-temp-files`
- `blobstore.executeReconciliationPlan`
- `blobstore.gcs.soft-deleted-blobs.migration`
- `blobstore.group.memberRemoval`
- `blobstore.metrics.reconcile`
- `blobstore.planReconciliation`
- `h2.backup.task`
- `license.expiration.notification`
- `repository.export`
- `repository.import`
- `repository.move`
- `s3.compact.task.scheduling.migration`

## How Cloud Mode Is Chosen

The provider decides whether it runs in Cloud mode when it is configured. The first of these rules that applies wins:

1. `cloud_mode` in the provider configuration, if it is `on` or `off`.
2. Otherwise the `NXRM_CLOUD_MODE` environment variable, if it is `on` or `off`.
3. Otherwise automatic detection: Cloud mode is on if the host of `url` matches `*.repo.sonatype.app`.
4. Otherwise Cloud mode is off.

`auto`, or no value, moves on to the next rule. So `off` always wins over automatic detection, and `cloud_mode = "auto"` lets `NXRM_CLOUD_MODE` decide.

- Only `auto`, `on` and `off` are accepted, in lower case. Terraform rejects any other value of `cloud_mode` before the provider connects, with the error *Invalid Attribute Value Match* (`Attribute cloud_mode value must be one of: ["auto" "on" "off"]`). Any other value of `NXRM_CLOUD_MODE` is an error (*Invalid NXRM_CLOUD_MODE environment variable*), unless `cloud_mode` is `on` or `off`, in which case the environment variable is not read.
- An unknown `cloud_mode`, for example one that depends on a value known only after apply, is an error (_Cloud mode is unknown_).
- Automatic detection looks only at the host of `url`, which must be a subdomain of `repo.sonatype.app`. Letter case and a port in the URL do not matter. The bare domain `repo.sonatype.app`, and the domain anywhere other than the end of the host (for example in the path), do not match.
- The provider logs the mode it chose, and the rule that chose it, at the `INFO` log level, for example `Cloud mode is on: the server URL host matches *.repo.sonatype.app`. Set `TF_LOG=INFO` to see it.

With automatic detection, no setting is needed:

```terraform
provider "sonatyperepo" {
  url          = "https://<instance>.repo.sonatype.app"
  bearer_token = var.service_account_token
}
```

### Forcing Cloud Mode On or Off

Set `cloud_mode` to `on` when you reach Nexus Repository Cloud through a host name that does not match `*.repo.sonatype.app`, for example a custom domain or a reverse proxy that you run:

```terraform
provider "sonatyperepo" {
  url          = "https://nexus.example.com"
  bearer_token = var.service_account_token
  cloud_mode   = "on"
}
```

or set the environment variable instead:

```bash
export NXRM_SERVER_URL="https://nexus.example.com"
export NXRM_CLOUD_MODE="on"
terraform plan
```

Forcing Cloud mode on for a host that does not match `*.repo.sonatype.app` is allowed. It gives the warning _Cloud mode is on for a host outside Sonatype Nexus Repository Cloud_, which is expected in this case.

Set `cloud_mode` (or `NXRM_CLOUD_MODE`) to `off` to turn Cloud mode off, whatever the host of `url`:

```terraform
provider "sonatyperepo" {
  url        = "https://nexus.example.com"
  username   = "username"
  password   = "password"
  cloud_mode = "off"
}
```

## Authentication

Nexus Repository Cloud authenticates API clients, such as Terraform, with Service Account Tokens. See [Service Account Tokens](https://help.sonatype.com/en/service-account-tokens.html) in the Sonatype documentation for how to create one. The provider can send a token in two ways, to Nexus Repository Cloud or to self-hosted Sonatype Nexus Repository.

The service account needs the privileges for what Terraform manages (see _Required Privileges_ in the provider documentation). In Cloud mode it does not need `nx-metrics-all`, because the provider does not check the cluster status.

### Basic Authentication

Set `username` to the service account name and `password` to the token, or set the `NXRM_SERVER_USERNAME` and `NXRM_SERVER_PASSWORD` environment variables. They are sent using HTTP Basic authentication.

```terraform
provider "sonatyperepo" {
  url      = "https://<instance>.repo.sonatype.app"
  username = var.service_account_name
  password = var.service_account_token
}
```

### Bearer Token Authentication

Set `bearer_token`, or the `NXRM_SERVER_BEARER_TOKEN` environment variable, to the token. The provider sends it as `Authorization: Bearer <token>` with every request. Supply only the token itself, without a `Bearer ` prefix: a value that contains spaces, line breaks or other control characters is an error (_Invalid bearer token_).

```terraform
provider "sonatyperepo" {
  url          = "https://<instance>.repo.sonatype.app"
  bearer_token = var.service_account_token
}
```

In a CI/CD pipeline, use the environment variables:

```bash
export NXRM_SERVER_URL="https://<instance>.repo.sonatype.app"
export NXRM_SERVER_BEARER_TOKEN="${SERVICE_ACCOUNT_TOKEN}"  # from a CI/CD secret
terraform plan
```

A bearer token cannot be combined with a username and password:

- The provider block decides first. If it sets `bearer_token`, `NXRM_SERVER_USERNAME` and `NXRM_SERVER_PASSWORD` are ignored. If it sets `username` or `password`, `NXRM_SERVER_BEARER_TOKEN` is ignored.
- Setting `bearer_token` together with `username` or `password` in the provider block is an error (_Conflicting authentication settings_).
- When the provider block sets no credentials, setting `NXRM_SERVER_BEARER_TOKEN` together with `NXRM_SERVER_USERNAME` or `NXRM_SERVER_PASSWORD` is an error (_Conflicting authentication environment variables_).

> [!NOTE]
> Bearer-token rate limits apply to requests that authenticate with a bearer token. See [Service Account Tokens](https://help.sonatype.com/en/service-account-tokens.html) in the Sonatype documentation.

## Repositories

Every repository format and type (hosted, proxy and group) is supported in Cloud mode, and the same configuration can be applied to self-hosted Sonatype Nexus Repository and to Nexus Repository Cloud. The differences are described below.

### Blob Store Name

`storage.blob_store_name` is optional in the schema of every repository resource:

- **Self-hosted Sonatype Nexus Repository:** it is required. A plan for a repository whose `storage` block has no `blob_store_name` fails with the error *Missing blob_store_name*. This is checked when Terraform plans, so `terraform validate` does not report it.
- **Nexus Repository Cloud:** there are no blob stores, so `blob_store_name` is ignored. A configured value is not sent, and the plan shows the warning _Ignored on Nexus Repository Cloud_ (`Blob stores do not exist on Nexus Repository Cloud; the value of storage.blob_store_name is ignored.`). Terraform state keeps the configured value, so the apply succeeds and the next plan shows no changes. If you leave `blob_store_name` out, or set it to `null`, there is no warning and state holds `null`. After `terraform import`, it is `null`.

To apply one configuration to both without the warning, set `blob_store_name` to `null` for Nexus Repository Cloud:

```terraform
variable "nexus_repository_cloud" {
  description = "Whether this configuration is applied to Nexus Repository Cloud"
  type        = bool
  default     = false
}

resource "sonatyperepo_repository_maven2_hosted" "releases" {
  name   = "maven-releases"
  online = true

  storage = {
    # Required for self-hosted Sonatype Nexus Repository, ignored on Nexus Repository Cloud
    blob_store_name                = var.nexus_repository_cloud ? null : "default"
    strict_content_type_validation = true
    write_policy                   = "ALLOW_ONCE"
  }

  maven = {
    version_policy = "RELEASE"
    layout_policy  = "STRICT"
  }
}
```

### Attributes Ignored on Nexus Repository Cloud

The Nexus Repository Cloud REST API has no setting for the repository attributes below, or does not return them. In Cloud mode:

| Attribute | Resources | In Cloud mode |
|---|---|---|
| `storage.blob_store_name` | Every repository resource | Ignored. Warning when set (see [Blob Store Name](#blob-store-name)). |
| `docker.force_basic_auth` | `sonatyperepo_repository_docker_hosted`, `sonatyperepo_repository_docker_proxy`, `sonatyperepo_repository_docker_group` | Ignored. The attribute is required and has no default, so a Docker repository always gets the warning. |
| `maven.content_disposition` | `sonatyperepo_repository_maven2_hosted`, `sonatyperepo_repository_maven2_proxy`, and the deprecated `sonatyperepo_repository_maven_hosted` and `sonatyperepo_repository_maven_proxy` | Ignored. Warning when set to a value other than the default, `ATTACHMENT`. |
| `raw.content_disposition` | `sonatyperepo_repository_raw_hosted`, `sonatyperepo_repository_raw_proxy`, `sonatyperepo_repository_raw_group` | Ignored. The attribute is required and has no default, so a Raw repository always gets the warning. |
| `http_client.authentication.preemptive` | Every proxy repository resource except Conda, Maven, PyPI and Terraform | Ignored. Warning when set to `true`. |
| `http_client.authentication.preemptive` | `sonatyperepo_repository_pypi_proxy` | Sent to Nexus Repository Cloud, which does not return it. No warning. |

For the Maven and Terraform proxy repositories, `http_client.authentication.preemptive` works as on self-hosted Sonatype Nexus Repository.

The warning has the summary _Ignored on Nexus Repository Cloud_, and says that the attribute is not supported on Nexus Repository Cloud and is ignored, and that its value is kept in Terraform state but has no effect on the repository.

For `sonatyperepo_repository_conda_proxy`, `http_client.authentication.preemptive` behaves differently in the two modes. On self-hosted Sonatype Nexus Repository the attribute is deprecated and has no effect. In Cloud mode the value is sent to Nexus Repository Cloud and takes effect, and there is no _Ignored on Nexus Repository Cloud_ warning. When you set the attribute, Terraform still shows its deprecation warning in Cloud mode, which says that the attribute has no effect: that statement applies only to self-hosted Sonatype Nexus Repository.

**Why state keeps the configured value:** Nexus Repository Cloud does not return these attributes. If the provider stored what it reads back, every apply that sets one would fail with _Provider produced inconsistent result after apply_, and every later plan would show a change. Instead, in Cloud mode, state holds the planned value after a create or update, and keeps its value when Terraform refreshes. A configuration that sets these attributes therefore applies, and then plans with no changes. Changing one of the values plans an update that has no effect on the repository.

**After `terraform import`:** `blob_store_name` is `null`, and `maven.content_disposition` and `http_client.authentication.preemptive` take their defaults. `docker.force_basic_auth` and `raw.content_disposition` have no default, so the first plan after an import can show a change to the value in your configuration. Applying it changes nothing on the repository.

## Users

Nexus Repository Cloud users cannot be created with Terraform. Users are invited outside Terraform, through the Nexus Repository Cloud UI or API, and must sign in at least once before Terraform can find them or manage their roles.

- `sonatyperepo_user` creates and updates users of self-hosted Sonatype Nexus Repository. In Cloud mode, a plan that creates or updates it fails with _Not supported on Nexus Repository Cloud_. A plan that leaves an existing `sonatyperepo_user` unchanged, or destroys it, is not refused.
- The `sonatyperepo_users` data source lists users in Cloud mode, as on self-hosted Sonatype Nexus Repository.
- `sonatyperepo_cloud_user_roles`, `sonatyperepo_cloud_user` and `sonatyperepo_cloud_users` are only for Nexus Repository Cloud. Outside Cloud mode they fail with _Only supported on Nexus Repository Cloud_.

### Managing the Roles of a User

1. Invite the user through the Nexus Repository Cloud UI or API.
2. The user signs in to Nexus Repository Cloud once.
3. Manage the roles of the user with `sonatyperepo_cloud_user_roles`.

```terraform
resource "sonatyperepo_cloud_user_roles" "jane" {
  realm   = "OAuth2Realm"
  user_id = "jane.doe@example.com"
  roles   = [sonatyperepo_role.developers.id]
}
```

- `realm` is `OAuth2Realm`. `user_id` is the user ID exactly as Nexus Repository Cloud reports it (see the `sonatyperepo_cloud_users` data source). Changing either manages a different user, so the resource is replaced.
- `roles` is authoritative: it is the complete set of roles of the user. Applying it replaces every role the user has, including roles assigned outside Terraform, for example in the Nexus Repository Cloud UI. An empty set removes every role. Manage each user with no more than one `sonatyperepo_cloud_user_roles`.
- `status` is optional: `active`, `locked` or `disabled`. When set, Terraform sets the status of the user and reports a change made outside Terraform as drift. When not set, Terraform leaves the status unchanged and does not track it.
- Destroying the resource removes every role from the user, but does not delete the user, and leaves their status unchanged.
- Import it with the identifier `<realm>/<user_id>`, for example `terraform import sonatyperepo_cloud_user_roles.jane OAuth2Realm/jane.doe@example.com`. The status is not imported: set `status` in the configuration to manage it from the next apply.
- Until the user has signed in, creating or reading the resource fails with _Nexus Repository Cloud user not found_. If the user is later deleted from Nexus Repository Cloud, reading the resource fails in the same way: remove it from the configuration and from the Terraform state (for example with `terraform state rm`).

### Reading Users

- `sonatyperepo_cloud_user` reads one user by `realm` and `user_id`: their email address, first and last name, source, status, read-only flag, roles and external roles. It fails with _Nexus Repository Cloud user not found_ until the user has signed in.
- `sonatyperepo_cloud_users` lists every user, with the same attributes. A user who has not signed in yet is not listed.

```terraform
data "sonatyperepo_cloud_users" "all" {}

output "cloud_user_ids" {
  value = [for user in data.sonatyperepo_cloud_users.all.users : user.user_id]
}
```

## Version Handling

With self-hosted Sonatype Nexus Repository, the provider reads the version from the _Server_ HTTP response header, or from `version_hint`, and uses the API client that matches that version. In Cloud mode:

- The _Server_ header is not used, and `version_hint` is ignored. Setting `version_hint` gives the warning *version_hint is ignored in Cloud mode*: remove it from the provider configuration.
- The provider always uses its Nexus Repository Cloud API client. Nexus Repository Cloud may run ahead of the latest self-hosted (on-premise) release, so its REST API can differ from the API of any released self-hosted version.
- Provider features that depend on the version of self-hosted Sonatype Nexus Repository behave as for the newest self-hosted Pro version that the provider supports.
- The cluster status check is skipped and a single node is assumed. `cluster_stabilisation_delay_ms` has no effect, and the `nx-metrics-all` privilege is not needed.
- The writable status check (`GET /service/rest/v1/status/writable`) still runs when the provider is configured.

Nexus Repository Cloud is not covered by the provider's CI acceptance tests, which run against released versions of self-hosted Sonatype Nexus Repository.

## Troubleshooting

### The Provider Is Not in Cloud Mode

If the provider connects to Nexus Repository Cloud with Cloud mode off, for example because you reach it through a host name that does not match `*.repo.sonatype.app`, it treats the server as self-hosted Sonatype Nexus Repository and fails. For example:

- _Unable to check Sonatype Nexus Repository Cluster Node Count_ when the provider is configured.
- _Plan is not supported for Sonatype Nexus Repository Manager: 0.0.0-0 (PRO=false)_, because no version can be read from the _Server_ header.

Check `url`, or force Cloud mode on with `cloud_mode = "on"` or `NXRM_CLOUD_MODE=on` (see [Forcing Cloud Mode On or Off](#forcing-cloud-mode-on-or-off)). Do not set `version_hint` for Nexus Repository Cloud. The `INFO` log line that starts with `Cloud mode is` says which mode the provider chose and why.

### Not Supported on Nexus Repository Cloud

The error _Not supported on Nexus Repository Cloud_ reads `sonatyperepo_<type> is not supported on Nexus Repository Cloud: <reason>. Remove it from your configuration.` The configuration uses a resource or data source that Nexus Repository Cloud does not support (see [Supported and Not Supported](#supported-and-not-supported)).

- Remove it from your configuration.
- If the resource is already in your Terraform state, for example because the configuration was written for self-hosted Sonatype Nexus Repository, also remove it from the state with `terraform state rm <address>`. Terraform cannot manage it through the Nexus Repository Cloud REST API.
- For `sonatyperepo_user`, only plans that create or update the user fail. Manage the roles of Nexus Repository Cloud users with `sonatyperepo_cloud_user_roles` instead (see [Users](#users)).
- For a Task resource, the reason names the Task type that Nexus Repository Cloud does not offer.

### Only Supported on Nexus Repository Cloud

The error _Only supported on Nexus Repository Cloud_ reads ``sonatyperepo_<type> is only supported on Nexus Repository Cloud, and the provider is not in Cloud mode (see `cloud_mode` in the provider configuration). Remove it from your configuration.`` It is reported for `sonatyperepo_cloud_user_roles`, `sonatyperepo_cloud_user` and `sonatyperepo_cloud_users` when Cloud mode is off. If the server is Nexus Repository Cloud, see [The Provider Is Not in Cloud Mode](#the-provider-is-not-in-cloud-mode).

### Ignored on Nexus Repository Cloud

The warning _Ignored on Nexus Repository Cloud_ is reported in Cloud mode for a configured attribute that Nexus Repository Cloud does not support (see [Attributes Ignored on Nexus Repository Cloud](#attributes-ignored-on-nexus-repository-cloud)). It does not stop the plan or the apply, and is expected when one configuration is applied to both self-hosted Sonatype Nexus Repository and Nexus Repository Cloud. For `storage.blob_store_name`, set it to `null` on Nexus Repository Cloud to avoid the warning (see [Blob Store Name](#blob-store-name)).

### Missing Blob Store Name

The error *Missing blob_store_name* reads `storage.blob_store_name is required for self-hosted Sonatype Nexus Repository: set it to the name of the Blob Store this Repository uses. It is optional only on Nexus Repository Cloud.` Cloud mode is off, and a repository has no `blob_store_name`. Set it, or, if the server is Nexus Repository Cloud, see [The Provider Is Not in Cloud Mode](#the-provider-is-not-in-cloud-mode).

### Nexus Repository Cloud User Not Found

The error _Nexus Repository Cloud user not found_ reads `No user "<user_id>" was found in realm "<realm>". ...`. Nexus Repository Cloud does not report that user:

- The user has not been invited, or has not signed in yet. Users are invited outside Terraform, through the Nexus Repository Cloud UI or API, and must sign in at least once.
- `realm` or `user_id` does not match what Nexus Repository Cloud reports. List the users with the `sonatyperepo_cloud_users` data source.
- The user has been deleted. Remove the `sonatyperepo_cloud_user_roles` resource from the configuration and from the Terraform state (for example with `terraform state rm`).

### Other Messages

- *version_hint is ignored in Cloud mode* (warning): remove `version_hint` from the provider configuration.
- _Cloud mode is on for a host outside Sonatype Nexus Repository Cloud_ (warning): expected when you force Cloud mode on for a custom host name. Otherwise, set `cloud_mode` to `auto` or `off`.
- *Invalid Attribute Value Match* on `cloud_mode`, or *Invalid NXRM_CLOUD_MODE environment variable* (error): use `auto`, `on` or `off`, in lower case.
- _Conflicting authentication settings_ or _Conflicting authentication environment variables_ (error): use either a bearer token, or a username and password (see [Authentication](#authentication)).
- _Invalid bearer token_ (error): supply only the token, without a `Bearer ` prefix or a trailing line break.
