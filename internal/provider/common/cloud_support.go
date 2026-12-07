/*
 * Copyright (c) 2019-present Sonatype, Inc.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package common

import (
	"fmt"
	"maps"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const (
	// PROVIDER_TYPE_NAME prefixes the type name of every resource and data source.
	PROVIDER_TYPE_NAME string = "sonatyperepo"
	// CLOUD_NOT_SUPPORTED_SUMMARY is the summary of the error for a resource or data source that Sonatype Nexus
	// Repository Cloud does not support.
	CLOUD_NOT_SUPPORTED_SUMMARY string = "Not supported on Nexus Repository Cloud"
)

// CloudSupport says whether a resource, data source or Task type works with Sonatype Nexus Repository Cloud.
//
// The classification follows the endpoints and Task types that the Sonatype Nexus Repository Cloud REST API
// offers. A Supported type has a matching endpoint; its behaviour on Cloud is not otherwise verified.
type CloudSupport struct {
	// Supported is false when the Sonatype Nexus Repository Cloud REST API does not offer what the type manages.
	Supported bool
	// Reason says why a type is not supported. It completes the sentence
	// "<type> is not supported on Nexus Repository Cloud: <reason>." and is empty for a Supported type.
	Reason string
	// OnlyCreateAndUpdate limits a Not Supported resource to failing the plans that create or update it, because
	// the Sonatype Nexus Repository Cloud REST API can still read and delete it.
	OnlyCreateAndUpdate bool
	// CloudOnly marks a Supported type that only Sonatype Nexus Repository Cloud offers: outside Cloud mode, a plan
	// with the resource in the configuration fails, and reading the data source fails.
	CloudOnly bool
}

// NotSupportedMessage is the error detail for typeName, given without the provider prefix.
func (cs CloudSupport) NotSupportedMessage(typeName string) string {
	return fmt.Sprintf(
		"%s_%s is not supported on Nexus Repository Cloud: %s. Remove it from your configuration.",
		PROVIDER_TYPE_NAME, typeName, cs.Reason,
	)
}

var cloudSupported = CloudSupport{Supported: true}

// cloudOnly is the classification of a type that only Sonatype Nexus Repository Cloud offers.
var cloudOnly = CloudSupport{Supported: true, CloudOnly: true}

func cloudNotSupported(reason string) CloudSupport {
	return CloudSupport{Reason: reason}
}

// cloudTaskTypeNotOffered is the classification of a Task type that is not offered on Sonatype Nexus
// Repository Cloud (it is absent from the Task templates that the Cloud REST API lists).
func cloudTaskTypeNotOffered(taskType TaskType) CloudSupport {
	return cloudNotSupported(fmt.Sprintf("its REST API does not offer the %s task type", taskType))
}

var (
	cloudNotSupportedAnonymousAccess = cloudNotSupported("its REST API has no anonymous access endpoint")
	cloudNotSupportedBlobStores      = cloudNotSupported("its REST API has no blob store endpoints")
	cloudNotSupportedHttpSettings    = cloudNotSupported("its REST API has no HTTP settings endpoint")
	cloudNotSupportedLdap            = cloudNotSupported("its REST API has no LDAP endpoints")
	cloudNotSupportedMail            = cloudNotSupported("its REST API has no email server endpoints")
	cloudNotSupportedOAuth2          = cloudNotSupported("its REST API has no OAuth2 configuration endpoint")
	cloudNotSupportedProductLicense  = cloudNotSupported("its REST API has no product license endpoints")
	cloudNotSupportedRealms          = cloudNotSupported("its REST API has no security realm endpoints")
	cloudNotSupportedSaml            = cloudNotSupported("its REST API has no SAML endpoints")
	cloudNotSupportedScriptPrivilege = cloudNotSupported("its REST API has no script privilege endpoints")
	cloudNotSupportedSslTruststore   = cloudNotSupported("its REST API has no SSL truststore endpoints")
	cloudNotSupportedSsrfProtection  = cloudNotSupported("its REST API has no SSRF protection endpoint")
	// The Cloud REST API lists, reads and deletes users, but has no endpoint to create or update one
	cloudNotSupportedUserWrites = CloudSupport{
		Reason:              "its REST API cannot create or update users",
		OnlyCreateAndUpdate: true,
	}
)

// cloudSupportTaskTypes classifies every TaskType (see task.go).
var cloudSupportTaskTypes = map[TaskType]CloudSupport{
	TASK_TYPE_BLOBSTORE_COMPACT:                                 cloudTaskTypeNotOffered(TASK_TYPE_BLOBSTORE_COMPACT),
	TASK_TYPE_BLOBSTORE_DELETE_TEMP_FILES:                       cloudTaskTypeNotOffered(TASK_TYPE_BLOBSTORE_DELETE_TEMP_FILES),
	TASK_TYPE_BLOBSTORE_EXECUTERECONCILIATIONPLAN:               cloudTaskTypeNotOffered(TASK_TYPE_BLOBSTORE_EXECUTERECONCILIATIONPLAN),
	TASK_TYPE_BLOBSTORE_GCS_SOFT_DELETED_BLOBS_MIGRATION:        cloudTaskTypeNotOffered(TASK_TYPE_BLOBSTORE_GCS_SOFT_DELETED_BLOBS_MIGRATION),
	TASK_TYPE_BLOBSTORE_GROUP_MEMBERREMOVAL:                     cloudTaskTypeNotOffered(TASK_TYPE_BLOBSTORE_GROUP_MEMBERREMOVAL),
	TASK_TYPE_BLOBSTORE_METRICS_RECONCILE:                       cloudTaskTypeNotOffered(TASK_TYPE_BLOBSTORE_METRICS_RECONCILE),
	TASK_TYPE_BLOBSTORE_PLANRECONCILIATION:                      cloudTaskTypeNotOffered(TASK_TYPE_BLOBSTORE_PLANRECONCILIATION),
	TASK_TYPE_CREATE_BROWSE_NODES:                               cloudSupported,
	TASK_TYPE_H2_BACKUP_TASK:                                    cloudTaskTypeNotOffered(TASK_TYPE_H2_BACKUP_TASK),
	TASK_TYPE_LICENSE_EXPIRATION_NOTIFICATION:                   cloudTaskTypeNotOffered(TASK_TYPE_LICENSE_EXPIRATION_NOTIFICATION),
	TASK_TYPE_MALWARE_REMEDIATOR:                                cloudSupported,
	TASK_TYPE_REPOSITORY_APT_REBUILD_METADATA:                   cloudSupported,
	TASK_TYPE_REPOSITORY_DOCKER_GC:                              cloudSupported,
	TASK_TYPE_REPOSITORY_DOCKER_UPLOAD_PURGE:                    cloudSupported,
	TASK_TYPE_REPOSITORY_EXPORT:                                 cloudTaskTypeNotOffered(TASK_TYPE_REPOSITORY_EXPORT),
	TASK_TYPE_REPOSITORY_HELM_REBUILD_METADATA:                  cloudSupported,
	TASK_TYPE_REPOSITORY_IMPORT:                                 cloudTaskTypeNotOffered(TASK_TYPE_REPOSITORY_IMPORT),
	TASK_TYPE_REPOSITORY_MAVEN_PUBLISH_DOTINDEX:                 cloudSupported,
	TASK_TYPE_REPOSITORY_MAVEN_PURGE_UNUSED_SNAPSHOTS:           cloudSupported,
	TASK_TYPE_REPOSITORY_MAVEN_REBUILD_METADATA:                 cloudSupported,
	TASK_TYPE_REPOSITORY_MAVEN_REMOVE_SNAPSHOTS:                 cloudSupported,
	TASK_TYPE_REPOSITORY_MAVEN_REPAIR_BASE_VERSION:              cloudSupported,
	TASK_TYPE_REPOSITORY_MAVEN_UNPUBLISH_DOTINDEX:               cloudSupported,
	TASK_TYPE_REPOSITORY_MOVE:                                   cloudTaskTypeNotOffered(TASK_TYPE_REPOSITORY_MOVE),
	TASK_TYPE_REPOSITORY_NPM_REBUILD_METADATA:                   cloudSupported,
	TASK_TYPE_REPOSITORY_NPM_REINDEX:                            cloudSupported,
	TASK_TYPE_REPOSITORY_PURGE_UNUSED:                           cloudSupported,
	TASK_TYPE_REPOSITORY_PYPI_GENERATE_MISSING_SHA256_CHECKSUMS: cloudSupported,
	TASK_TYPE_REPOSITORY_PYPI_REBUILD_METADATA:                  cloudSupported,
	TASK_TYPE_REPOSITORY_REBUILD_INDEX:                          cloudSupported,
	TASK_TYPE_REPOSITORY_RUBY_REBUILD_VERSIONS:                  cloudSupported,
	TASK_TYPE_REPOSITORY_YUM_REBUILD_METADATA:                   cloudSupported,
	TASK_TYPE_S3_COMPACT_TASK_SCHEDULING_MIGRATION:              cloudTaskTypeNotOffered(TASK_TYPE_S3_COMPACT_TASK_SCHEDULING_MIGRATION),
	TASK_TYPE_SECURITY_PURGE_API_KEYS:                           cloudSupported,
	TASK_TYPE_TAGS_CLEANUP:                                      cloudSupported,
}

// cloudSupportResources classifies every resource, keyed by its type name without the provider prefix. A Task
// resource takes the classification of its Task type.
var cloudSupportResources = map[string]CloudSupport{
	"blob_store_acs":                           cloudNotSupportedBlobStores,
	"blob_store_file":                          cloudNotSupportedBlobStores,
	"blob_store_gcs":                           cloudNotSupportedBlobStores,
	"blob_store_group":                         cloudNotSupportedBlobStores,
	"blob_store_s3":                            cloudNotSupportedBlobStores,
	"capability_audit":                         cloudSupported,
	"capability_base_url":                      cloudSupported,
	"capability_custom_s3_regions":             cloudSupported,
	"capability_default_role":                  cloudSupported,
	"capability_firewall_audit_and_quarantine": cloudSupported,
	"capability_healthcheck":                   cloudSupported,
	"capability_outreach_management":           cloudSupported,
	"capability_rut_auth":                      cloudSupported,
	"capability_storage_settings":              cloudSupported,
	"capability_ui_branding":                   cloudSupported,
	"capability_ui_settings":                   cloudSupported,
	"capability_webhook_global":                cloudSupported,
	"capability_webhook_repository":            cloudSupported,
	"cleanup_policy":                           cloudSupported,
	"cloud_user_roles":                         cloudOnly,
	"content_selector":                         cloudSupported,
	"privilege_application":                    cloudSupported,
	"privilege_repository_admin":               cloudSupported,
	"privilege_repository_content_selector":    cloudSupported,
	"privilege_repository_view":                cloudSupported,
	"privilege_script":                         cloudNotSupportedScriptPrivilege,
	"privilege_wildcard":                       cloudSupported,
	"repository_alpine_group":                  cloudSupported,
	"repository_alpine_hosted":                 cloudSupported,
	"repository_alpine_proxy":                  cloudSupported,
	"repository_ansiblegalaxy_group":           cloudSupported,
	"repository_ansiblegalaxy_hosted":          cloudSupported,
	"repository_ansiblegalaxy_proxy":           cloudSupported,
	"repository_apt_hosted":                    cloudSupported,
	"repository_apt_proxy":                     cloudSupported,
	"repository_cargo_group":                   cloudSupported,
	"repository_cargo_hosted":                  cloudSupported,
	"repository_cargo_proxy":                   cloudSupported,
	"repository_cocoapods_proxy":               cloudSupported,
	"repository_composer_proxy":                cloudSupported,
	"repository_conan_group":                   cloudSupported,
	"repository_conan_hosted":                  cloudSupported,
	"repository_conan_proxy":                   cloudSupported,
	"repository_conda_proxy":                   cloudSupported,
	"repository_docker_group":                  cloudSupported,
	"repository_docker_hosted":                 cloudSupported,
	"repository_docker_proxy":                  cloudSupported,
	"repository_gitlfs_hosted":                 cloudSupported,
	"repository_go_group":                      cloudSupported,
	"repository_go_hosted":                     cloudSupported,
	"repository_go_proxy":                      cloudSupported,
	"repository_helm_group":                    cloudSupported,
	"repository_helm_hosted":                   cloudSupported,
	"repository_helm_proxy":                    cloudSupported,
	"repository_huggingface_proxy":             cloudSupported,
	"repository_maven_group":                   cloudSupported,
	"repository_maven_hosted":                  cloudSupported,
	"repository_maven_proxy":                   cloudSupported,
	"repository_maven2_group":                  cloudSupported,
	"repository_maven2_hosted":                 cloudSupported,
	"repository_maven2_proxy":                  cloudSupported,
	"repository_npm_group":                     cloudSupported,
	"repository_npm_hosted":                    cloudSupported,
	"repository_npm_proxy":                     cloudSupported,
	"repository_nuget_group":                   cloudSupported,
	"repository_nuget_hosted":                  cloudSupported,
	"repository_nuget_proxy":                   cloudSupported,
	"repository_oci_group":                     cloudSupported,
	"repository_oci_hosted":                    cloudSupported,
	"repository_oci_proxy":                     cloudSupported,
	"repository_p2_proxy":                      cloudSupported,
	"repository_pub_group":                     cloudSupported,
	"repository_pub_hosted":                    cloudSupported,
	"repository_pub_proxy":                     cloudSupported,
	"repository_pypi_group":                    cloudSupported,
	"repository_pypi_hosted":                   cloudSupported,
	"repository_pypi_proxy":                    cloudSupported,
	"repository_r_group":                       cloudSupported,
	"repository_r_hosted":                      cloudSupported,
	"repository_r_proxy":                       cloudSupported,
	"repository_raw_group":                     cloudSupported,
	"repository_raw_hosted":                    cloudSupported,
	"repository_raw_proxy":                     cloudSupported,
	"repository_ruby_gems_group":               cloudSupported,
	"repository_ruby_gems_hosted":              cloudSupported,
	"repository_ruby_gems_proxy":               cloudSupported,
	"repository_rubygems_group":                cloudSupported,
	"repository_rubygems_hosted":               cloudSupported,
	"repository_rubygems_proxy":                cloudSupported,
	"repository_swift_group":                   cloudSupported,
	"repository_swift_proxy":                   cloudSupported,
	"repository_terraform_group":               cloudSupported,
	"repository_terraform_hosted":              cloudSupported,
	"repository_terraform_proxy":               cloudSupported,
	"repository_yum_group":                     cloudSupported,
	"repository_yum_hosted":                    cloudSupported,
	"repository_yum_proxy":                     cloudSupported,
	"role":                                     cloudSupported,
	"routing_rule":                             cloudSupported,
	"security_oauth2":                          cloudNotSupportedOAuth2,
	"security_realms":                          cloudNotSupportedRealms,
	"security_saml":                            cloudNotSupportedSaml,
	"security_service_account_token":           cloudSupported,
	"security_ssl_truststore":                  cloudNotSupportedSslTruststore,
	"security_ssrf_protection":                 cloudNotSupportedSsrfProtection,
	"security_user_tokens":                     cloudSupported,
	"system_anonymous_access":                  cloudNotSupportedAnonymousAccess,
	"system_config_http":                       cloudNotSupportedHttpSettings,
	"system_config_ldap_connection":            cloudNotSupportedLdap,
	"system_config_mail":                       cloudNotSupportedMail,
	"system_config_product_license":            cloudNotSupportedProductLicense,
	"system_iq_connection":                     cloudSupported,
	"task_blobstore_compact":                   cloudSupportTaskTypes[TASK_TYPE_BLOBSTORE_COMPACT],
	"task_license_expiration_notification":     cloudSupportTaskTypes[TASK_TYPE_LICENSE_EXPIRATION_NOTIFICATION],
	"task_malware_remediator":                  cloudSupportTaskTypes[TASK_TYPE_MALWARE_REMEDIATOR],
	"task_repair_create_browse_nodes":          cloudSupportTaskTypes[TASK_TYPE_CREATE_BROWSE_NODES],
	"task_repository_docker_gc":                cloudSupportTaskTypes[TASK_TYPE_REPOSITORY_DOCKER_GC],
	"task_repository_docker_upload_purge":      cloudSupportTaskTypes[TASK_TYPE_REPOSITORY_DOCKER_UPLOAD_PURGE],
	"task_repository_maven_remove_snapshots":   cloudSupportTaskTypes[TASK_TYPE_REPOSITORY_MAVEN_REMOVE_SNAPSHOTS],
	"task_repository_purge_unused":             cloudSupportTaskTypes[TASK_TYPE_REPOSITORY_PURGE_UNUSED],
	"user":                                     cloudNotSupportedUserWrites,
}

// cloudSupportDataSources classifies every data source, keyed by its type name without the provider prefix.
var cloudSupportDataSources = map[string]CloudSupport{
	"blob_store_acs":       cloudNotSupportedBlobStores,
	"blob_store_file":      cloudNotSupportedBlobStores,
	"blob_store_group":     cloudNotSupportedBlobStores,
	"blob_store_s3":        cloudNotSupportedBlobStores,
	"blob_stores":          cloudNotSupportedBlobStores,
	"capabilities":         cloudSupported,
	"cloud_user":           cloudOnly,
	"cloud_users":          cloudOnly,
	"content_selector":     cloudSupported,
	"content_selectors":    cloudSupported,
	"privileges":           cloudSupported,
	"repositories":         cloudSupported,
	"roles":                cloudSupported,
	"routing_rule":         cloudSupported,
	"routing_rules":        cloudSupported,
	"security_user_tokens": cloudSupported,
	"task":                 cloudSupported,
	"tasks":                cloudSupported,
	"users":                cloudSupported,
}

// CloudSupportForResource returns how Sonatype Nexus Repository Cloud supports the resource typeName, given
// without the provider prefix (for example "blob_store_file"), and false if typeName is not classified.
func CloudSupportForResource(typeName string) (CloudSupport, bool) {
	support, ok := cloudSupportResources[typeName]
	return support, ok
}

// CloudSupportForDataSource returns how Sonatype Nexus Repository Cloud supports the data source typeName, given
// without the provider prefix (for example "blob_stores"), and false if typeName is not classified.
func CloudSupportForDataSource(typeName string) (CloudSupport, bool) {
	support, ok := cloudSupportDataSources[typeName]
	return support, ok
}

// CloudSupportForTaskType returns how Sonatype Nexus Repository Cloud supports taskType, and false if taskType is
// not classified.
func CloudSupportForTaskType(taskType TaskType) (CloudSupport, bool) {
	support, ok := cloudSupportTaskTypes[taskType]
	return support, ok
}

// CloudSupportResources returns the classification of every resource, keyed as for CloudSupportForResource.
func CloudSupportResources() map[string]CloudSupport {
	return maps.Clone(cloudSupportResources)
}

// CloudSupportDataSources returns the classification of every data source, keyed as for CloudSupportForDataSource.
func CloudSupportDataSources() map[string]CloudSupport {
	return maps.Clone(cloudSupportDataSources)
}

// CloudSupportTaskTypes returns the classification of every Task type.
func CloudSupportTaskTypes() map[TaskType]CloudSupport {
	return maps.Clone(cloudSupportTaskTypes)
}

// FailPlanIfNotSupportedOnCloud fails the plan when the provider runs in Cloud mode and Sonatype Nexus Repository
// Cloud does not support the resource typeName, given without the provider prefix. Call it from ModifyPlan: unlike
// ValidateConfig, it runs once the provider is configured, so Cloud mode is known.
//
// Outside Cloud mode it only fails the plan of a CloudOnly resource. It never fails a destroy plan, so that removing
// the resource from the configuration works.
func (r *BaseResource) FailPlanIfNotSupportedOnCloud(typeName string, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}

	support, ok := CloudSupportForResource(typeName)
	if !ok {
		return
	}
	if !r.IsCloud() {
		if support.CloudOnly {
			resp.Diagnostics.AddError(CLOUD_ONLY_SUMMARY, CloudOnlyMessage(typeName))
		}
		return
	}
	if support.Supported {
		return
	}

	// The resource is in state and the plan changes nothing, so it neither creates nor updates it
	if support.OnlyCreateAndUpdate && !req.State.Raw.IsNull() && req.Plan.Raw.Equal(req.State.Raw) {
		return
	}

	resp.Diagnostics.AddError(CLOUD_NOT_SUPPORTED_SUMMARY, support.NotSupportedMessage(typeName))
}

// FailDeleteIfNotSupportedOnCloud adds an error to diags and returns true when the provider runs in Cloud mode and
// Sonatype Nexus Repository Cloud does not support the resource typeName, given without the provider prefix, so that
// a resource whose Delete calls the API without going through a service (whose Cloud adapter would fail without a
// request) sends no request to Cloud. Call it first in Delete, and return when it returns true. It never fails outside
// Cloud mode, nor for an OnlyCreateAndUpdate resource, which the Cloud REST API can delete.
func (r *BaseResource) FailDeleteIfNotSupportedOnCloud(typeName string, diags *diag.Diagnostics) bool {
	if !r.IsCloud() {
		return false
	}
	support, ok := CloudSupportForResource(typeName)
	if !ok || support.Supported || support.OnlyCreateAndUpdate {
		return false
	}

	diags.AddError(CLOUD_NOT_SUPPORTED_SUMMARY, support.NotSupportedMessage(typeName))
	return true
}

// FailReadIfNotSupportedOnCloud adds an error to diags and returns true when the provider runs in Cloud mode and
// Sonatype Nexus Repository Cloud does not support the data source typeName, given without the provider prefix.
// Call it first in Read, and return when it returns true. Outside Cloud mode it only fails a CloudOnly data source.
func (d *BaseDataSource) FailReadIfNotSupportedOnCloud(typeName string, diags *diag.Diagnostics) bool {
	support, ok := CloudSupportForDataSource(typeName)
	if !ok {
		return false
	}
	if !d.IsCloud() {
		if !support.CloudOnly {
			return false
		}
		diags.AddError(CLOUD_ONLY_SUMMARY, CloudOnlyMessage(typeName))
		return true
	}
	if support.Supported {
		return false
	}

	diags.AddError(CLOUD_NOT_SUPPORTED_SUMMARY, support.NotSupportedMessage(typeName))
	return true
}
