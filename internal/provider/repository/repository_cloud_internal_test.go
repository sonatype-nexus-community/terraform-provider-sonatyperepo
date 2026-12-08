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

package repository

import (
	"context"
	"strings"
	"testing"

	"terraform-provider-sonatyperepo/internal/provider/common"
	"terraform-provider-sonatyperepo/internal/provider/repository/format"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

// cloudTestResource returns a repository resource configured in or out of Cloud mode. An unconfigured resource
// has had no provider data.
func cloudTestResource(repositoryFormat format.RepositoryFormat, repositoryType format.RepositoryType, cloud, configured bool) *repositoryResource {
	r := &repositoryResource{RepositoryFormat: repositoryFormat, RepositoryType: repositoryType}
	if configured {
		r.Client = sonatyperepo.NewAPIClient(sonatyperepo.NewConfiguration())
		r.CloudMode = cloud
	}
	return r
}

// cloudTestPlan returns a plan for r with every attribute null except those in values.
func cloudTestPlan(t *testing.T, r *repositoryResource, values map[string]attr.Value) tfsdk.Plan {
	t.Helper()
	ctx := context.Background()
	schemaResp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
	s := schemaResp.Schema

	objectType := s.Type().TerraformType(ctx).(tftypes.Object)
	nulls := map[string]tftypes.Value{}
	for name, attributeType := range objectType.AttributeTypes {
		nulls[name] = tftypes.NewValue(attributeType, nil)
	}
	plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(objectType, nulls)}
	for p, v := range values {
		names := strings.Split(p, ".")
		attributePath := path.Root(names[0])
		for _, name := range names[1:] {
			attributePath = attributePath.AtName(name)
		}
		require.False(t, plan.SetAttribute(ctx, attributePath, v).HasError(), "setting %s", p)
	}
	return plan
}

func modifyPlan(t *testing.T, r *repositoryResource, values map[string]attr.Value, destroy bool) diag.Diagnostics {
	t.Helper()
	plan := cloudTestPlan(t, r, values)
	if destroy {
		plan.Raw = tftypes.NewValue(plan.Raw.Type(), nil)
	}
	req := resource.ModifyPlanRequest{
		Config: tfsdk.Config(plan),
		Plan:   plan,
		State:  tfsdk.State{Schema: plan.Schema, Raw: tftypes.NewValue(plan.Raw.Type(), nil)},
	}
	resp := &resource.ModifyPlanResponse{Plan: plan}
	r.ModifyPlan(context.Background(), req, resp)
	assert.True(t, resp.Plan.Raw.Equal(plan.Raw), "ModifyPlan must not change the plan")
	return resp.Diagnostics
}

// TestRepositoryModifyPlanBlobStoreName checks that storage.blob_store_name is required outside Cloud mode, and
// gives a warning when set in Cloud mode.
func TestRepositoryModifyPlanBlobStoreName(t *testing.T) {
	online := types.BoolValue(true)
	tests := []struct {
		name          string
		cloud         bool
		unconfigured  bool
		destroy       bool
		blobStoreName attr.Value
		wantError     bool
		wantWarning   bool
	}{
		{name: "self-hosted with blob_store_name", blobStoreName: types.StringValue("default")},
		{name: "self-hosted without blob_store_name", blobStoreName: types.StringNull(), wantError: true},
		{name: "self-hosted with unknown blob_store_name", blobStoreName: types.StringUnknown()},
		{name: "self-hosted destroy", blobStoreName: types.StringNull(), destroy: true},
		{name: "provider not configured", unconfigured: true, blobStoreName: types.StringNull()},
		{name: "cloud without blob_store_name", cloud: true, blobStoreName: types.StringNull()},
		{name: "cloud with blob_store_name", cloud: true, blobStoreName: types.StringValue("default"), wantWarning: true},
		{name: "cloud with unknown blob_store_name", cloud: true, blobStoreName: types.StringUnknown()},
	}
	repositoryTypes := map[string]struct {
		repositoryFormat format.RepositoryFormat
		repositoryType   format.RepositoryType
	}{
		"hosted":        {&format.NpmRepositoryFormatHosted{}, format.REPO_TYPE_HOSTED},
		"proxy":         {&format.NpmRepositoryFormatProxy{}, format.REPO_TYPE_PROXY},
		"group":         {&format.NpmRepositoryFormatGroup{}, format.REPO_TYPE_GROUP},
		"docker hosted": {&format.DockerRepositoryFormatHosted{}, format.REPO_TYPE_HOSTED},
	}
	for typeName, rt := range repositoryTypes {
		for _, tt := range tests {
			t.Run(typeName+"/"+tt.name, func(t *testing.T) {
				r := cloudTestResource(rt.repositoryFormat, rt.repositoryType, tt.cloud, !tt.unconfigured)
				diags := modifyPlan(t, r, map[string]attr.Value{
					"name":                                   types.StringValue("test"),
					"online":                                 online,
					"storage.blob_store_name":                tt.blobStoreName,
					"storage.strict_content_type_validation": online,
				}, tt.destroy)

				if tt.wantError {
					require.Equal(t, 1, diags.ErrorsCount(), "%v", diags)
					assert.Equal(t, BLOB_STORE_NAME_REQUIRED_SUMMARY, diags.Errors()[0].Summary())
					assert.Equal(t, BLOB_STORE_NAME_REQUIRED_DETAIL, diags.Errors()[0].Detail())
					assertDiagnosticPath(t, diags.Errors()[0], pathBlobStoreName)
				} else {
					assert.Zero(t, diags.ErrorsCount(), "%v", diags)
				}
				if tt.wantWarning {
					require.Equal(t, 1, diags.WarningsCount(), "%v", diags)
					assert.Equal(t, CLOUD_IGNORED_SUMMARY, diags.Warnings()[0].Summary())
					assert.Contains(t, diags.Warnings()[0].Detail(), "Blob stores do not exist on Sonatype Nexus Repository Cloud")
					assertDiagnosticPath(t, diags.Warnings()[0], pathBlobStoreName)
				} else {
					assert.Zero(t, diags.WarningsCount(), "%v", diags)
				}
			})
		}
	}
}

// TestRepositoryModifyPlanCloudIgnoredAttributes checks the warning for a configured attribute that Sonatype Nexus
// Repository Cloud ignores: only in Cloud mode, and only for a value other than the default.
func TestRepositoryModifyPlanCloudIgnoredAttributes(t *testing.T) {
	tests := []struct {
		name             string
		repositoryFormat format.RepositoryFormat
		repositoryType   format.RepositoryType
		values           map[string]attr.Value
		wantWarning      path.Path
	}{
		{
			name:             "maven content_disposition other than the default",
			repositoryFormat: &format.MavenRepositoryFormatHosted{},
			repositoryType:   format.REPO_TYPE_HOSTED,
			values:           map[string]attr.Value{"maven.content_disposition": types.StringValue(common.MAVEN_CONTENT_DISPOSITION_INLINE)},
			wantWarning:      path.Root("maven").AtName("content_disposition"),
		},
		{
			name:             "maven content_disposition set to the default",
			repositoryFormat: &format.MavenRepositoryFormatProxy{},
			repositoryType:   format.REPO_TYPE_PROXY,
			values:           map[string]attr.Value{"maven.content_disposition": types.StringValue(common.MAVEN_CONTENT_DISPOSITION_ATTACHMENT)},
		},
		{
			name:             "raw content_disposition",
			repositoryFormat: &format.RawRepositoryFormatGroup{},
			repositoryType:   format.REPO_TYPE_GROUP,
			values:           map[string]attr.Value{"raw.content_disposition": types.StringValue(common.CONTENT_DISPOSITION_INLINE)},
			wantWarning:      path.Root("raw").AtName("content_disposition"),
		},
		{
			name:             "docker force_basic_auth",
			repositoryFormat: &format.DockerRepositoryFormatHosted{},
			repositoryType:   format.REPO_TYPE_HOSTED,
			values:           map[string]attr.Value{"docker.force_basic_auth": types.BoolValue(true)},
			wantWarning:      path.Root("docker").AtName("force_basic_auth"),
		},
		{
			name:             "npm proxy preemptive authentication",
			repositoryFormat: &format.NpmRepositoryFormatProxy{},
			repositoryType:   format.REPO_TYPE_PROXY,
			values:           map[string]attr.Value{"http_client.authentication.preemptive": types.BoolValue(true)},
			wantWarning:      pathPreemptive,
		},
		{
			name:             "npm proxy preemptive authentication set to the default",
			repositoryFormat: &format.NpmRepositoryFormatProxy{},
			repositoryType:   format.REPO_TYPE_PROXY,
			values:           map[string]attr.Value{"http_client.authentication.preemptive": types.BoolValue(false)},
		},
		{
			name:             "pypi proxy preemptive authentication, which Cloud applies",
			repositoryFormat: &format.PyPiRepositoryFormatProxy{},
			repositoryType:   format.REPO_TYPE_PROXY,
			values:           map[string]attr.Value{"http_client.authentication.preemptive": types.BoolValue(true)},
		},
		{
			name:             "maven proxy preemptive authentication, which Cloud supports",
			repositoryFormat: &format.MavenRepositoryFormatProxy{},
			repositoryType:   format.REPO_TYPE_PROXY,
			values:           map[string]attr.Value{"http_client.authentication.preemptive": types.BoolValue(true)},
		},
		{
			name:             "conda proxy preemptive authentication, which Cloud supports",
			repositoryFormat: &format.CondaRepositoryFormatProxy{},
			repositoryType:   format.REPO_TYPE_PROXY,
			values:           map[string]attr.Value{"http_client.authentication.preemptive": types.BoolValue(true)},
		},
	}
	for _, tt := range tests {
		for _, cloud := range []bool{false, true} {
			name := tt.name + "/self-hosted"
			if cloud {
				name = tt.name + "/cloud"
			}
			t.Run(name, func(t *testing.T) {
				values := map[string]attr.Value{
					"name":   types.StringValue("test"),
					"online": types.BoolValue(true),
					"storage.strict_content_type_validation": types.BoolValue(true),
				}
				if !cloud {
					values["storage.blob_store_name"] = types.StringValue("default")
				}
				for p, v := range tt.values {
					values[p] = v
				}
				diags := modifyPlan(t, cloudTestResource(tt.repositoryFormat, tt.repositoryType, cloud, true), values, false)

				assert.Zero(t, diags.ErrorsCount(), "%v", diags)
				if !cloud || len(tt.wantWarning.Steps()) == 0 {
					assert.Zero(t, diags.WarningsCount(), "%v", diags)
					return
				}
				require.Equal(t, 1, diags.WarningsCount(), "%v", diags)
				assert.Equal(t, CLOUD_IGNORED_SUMMARY, diags.Warnings()[0].Summary())
				assert.Contains(t, diags.Warnings()[0].Detail(), "is not supported on Sonatype Nexus Repository Cloud and is ignored")
				assertDiagnosticPath(t, diags.Warnings()[0], tt.wantWarning)
			})
		}
	}
}

func assertDiagnosticPath(t *testing.T, d diag.Diagnostic, want path.Path) {
	t.Helper()
	withPath, ok := d.(diag.DiagnosticWithPath)
	require.True(t, ok, "diagnostic %q has no attribute path", d.Summary())
	assert.True(t, withPath.Path().Equal(want), "path %s, want %s", withPath.Path(), want)
}

// TestRepositoryRestoreCloudIgnoredAttributes checks that, in Cloud mode only, state keeps the prior value of each
// attribute Cloud does not return, and that an import sets the default.
func TestRepositoryRestoreCloudIgnoredAttributes(t *testing.T) {
	ctx := context.Background()
	contentDisposition := path.Root("maven").AtName("content_disposition")
	for _, cloud := range []bool{false, true} {
		r := cloudTestResource(&format.MavenRepositoryFormatHosted{}, format.REPO_TYPE_HOSTED, cloud, true)
		prior := cloudTestPlan(t, r, map[string]attr.Value{
			"storage.blob_store_name":   types.StringValue("ignored"),
			"maven.content_disposition": types.StringValue(common.MAVEN_CONTENT_DISPOSITION_INLINE),
		})
		// As read from Cloud: no blob store name, no content disposition
		read := cloudTestPlan(t, r, map[string]attr.Value{
			"storage.blob_store_name":   types.StringNull(),
			"maven.content_disposition": types.StringNull(),
		})
		state := tfsdk.State{Schema: read.Schema, Raw: read.Raw.Copy()}

		require.False(t, r.restoreCloudIgnoredAttributes(ctx, prior, &state).HasError())

		var blobStoreName, disposition types.String
		require.False(t, state.GetAttribute(ctx, pathBlobStoreName, &blobStoreName).HasError())
		require.False(t, state.GetAttribute(ctx, contentDisposition, &disposition).HasError())
		if cloud {
			assert.Equal(t, "ignored", blobStoreName.ValueString())
			assert.Equal(t, common.MAVEN_CONTENT_DISPOSITION_INLINE, disposition.ValueString())
		} else {
			assert.True(t, blobStoreName.IsNull())
			assert.True(t, disposition.IsNull())
		}

		// Import
		imported := tfsdk.State{Schema: read.Schema, Raw: read.Raw.Copy()}
		require.False(t, r.setCloudIgnoredAttributeDefaults(ctx, &imported).HasError())
		require.False(t, imported.GetAttribute(ctx, pathBlobStoreName, &blobStoreName).HasError())
		require.False(t, imported.GetAttribute(ctx, contentDisposition, &disposition).HasError())
		assert.True(t, blobStoreName.IsNull(), "an imported blob_store_name stays null")
		if cloud {
			assert.Equal(t, common.MAVEN_CONTENT_DISPOSITION_ATTACHMENT, disposition.ValueString())
		} else {
			assert.True(t, disposition.IsNull())
		}
	}
}

// TestRepositoryRestoreCloudIgnoredAttributesNullParent checks that an attribute under a nested object that is
// null in state is left alone, rather than creating that object.
func TestRepositoryRestoreCloudIgnoredAttributesNullParent(t *testing.T) {
	ctx := context.Background()
	r := cloudTestResource(&format.NpmRepositoryFormatProxy{}, format.REPO_TYPE_PROXY, true, true)
	prior := cloudTestPlan(t, r, map[string]attr.Value{"http_client.authentication.preemptive": types.BoolValue(true)})
	read := cloudTestPlan(t, r, map[string]attr.Value{"http_client.auto_block": types.BoolValue(true)})
	state := tfsdk.State{Schema: read.Schema, Raw: read.Raw.Copy()}

	require.False(t, r.restoreCloudIgnoredAttributes(ctx, prior, &state).HasError())

	var authentication types.Object
	require.False(t, state.GetAttribute(ctx, path.Root("http_client").AtName("authentication"), &authentication).HasError())
	assert.True(t, authentication.IsNull())
}
