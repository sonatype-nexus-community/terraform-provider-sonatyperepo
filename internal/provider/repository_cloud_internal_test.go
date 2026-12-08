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

package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"

	"terraform-provider-sonatyperepo/internal/provider/common"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	tfschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const cloudTestRepositoryName = "cloud-test"

// cloudRepositoryServer is a fake Sonatype Nexus Repository Cloud server for one repository resource. It keeps the body
// of every create and update request, and answers a read of the repository with the body last written. A read
// therefore has exactly the fields the provider sent through the Sonatype Nexus Repository Cloud API client, and none of
// the fields that client has no place for.
type cloudRepositoryServer struct {
	mu       sync.Mutex
	format   string
	repoType string
	url      string
	stored   map[string]map[string]any
}

func newCloudRepositoryServer(t *testing.T, format, repoType string) (*cloudRepositoryServer, *sonatyperepoCloud.APIClient) {
	t.Helper()
	fake := &cloudRepositoryServer{format: format, repoType: repoType, stored: map[string]map[string]any{}}
	server := httptest.NewServer(http.HandlerFunc(fake.serve))
	t.Cleanup(server.Close)
	fake.url = server.URL

	configuration := sonatyperepoCloud.NewConfiguration()
	configuration.Servers = sonatyperepoCloud.ServerConfigurations{{URL: server.URL + "/service/rest"}}
	return fake, sonatyperepoCloud.NewAPIClient(configuration)
}

func (s *cloudRepositoryServer) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	key := strings.TrimPrefix(r.URL.Path, "/service/rest/")
	switch r.Method {
	case http.MethodPost, http.MethodPut:
		body := map[string]any{}
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if r.Method == http.MethodPost {
			key = key + "/" + fmt.Sprint(body["name"])
		}
		s.stored[key] = body
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
		} else {
			w.WriteHeader(http.StatusNoContent)
		}
	case http.MethodGet:
		body, ok := s.stored[key]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		response := map[string]any{}
		for k, v := range body {
			response[k] = v
		}
		response["format"] = s.format
		response["type"] = s.repoType
		response["url"] = s.url + "/repository/" + fmt.Sprint(body["name"])
		raw, _ := json.Marshal(response)
		_, _ = w.Write(raw)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// repositoryFormatAndType returns the format (as the Cloud API names it in a response) and type of the
// repository resource typeName, given without the provider prefix.
func repositoryFormatAndType(typeName string) (string, string) {
	name := strings.TrimPrefix(typeName, "repository_")
	i := strings.LastIndex(name, "_")
	format, repoType := name[:i], name[i+1:]
	// Deprecated resource names
	switch format {
	case "maven":
		format = "maven2"
	case "ruby_gems":
		format = "rubygems"
	}
	return format, repoType
}

// attributeHasDefault reports whether a schema attribute has a default value.
func attributeHasDefault(a tfschema.Attribute) bool {
	switch a := a.(type) {
	case tfschema.StringAttribute:
		return a.Default != nil
	case tfschema.BoolAttribute:
		return a.Default != nil
	case tfschema.Int64Attribute:
		return a.Default != nil
	case tfschema.Int32Attribute:
		return a.Default != nil
	case tfschema.ListAttribute:
		return a.Default != nil
	case tfschema.SetAttribute:
		return a.Default != nil
	case tfschema.SingleNestedAttribute:
		return a.Default != nil
	}
	return false
}

// attributeDefaultValue returns the default value of a string or bool schema attribute, and false when it has none.
func attributeDefaultValue(ctx context.Context, a any) (attr.Value, bool) {
	switch a := a.(type) {
	case tfschema.StringAttribute:
		if a.Default != nil {
			resp := &defaults.StringResponse{}
			a.Default.DefaultString(ctx, defaults.StringRequest{}, resp)
			return resp.PlanValue, true
		}
	case tfschema.BoolAttribute:
		if a.Default != nil {
			resp := &defaults.BoolResponse{}
			a.Default.DefaultBool(ctx, defaults.BoolRequest{}, resp)
			return resp.PlanValue, true
		}
	}
	return nil, false
}

// cloudTestValues returns the configuration and planned value of a configuration that sets attribute a to a
// non-default value, as Terraform would plan creating it. An attribute the configuration cannot set, or that is
// computed when not set and has no default, is left out: null in the configuration and unknown in the plan.
func cloudTestValues(t *testing.T, p path.Path, a tfschema.Attribute, overrides map[string]tftypes.Value) (tftypes.Value, tftypes.Value) {
	t.Helper()
	ctx := context.Background()
	typ := a.GetType().TerraformType(ctx)

	if v, ok := overrides[p.String()]; ok {
		return v, v
	}
	computedOnly := a.IsComputed() && !a.IsOptional() && !a.IsRequired()
	if computedOnly || (a.IsOptional() && a.IsComputed() && !attributeHasDefault(a)) {
		return tftypes.NewValue(typ, nil), tftypes.NewValue(typ, tftypes.UnknownValue)
	}

	switch a := a.(type) {
	case tfschema.SingleNestedAttribute:
		configValues := map[string]tftypes.Value{}
		planValues := map[string]tftypes.Value{}
		for name, child := range a.Attributes {
			configValues[name], planValues[name] = cloudTestValues(t, p.AtName(name), child, overrides)
		}
		return tftypes.NewValue(typ, configValues), tftypes.NewValue(typ, planValues)
	}

	var v tftypes.Value
	switch {
	case typ.Is(tftypes.String):
		v = tftypes.NewValue(typ, "value-"+strings.ReplaceAll(p.String(), ".", "-"))
	case typ.Is(tftypes.Bool):
		v = tftypes.NewValue(typ, true)
	case typ.Is(tftypes.Number):
		v = tftypes.NewValue(typ, big.NewFloat(7))
	case typ.Is(tftypes.List{ElementType: tftypes.String}), typ.Is(tftypes.Set{ElementType: tftypes.String}):
		v = tftypes.NewValue(typ, []tftypes.Value{tftypes.NewValue(tftypes.String, "value-"+strings.ReplaceAll(p.String(), ".", "-"))})
	default:
		t.Fatalf("%s: no test value for attribute type %s", p, typ)
	}
	return v, v
}

// knownDifferences lists every attribute that is known in want but has another value in got.
func knownDifferences(p string, want, got tftypes.Value) []string {
	if !want.IsKnown() {
		return nil
	}
	if _, ok := want.Type().(tftypes.Object); ok && !want.IsNull() && !got.IsNull() && got.IsKnown() {
		var wantAttributes, gotAttributes map[string]tftypes.Value
		_ = want.As(&wantAttributes)
		_ = got.As(&gotAttributes)
		var differences []string
		for name, w := range wantAttributes {
			childPath := name
			if p != "" {
				childPath = p + "." + name
			}
			differences = append(differences, knownDifferences(childPath, w, gotAttributes[name])...)
		}
		sort.Strings(differences)
		return differences
	}
	if !want.IsFullyKnown() || want.Equal(got) {
		return nil
	}
	return []string{fmt.Sprintf("%s: want %s, got %s", p, want, got)}
}

// authenticationTypes are the variants of http_client.authentication.type, each of which sends other fields.
var authenticationTypes = []string{common.HTTP_AUTH_TYPE_USERNAME, common.HTTP_AUTH_TYPE_NTLM, common.HTTP_AUTH_TYPE_BEARER_TOKEN}

// authenticationOverrides sets http_client.authentication.type to authenticationType, and leaves out the
// authentication attributes that type does not use.
func authenticationOverrides(authenticationType string) map[string]tftypes.Value {
	null := tftypes.NewValue(tftypes.String, nil)
	overrides := map[string]tftypes.Value{
		"http_client.authentication.type": tftypes.NewValue(tftypes.String, authenticationType),
	}
	unused := map[string][]string{
		common.HTTP_AUTH_TYPE_USERNAME:     {"ntlm_host", "ntlm_domain", "bearer_token"},
		common.HTTP_AUTH_TYPE_NTLM:         {"bearer_token"},
		common.HTTP_AUTH_TYPE_BEARER_TOKEN: {"username", "password", "ntlm_host", "ntlm_domain"},
	}
	for _, name := range unused[authenticationType] {
		overrides["http_client.authentication."+name] = null
	}
	return overrides
}

// cloudIgnoredAttributes returns the attributes of the repository resource r that Sonatype Nexus Repository Cloud does
// not return.
func cloudIgnoredAttributes(t *testing.T, r resource.Resource) []path.Path {
	t.Helper()
	withIgnored, ok := r.(interface{ CloudIgnoredAttributes() []path.Path })
	require.True(t, ok, "%T does not list the attributes Sonatype Nexus Repository Cloud ignores", r)
	return withIgnored.CloudIgnoredAttributes()
}

// TestRepositoryCloudIgnoredAttributesExist fails for an attribute that the list of attributes Nexus Repository
// Cloud ignores (internal/provider/repository/repository_cloud.go) gives a repository resource without it.
func TestRepositoryCloudIgnoredAttributesExist(t *testing.T) {
	ctx := context.Background()
	for typeName, r := range registeredResources(t) {
		if !strings.HasPrefix(typeName, "repository_") {
			continue
		}
		t.Run(typeName, func(t *testing.T) {
			schemaResp := &resource.SchemaResponse{}
			r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
			ignored := cloudIgnoredAttributes(t, r)
			assert.Contains(t, ignored, path.Root("storage").AtName("blob_store_name"))
			for _, p := range ignored {
				_, diags := schemaResp.Schema.AttributeAtPath(ctx, p)
				assert.False(t, diags.HasError(), "%s has no attribute %s", typeName, p)
			}
		})
	}
}

// TestRepositoryResourcesOnCloud creates, reads, updates and imports every repository resource in Cloud mode,
// against a fake Sonatype Nexus Repository Cloud server that answers each read with what the provider last wrote. Every
// attribute is set to a value other than its default, with and without storage.blob_store_name. State after
// apply must equal the plan, and a read must not change it, so the same configuration applies with no "Provider
// produced inconsistent result after apply" and plans with no changes afterwards. An import leaves
// blob_store_name null, and sets every other attribute that Cloud does not return to its default.
func TestRepositoryResourcesOnCloud(t *testing.T) {
	ctx := context.Background()
	for typeName, r := range registeredResources(t) {
		if !strings.HasPrefix(typeName, "repository_") {
			continue
		}
		schemaResp := &resource.SchemaResponse{}
		r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
		s := schemaResp.Schema

		var variants []string
		authenticationVariants := []string{""}
		if _, diags := s.AttributeAtPath(ctx, path.Root("http_client").AtName("authentication")); !diags.HasError() {
			authenticationVariants = authenticationTypes
		}
		for _, authenticationVariant := range authenticationVariants {
			variants = append(variants, authenticationVariant+"/blob_store_name", authenticationVariant+"/no_blob_store_name")
		}

		for _, variant := range variants {
			t.Run(typeName+"/"+strings.TrimPrefix(variant, "/"), func(t *testing.T) {
				variant, blobStoreVariant, _ := strings.Cut(variant, "/")
				format, repoType := repositoryFormatAndType(typeName)
				_, client := newCloudRepositoryServer(t, format, repoType)
				configurable := r.(resource.ResourceWithConfigure)
				configureResp := &resource.ConfigureResponse{}
				configurable.Configure(ctx, resource.ConfigureRequest{ProviderData: common.SonatypeDataSourceData{
					CloudMode:   true,
					NodeCount:   1,
					NxrmVersion: common.CloudModeVersion(),
					Services:    common.NewServicesCloud(client),
				}}, configureResp)
				require.False(t, configureResp.Diagnostics.HasError(), "%v", configureResp.Diagnostics)

				overrides := authenticationOverrides(variant)
				overrides["name"] = tftypes.NewValue(tftypes.String, cloudTestRepositoryName)
				// Quarantine and PCCS cannot both be on (see validateFirewallQuarantineAndPccs)
				overrides["repository_firewall.pccs_enabled"] = tftypes.NewValue(tftypes.Bool, false)
				if blobStoreVariant == "no_blob_store_name" {
					overrides["storage.blob_store_name"] = tftypes.NewValue(tftypes.String, nil)
				}
				objectType := s.Type().TerraformType(ctx).(tftypes.Object)
				configValues := map[string]tftypes.Value{}
				planValues := map[string]tftypes.Value{}
				for name, a := range s.Attributes {
					configValues[name], planValues[name] = cloudTestValues(t, path.Root(name), a, overrides)
				}
				config := tfsdk.Config{Schema: s, Raw: tftypes.NewValue(objectType, configValues)}
				plan := tfsdk.Plan{Schema: s, Raw: tftypes.NewValue(objectType, planValues)}
				noState := tfsdk.State{Schema: s, Raw: tftypes.NewValue(objectType, nil)}

				if modifier, ok := r.(resource.ResourceWithModifyPlan); ok {
					modifyResp := &resource.ModifyPlanResponse{Plan: plan}
					modifier.ModifyPlan(ctx, resource.ModifyPlanRequest{Config: config, Plan: plan, State: noState}, modifyResp)
					require.False(t, modifyResp.Diagnostics.HasError(), "%v", modifyResp.Diagnostics)
					require.True(t, modifyResp.Plan.Raw.Equal(plan.Raw), "ModifyPlan must not change the plan")
				}

				// Create
				createResp := &resource.CreateResponse{State: tfsdk.State{Schema: s, Raw: plan.Raw.Copy()}}
				r.Create(ctx, resource.CreateRequest{Config: config, Plan: plan}, createResp)
				require.False(t, createResp.Diagnostics.HasError(), "%v", createResp.Diagnostics)
				assert.Empty(t, knownDifferences("", plan.Raw, createResp.State.Raw), "state after create must match the plan")

				// Read
				readResp := &resource.ReadResponse{State: createResp.State}
				r.Read(ctx, resource.ReadRequest{State: createResp.State}, readResp)
				require.False(t, readResp.Diagnostics.HasError(), "%v", readResp.Diagnostics)
				assert.Empty(t, knownDifferences("", createResp.State.Raw, readResp.State.Raw), "a read must not change state")

				// Update
				updateResp := &resource.UpdateResponse{State: tfsdk.State{Schema: s, Raw: plan.Raw.Copy()}}
				r.Update(ctx, resource.UpdateRequest{Config: config, Plan: plan, State: readResp.State}, updateResp)
				require.False(t, updateResp.Diagnostics.HasError(), "%v", updateResp.Diagnostics)
				assert.Empty(t, knownDifferences("", plan.Raw, updateResp.State.Raw), "state after update must match the plan")

				// Import
				importable := r.(resource.ResourceWithImportState)
				importResp := &resource.ImportStateResponse{State: noState}
				importable.ImportState(ctx, resource.ImportStateRequest{ID: cloudTestRepositoryName}, importResp)
				if importResp.Diagnostics.HasError() && strings.Contains(importResp.Diagnostics.Errors()[0].Detail(), "import not implemented") {
					// Some formats do not support import, in or out of Cloud mode
					return
				}
				require.False(t, importResp.Diagnostics.HasError(), "%v", importResp.Diagnostics)
				for _, p := range cloudIgnoredAttributes(t, r) {
					var imported attr.Value
					require.False(t, importResp.State.GetAttribute(ctx, p, &imported).HasError())
					if p.Equal(path.Root("storage").AtName("blob_store_name")) {
						assert.True(t, imported.IsNull(), "an imported blob_store_name must be null, not %s", imported)
						continue
					}
					var parent attr.Value
					require.False(t, importResp.State.GetAttribute(ctx, p.ParentPath(), &parent).HasError())
					a, _ := s.AttributeAtPath(ctx, p)
					defaultValue, ok := attributeDefaultValue(ctx, a)
					if parent.IsNull() || !ok {
						continue
					}
					assert.True(t, defaultValue.Equal(imported), "%s: imported %s, want the default %s", p, imported, defaultValue)
				}
			})
		}
	}
}
