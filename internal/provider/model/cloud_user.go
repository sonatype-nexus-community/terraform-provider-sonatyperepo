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

package model

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// CloudUserModel (used by the sonatyperepo_cloud_user data source)
// ------------------------------------
// The user is looked up by Realm and UserId; UserModel.MapFromApi fills in the rest. The sonatyperepo_cloud_users
// data source uses UsersModel.
type CloudUserModel struct {
	Realm types.String `tfsdk:"realm"`
	UserModel
}

// CloudUserRolesModel (used by the sonatyperepo_cloud_user_roles resource)
// ------------------------------------
// A null Status means that Terraform does not manage the status of the user.
type CloudUserRolesModel struct {
	Realm       types.String   `tfsdk:"realm"`
	UserId      types.String   `tfsdk:"user_id"`
	Roles       []types.String `tfsdk:"roles"`
	Status      types.String   `tfsdk:"status"`
	LastUpdated types.String   `tfsdk:"last_updated"`
}

// RolesToApi returns the roles to assign. It is never nil, so that an empty set removes every role.
func (m *CloudUserRolesModel) RolesToApi() []string {
	roles := make([]string, 0, len(m.Roles))
	for _, r := range m.Roles {
		roles = append(roles, r.ValueString())
	}
	return roles
}

// MapRolesFromApi sets Roles to the roles assigned to the user, as an empty set (not null) when there are none.
func (m *CloudUserRolesModel) MapRolesFromApi(roles []string) {
	m.Roles = make([]types.String, 0, len(roles))
	for _, r := range roles {
		m.Roles = append(m.Roles, types.StringValue(r))
	}
}
