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

package system

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	tfschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
)

const (
	// iqConnectionTypeName is the type name of sonatyperepo_system_iq_connection, without the provider prefix.
	iqConnectionTypeName = "system_iq_connection"

	// IQ_CONNECTION_REQUIRED_SELF_HOSTED_DESCRIPTION follows the schema description of an attribute that
	// self-hosted Sonatype Nexus Repository requires but Sonatype Nexus Repository Cloud ignores.
	IQ_CONNECTION_REQUIRED_SELF_HOSTED_DESCRIPTION = "Required for self-hosted Sonatype Nexus Repository."
	// IQ_CONNECTION_CLOUD_IGNORED_DESCRIPTION ends the schema description of every attribute that Sonatype Nexus
	// Repository Cloud ignores.
	IQ_CONNECTION_CLOUD_IGNORED_DESCRIPTION = "Ignored on Sonatype Nexus Repository Cloud."

	// IQ_CONNECTION_REQUIRED_SUMMARY is the summary of the error for a plan without an attribute that self-hosted
	// Sonatype Nexus Repository requires, outside Cloud mode.
	IQ_CONNECTION_REQUIRED_SUMMARY = "Missing required argument"
	// IQ_CONNECTION_CLOUD_IGNORED_SUMMARY is the summary of the warning for a configured attribute that Sonatype Nexus
	// Repository Cloud ignores.
	IQ_CONNECTION_CLOUD_IGNORED_SUMMARY = "Ignored on Sonatype Nexus Repository Cloud"
)

// iqConnectionCloudIgnoredAttribute is an attribute of sonatyperepo_system_iq_connection that the Sonatype Nexus
// Repository Cloud REST API cannot set: its IQ Connection only takes enabled, username, password and showLink.
// In Cloud mode the value in state is the planned value (on create and update) or the prior value (on refresh),
// not the value read back, so that a configuration that sets it applies and then plans with no changes. Import,
// which has no prior value, sets the schema default (null for an attribute without one).
type iqConnectionCloudIgnoredAttribute struct {
	name string
	// requiredSelfHosted marks an attribute that self-hosted Sonatype Nexus Repository requires. The schema leaves
	// it optional, so that the same configuration works on Sonatype Nexus Repository Cloud, and ModifyPlan requires it
	// outside Cloud mode.
	requiredSelfHosted bool
	// warning is the detail of the plan warning for a configured value other than the default.
	warning string
}

func (a iqConnectionCloudIgnoredAttribute) path() path.Path {
	return path.Root(a.name)
}

// iqConnectionCloudIgnoredWarning is the plan warning detail for an attribute that Sonatype Nexus Repository Cloud does
// not support.
func iqConnectionCloudIgnoredWarning(attributeName string) string {
	return fmt.Sprintf("%s is not supported on Sonatype Nexus Repository Cloud and is ignored. "+
		"Its value is kept in Terraform state, but has no effect on the IQ Server Connection.", attributeName)
}

// iqConnectionCloudIgnoredAttributes lists every attribute of sonatyperepo_system_iq_connection that the Sonatype Nexus
// Repository Cloud REST API cannot set.
var iqConnectionCloudIgnoredAttributes = []iqConnectionCloudIgnoredAttribute{
	{
		// Sonatype Nexus Repository Cloud reports the address of the IQ Server, but cannot set it
		name:               "url",
		requiredSelfHosted: true,
		warning: "url cannot be set on Sonatype Nexus Repository Cloud and is ignored. " +
			"Its value is kept in Terraform state, but has no effect on the IQ Server Connection.",
	},
	{name: "authentication_method", requiredSelfHosted: true, warning: iqConnectionCloudIgnoredWarning("authentication_method")},
	{name: "nexus_trust_store_enabled", requiredSelfHosted: true, warning: iqConnectionCloudIgnoredWarning("nexus_trust_store_enabled")},
	{name: "connection_timeout", warning: iqConnectionCloudIgnoredWarning("connection_timeout")},
	{name: "properties", warning: iqConnectionCloudIgnoredWarning("properties")},
	{name: "fail_open_mode_enabled", requiredSelfHosted: true, warning: iqConnectionCloudIgnoredWarning("fail_open_mode_enabled")},
}

// iqConnectionRequiredSelfHostedDetail is the detail of the error for a plan without attributeName outside
// Cloud mode.
func iqConnectionRequiredSelfHostedDetail(attributeName string) string {
	return fmt.Sprintf("The argument %q is required for self-hosted Sonatype Nexus Repository, but no definition was found. "+
		"It is optional only on Sonatype Nexus Repository Cloud, which ignores it.", attributeName)
}

// ModifyPlan checks the attributes that the schema leaves optional so that the same configuration works on
// self-hosted Sonatype Nexus Repository and on Sonatype Nexus Repository Cloud. Outside Cloud mode, the attributes that
// self-hosted Sonatype Nexus Repository requires must be set. In Cloud mode, a configured attribute that Cloud
// ignores gives a warning. It never changes the plan.
func (r *systemConfigIqConnectionResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	r.FailPlanIfNotSupportedOnCloud(iqConnectionTypeName, req, resp)

	// Destroy
	if req.Plan.Raw.IsNull() {
		return
	}

	if !r.IsCloud() {
		r.checkRequiredSelfHosted(ctx, req.Config, &resp.Diagnostics)
		return
	}

	s := r.schema(ctx)
	for _, a := range iqConnectionCloudIgnoredAttributes {
		var configured attr.Value
		if diags := req.Config.GetAttribute(ctx, a.path(), &configured); diags.HasError() || configured == nil ||
			configured.IsNull() || configured.IsUnknown() {
			continue
		}
		if defaultValue, ok := iqConnectionAttributeDefault(ctx, s, a.name); ok && configured.Equal(defaultValue) {
			continue
		}
		resp.Diagnostics.AddAttributeWarning(a.path(), IQ_CONNECTION_CLOUD_IGNORED_SUMMARY, a.warning)
	}
}

// checkRequiredSelfHosted adds an error to diags for every attribute that self-hosted Sonatype Nexus Repository
// requires and the configuration leaves out. It does nothing until the provider is configured, because Cloud
// mode is not known before then.
func (r *systemConfigIqConnectionResource) checkRequiredSelfHosted(ctx context.Context, config tfsdk.Config, diags *diag.Diagnostics) {
	if !r.IsConfigured() {
		return
	}
	for _, a := range iqConnectionCloudIgnoredAttributes {
		if !a.requiredSelfHosted {
			continue
		}
		var configured attr.Value
		if d := config.GetAttribute(ctx, a.path(), &configured); d.HasError() || configured == nil {
			continue
		}
		if configured.IsNull() {
			diags.AddAttributeError(a.path(), IQ_CONNECTION_REQUIRED_SUMMARY, iqConnectionRequiredSelfHostedDetail(a.name))
		}
	}
}

// restoreCloudIgnoredAttributes sets every attribute of state that Sonatype Nexus Repository Cloud cannot set to its value
// in prior: the prior state after a refresh. It does nothing outside Cloud mode.
func (r *systemConfigIqConnectionResource) restoreCloudIgnoredAttributes(ctx context.Context, prior tfsdk.State, state *tfsdk.State) diag.Diagnostics {
	var diags diag.Diagnostics
	if !r.IsCloud() {
		return diags
	}
	for _, a := range iqConnectionCloudIgnoredAttributes {
		var want attr.Value
		diags.Append(prior.GetAttribute(ctx, a.path(), &want)...)
		if diags.HasError() {
			return diags
		}
		diags.Append(state.SetAttribute(ctx, a.path(), want)...)
	}
	return diags
}

// setCloudIgnoredAttributeDefaults sets every attribute of an imported state that Sonatype Nexus Repository Cloud cannot
// set to its schema default, which is the value a configuration that leaves it out plans. An attribute without a
// default stays null. It does nothing outside Cloud mode.
func (r *systemConfigIqConnectionResource) setCloudIgnoredAttributeDefaults(ctx context.Context, state *tfsdk.State) diag.Diagnostics {
	var diags diag.Diagnostics
	if !r.IsCloud() {
		return diags
	}
	s := r.schema(ctx)
	for _, a := range iqConnectionCloudIgnoredAttributes {
		if defaultValue, ok := iqConnectionAttributeDefault(ctx, s, a.name); ok {
			diags.Append(state.SetAttribute(ctx, a.path(), defaultValue)...)
		}
	}
	return diags
}

// schema returns the schema of the resource.
func (r *systemConfigIqConnectionResource) schema(ctx context.Context) tfschema.Schema {
	resp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, resp)
	return resp.Schema
}

// iqConnectionAttributeDefault returns the default of the top-level attribute name of s, and false when it has
// none.
func iqConnectionAttributeDefault(ctx context.Context, s tfschema.Schema, name string) (attr.Value, bool) {
	switch a := s.Attributes[name].(type) {
	case tfschema.StringAttribute:
		if a.Default != nil {
			resp := &defaults.StringResponse{}
			a.Default.DefaultString(ctx, defaults.StringRequest{Path: path.Root(name)}, resp)
			return resp.PlanValue, !resp.Diagnostics.HasError()
		}
	case tfschema.BoolAttribute:
		if a.Default != nil {
			resp := &defaults.BoolResponse{}
			a.Default.DefaultBool(ctx, defaults.BoolRequest{Path: path.Root(name)}, resp)
			return resp.PlanValue, !resp.Diagnostics.HasError()
		}
	case tfschema.Int32Attribute:
		if a.Default != nil {
			resp := &defaults.Int32Response{}
			a.Default.DefaultInt32(ctx, defaults.Int32Request{Path: path.Root(name)}, resp)
			return resp.PlanValue, !resp.Diagnostics.HasError()
		}
	}
	return nil, false
}
