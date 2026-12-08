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

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// CLOUD_ONLY_SUMMARY is the summary of the error for a resource or data source that only Sonatype Nexus Repository
// Cloud supports, used while the provider is not in Cloud mode.
const CLOUD_ONLY_SUMMARY string = "Only supported on Sonatype Nexus Repository Cloud"

// CloudOnlyMessage is the error detail for the Cloud-only resource or data source typeName, given without the
// provider prefix.
func CloudOnlyMessage(typeName string) string {
	return fmt.Sprintf(
		"sonatyperepo_%s is only supported on Sonatype Nexus Repository Cloud, and the provider is not in Cloud mode (see `cloud_mode` in the provider configuration). Remove it from your configuration.",
		typeName,
	)
}

// FailIfNotCloud adds an error to diags and returns true when the provider is not in Cloud mode, for the Cloud-only
// resource typeName, given without the provider prefix. Call it first in Create, Read, Update and Delete, and return
// when it returns true. FailPlanIfNotSupportedOnCloud fails the plan the same way for a resource that the Sonatype Nexus
// Repository Cloud support registry classifies as CloudOnly, and FailReadIfNotSupportedOnCloud does so for a data
// source.
func (r *BaseResource) FailIfNotCloud(typeName string, diags *diag.Diagnostics) bool {
	if r.IsCloud() {
		return false
	}
	diags.AddError(CLOUD_ONLY_SUMMARY, CloudOnlyMessage(typeName))
	return true
}

// CLOUD_NOT_YET_AVAILABLE_SUMMARY is the summary of the error for a Cloud-only resource or data source that this
// version of the provider cannot use yet, even in Cloud mode.
const CLOUD_NOT_YET_AVAILABLE_SUMMARY string = "Not yet available on Sonatype Nexus Repository Cloud"

// CloudNotYetAvailableMessage is the error detail for the Cloud-only resource or data source typeName, given without
// the provider prefix, while this version of the provider cannot use it yet.
func CloudNotYetAvailableMessage(typeName string) string {
	return fmt.Sprintf(
		"sonatyperepo_%s is not yet available on Sonatype Nexus Repository Cloud in this version of the provider. Remove it from your configuration.",
		typeName,
	)
}

// FailIfCloudServiceUnavailable adds an error to diags and returns true when available is false, for the Cloud-only
// resource or data source typeName, given without the provider prefix. A service that only Sonatype Nexus Repository Cloud
// has is only set by NewServicesCloud, so it is nil whenever the provider data was built without it. Call it after the
// Cloud mode check, passing whether the service the type uses is set, and return when it returns true.
func FailIfCloudServiceUnavailable(available bool, typeName string, diags *diag.Diagnostics) bool {
	if available {
		return false
	}
	diags.AddError(CLOUD_NOT_YET_AVAILABLE_SUMMARY, CloudNotYetAvailableMessage(typeName))
	return true
}
