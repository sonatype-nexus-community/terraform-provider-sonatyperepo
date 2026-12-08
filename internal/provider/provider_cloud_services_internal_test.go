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
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"sync"
	"testing"

	"terraform-provider-sonatyperepo/internal/provider/common"
	"terraform-provider-sonatyperepo/internal/provider/repository"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	cloudMavenHostedPath     = "/service/rest/v1/repositories/maven/hosted"
	cloudMavenHostedReadPath = cloudMavenHostedPath + "/example-hosted"
)

// cloudMavenHostedResponse is a Maven hosted repository as Sonatype Nexus Repository Cloud returns it:
// storage has no blobStoreName, and maven has only versionPolicy and layoutPolicy.
const cloudMavenHostedResponse = `{
  "name" : "example-hosted",
  "format" : "maven2",
  "type" : "hosted",
  "url" : "https://example.repo.sonatype.app/repository/example-hosted",
  "online" : true,
  "storage" : {
    "strictContentTypeValidation" : true,
    "writePolicy" : "ALLOW_ONCE"
  },
  "cleanup" : null,
  "component" : {
    "proprietaryComponents" : false
  },
  "maven" : {
    "versionPolicy" : "RELEASE",
    "layoutPolicy" : "STRICT"
  }
}`

// cloudServerRequest is one request received by cloudServer.
type cloudServerRequest struct {
	Method string
	Path   string
	Body   string
}

// cloudServer answers like Sonatype Nexus Repository Cloud: the writable check, and Maven hosted
// repository create and read with Cloud-shaped JSON. It sends no Server header, has no cluster
// status check, and answers every other request with 404. It records the requests it received.
type cloudServer struct {
	*authorizationRecorder
	mu       sync.Mutex
	requests []cloudServerRequest
}

func newCloudServer(t *testing.T) *cloudServer {
	t.Helper()
	s := &cloudServer{}
	s.authorizationRecorder = newAuthorizationRecorder(t, func(w http.ResponseWriter, req *http.Request) {
		body, _ := io.ReadAll(req.Body)
		s.mu.Lock()
		s.requests = append(s.requests, cloudServerRequest{Method: req.Method, Path: req.URL.Path, Body: string(body)})
		s.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.Method == http.MethodGet && req.URL.Path == writablePath:
			w.WriteHeader(http.StatusOK)
		case req.Method == http.MethodPost && req.URL.Path == cloudMavenHostedPath:
			w.WriteHeader(http.StatusCreated)
		case req.Method == http.MethodGet && req.URL.Path == cloudMavenHostedReadPath:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(cloudMavenHostedResponse))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	return s
}

func (s *cloudServer) received() []cloudServerRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]cloudServerRequest(nil), s.requests...)
}

// configureCloudProvider configures the provider in Cloud mode against server, with the given
// provider block values, and returns its provider data.
func configureCloudProvider(t *testing.T, server *cloudServer, block map[string]string) common.SonatypeDataSourceData {
	t.Helper()
	setCredentialEnvironment(t, nil)
	values := map[string]string{"url": server.URL, "cloud_mode": "on"}
	for k, v := range block {
		values[k] = v
	}
	p := &SonatypeRepoProvider{version: "test"}
	resp := &provider.ConfigureResponse{}

	p.Configure(context.Background(), configureRequest(t, p, values), resp)

	require.False(t, resp.Diagnostics.HasError(), "unexpected errors: %v", diagnosticSummaries(resp.Diagnostics))
	ds, ok := resp.ResourceData.(common.SonatypeDataSourceData)
	require.True(t, ok)
	require.Equal(t, ds, resp.DataSourceData)
	return ds
}

// TestConfigureCloudModeSelectsCloudServices checks that Configure in Cloud mode builds every
// service on the Sonatype Nexus Repository Cloud API client, leaving none nil, and sends its writable
// check through the Cloud status service.
func TestConfigureCloudModeSelectsCloudServices(t *testing.T) {
	server := newCloudServer(t)

	ds := configureCloudProvider(t, server, map[string]string{"bearer_token": testBearerToken})

	assert.True(t, ds.IsCloud())
	assert.True(t, ds.NxrmWritable)
	assert.Equal(t, common.CloudModeVersion(), ds.NxrmVersion)
	assert.Equal(t, int32(1), ds.NodeCount)
	assert.Equal(t, []cloudServerRequest{{Method: http.MethodGet, Path: writablePath}}, server.received())

	services := reflect.ValueOf(ds.Services)
	for i := 0; i < services.NumField(); i++ {
		name := services.Type().Field(i).Name
		require.False(t, services.Field(i).IsNil(), "Services.%s", name)
		assert.Contains(t, fmt.Sprintf("%T", services.Field(i).Interface()), "Cloud", "Services.%s", name)
	}
}

// TestCloudMavenHostedRepositoryEndToEnd configures the provider in Cloud mode and creates a Maven
// hosted repository through the resource, as Terraform does: the request goes through the Cloud
// repository service with the configured credentials, leaves out what Cloud does not have
// (storage.blobStoreName and maven.contentDisposition), and the Cloud-shaped response is read
// back into state.
func TestCloudMavenHostedRepositoryEndToEnd(t *testing.T) {
	wantBasic := "Basic " + base64.StdEncoding.EncodeToString([]byte(testBasicUsername+":"+testBasicPassword))

	testCases := map[string]struct {
		block map[string]string
		// The writable check at start-up is sent without the request context's Basic
		// credentials, as on-prem
		expectedAuthorizations []string
	}{
		"username and password": {
			block:                  map[string]string{"username": testBasicUsername, "password": testBasicPassword},
			expectedAuthorizations: []string{noAuthorization, wantBasic, wantBasic},
		},
		"bearer token": {
			block:                  map[string]string{"bearer_token": testBearerToken},
			expectedAuthorizations: []string{wantBearerAuthorization, wantBearerAuthorization, wantBearerAuthorization},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			server := newCloudServer(t)
			ds := configureCloudProvider(t, server, tc.block)

			r := repository.NewRepositoryMavenHostedResource()
			configurable, ok := r.(resource.ResourceWithConfigure)
			require.True(t, ok)
			configureResp := &resource.ConfigureResponse{}
			configurable.Configure(ctx, resource.ConfigureRequest{ProviderData: ds}, configureResp)
			require.False(t, configureResp.Diagnostics.HasError(), "%v", configureResp.Diagnostics)

			schemaResp := &resource.SchemaResponse{}
			r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
			require.False(t, schemaResp.Diagnostics.HasError(), "%v", schemaResp.Diagnostics)
			plan := mavenHostedPlan(t, schemaResp.Schema.Type().TerraformType(ctx))

			createResp := &resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema, Raw: tftypes.NewValue(plan.Type(), nil)}}
			r.Create(ctx, resource.CreateRequest{
				Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: plan},
				Plan:   tfsdk.Plan{Schema: schemaResp.Schema, Raw: plan},
			}, createResp)
			require.False(t, createResp.Diagnostics.HasError(), "unexpected errors: %v", diagnosticSummaries(createResp.Diagnostics))

			requests := server.received()
			require.Len(t, requests, 3)
			assert.Equal(t, cloudServerRequest{Method: http.MethodGet, Path: writablePath}, requests[0])
			assert.Equal(t, http.MethodPost, requests[1].Method)
			assert.Equal(t, cloudMavenHostedPath, requests[1].Path)
			assert.Equal(t, cloudServerRequest{Method: http.MethodGet, Path: cloudMavenHostedReadPath}, requests[2])
			assert.Equal(t, tc.expectedAuthorizations, server.authorizations(), "one entry per request")

			var sent map[string]any
			require.NoError(t, json.Unmarshal([]byte(requests[1].Body), &sent))
			assert.Equal(t, "example-hosted", sent["name"])
			assert.Equal(t, map[string]any{"strictContentTypeValidation": true, "writePolicy": "ALLOW_ONCE"}, sent["storage"], "no blobStoreName is sent to Cloud")
			assert.Equal(t, map[string]any{"versionPolicy": "RELEASE", "layoutPolicy": "STRICT"}, sent["maven"], "no contentDisposition is sent to Cloud")

			for attributePath, expected := range map[string]struct {
				path  path.Path
				value attr.Value
			}{
				"name":                 {path.Root("name"), types.StringValue("example-hosted")},
				"online":               {path.Root("online"), types.BoolValue(true)},
				"url":                  {path.Root("url"), types.StringValue("https://example.repo.sonatype.app/repository/example-hosted")},
				"maven.version_policy": {path.Root("maven").AtName("version_policy"), types.StringValue("RELEASE")},
				"maven.layout_policy":  {path.Root("maven").AtName("layout_policy"), types.StringValue("STRICT")},
				"storage.write_policy": {path.Root("storage").AtName("write_policy"), types.StringValue("ALLOW_ONCE")},
			} {
				var actual attr.Value
				require.False(t, createResp.State.GetAttribute(ctx, expected.path, &actual).HasError(), attributePath)
				assert.Equal(t, expected.value, actual, attributePath)
			}
		})
	}
}

// mavenHostedPlan is the plan of a Maven hosted repository, every attribute not set here null.
func mavenHostedPlan(t *testing.T, terraformType tftypes.Type) tftypes.Value {
	t.Helper()
	objectType, ok := terraformType.(tftypes.Object)
	require.True(t, ok)
	return objectValue(t, objectType, map[string]tftypes.Value{
		"name":   tftypes.NewValue(tftypes.String, "example-hosted"),
		"online": tftypes.NewValue(tftypes.Bool, true),
		"storage": objectValue(t, objectType.AttributeTypes["storage"], map[string]tftypes.Value{
			"blob_store_name":                tftypes.NewValue(tftypes.String, "default"),
			"strict_content_type_validation": tftypes.NewValue(tftypes.Bool, true),
			"write_policy":                   tftypes.NewValue(tftypes.String, "ALLOW_ONCE"),
		}),
		"maven": objectValue(t, objectType.AttributeTypes["maven"], map[string]tftypes.Value{
			"version_policy":      tftypes.NewValue(tftypes.String, "RELEASE"),
			"layout_policy":       tftypes.NewValue(tftypes.String, "STRICT"),
			"content_disposition": tftypes.NewValue(tftypes.String, "INLINE"),
		}),
	})
}

// objectValue is a value of the object type t with the given attributes, and every other attribute null.
func objectValue(t *testing.T, objectTypeValue tftypes.Type, attributes map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	objectType, ok := objectTypeValue.(tftypes.Object)
	require.True(t, ok, "%s is not an object", objectTypeValue)
	values := make(map[string]tftypes.Value, len(objectType.AttributeTypes))
	for name, attributeType := range objectType.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	for name, value := range attributes {
		require.Contains(t, objectType.AttributeTypes, name)
		values[name] = value
	}
	return tftypes.NewValue(objectType, values)
}
