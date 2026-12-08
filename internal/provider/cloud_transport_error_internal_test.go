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
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"

	"terraform-provider-sonatyperepo/internal/provider/common"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// knownTestValue returns a value of t with every attribute set: strings "example", numbers 1,
// bools false, and empty collections, so that every resource model can read it.
func knownTestValue(t tftypes.Type) tftypes.Value {
	switch {
	case t.Is(tftypes.String):
		return tftypes.NewValue(t, "example")
	case t.Is(tftypes.Number):
		return tftypes.NewValue(t, big.NewFloat(1))
	case t.Is(tftypes.Bool):
		return tftypes.NewValue(t, false)
	}
	switch typ := t.(type) {
	case tftypes.Object:
		values := map[string]tftypes.Value{}
		for name, attributeType := range typ.AttributeTypes {
			values[name] = knownTestValue(attributeType)
		}
		return tftypes.NewValue(typ, values)
	case tftypes.List, tftypes.Set:
		return tftypes.NewValue(typ, []tftypes.Value{})
	case tftypes.Map:
		return tftypes.NewValue(typ, map[string]tftypes.Value{})
	}
	return tftypes.NewValue(t, nil)
}

// unreachableCloudProviderData returns provider data in Cloud mode whose clients point at a server
// that cannot be reached, so that every request fails with no HTTP response at all.
func unreachableCloudProviderData() common.SonatypeDataSourceData {
	unreachable := httptest.NewServer(http.NotFoundHandler())
	unreachable.Close()

	configuration := sonatyperepo.NewConfiguration()
	configuration.Servers = sonatyperepo.ServerConfigurations{{URL: unreachable.URL + "/service/rest"}}
	configurationCloud := sonatyperepoCloud.NewConfiguration()
	configurationCloud.Servers = sonatyperepoCloud.ServerConfigurations{{URL: unreachable.URL + "/service/rest"}}
	return common.SonatypeDataSourceData{
		CloudMode:    true,
		NxrmVersion:  common.CloudModeVersion(),
		NxrmWritable: true,
		Client:       sonatyperepo.NewAPIClient(configuration),
		Services:     common.NewServicesCloud(sonatyperepoCloud.NewAPIClient(configurationCloud)),
	}
}

// TestCloudResourcesReportTransportErrors creates, reads, updates and deletes every resource that
// runs on Sonatype Nexus Repository Cloud against a server that cannot be reached, so that every request
// fails with no HTTP response at all. Each operation must report the failure as an error
// diagnostic rather than dereference the missing response.
func TestCloudResourcesReportTransportErrors(t *testing.T) {
	ctx := context.Background()
	data := unreachableCloudProviderData()

	tested := 0
	for typeName, r := range registeredResources(t) {
		support, ok := common.CloudSupportForResource(typeName)
		require.True(t, ok)
		if !support.Supported && !support.OnlyCreateAndUpdate {
			continue
		}
		tested++

		t.Run(typeName, func(t *testing.T) {
			configurable, ok := r.(resource.ResourceWithConfigure)
			require.True(t, ok)
			configureResp := &resource.ConfigureResponse{}
			configurable.Configure(ctx, resource.ConfigureRequest{ProviderData: data}, configureResp)
			require.False(t, configureResp.Diagnostics.HasError(), "%v", configureResp.Diagnostics)

			schemaResp := &resource.SchemaResponse{}
			r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
			require.False(t, schemaResp.Diagnostics.HasError(), "%v", schemaResp.Diagnostics)
			s := schemaResp.Schema
			objectType := s.Type().TerraformType(ctx)
			value := knownTestValue(objectType)
			config := tfsdk.Config{Schema: s, Raw: value}
			plan := tfsdk.Plan{Schema: s, Raw: value}
			state := tfsdk.State{Schema: s, Raw: value}
			null := tfsdk.State{Schema: s, Raw: tftypes.NewValue(objectType, nil)}

			operations := map[string]func() diag.Diagnostics{
				"create": func() diag.Diagnostics {
					resp := &resource.CreateResponse{State: null}
					r.Create(ctx, resource.CreateRequest{Config: config, Plan: plan}, resp)
					return resp.Diagnostics
				},
				"read": func() diag.Diagnostics {
					resp := &resource.ReadResponse{State: state}
					r.Read(ctx, resource.ReadRequest{State: state}, resp)
					return resp.Diagnostics
				},
				"update": func() diag.Diagnostics {
					resp := &resource.UpdateResponse{State: state}
					r.Update(ctx, resource.UpdateRequest{Config: config, Plan: plan, State: state}, resp)
					return resp.Diagnostics
				},
				"delete": func() diag.Diagnostics {
					resp := &resource.DeleteResponse{State: state}
					r.Delete(ctx, resource.DeleteRequest{State: state}, resp)
					return resp.Diagnostics
				},
			}
			for name, operation := range operations {
				t.Run(name, func(t *testing.T) {
					var diags diag.Diagnostics
					require.NotPanics(t, func() { diags = operation() })
					assert.True(t, diags.HasError(), "the failed request is reported: %v", diags)
				})
			}
		})
	}
	assert.NotZero(t, tested, "no resource runs on Sonatype Nexus Repository Cloud")
}

// TestCloudDataSourcesReportTransportErrors reads every data source that runs on Nexus Repository
// Cloud against a server that cannot be reached. Each read must report the failure as an error
// diagnostic rather than dereference the missing response.
func TestCloudDataSourcesReportTransportErrors(t *testing.T) {
	ctx := context.Background()
	data := unreachableCloudProviderData()

	tested := 0
	for typeName, d := range registeredDataSources(t) {
		support, ok := common.CloudSupportForDataSource(typeName)
		require.True(t, ok)
		if !support.Supported {
			continue
		}
		tested++

		t.Run(typeName, func(t *testing.T) {
			configurable, ok := d.(datasource.DataSourceWithConfigure)
			require.True(t, ok)
			configureResp := &datasource.ConfigureResponse{}
			configurable.Configure(ctx, datasource.ConfigureRequest{ProviderData: data}, configureResp)
			require.False(t, configureResp.Diagnostics.HasError(), "%v", configureResp.Diagnostics)

			schemaResp := &datasource.SchemaResponse{}
			d.Schema(ctx, datasource.SchemaRequest{}, schemaResp)
			require.False(t, schemaResp.Diagnostics.HasError(), "%v", schemaResp.Diagnostics)
			s := schemaResp.Schema
			objectType := s.Type().TerraformType(ctx)
			req := datasource.ReadRequest{Config: tfsdk.Config{Schema: s, Raw: knownTestValue(objectType)}}
			resp := &datasource.ReadResponse{State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(objectType, nil)}}

			require.NotPanics(t, func() { d.Read(ctx, req, resp) })
			assert.True(t, resp.Diagnostics.HasError(), "the failed request is reported: %v", resp.Diagnostics)
		})
	}
	assert.NotZero(t, tested, "no data source runs on Sonatype Nexus Repository Cloud")
}
