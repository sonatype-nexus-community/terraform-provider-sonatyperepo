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
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	tfschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/sonatype-nexus-community/terraform-provider-shared/errors"
	"github.com/sonatype-nexus-community/terraform-provider-shared/schema"

	"terraform-provider-sonatyperepo/internal/provider/common"
	"terraform-provider-sonatyperepo/internal/provider/model"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &cloudUsersDataSource{}
	_ datasource.DataSourceWithConfigure = &cloudUsersDataSource{}
)

// CloudUsersDataSource is a helper function to simplify the provider implementation.
func CloudUsersDataSource() datasource.DataSource {
	return &cloudUsersDataSource{}
}

// cloudUsersDataSource is the data source implementation.
type cloudUsersDataSource struct {
	common.BaseDataSource
}

// Metadata returns the data source type name.
func (d *cloudUsersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + cloudUsersTypeName
}

// Schema defines the schema for the data source.
func (d *cloudUsersDataSource) Schema(_ context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attributes := cloudUserComputedAttributes()
	attributes["user_id"] = schema.DataSourceComputedString("The user ID of the user.")

	resp.Schema = tfschema.Schema{
		MarkdownDescription: "Use this data source to list the users of Sonatype Nexus Repository Cloud.\n\n" +
			cloudOnlyNote + "\n\n" +
			cloudEarlyAccessNote + "\n\n" +
			cloudUserInvitedNote + " Until then, they are not listed.",
		Attributes: map[string]tfschema.Attribute{
			"users": schema.DataSourceComputedListNestedAttribute(
				"List of Users",
				tfschema.NestedAttributeObject{
					Attributes: attributes,
				},
			),
		},
	}
}

// Read refreshes the Terraform state with the latest data.
func (d *cloudUsersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if d.FailReadIfNotSupportedOnCloud(cloudUsersTypeName, &resp.Diagnostics) || failIfCloudUsersUnavailable(d.Services, cloudUsersTypeName, &resp.Diagnostics) {
		return
	}

	ctx = d.AuthContext(ctx)

	users, httpResponse, err := d.Services.CloudUsers.ListUsers(ctx)
	if err != nil {
		errors.HandleAPIError(
			"Unable to list Sonatype Nexus Repository Cloud users",
			&err,
			httpResponse,
			&resp.Diagnostics,
		)
		return
	}

	tflog.Debug(ctx, fmt.Sprintf("Iterating %d Users", len(users)))

	state := model.UsersModel{Users: make([]model.UserModel, 0, len(users))}
	for i := range users {
		user := model.UserModel{}
		user.MapFromApi(&users[i])
		state.Users = append(state.Users, user)
	}

	// Set state
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
