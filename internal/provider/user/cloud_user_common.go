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

package user

import (
	"fmt"
	"strings"

	tfschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/sonatype-nexus-community/terraform-provider-shared/schema"

	"terraform-provider-sonatyperepo/internal/provider/common"
)

// Type names of the Cloud-only users resource and data sources, without the provider prefix.
const (
	cloudUserTypeName      = "cloud_user"
	cloudUsersTypeName     = "cloud_users"
	cloudUserRolesTypeName = "cloud_user_roles"
)

const (
	// cloudUserNotFoundSummary is the summary of the error for a user that Sonatype Nexus Repository Cloud does not report.
	cloudUserNotFoundSummary = "Sonatype Nexus Repository Cloud user not found"

	// cloudOnlyNote opens the description of every Cloud-only users resource and data source.
	cloudOnlyNote = "**Only supported on Sonatype Nexus Repository Cloud.** Outside Cloud mode (see `cloud_mode` in the provider " +
		"configuration) it fails with an error."

	// cloudEarlyAccessNote follows cloudOnlyNote in the description of every Cloud-only users resource and data source.
	cloudEarlyAccessNote = "~> " + common.CLOUD_EARLY_ACCESS_NOTE

	// cloudUserInvitedNote explains when a user can be found.
	cloudUserInvitedNote = "Terraform does not create Sonatype Nexus Repository Cloud users. They are invited outside Terraform, " +
		"through the Sonatype Nexus Repository Cloud UI or API, and must have signed in at least once before Terraform can find " +
		"them or manage their roles."
)

// failIfCloudUsersUnavailable adds an error to diags and returns true when services has no Cloud users service, for
// the Cloud-only type typeName. Call it right after the Cloud mode check, and return when it returns true.
func failIfCloudUsersUnavailable(services common.Services, typeName string, diags *diag.Diagnostics) bool {
	return common.FailIfCloudServiceUnavailable(services.CloudUsers != nil, typeName, diags)
}

// cloudUserRealmDescription describes the realm attribute of the resource and the single user data source.
func cloudUserRealmDescription() string {
	return fmt.Sprintf(
		"The realm of the user: `%s` for users who sign in to Sonatype Nexus Repository Cloud. The users API reports these users with the source `%s`, which is not a realm.",
		common.CLOUD_USER_REALM_OAUTH2, common.CLOUD_USER_SOURCE_OAUTH2,
	)
}

// cloudUserNotFoundDetail explains that the users API does not report the user userId in realm, and what that
// means for managing their roles.
func cloudUserNotFoundDetail(realm, userId string) string {
	return fmt.Sprintf(
		"No user %q was found in realm %q. Users are invited outside Terraform, through the Sonatype Nexus Repository Cloud UI or API, "+
			"and the user must have signed in at least once before Terraform can manage their roles. If the user has been "+
			"deleted, remove this resource from the configuration and from the Terraform state (for example with `terraform state rm`).",
		userId, realm,
	)
}

// cloudUserDataSourceNotFoundDetail explains that the users API does not report the user userId in realm.
func cloudUserDataSourceNotFoundDetail(realm, userId string) string {
	return fmt.Sprintf(
		"No user %q was found in realm %q. Users are invited outside Terraform, through the Sonatype Nexus Repository Cloud UI or API, "+
			"and the user must have signed in at least once before Terraform can read them.",
		userId, realm,
	)
}

// quotedList returns values as a comma-separated list of Markdown code spans, for descriptions.
func quotedList(values []string) string {
	quoted := make([]string, 0, len(values))
	for _, value := range values {
		quoted = append(quoted, "`"+value+"`")
	}
	return strings.Join(quoted, ", ")
}

// cloudUserComputedAttributes are the attributes of a user that Sonatype Nexus Repository Cloud reports, apart from the
// user ID, for the data sources.
func cloudUserComputedAttributes() map[string]tfschema.Attribute {
	return map[string]tfschema.Attribute{
		"first_name":    schema.DataSourceComputedString("The first name of the user."),
		"last_name":     schema.DataSourceComputedString("The last name of the user."),
		"email_address": schema.DataSourceComputedString("The email address of the user."),
		"source": schema.DataSourceComputedString(fmt.Sprintf(
			"The user source that Sonatype Nexus Repository Cloud reports for the user, for example `%s` for users in the `%s` realm.",
			common.CLOUD_USER_SOURCE_OAUTH2, common.CLOUD_USER_REALM_OAUTH2,
		)),
		"status": schema.DataSourceComputedString(fmt.Sprintf(
			"The status of the user: one of %s. Manage it with the `status` attribute of the `sonatyperepo_cloud_user_roles` resource.",
			quotedList(common.AllUserStatusTypes()),
		)),
		"read_only": schema.DataSourceComputedBool("Whether Sonatype Nexus Repository Cloud reports the user as read-only."),
		"roles": schema.DataSourceComputedStringSet(
			"The roles assigned to the user in Sonatype Nexus Repository Cloud. Manage them with the `sonatyperepo_cloud_user_roles` resource.",
		),
		"external_roles": schema.DataSourceComputedStringSet(
			"The roles the user has from an external source. These cannot be changed in Sonatype Nexus Repository Cloud.",
		),
	}
}
