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
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	tfschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"terraform-provider-sonatyperepo/internal/provider/common"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

const (
	cloudIqTestPath = "/service/rest/v1/iq"
	// cloudIqTestReportedUrl is the IQ Server address that the fake Sonatype Nexus Repository Cloud server reports
	cloudIqTestReportedUrl = "https://firewall.example.com"
)

// cloudIqConnectionInputFields are the fields that the Sonatype Nexus Repository Cloud IQ Connection API takes on a write
// (MTIQTenantConnectionInput).
var cloudIqConnectionInputFields = []string{"enabled", "password", "showLink", "username"}

// cloudIqConnectionServer is a fake Sonatype Nexus Repository Cloud server for the IQ Connection API. It rejects a write
// with a field that the Cloud API does not take, and answers a read with what was last written, without the
// password, plus the fields that only a Cloud read returns: the IQ Server address, hasFirewall and
// licensedSolutions. A read therefore has none of authenticationType, useTrustStoreForUrl, timeoutSeconds,
// properties and failOpenModeEnabled.
type cloudIqConnectionServer struct {
	mu     sync.Mutex
	stored map[string]any
	writes []map[string]any
}

func newCloudIqConnectionServer(t *testing.T, stored map[string]any) (*cloudIqConnectionServer, common.Services) {
	t.Helper()
	fake := &cloudIqConnectionServer{stored: stored}
	server := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(server.Close)

	configuration := sonatyperepoCloud.NewConfiguration()
	configuration.Servers = sonatyperepoCloud.ServerConfigurations{{URL: server.URL + "/service/rest"}}
	return fake, common.NewServicesCloud(sonatyperepoCloud.NewAPIClient(configuration))
}

func (s *cloudIqConnectionServer) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodPut && r.URL.Path == cloudIqTestPath:
		body := map[string]any{}
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		for field := range body {
			if !slices.Contains(cloudIqConnectionInputFields, field) {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = fmt.Fprintf(w, `[{"id":"*","message":"unknown field %s"}]`, field)
				return
			}
		}
		s.stored = body
		s.writes = append(s.writes, body)
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodGet && r.URL.Path == cloudIqTestPath:
		response := maps.Clone(s.stored)
		delete(response, "password")
		response["url"] = cloudIqTestReportedUrl
		response["hasFirewall"] = true
		response["licensedSolutions"] = []map[string]string{{"id": "firewall", "url": cloudIqTestReportedUrl + "/firewall"}}
		raw, _ := json.Marshal(response)
		_, _ = w.Write(raw)
	case r.Method == http.MethodPost && r.URL.Path == cloudIqTestPath+"/disable":
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (s *cloudIqConnectionServer) lastWrite() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.writes) == 0 {
		return nil
	}
	return s.writes[len(s.writes)-1]
}

// iqConnectionTestResource returns the resource configured in or out of Cloud mode with services. An
// unconfigured resource has had no provider data.
func iqConnectionTestResource(cloud, configured bool, services common.Services) *systemConfigIqConnectionResource {
	r := &systemConfigIqConnectionResource{}
	if configured {
		r.Client = sonatyperepo.NewAPIClient(sonatyperepo.NewConfiguration())
		r.CloudMode = cloud
		r.Services = services
	}
	return r
}

func iqConnectionTestSchema(t *testing.T) tfschema.Schema {
	t.Helper()
	resp := &resource.SchemaResponse{}
	NewSystemConfigIqConnectionResource().Schema(context.Background(), resource.SchemaRequest{}, resp)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	return resp.Schema
}

// iqConnectionTestValue returns the resource object with every attribute null except those in values.
func iqConnectionTestValue(t *testing.T, s tfschema.Schema, values map[string]attr.Value) tftypes.Value {
	t.Helper()
	ctx := context.Background()
	objectType := s.Type().TerraformType(ctx).(tftypes.Object)
	nulls := map[string]tftypes.Value{}
	for name, attributeType := range objectType.AttributeTypes {
		nulls[name] = tftypes.NewValue(attributeType, nil)
	}
	plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(objectType, nulls)}
	for name, v := range values {
		require.False(t, plan.SetAttribute(ctx, path.Root(name), v).HasError(), "setting %s", name)
	}
	return plan.Raw
}

// iqConnectionTestPlan returns the plan for config as Terraform makes it against prior (nil to create): every
// attribute that config leaves out takes its schema default, and last_updated keeps its prior value when nothing
// else changes and is unknown otherwise.
func iqConnectionTestPlan(t *testing.T, s tfschema.Schema, config tftypes.Value, prior *tfsdk.State) tfsdk.Plan {
	t.Helper()
	ctx := context.Background()
	plan := tfsdk.Plan{Schema: s, Raw: config.Copy()}
	for name := range s.Attributes {
		var configured attr.Value
		require.False(t, plan.GetAttribute(ctx, path.Root(name), &configured).HasError())
		if defaultValue, ok := iqConnectionAttributeDefault(ctx, s, name); ok && configured.IsNull() {
			require.False(t, plan.SetAttribute(ctx, path.Root(name), defaultValue).HasError())
		}
	}

	lastUpdated := types.StringUnknown()
	if prior != nil {
		var priorLastUpdated types.String
		require.False(t, prior.GetAttribute(ctx, path.Root("last_updated"), &priorLastUpdated).HasError())
		require.False(t, plan.SetAttribute(ctx, path.Root("last_updated"), priorLastUpdated).HasError())
		if plan.Raw.Equal(prior.Raw) {
			return plan
		}
	}
	require.False(t, plan.SetAttribute(ctx, path.Root("last_updated"), lastUpdated).HasError())
	return plan
}

// iqConnectionDifferences lists every attribute, other than those in ignore, that is known in want but has
// another value in got.
func iqConnectionDifferences(t *testing.T, want, got tftypes.Value, ignore ...string) []string {
	t.Helper()
	var wantAttributes, gotAttributes map[string]tftypes.Value
	require.NoError(t, want.As(&wantAttributes))
	require.NoError(t, got.As(&gotAttributes))
	var differences []string
	for name, w := range wantAttributes {
		if slices.Contains(ignore, name) || !w.IsKnown() || w.Equal(gotAttributes[name]) {
			continue
		}
		differences = append(differences, fmt.Sprintf("%s: want %s, got %s", name, w, gotAttributes[name]))
	}
	sort.Strings(differences)
	return differences
}

// warningAttributes returns the attribute names of the warnings in diags.
func warningAttributes(t *testing.T, diags diag.Diagnostics) []string {
	t.Helper()
	var names []string
	for _, d := range diags.Warnings() {
		assert.Equal(t, IQ_CONNECTION_CLOUD_IGNORED_SUMMARY, d.Summary())
		withPath, ok := d.(diag.DiagnosticWithPath)
		require.True(t, ok, "warning %q has no attribute path", d.Summary())
		names = append(names, withPath.Path().String())
	}
	sort.Strings(names)
	return names
}

func iqConnectionModifyPlan(t *testing.T, r *systemConfigIqConnectionResource, config tftypes.Value, plan tfsdk.Plan, state tfsdk.State) diag.Diagnostics {
	t.Helper()
	req := resource.ModifyPlanRequest{Config: tfsdk.Config{Schema: plan.Schema, Raw: config}, Plan: plan, State: state}
	resp := &resource.ModifyPlanResponse{Plan: plan}
	r.ModifyPlan(context.Background(), req, resp)
	assert.True(t, resp.Plan.Raw.Equal(plan.Raw), "ModifyPlan must not change the plan")
	return resp.Diagnostics
}

// cloudAppliedValues sets every attribute that Sonatype Nexus Repository Cloud applies.
var cloudAppliedValues = map[string]attr.Value{
	"enabled":             types.BoolValue(true),
	"username":            types.StringValue("example-user"),
	"password":            types.StringValue("example-password"),
	"show_iq_server_link": types.BoolValue(true),
}

func withCloudApplied(values map[string]attr.Value) map[string]attr.Value {
	all := maps.Clone(cloudAppliedValues)
	maps.Copy(all, values)
	return all
}

// TestIqConnectionOnCloudNoDrift creates, reads, plans, updates and imports the IQ Connection in Cloud mode, against
// a fake Sonatype Nexus Repository Cloud server that only takes and returns the fields of the Cloud IQ Connection API. State
// after apply must equal the plan, a read must not change it, and planning the same configuration again must show
// no changes, whether or not the configuration sets the attributes that Cloud ignores. An import leaves those
// attributes null (or at their schema default), so a configuration without them plans no changes after import.
func TestIqConnectionOnCloudNoDrift(t *testing.T) {
	ctx := context.Background()
	s := iqConnectionTestSchema(t)

	tests := []struct {
		name   string
		values map[string]attr.Value
		// wantWarnings lists the attributes whose configured value Cloud ignores
		wantWarnings []string
	}{
		{
			name:   "only the attributes Cloud applies",
			values: cloudAppliedValues,
		},
		{
			name: "self-hosted configuration",
			values: withCloudApplied(map[string]attr.Value{
				"url":                       types.StringValue("https://iq.example.com"),
				"authentication_method":     types.StringValue(common.IQ_AUTHENTICATON_TYPE_PKI),
				"nexus_trust_store_enabled": types.BoolValue(true),
				"connection_timeout":        types.Int32Value(60),
				"properties":                types.StringValue("key1=value1&key2=value2"),
				"fail_open_mode_enabled":    types.BoolValue(true),
			}),
			wantWarnings: []string{
				"authentication_method", "connection_timeout", "fail_open_mode_enabled", "nexus_trust_store_enabled", "properties", "url",
			},
		},
		{
			name: "self-hosted configuration with the defaults",
			values: withCloudApplied(map[string]attr.Value{
				"url":                       types.StringValue("https://iq.example.com"),
				"authentication_method":     types.StringValue(common.IQ_AUTHENTICATON_TYPE_USER),
				"nexus_trust_store_enabled": types.BoolValue(false),
				"connection_timeout":        types.Int32Value(common.IQ_DEFAULT_CONNECTION_TIMEOUT_SECONDS),
				"properties":                types.StringValue(""),
				"fail_open_mode_enabled":    types.BoolValue(false),
			}),
			wantWarnings: []string{"authentication_method", "fail_open_mode_enabled", "nexus_trust_store_enabled", "url"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake, services := newCloudIqConnectionServer(t, map[string]any{"enabled": false, "showLink": false})
			r := iqConnectionTestResource(true, true, services)
			config := iqConnectionTestValue(t, s, tc.values)
			noState := tfsdk.State{Schema: s, Raw: tftypes.NewValue(config.Type(), nil)}

			// Plan
			plan := iqConnectionTestPlan(t, s, config, nil)
			diags := iqConnectionModifyPlan(t, r, config, plan, noState)
			require.False(t, diags.HasError(), "%v", diags)
			assert.Equal(t, tc.wantWarnings, warningAttributes(t, diags))

			// Create
			createResp := &resource.CreateResponse{State: tfsdk.State{Schema: s, Raw: plan.Raw.Copy()}}
			r.Create(ctx, resource.CreateRequest{Config: tfsdk.Config{Schema: s, Raw: config}, Plan: plan}, createResp)
			require.False(t, createResp.Diagnostics.HasError(), "%v", createResp.Diagnostics)
			assert.Empty(t, iqConnectionDifferences(t, plan.Raw, createResp.State.Raw), "state after create must match the plan")
			assert.Equal(t, map[string]any{
				"enabled":  true,
				"username": "example-user",
				"password": "example-password",
				"showLink": true,
			}, fake.lastWrite(), "only the fields the Cloud API takes are sent")

			// Read
			readResp := &resource.ReadResponse{State: createResp.State}
			r.Read(ctx, resource.ReadRequest{State: createResp.State}, readResp)
			require.False(t, readResp.Diagnostics.HasError(), "%v", readResp.Diagnostics)
			assert.Empty(t, iqConnectionDifferences(t, createResp.State.Raw, readResp.State.Raw), "a read must not change state")

			// Plan the same configuration again: no changes
			replan := iqConnectionTestPlan(t, s, config, &readResp.State)
			assert.Empty(t, iqConnectionDifferences(t, replan.Raw, readResp.State.Raw), "the same configuration must plan no changes")
			assert.True(t, replan.Raw.Equal(readResp.State.Raw), "the same configuration must plan no changes")
			diags = iqConnectionModifyPlan(t, r, config, replan, readResp.State)
			require.False(t, diags.HasError(), "%v", diags)

			// Update
			updatedValues := maps.Clone(tc.values)
			updatedValues["show_iq_server_link"] = types.BoolValue(false)
			updatedConfig := iqConnectionTestValue(t, s, updatedValues)
			updatePlan := iqConnectionTestPlan(t, s, updatedConfig, &readResp.State)
			updateResp := &resource.UpdateResponse{State: readResp.State}
			r.Update(ctx, resource.UpdateRequest{Config: tfsdk.Config{Schema: s, Raw: updatedConfig}, Plan: updatePlan, State: readResp.State}, updateResp)
			require.False(t, updateResp.Diagnostics.HasError(), "%v", updateResp.Diagnostics)
			assert.Empty(t, iqConnectionDifferences(t, updatePlan.Raw, updateResp.State.Raw), "state after update must match the plan")

			rereadResp := &resource.ReadResponse{State: updateResp.State}
			r.Read(ctx, resource.ReadRequest{State: updateResp.State}, rereadResp)
			require.False(t, rereadResp.Diagnostics.HasError(), "%v", rereadResp.Diagnostics)
			assert.Empty(t, iqConnectionDifferences(t, updateResp.State.Raw, rereadResp.State.Raw), "a read after update must not change state")

			// Import, then the Read that follows it
			importResp := &resource.ImportStateResponse{State: noState}
			r.ImportState(ctx, resource.ImportStateRequest{ID: "system-iq-config"}, importResp)
			require.False(t, importResp.Diagnostics.HasError(), "%v", importResp.Diagnostics)
			importReadResp := &resource.ReadResponse{State: importResp.State}
			r.Read(ctx, resource.ReadRequest{State: importResp.State}, importReadResp)
			require.False(t, importReadResp.Diagnostics.HasError(), "%v", importReadResp.Diagnostics)

			for _, a := range iqConnectionCloudIgnoredAttributes {
				var imported attr.Value
				require.False(t, importReadResp.State.GetAttribute(ctx, a.path(), &imported).HasError())
				if defaultValue, ok := iqConnectionAttributeDefault(ctx, s, a.name); ok {
					assert.True(t, defaultValue.Equal(imported), "%s: imported %s, want the default %s", a.name, imported, defaultValue)
				} else {
					assert.True(t, imported.IsNull(), "%s: imported %s, want null", a.name, imported)
				}
			}
			var enabled, showLink types.Bool
			var username types.String
			require.False(t, importReadResp.State.GetAttribute(ctx, path.Root("enabled"), &enabled).HasError())
			require.False(t, importReadResp.State.GetAttribute(ctx, path.Root("show_iq_server_link"), &showLink).HasError())
			require.False(t, importReadResp.State.GetAttribute(ctx, path.Root("username"), &username).HasError())
			assert.True(t, enabled.ValueBool(), "an import reads enabled")
			assert.False(t, showLink.ValueBool(), "an import reads show_iq_server_link")
			assert.Equal(t, "example-user", username.ValueString(), "an import reads username")

			// After import, the updated configuration plans a change only for the ignored attributes it sets to
			// something other than null or their default. The password is never read back, on Cloud or
			// self-hosted.
			importPlan := iqConnectionTestPlan(t, s, updatedConfig, &importReadResp.State)
			var changed []string
			for _, difference := range iqConnectionDifferences(t, importPlan.Raw, importReadResp.State.Raw, "password") {
				name, _, _ := strings.Cut(difference, ":")
				changed = append(changed, name)
			}
			assert.Equal(t, tc.wantWarnings, changed, "after import, the configuration must plan no changes to other attributes")
		})
	}
}

// TestIqConnectionModifyPlan checks, in and out of Cloud mode, the error for an attribute that self-hosted
// Sonatype Nexus Repository requires and the warning for a configured attribute that Sonatype Nexus Repository Cloud
// ignores.
func TestIqConnectionModifyPlan(t *testing.T) {
	selfHosted := withCloudApplied(map[string]attr.Value{
		"url":                       types.StringValue("https://iq.example.com"),
		"authentication_method":     types.StringValue(common.IQ_AUTHENTICATON_TYPE_USER),
		"nexus_trust_store_enabled": types.BoolValue(false),
		"fail_open_mode_enabled":    types.BoolValue(false),
	})
	without := func(values map[string]attr.Value, name string) map[string]attr.Value {
		v := maps.Clone(values)
		delete(v, name)
		return v
	}
	tests := []struct {
		name         string
		cloud        bool
		unconfigured bool
		destroy      bool
		values       map[string]attr.Value
		wantErrors   []string
		wantWarnings []string
	}{
		{name: "self-hosted with every attribute it requires", values: selfHosted},
		{name: "self-hosted without url", values: without(selfHosted, "url"), wantErrors: []string{"url"}},
		{name: "self-hosted without authentication_method", values: without(selfHosted, "authentication_method"), wantErrors: []string{"authentication_method"}},
		{name: "self-hosted without nexus_trust_store_enabled", values: without(selfHosted, "nexus_trust_store_enabled"), wantErrors: []string{"nexus_trust_store_enabled"}},
		{name: "self-hosted without fail_open_mode_enabled", values: without(selfHosted, "fail_open_mode_enabled"), wantErrors: []string{"fail_open_mode_enabled"}},
		{
			name:       "self-hosted with only the attributes Cloud applies",
			values:     cloudAppliedValues,
			wantErrors: []string{"authentication_method", "fail_open_mode_enabled", "nexus_trust_store_enabled", "url"},
		},
		{name: "self-hosted with unknown url", values: withValue(selfHosted, "url", types.StringUnknown())},
		{name: "self-hosted with connection_timeout and properties", values: withValue(withValue(selfHosted, "connection_timeout", types.Int32Value(60)), "properties", types.StringValue("a=b"))},
		{name: "self-hosted destroy", values: cloudAppliedValues, destroy: true},
		{name: "provider not configured", unconfigured: true, values: cloudAppliedValues},
		{name: "cloud with only the attributes Cloud applies", cloud: true, values: cloudAppliedValues},
		{name: "cloud with url", cloud: true, values: withValue(cloudAppliedValues, "url", types.StringValue("https://iq.example.com")), wantWarnings: []string{"url"}},
		{name: "cloud with unknown url", cloud: true, values: withValue(cloudAppliedValues, "url", types.StringUnknown())},
		{
			name:         "cloud with authentication_method",
			cloud:        true,
			values:       withValue(cloudAppliedValues, "authentication_method", types.StringValue(common.IQ_AUTHENTICATON_TYPE_USER)),
			wantWarnings: []string{"authentication_method"},
		},
		{name: "cloud with nexus_trust_store_enabled false", cloud: true, values: withValue(cloudAppliedValues, "nexus_trust_store_enabled", types.BoolValue(false)), wantWarnings: []string{"nexus_trust_store_enabled"}},
		{name: "cloud with fail_open_mode_enabled", cloud: true, values: withValue(cloudAppliedValues, "fail_open_mode_enabled", types.BoolValue(true)), wantWarnings: []string{"fail_open_mode_enabled"}},
		{name: "cloud with connection_timeout other than the default", cloud: true, values: withValue(cloudAppliedValues, "connection_timeout", types.Int32Value(60)), wantWarnings: []string{"connection_timeout"}},
		{name: "cloud with connection_timeout set to the default", cloud: true, values: withValue(cloudAppliedValues, "connection_timeout", types.Int32Value(common.IQ_DEFAULT_CONNECTION_TIMEOUT_SECONDS))},
		{name: "cloud with properties", cloud: true, values: withValue(cloudAppliedValues, "properties", types.StringValue("a=b")), wantWarnings: []string{"properties"}},
		{name: "cloud with properties set to the default", cloud: true, values: withValue(cloudAppliedValues, "properties", types.StringValue(""))},
		{name: "cloud with the self-hosted configuration", cloud: true, values: selfHosted, wantWarnings: []string{"authentication_method", "fail_open_mode_enabled", "nexus_trust_store_enabled", "url"}},
		{name: "cloud destroy", cloud: true, values: selfHosted, destroy: true},
	}

	s := iqConnectionTestSchema(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := iqConnectionTestResource(tc.cloud, !tc.unconfigured, common.Services{})
			config := iqConnectionTestValue(t, s, tc.values)
			plan := iqConnectionTestPlan(t, s, config, nil)
			if tc.destroy {
				config = tftypes.NewValue(config.Type(), nil)
				plan.Raw = tftypes.NewValue(config.Type(), nil)
			}

			diags := iqConnectionModifyPlan(t, r, config, plan, tfsdk.State{Schema: s, Raw: tftypes.NewValue(config.Type(), nil)})

			var errorAttributes []string
			for _, d := range diags.Errors() {
				assert.Equal(t, IQ_CONNECTION_REQUIRED_SUMMARY, d.Summary())
				withPath, ok := d.(diag.DiagnosticWithPath)
				require.True(t, ok, "error %q has no attribute path", d.Summary())
				name := withPath.Path().String()
				assert.Equal(t, iqConnectionRequiredSelfHostedDetail(name), d.Detail())
				assert.Contains(t, d.Detail(), fmt.Sprintf("The argument %q is required for self-hosted Sonatype Nexus Repository", name))
				errorAttributes = append(errorAttributes, name)
			}
			sort.Strings(errorAttributes)
			assert.Equal(t, tc.wantErrors, errorAttributes, "%v", diags)

			assert.Equal(t, tc.wantWarnings, warningAttributes(t, diags), "%v", diags)
			for _, d := range diags.Warnings() {
				assert.Contains(t, d.Detail(), "on Sonatype Nexus Repository Cloud and is ignored")
			}
		})
	}
}

// TestIqConnectionSchemaCloudIgnoredAttributes checks that the attributes Sonatype Nexus Repository Cloud ignores are
// optional and say so in their description, that the attributes Cloud applies stay required, and that every
// attribute is one or the other.
func TestIqConnectionSchemaCloudIgnoredAttributes(t *testing.T) {
	s := iqConnectionTestSchema(t)
	assert.Contains(t, s.Description, "On Sonatype Nexus Repository Cloud, only `enabled`, `username`, `password` and `show_iq_server_link` are applied")

	classified := []string{"last_updated"}
	for _, a := range iqConnectionCloudIgnoredAttributes {
		t.Run(a.name, func(t *testing.T) {
			attribute, ok := s.Attributes[a.name]
			require.True(t, ok, "the schema has no attribute %s", a.name)
			assert.True(t, attribute.IsOptional(), "an attribute Cloud ignores must be optional")
			assert.False(t, attribute.IsRequired(), "an attribute Cloud ignores must not be required")
			assert.True(t, strings.HasSuffix(attribute.GetMarkdownDescription(), " "+IQ_CONNECTION_CLOUD_IGNORED_DESCRIPTION), "description %q", attribute.GetMarkdownDescription())
			assert.Equal(t, a.requiredSelfHosted, strings.Contains(attribute.GetMarkdownDescription(), IQ_CONNECTION_REQUIRED_SELF_HOSTED_DESCRIPTION), "description %q", attribute.GetMarkdownDescription())
			assert.NotEmpty(t, a.warning)
		})
		classified = append(classified, a.name)
	}
	for name := range cloudAppliedValues {
		t.Run(name, func(t *testing.T) {
			attribute, ok := s.Attributes[name]
			require.True(t, ok, "the schema has no attribute %s", name)
			assert.True(t, attribute.IsRequired(), "an attribute Cloud applies stays required")
			assert.NotContains(t, attribute.GetMarkdownDescription(), "Nexus Repository Cloud")
		})
		classified = append(classified, name)
	}
	assert.ElementsMatch(t, slices.Collect(maps.Keys(s.Attributes)), classified,
		"every attribute must be one that Cloud applies or one in iqConnectionCloudIgnoredAttributes")
}

// fakeSelfHostedIqConfigurationService is the IQ Connection part of a self-hosted ConfigurationService. A read
// returns iq, and a write stores the body it is given.
type fakeSelfHostedIqConfigurationService struct {
	common.ConfigurationService
	iq sonatyperepo.IqConnectionXo
}

func (f *fakeSelfHostedIqConfigurationService) GetIqConnectionConfiguration(_ context.Context) (*sonatyperepo.IqConnectionXo, *http.Response, error) {
	iq := f.iq
	return &iq, &http.Response{StatusCode: http.StatusOK}, nil
}

func (f *fakeSelfHostedIqConfigurationService) UpdateIqConnectionConfiguration(_ context.Context, body sonatyperepo.IqConnectionXo) (*sonatyperepo.IqConnectionXo, *http.Response, error) {
	f.iq = body
	return &body, &http.Response{StatusCode: http.StatusNoContent}, nil
}

// TestIqConnectionSelfHostedUnchanged checks that outside Cloud mode a read still takes every attribute from the
// API, so that a change made outside Terraform shows as drift, and that an import sets nothing but last_updated
// before that read.
func TestIqConnectionSelfHostedUnchanged(t *testing.T) {
	ctx := context.Background()
	s := iqConnectionTestSchema(t)
	prior := iqConnectionTestValue(t, s, withCloudApplied(map[string]attr.Value{
		"url":                       types.StringValue("https://iq.example.com"),
		"authentication_method":     types.StringValue(common.IQ_AUTHENTICATON_TYPE_USER),
		"nexus_trust_store_enabled": types.BoolValue(false),
		"connection_timeout":        types.Int32Value(common.IQ_DEFAULT_CONNECTION_TIMEOUT_SECONDS),
		"properties":                types.StringValue(""),
		"fail_open_mode_enabled":    types.BoolValue(false),
		"last_updated":              types.StringValue("Saturday, 05-Dec-26 10:00:00 UTC"),
	}))
	changedOutsideTerraform := sonatyperepo.IqConnectionXo{
		AuthenticationType:  common.IQ_AUTHENTICATON_TYPE_PKI,
		Enabled:             common.NewTrue(),
		FailOpenModeEnabled: common.NewTrue(),
		Properties:          common.StringPointer("key1=value1\n"),
		ShowLink:            common.NewFalse(),
		TimeoutSeconds:      sonatyperepo.PtrInt32(60),
		Url:                 common.StringPointer("https://other-iq.example.com"),
		UseTrustStoreForUrl: common.NewTrue(),
		Username:            common.StringPointer("other-user"),
	}
	readBack := map[string]attr.Value{
		"url":                       types.StringValue("https://other-iq.example.com"),
		"authentication_method":     types.StringValue(common.IQ_AUTHENTICATON_TYPE_PKI),
		"nexus_trust_store_enabled": types.BoolValue(true),
		"connection_timeout":        types.Int32Value(60),
		"properties":                types.StringValue("key1=value1"),
		"fail_open_mode_enabled":    types.BoolValue(true),
		"username":                  types.StringValue("other-user"),
		"show_iq_server_link":       types.BoolValue(false),
		"enabled":                   types.BoolValue(true),
	}
	withoutTimeout := changedOutsideTerraform
	withoutTimeout.TimeoutSeconds = nil

	tests := []struct {
		name     string
		api      sonatyperepo.IqConnectionXo
		prior    tftypes.Value
		imported bool
		want     map[string]attr.Value
	}{
		{name: "read", api: changedOutsideTerraform, prior: prior, want: readBack},
		{
			name:  "read from an NXRM version without timeoutSeconds keeps the prior timeout",
			api:   withoutTimeout,
			prior: prior,
			want:  withValue(readBack, "connection_timeout", types.Int32Value(common.IQ_DEFAULT_CONNECTION_TIMEOUT_SECONDS)),
		},
		{name: "import", api: changedOutsideTerraform, imported: true, want: readBack},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service := &fakeSelfHostedIqConfigurationService{iq: tc.api}
			r := iqConnectionTestResource(false, true, common.Services{Configuration: service})

			state := tfsdk.State{Schema: s, Raw: tc.prior}
			if tc.imported {
				importResp := &resource.ImportStateResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), nil)}}
				r.ImportState(ctx, resource.ImportStateRequest{ID: "system-iq-config"}, importResp)
				require.False(t, importResp.Diagnostics.HasError(), "%v", importResp.Diagnostics)
				for _, a := range iqConnectionCloudIgnoredAttributes {
					var imported attr.Value
					require.False(t, importResp.State.GetAttribute(ctx, a.path(), &imported).HasError())
					assert.True(t, imported.IsNull(), "outside Cloud mode an import sets no default for %s", a.name)
				}
				state = importResp.State
			}

			readResp := &resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, readResp)
			require.False(t, readResp.Diagnostics.HasError(), "%v", readResp.Diagnostics)

			for name, want := range tc.want {
				var got attr.Value
				require.False(t, readResp.State.GetAttribute(ctx, path.Root(name), &got).HasError())
				assert.True(t, want.Equal(got), "%s: read %s, want %s", name, got, want)
			}
		})
	}
}

// withValue returns a copy of values with name set to value.
func withValue(values map[string]attr.Value, name string, value attr.Value) map[string]attr.Value {
	v := maps.Clone(values)
	v[name] = value
	return v
}
