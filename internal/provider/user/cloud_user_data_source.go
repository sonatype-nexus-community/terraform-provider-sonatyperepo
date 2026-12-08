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

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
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
	_ datasource.DataSource              = &cloudUserDataSource{}
	_ datasource.DataSourceWithConfigure = &cloudUserDataSource{}
)

// CloudUserDataSource is a helper function to simplify the provider implementation.
func CloudUserDataSource() datasource.DataSource {
	return &cloudUserDataSource{}
}

// cloudUserDataSource is the data source implementation.
type cloudUserDataSource struct {
	common.BaseDataSource
}

// Metadata returns the data source type name.
func (d *cloudUserDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + cloudUserTypeName
}

// Schema defines the schema for the data source.
func (d *cloudUserDataSource) Schema(_ context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attributes := cloudUserComputedAttributes()
	attributes["realm"] = schema.DataSourceRequiredStringWithValidators(
		cloudUserRealmDescription(),
		stringvalidator.OneOf(common.AllCloudUserRealms()...),
	)
	attributes["user_id"] = schema.DataSourceRequiredString(
		"The user ID of the user, exactly as Sonatype Nexus Repository Cloud reports it (see the `sonatyperepo_cloud_users` data source).",
	)

	resp.Schema = tfschema.Schema{
		MarkdownDescription: "Use this data source to read an existing Sonatype Nexus Repository Cloud user, by realm and user ID.\n\n" +
			cloudOnlyNote + "\n\n" +
			cloudEarlyAccessNote + "\n\n" +
			cloudUserInvitedNote + " Until then, reading this data source fails with an error saying so.",
		Attributes: attributes,
	}
}

// Read refreshes the Terraform state with the latest data.
func (d *cloudUserDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if d.FailReadIfNotSupportedOnCloud(cloudUserTypeName, &resp.Diagnostics) || failIfCloudUsersUnavailable(d.Services, cloudUserTypeName, &resp.Diagnostics) {
		return
	}

	var state model.CloudUserModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting request data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	ctx = d.AuthContext(ctx)

	realm, userId := state.Realm.ValueString(), state.UserId.ValueString()
	user, httpResponse, err := d.Services.CloudUsers.GetUser(ctx, realm, userId)
	if err != nil {
		errors.HandleAPIError(
			"Unable to read Sonatype Nexus Repository Cloud user",
			&err,
			httpResponse,
			&resp.Diagnostics,
		)
		return
	}
	if user == nil {
		resp.Diagnostics.AddError(cloudUserNotFoundSummary, cloudUserDataSourceNotFoundDetail(realm, userId))
		return
	}

	state.MapFromApi(user)

	// Set state
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
