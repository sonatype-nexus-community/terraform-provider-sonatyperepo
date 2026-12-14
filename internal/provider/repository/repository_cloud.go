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
	"fmt"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	tfschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-sonatyperepo/internal/provider/common"
	"terraform-provider-sonatyperepo/internal/provider/repository/format"
)

const (
	// BLOB_STORE_NAME_DESCRIPTION is the schema description of storage.blob_store_name.
	BLOB_STORE_NAME_DESCRIPTION = "Name of the Blob Store to use. Required for self-hosted Sonatype Nexus Repository. " +
		"Ignored on Sonatype Nexus Repository Cloud, which has no blob stores."

	// BLOB_STORE_NAME_REQUIRED_SUMMARY is the summary of the error for a plan without storage.blob_store_name
	// outside Cloud mode.
	BLOB_STORE_NAME_REQUIRED_SUMMARY = "Missing blob_store_name"
	// BLOB_STORE_NAME_REQUIRED_DETAIL is the detail of that error.
	BLOB_STORE_NAME_REQUIRED_DETAIL = "storage.blob_store_name is required for self-hosted Sonatype Nexus Repository: " +
		"set it to the name of the Blob Store this Repository uses. It is optional only on Sonatype Nexus Repository Cloud."

	// CLOUD_IGNORED_SUMMARY is the summary of the warning for a configured attribute that Sonatype Nexus Repository Cloud
	// ignores.
	CLOUD_IGNORED_SUMMARY = "Ignored on Sonatype Nexus Repository Cloud"
)

// cloudIgnoredAttribute is a repository resource attribute that the Sonatype Nexus Repository Cloud REST API has
// no field for, or does not return. In Cloud mode the value in state is the planned value (on create and update)
// or the prior value (on refresh), not the value read back, so that a configuration that sets it applies without
// "Provider produced inconsistent result after apply" and then plans with no changes. Import, which has no prior
// value, sets the schema default (null for an attribute without one).
type cloudIgnoredAttribute struct {
	path path.Path
	// formats lists the format keys (see format.RepositoryFormat.Key) the attribute applies to: empty for every
	// format
	formats []string
	// exceptFormats lists the format keys the attribute does not apply to
	exceptFormats []string
	// types lists the repository types the attribute applies to: empty for every type
	types []format.RepositoryType
	// warning is the detail of the plan warning for a configured value other than the default, because Cloud
	// ignores it. It is empty for an attribute that Cloud applies but does not return.
	warning string
}

// appliesTo reports whether the attribute is one of the resource for formatKey and repositoryType.
func (a cloudIgnoredAttribute) appliesTo(formatKey string, repositoryType format.RepositoryType) bool {
	return (len(a.formats) == 0 || slices.Contains(a.formats, formatKey)) &&
		!slices.Contains(a.exceptFormats, formatKey) &&
		(len(a.types) == 0 || slices.Contains(a.types, repositoryType))
}

// cloudIgnoredWarning is the plan warning detail for an attribute that Sonatype Nexus Repository Cloud does not support.
func cloudIgnoredWarning(attributePath string) string {
	return fmt.Sprintf("%s is not supported on Sonatype Nexus Repository Cloud and is ignored. "+
		"Its value is kept in Terraform state, but has no effect on the Repository.", attributePath)
}

var (
	pathBlobStoreName = path.Root("storage").AtName("blob_store_name")
	pathPreemptive    = path.Root("http_client").AtName("authentication").AtName("preemptive")

	pathPypiRemoteIndexPath = path.Root("pypi").AtName("remote_index_path")
)

// cloudIgnoredAttributes lists every repository attribute the Sonatype Nexus Repository Cloud REST API has no field for
// or does not return. TestRepositoryResourcesOnCloud (internal/provider) fails for an attribute that is missing
// here: it applies a configuration that sets every attribute against a fake Cloud server that only knows the
// fields of the Sonatype Nexus Repository Cloud API client.
var cloudIgnoredAttributes = []cloudIgnoredAttribute{
	{
		// Sonatype Nexus Repository Cloud has no blob stores
		path:    pathBlobStoreName,
		warning: "Blob stores do not exist on Sonatype Nexus Repository Cloud; the value of storage.blob_store_name is ignored.",
	},
	{
		path:    path.Root("docker").AtName("force_basic_auth"),
		formats: []string{common.REPO_FORMAT_DOCKER},
		warning: cloudIgnoredWarning("docker.force_basic_auth"),
	},
	{
		path:    path.Root("maven").AtName("content_disposition"),
		formats: []string{common.REPO_FORMAT_MAVEN},
		types:   []format.RepositoryType{format.REPO_TYPE_HOSTED, format.REPO_TYPE_PROXY},
		warning: cloudIgnoredWarning("maven.content_disposition"),
	},
	{
		path:    path.Root("raw").AtName("content_disposition"),
		formats: []string{common.REPO_FORMAT_RAW},
		warning: cloudIgnoredWarning("raw.content_disposition"),
	},
	{
		// The Maven, Conda and Terraform proxy APIs have preemptive authentication on Cloud; PyPI is below
		path: pathPreemptive,
		exceptFormats: []string{
			common.REPO_FORMAT_CONDA, common.REPO_FORMAT_MAVEN, common.REPO_FORMAT_PYPI, common.REPO_FORMAT_TERRAFORM,
		},
		types:         []format.RepositoryType{format.REPO_TYPE_PROXY},
		warning:       cloudIgnoredWarning("http_client.authentication.preemptive"),
	},
	{
		// The Sonatype Nexus Repository Cloud PyPI proxy API does not return pypi.suffix (the Remote Index Path)
		path:    pathPypiRemoteIndexPath,
		formats: []string{common.REPO_FORMAT_PYPI},
		types:   []format.RepositoryType{format.REPO_TYPE_PROXY},
		warning: cloudIgnoredWarning("pypi.remote_index_path"),
	},
	{
		// A PyPI proxy takes preemptive authentication, but does not return it
		path:    pathPreemptive,
		formats: []string{common.REPO_FORMAT_PYPI},
		types:   []format.RepositoryType{format.REPO_TYPE_PROXY},
	},
}

// CloudIgnoredAttributes returns the attributes of this resource that Sonatype Nexus Repository Cloud does not return
// (see cloudIgnoredAttributes).
func (r *repositoryResource) CloudIgnoredAttributes() []path.Path {
	var paths []path.Path
	for _, a := range r.cloudIgnoredAttributes() {
		paths = append(paths, a.path)
	}
	return paths
}

func (r *repositoryResource) cloudIgnoredAttributes() []cloudIgnoredAttribute {
	var attributes []cloudIgnoredAttribute
	for _, a := range cloudIgnoredAttributes {
		if a.appliesTo(r.RepositoryFormat.Key(), r.RepositoryType) {
			attributes = append(attributes, a)
		}
	}
	return attributes
}

// ModifyPlan checks storage.blob_store_name, which the schema leaves optional so that the same configuration
// works on self-hosted Sonatype Nexus Repository and on Sonatype Nexus Repository Cloud. Outside Cloud mode it is
// required. In Cloud mode a configured value, and any other configured attribute that Cloud ignores, gives a
// warning. It never changes the plan.
func (r *repositoryResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// Destroy
	if req.Plan.Raw.IsNull() {
		return
	}

	if !r.IsCloud() {
		r.checkBlobStoreName(ctx, req.Config, &resp.Diagnostics)
		r.warnPypiRemoteIndexPathUnsupported(ctx, req.Config, &resp.Diagnostics)
		return
	}

	for _, a := range r.cloudIgnoredAttributes() {
		if a.warning == "" {
			continue
		}
		var configured attr.Value
		if diags := req.Config.GetAttribute(ctx, a.path, &configured); diags.HasError() || configured == nil ||
			configured.IsNull() || configured.IsUnknown() {
			continue
		}
		if defaultValue, ok := attributeDefault(ctx, req.Config.Schema, a.path); ok && configured.Equal(defaultValue) {
			continue
		}
		resp.Diagnostics.AddAttributeWarning(a.path, CLOUD_IGNORED_SUMMARY, a.warning)
	}
}

// warnPypiRemoteIndexPathUnsupported adds a warning to diags when pypi.remote_index_path is configured to a value
// other than the default on a PyPI proxy, for a version of Sonatype Nexus Repository before 3.97.0, which has no
// pypi.suffix: the value is then neither sent nor read (GH-590). It does nothing until the provider is configured,
// because the version is not known before then.
func (r *repositoryResource) warnPypiRemoteIndexPathUnsupported(ctx context.Context, config tfsdk.Config, diags *diag.Diagnostics) {
	if r.RepositoryFormat.Key() != common.REPO_FORMAT_PYPI || r.RepositoryType != format.REPO_TYPE_PROXY ||
		!r.IsConfigured() || r.NxrmVersion.SupportsPypiRemoteIndexPath() {
		return
	}
	var configured types.String
	if d := config.GetAttribute(ctx, pathPypiRemoteIndexPath, &configured); d.HasError() ||
		configured.IsNull() || configured.IsUnknown() || configured.ValueString() == common.DEFAULT_PYPI_REMOTE_INDEX_PATH {
		return
	}
	diags.AddAttributeWarning(pathPypiRemoteIndexPath, "Ignored on this version of Sonatype Nexus Repository",
		fmt.Sprintf("pypi.remote_index_path requires Sonatype Nexus Repository 3.97.0 or later and is ignored on %s. "+
			"Its value is kept in Terraform state, but has no effect on the Repository.", r.NxrmVersion.SemVerString()))
}

// checkBlobStoreName adds an error to diags when the configuration has a storage block without
// storage.blob_store_name. It does nothing until the provider is configured, because Cloud mode is not known
// before then.
func (r *repositoryResource) checkBlobStoreName(ctx context.Context, config tfsdk.Config, diags *diag.Diagnostics) {
	if !r.IsConfigured() {
		return
	}
	var storage, blobStoreName attr.Value
	if d := config.GetAttribute(ctx, path.Root("storage"), &storage); d.HasError() || storage == nil ||
		storage.IsNull() || storage.IsUnknown() {
		return
	}
	if d := config.GetAttribute(ctx, pathBlobStoreName, &blobStoreName); d.HasError() || blobStoreName == nil {
		return
	}
	if blobStoreName.IsNull() {
		diags.AddAttributeError(pathBlobStoreName, BLOB_STORE_NAME_REQUIRED_SUMMARY, BLOB_STORE_NAME_REQUIRED_DETAIL)
	}
}

// attributeGetter is a tfsdk.Plan or tfsdk.State.
type attributeGetter interface {
	GetAttribute(ctx context.Context, p path.Path, target any) diag.Diagnostics
}

// restoreCloudIgnoredAttributes sets every attribute of state that Sonatype Nexus Repository Cloud does not return to its
// value in prior: the plan after a create or update, the prior state after a refresh. It does nothing outside
// Cloud mode. An attribute under a nested object that is null in state is left alone.
func (r *repositoryResource) restoreCloudIgnoredAttributes(ctx context.Context, prior attributeGetter, state *tfsdk.State) diag.Diagnostics {
	var diags diag.Diagnostics
	if !r.IsCloud() {
		return diags
	}
	for _, a := range r.cloudIgnoredAttributes() {
		var want attr.Value
		diags.Append(prior.GetAttribute(ctx, a.path, &want)...)
		if diags.HasError() {
			return diags
		}
		diags.Append(setUnlessParentNull(ctx, state, a.path, want)...)
	}
	return diags
}

// setCloudIgnoredAttributeDefaults sets every attribute of an imported state that Sonatype Nexus Repository Cloud does
// not return to its schema default, which is the value a configuration that leaves it out plans. An attribute
// without a default is left as read. It does nothing outside Cloud mode.
func (r *repositoryResource) setCloudIgnoredAttributeDefaults(ctx context.Context, state *tfsdk.State) diag.Diagnostics {
	var diags diag.Diagnostics
	if !r.IsCloud() {
		return diags
	}
	for _, a := range r.cloudIgnoredAttributes() {
		if defaultValue, ok := attributeDefault(ctx, state.Schema, a.path); ok {
			diags.Append(setUnlessParentNull(ctx, state, a.path, defaultValue)...)
		}
	}
	return diags
}

// setUnlessParentNull sets the attribute at p in state to value, unless it already has that value or the object
// that holds it is null or unknown in state.
func setUnlessParentNull(ctx context.Context, state *tfsdk.State, p path.Path, value attr.Value) diag.Diagnostics {
	var current, parent attr.Value
	diags := state.GetAttribute(ctx, p, &current)
	if parentPath := p.ParentPath(); len(parentPath.Steps()) > 0 {
		diags.Append(state.GetAttribute(ctx, parentPath, &parent)...)
		if diags.HasError() || parent == nil || parent.IsNull() || parent.IsUnknown() {
			return diags
		}
	}
	if diags.HasError() || (current != nil && current.Equal(value)) {
		return diags
	}
	diags.Append(state.SetAttribute(ctx, p, value)...)
	return diags
}

// attributeDefault returns the default of the attribute at p of s, the Schema of a tfsdk.Config, Plan or
// State, and false when it has none.
func attributeDefault(ctx context.Context, s any, p path.Path) (attr.Value, bool) {
	resourceSchema, ok := s.(tfschema.Schema)
	if !ok {
		return nil, false
	}
	a, diags := resourceSchema.AttributeAtPath(ctx, p)
	if diags.HasError() {
		return nil, false
	}
	switch a := a.(type) {
	case interface{ StringDefaultValue() defaults.String }:
		if d := a.StringDefaultValue(); d != nil {
			resp := &defaults.StringResponse{}
			d.DefaultString(ctx, defaults.StringRequest{Path: p}, resp)
			return resp.PlanValue, !resp.Diagnostics.HasError()
		}
	case interface{ BoolDefaultValue() defaults.Bool }:
		if d := a.BoolDefaultValue(); d != nil {
			resp := &defaults.BoolResponse{}
			d.DefaultBool(ctx, defaults.BoolRequest{Path: p}, resp)
			return resp.PlanValue, !resp.Diagnostics.HasError()
		}
	}
	return nil, false
}
