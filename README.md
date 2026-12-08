# Terraform Provider for Sonatype Nexus Repository Manager

[![shield_otr-version]][link_otr]
[![shield_tfr-version]][link_tfr]
![Terraform Provider Downloads](https://img.shields.io/terraform/provider/dm/572010)
[![shield_gh-workflow-test]][link_gh-workflow-test]
[![shield_license]][license_file] 
![shield_tf_version]
[![shield_nxrm_version]][link_nxrm_release]


---

This Terraform Provider allows you to use Configuration-as-Code (CasC) practises for managing the configuration of Sonatype Nexus Repository Manager.

This provider does not provide functionality for actually deploying Sonatype Nexus Repository Manager (i.e. Infrastructure or Application installation). For deployment and installation, see  the [official Help Documentation](https://help.sonatype.com/en/sonatype-nexus-repository.html).

## Upgrading from v0.x.x to v1.x.x

See the [Migration Guide](./MIGRATION-1.0.md).

## Version Support

We test this Provider against a range of Terraform versions and Sonatype Nexus Repository Manager versions as noted below.

### Sonatype Nexus Repository Manager

This Provider is tested on Sonatype Nexus Repository Manager versions that have not yet entered Extendend Maintenance. 

See [Sonatype Nexus Repository 3 Versions Status](https://help.sonatype.com/en/sonatype-nexus-repository-3-versions-status.html) for details.

### Terraform Version support

We test on the latest patch release of each the earliest and latest version of Terraform i.e. `1.7.x` and  `1.17.x` - i.e. we aim to support all Terraform versions since `1.7.0` (earlier verions may also work, but are not tested and bugs will not be actioned if they are proven to affect these earlier versions).

## Sonatype Nexus Repository Cloud

This Provider also works with Sonatype Nexus Repository Cloud. It runs in Cloud mode automatically when the provider `url` is on `*.repo.sonatype.app`, or when `cloud_mode` is set to `on`.

> [!IMPORTANT]
> **Early Access:** support for Sonatype Nexus Repository Cloud is released as early access in v1.23.0. The resources and attributes listed as Supported are implemented, but the project does not run its acceptance tests against Sonatype Nexus Repository Cloud, so behaviour, schema and diagnostics may change in later releases as we gather feedback. Please report problems at https://github.com/sonatype-nexus-community/terraform-provider-sonatyperepo/issues.

* **Supported:** repositories of every format and type, capabilities, cleanup policies, content selectors, privileges (except script privileges), roles, routing rules, the IQ Server connection, Service Account Tokens, user tokens, Tasks (except the two below), every data source except the blob store ones, and the Cloud-only `sonatyperepo_cloud_user_roles` resource and `sonatyperepo_cloud_user` and `sonatyperepo_cloud_users` data sources.
* **Not supported:** blob stores, LDAP, security realms, SAML, OAuth2 configuration, anonymous access, SSRF protection, the SSL truststore, email server, HTTP settings, the product license, script privileges, the `blobstore.compact` and `license.expiration.notification` Tasks, and creating or updating users with `sonatyperepo_user` (users are invited outside Terraform).

See the [Sonatype Nexus Repository Cloud guide](./docs/guides/nexus-repository-cloud.md) for the full list, authentication and troubleshooting.

## Usage

See our [documentation](./docs/index.md) and the [examples directory](./examples/).

## Known Issues

There are sometimes known issues that have no workaround - e.g. REST API does not return data. You can see the current known list
[here](https://github.com/sonatype-nexus-community/terraform-provider-sonatyperepo/issues?q=is%3Aissue%20label%3Aknown-issue).

## Development

See [CONTRIBUTING.md](./CONTRIBUTING.md) for details.

## The Fine Print

Remember:

It is worth noting that this is **NOT SUPPORTED** by Sonatype, and is a contribution of ours to the open source community (read: you!)

* Use this contribution at the risk tolerance that you have
* Do NOT file Sonatype support tickets related to `terraform-provider-sonatyperepo`
* DO file issues here on GitHub, so that the community can pitch in

Phew, that was easier than I thought. Last but not least of all - have fun!


[shield_gh-workflow-test]: https://img.shields.io/github/actions/workflow/status/sonatype-nexus-community/terraform-provider-sonatyperepo/test-trusted.yml?branch=main&logo=GitHub&logoColor=white "build"
[shield_otr-version]: https://img.shields.io/badge/OpenTofu%20Registry-v1.22.2-8A2BE2
[shield_tfr-version]: https://img.shields.io/badge/Terraform%20Registry-v1.22.2-8A2BE2
[shield_license]: https://img.shields.io/github/license/sonatype-nexus-community/terraform-provider-sonatyperepo?logo=open%20source%20initiative&logoColor=white "license"
[shield_tf_version]: https://img.shields.io/badge/Terraform-1.7.0&nbsp;&ndash;&nbsp;1.17.x-blue
[shield_nxrm_version]: https://img.shields.io/badge/Sonatype_Nexus_Repository-3.82.0&nbsp;&ndash;&nbsp;3.98.1-blue

[link_otr]: https://search.opentofu.org/provider/sonatype-nexus-community/sonatyperepo/latest
[link_tfr]: https://registry.terraform.io/providers/sonatype-nexus-community/sonatyperepo/latest
[link_gh-workflow-test]: https://github.com/sonatype-nexus-community/terraform-provider-sonatyperepo/actions/workflows/test-trusted.yml?query=branch%3Amain
[license_file]: https://github.com/sonatype-nexus-community/terraform-provider-sonatyperepo/blob/main/LICENSE
[link_nxrm_release]: https://help.sonatype.com/en/sonatype-nexus-repository-3-98-0-release-notes.html
