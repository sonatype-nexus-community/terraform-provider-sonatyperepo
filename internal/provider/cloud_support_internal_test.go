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
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"terraform-provider-sonatyperepo/internal/provider/common"
	tasktype "terraform-provider-sonatyperepo/internal/provider/task/task_type"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCloudSupportProviderTypeName checks that the provider type name is the prefix that the Nexus Repository
// Cloud support diagnostics give each type.
func TestCloudSupportProviderTypeName(t *testing.T) {
	resp := &provider.MetadataResponse{}
	(&SonatypeRepoProvider{version: "test"}).Metadata(context.Background(), provider.MetadataRequest{}, resp)
	assert.Equal(t, common.PROVIDER_TYPE_NAME, resp.TypeName)
}

// registeredResources returns every resource the provider registers, keyed by its type name without the
// provider prefix.
func registeredResources(t *testing.T) map[string]resource.Resource {
	t.Helper()
	ctx := context.Background()
	p := &SonatypeRepoProvider{version: "test"}

	resources := map[string]resource.Resource{}
	for _, newResource := range p.Resources(ctx) {
		r := newResource()
		metadata := &resource.MetadataResponse{}
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: common.PROVIDER_TYPE_NAME}, metadata)
		typeName, ok := strings.CutPrefix(metadata.TypeName, common.PROVIDER_TYPE_NAME+"_")
		require.True(t, ok, "resource type %q lacks the provider prefix", metadata.TypeName)
		resources[typeName] = r
	}
	return resources
}

// registeredDataSources returns every data source the provider registers, keyed by its type name without the
// provider prefix.
func registeredDataSources(t *testing.T) map[string]datasource.DataSource {
	t.Helper()
	ctx := context.Background()
	p := &SonatypeRepoProvider{version: "test"}

	dataSources := map[string]datasource.DataSource{}
	for _, newDataSource := range p.DataSources(ctx) {
		d := newDataSource()
		metadata := &datasource.MetadataResponse{}
		d.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: common.PROVIDER_TYPE_NAME}, metadata)
		typeName, ok := strings.CutPrefix(metadata.TypeName, common.PROVIDER_TYPE_NAME+"_")
		require.True(t, ok, "data source type %q lacks the provider prefix", metadata.TypeName)
		dataSources[typeName] = d
	}
	return dataSources
}

// TestCloudSupportClassifiesEveryResource fails when a registered resource has no Sonatype Nexus Repository Cloud
// support classification, or when the registry classifies a resource that is not registered.
func TestCloudSupportClassifiesEveryResource(t *testing.T) {
	resources := registeredResources(t)
	for typeName := range resources {
		_, ok := common.CloudSupportForResource(typeName)
		assert.True(t, ok, "resource %q is not classified in internal/provider/common/cloud_support.go", typeName)
	}
	for typeName := range common.CloudSupportResources() {
		assert.Contains(t, resources, typeName, "the registry classifies resource %q, which is not registered", typeName)
	}
}

// TestCloudSupportClassifiesEveryDataSource fails when a registered data source has no Sonatype Nexus Repository Cloud
// support classification, or when the registry classifies a data source that is not registered.
func TestCloudSupportClassifiesEveryDataSource(t *testing.T) {
	dataSources := registeredDataSources(t)
	for typeName := range dataSources {
		_, ok := common.CloudSupportForDataSource(typeName)
		assert.True(t, ok, "data source %q is not classified in internal/provider/common/cloud_support.go", typeName)
	}
	for typeName := range common.CloudSupportDataSources() {
		assert.Contains(t, dataSources, typeName, "the registry classifies data source %q, which is not registered", typeName)
	}
}

// TestCloudSupportNotSupportedTypes pins the resources and data sources that Sonatype Nexus Repository Cloud does not
// support.
func TestCloudSupportNotSupportedTypes(t *testing.T) {
	expectedResources := []string{
		"blob_store_acs", "blob_store_file", "blob_store_gcs", "blob_store_group", "blob_store_s3",
		"privilege_script",
		"security_oauth2", "security_realms", "security_saml", "security_ssl_truststore", "security_ssrf_protection",
		"system_anonymous_access", "system_config_http", "system_config_ldap_connection", "system_config_mail", "system_config_product_license",
		"task_blobstore_compact", "task_license_expiration_notification",
		"user",
	}
	expectedDataSources := []string{"blob_store_acs", "blob_store_file", "blob_store_group", "blob_store_s3", "blob_stores"}

	assert.ElementsMatch(t, expectedResources, notSupported(common.CloudSupportResources()))
	assert.ElementsMatch(t, expectedDataSources, notSupported(common.CloudSupportDataSources()))
}

// TestCloudSupportCloudOnlyTypes pins the resources and data sources that only Sonatype Nexus Repository Cloud supports.
func TestCloudSupportCloudOnlyTypes(t *testing.T) {
	assert.ElementsMatch(t, []string{"cloud_user_roles"}, cloudOnly(common.CloudSupportResources()))
	assert.ElementsMatch(t, []string{"cloud_user", "cloud_users"}, cloudOnly(common.CloudSupportDataSources()))
}

// TestCloudSupportTaskResourcesFollowTaskType checks that every registered Task resource has the Nexus Repository
// Cloud support classification of the Task type it manages, so that a Task type that Cloud does not offer fails
// the plan.
func TestCloudSupportTaskResourcesFollowTaskType(t *testing.T) {
	taskResources := 0
	for typeName, r := range registeredResources(t) {
		if !strings.HasPrefix(typeName, "task_") {
			continue
		}
		taskResources++

		t.Run(typeName, func(t *testing.T) {
			// Every Task resource holds the Task type it manages in its TaskType field
			field := reflect.Indirect(reflect.ValueOf(r)).FieldByName("TaskType")
			require.True(t, field.IsValid(), "Task resource %q has no TaskType field", typeName)
			taskType, ok := field.Interface().(tasktype.TaskTypeI)
			require.True(t, ok, "the TaskType field of %q is a %T", typeName, field.Interface())

			taskTypeSupport, ok := common.CloudSupportForTaskType(taskType.Type())
			require.True(t, ok, "Task type %q is not classified", taskType.Type())
			resourceSupport, ok := common.CloudSupportForResource(typeName)
			require.True(t, ok, "resource %q is not classified", typeName)

			assert.Equal(t, taskTypeSupport, resourceSupport)
		})
	}
	assert.NotZero(t, taskResources, "no Task resources are registered")
}

func notSupported(classifications map[string]common.CloudSupport) []string {
	var typeNames []string
	for typeName, support := range classifications {
		if !support.Supported {
			typeNames = append(typeNames, typeName)
		}
	}
	slices.Sort(typeNames)
	return typeNames
}

func cloudOnly(classifications map[string]common.CloudSupport) []string {
	var typeNames []string
	for typeName, support := range classifications {
		if support.CloudOnly {
			typeNames = append(typeNames, typeName)
		}
	}
	slices.Sort(typeNames)
	return typeNames
}

// providerData returns provider data in or out of Cloud mode. In Cloud mode it holds the Sonatype Nexus Repository Cloud
// services, which these tests never call.
func providerData(cloud bool) common.SonatypeDataSourceData {
	if !cloud {
		return common.SonatypeDataSourceData{}
	}
	return common.SonatypeDataSourceData{
		CloudMode: true,
		Services:  common.NewServicesCloud(sonatyperepoCloud.NewAPIClient(sonatyperepoCloud.NewConfiguration())),
	}
}

// configureResource passes provider data in or out of Cloud mode to r.
func configureResource(t *testing.T, r resource.Resource, cloud bool) {
	t.Helper()
	configurable, ok := r.(resource.ResourceWithConfigure)
	require.True(t, ok)
	resp := &resource.ConfigureResponse{}
	configurable.Configure(context.Background(), resource.ConfigureRequest{ProviderData: providerData(cloud)}, resp)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
}

// createPlan returns the request to plan creating r, with every attribute null.
func createPlan(t *testing.T, r resource.Resource) resource.ModifyPlanRequest {
	t.Helper()
	ctx := context.Background()
	schemaResp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
	require.False(t, schemaResp.Diagnostics.HasError(), "%v", schemaResp.Diagnostics)

	objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	require.True(t, ok)
	values := map[string]tftypes.Value{}
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	planned := tftypes.NewValue(objectType, values)

	return resource.ModifyPlanRequest{
		Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: planned},
		Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: planned},
		State:  tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)},
	}
}

// TestCloudSupportResourcePlans plans creating every registered resource: in Cloud mode it fails exactly for the
// Not Supported resources, with the message naming the resource type; out of Cloud mode it fails exactly for the
// Cloud-only resources.
func TestCloudSupportResourcePlans(t *testing.T) {
	for typeName, r := range registeredResources(t) {
		t.Run(typeName, func(t *testing.T) {
			support, ok := common.CloudSupportForResource(typeName)
			require.True(t, ok)

			modifier, ok := r.(resource.ResourceWithModifyPlan)
			if !ok {
				assert.True(t, support.Supported, "a Not Supported resource must implement ModifyPlan and call FailPlanIfNotSupportedOnCloud")
				assert.False(t, support.CloudOnly, "a Cloud-only resource must implement ModifyPlan and call FailPlanIfNotSupportedOnCloud")
				return
			}

			for _, cloud := range []bool{false, true} {
				configureResource(t, r, cloud)
				req := createPlan(t, r)
				resp := &resource.ModifyPlanResponse{Plan: req.Plan}

				modifier.ModifyPlan(context.Background(), req, resp)

				if !cloud && support.CloudOnly {
					require.Equal(t, 1, resp.Diagnostics.ErrorsCount(), "%v", resp.Diagnostics)
					assert.Equal(t, common.CLOUD_ONLY_SUMMARY, resp.Diagnostics[0].Summary())
					assert.Equal(t, common.CloudOnlyMessage(typeName), resp.Diagnostics[0].Detail())
					continue
				}
				if !cloud || support.Supported {
					assert.Empty(t, resp.Diagnostics, "Cloud mode %t", cloud)
					continue
				}
				require.Equal(t, 1, resp.Diagnostics.ErrorsCount(), "%v", resp.Diagnostics)
				assert.Equal(t, common.CLOUD_NOT_SUPPORTED_SUMMARY, resp.Diagnostics[0].Summary())
				assert.Equal(t, support.NotSupportedMessage(typeName), resp.Diagnostics[0].Detail())
				assert.True(t, strings.HasPrefix(resp.Diagnostics[0].Detail(), common.PROVIDER_TYPE_NAME+"_"+typeName+" is not supported"))
			}
		})
	}
}

// TestCloudSupportBlobStoreDeletes deletes every blob store resource in Cloud mode, as when one is still in state
// once the provider is switched to Cloud mode. A blob store's Delete calls the generated client directly rather than
// a service, so without the check it would send a DELETE to Sonatype Nexus Repository Cloud. It must instead fail with the
// message naming the resource type, keep the resource in state, and send no request at all.
func TestCloudSupportBlobStoreDeletes(t *testing.T) {
	ctx := context.Background()
	var mu sync.Mutex
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests = append(requests, r.Method+" "+r.URL.Path)
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)

	configuration := sonatyperepo.NewConfiguration()
	configuration.Servers = sonatyperepo.ServerConfigurations{{URL: server.URL + "/service/rest"}}
	configurationCloud := sonatyperepoCloud.NewConfiguration()
	configurationCloud.Servers = sonatyperepoCloud.ServerConfigurations{{URL: server.URL + "/service/rest"}}
	data := common.SonatypeDataSourceData{
		CloudMode: true,
		Client:    sonatyperepo.NewAPIClient(configuration),
		Services:  common.NewServicesCloud(sonatyperepoCloud.NewAPIClient(configurationCloud)),
	}

	blobStores := 0
	for typeName, r := range registeredResources(t) {
		if !strings.HasPrefix(typeName, "blob_store_") {
			continue
		}
		blobStores++

		t.Run(typeName, func(t *testing.T) {
			support, ok := common.CloudSupportForResource(typeName)
			require.True(t, ok)
			require.False(t, support.Supported)

			configurable, ok := r.(resource.ResourceWithConfigure)
			require.True(t, ok)
			configureResp := &resource.ConfigureResponse{}
			configurable.Configure(ctx, resource.ConfigureRequest{ProviderData: data}, configureResp)
			require.False(t, configureResp.Diagnostics.HasError(), "%v", configureResp.Diagnostics)

			schemaResp := &resource.SchemaResponse{}
			r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
			require.False(t, schemaResp.Diagnostics.HasError(), "%v", schemaResp.Diagnostics)
			objectType, ok := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)
			require.True(t, ok)
			values := map[string]tftypes.Value{}
			for name, attributeType := range objectType.AttributeTypes {
				values[name] = tftypes.NewValue(attributeType, nil)
			}
			values["name"] = tftypes.NewValue(tftypes.String, "example-blob-store")
			state := tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, values)}
			resp := &resource.DeleteResponse{State: state}

			r.Delete(ctx, resource.DeleteRequest{State: state}, resp)

			require.Equal(t, 1, resp.Diagnostics.ErrorsCount(), "%v", resp.Diagnostics)
			assert.Equal(t, common.CLOUD_NOT_SUPPORTED_SUMMARY, resp.Diagnostics[0].Summary())
			assert.Equal(t, support.NotSupportedMessage(typeName), resp.Diagnostics[0].Detail())
			assert.True(t, resp.State.Raw.Equal(state.Raw), "the blob store stays in state")
			mu.Lock()
			defer mu.Unlock()
			assert.Empty(t, requests, "no request is sent to Sonatype Nexus Repository Cloud")
		})
	}
	assert.Equal(t, 5, blobStores, "the blob store resources")
}

// TestCloudSupportDataSourceReads reads every Not Supported data source in Cloud mode, and every Cloud-only data
// source out of Cloud mode: it fails with the message naming the data source type, before any request is made.
func TestCloudSupportDataSourceReads(t *testing.T) {
	ctx := context.Background()
	for typeName, d := range registeredDataSources(t) {
		support, ok := common.CloudSupportForDataSource(typeName)
		require.True(t, ok)

		var cloud bool
		var expectedSummary, expectedDetail string
		switch {
		case !support.Supported:
			cloud, expectedSummary, expectedDetail = true, common.CLOUD_NOT_SUPPORTED_SUMMARY, support.NotSupportedMessage(typeName)
		case support.CloudOnly:
			cloud, expectedSummary, expectedDetail = false, common.CLOUD_ONLY_SUMMARY, common.CloudOnlyMessage(typeName)
		default:
			continue
		}

		t.Run(typeName, func(t *testing.T) {
			configurable, ok := d.(datasource.DataSourceWithConfigure)
			require.True(t, ok)
			configureResp := &datasource.ConfigureResponse{}
			// No services are configured, so reaching any API request would panic
			configurable.Configure(ctx, datasource.ConfigureRequest{ProviderData: common.SonatypeDataSourceData{CloudMode: cloud}}, configureResp)
			require.False(t, configureResp.Diagnostics.HasError(), "%v", configureResp.Diagnostics)

			schemaResp := &datasource.SchemaResponse{}
			d.Schema(ctx, datasource.SchemaRequest{}, schemaResp)
			objectType := schemaResp.Schema.Type().TerraformType(ctx)
			req := datasource.ReadRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}
			resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objectType, nil)}}

			d.Read(ctx, req, resp)

			require.Equal(t, 1, resp.Diagnostics.ErrorsCount(), "%v", resp.Diagnostics)
			assert.Equal(t, expectedSummary, resp.Diagnostics[0].Summary())
			assert.Equal(t, expectedDetail, resp.Diagnostics[0].Detail())
		})
	}
}
