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

package common_test

import (
	"context"
	"testing"

	"terraform-provider-sonatyperepo/internal/provider/common"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	cloudOnlyTypeName = "cloud_example"
	cloudOnlyError    = "sonatyperepo_cloud_example is only supported on Nexus Repository Cloud, and the provider is not in Cloud mode (see `cloud_mode` in the provider configuration). Remove it from your configuration."
)

// cloudOnlyTestSchema is a minimal resource schema for the plan check tests.
var cloudOnlyTestSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"name": schema.StringAttribute{Required: true},
	},
}

// cloudOnlyTestValue returns a resource object with the given name, or a null object when name is nil.
func cloudOnlyTestValue(name *string) tftypes.Value {
	objectType := cloudOnlyTestSchema.Type().TerraformType(context.Background())
	if name == nil {
		return tftypes.NewValue(objectType, nil)
	}
	return tftypes.NewValue(objectType, map[string]tftypes.Value{
		"name": tftypes.NewValue(tftypes.String, *name),
	})
}

func TestCloudOnlyMessage(t *testing.T) {
	assert.Equal(t, cloudOnlyError, common.CloudOnlyMessage(cloudOnlyTypeName))
}

// TestFailIfNotCloud covers resources and data sources, in and out of Cloud mode.
func TestFailIfNotCloud(t *testing.T) {
	testCases := map[string]struct {
		cloud bool
		fail  func(cloud bool, diags *diag.Diagnostics) bool
	}{
		"resource": {fail: func(cloud bool, diags *diag.Diagnostics) bool {
			r := common.BaseResource{CloudMode: cloud}
			return r.FailIfNotCloud(cloudOnlyTypeName, diags)
		}},
		"data source": {fail: func(cloud bool, diags *diag.Diagnostics) bool {
			d := common.BaseDataSource{CloudMode: cloud}
			return d.FailIfNotCloud(cloudOnlyTypeName, diags)
		}},
	}

	for name, tc := range testCases {
		t.Run(name+" in Cloud mode", func(t *testing.T) {
			diags := diag.Diagnostics{}
			assert.False(t, tc.fail(true, &diags))
			assert.Empty(t, diags)
		})
		t.Run(name+" on-prem", func(t *testing.T) {
			diags := diag.Diagnostics{}
			assert.True(t, tc.fail(false, &diags))
			require.Equal(t, 1, diags.ErrorsCount(), "%v", diags)
			assert.Equal(t, common.CLOUD_ONLY_SUMMARY, diags[0].Summary())
			assert.Equal(t, cloudOnlyError, diags[0].Detail())
		})
	}
}

func TestFailIfCloudServiceUnavailable(t *testing.T) {
	testCases := map[string]struct {
		available   bool
		expectError bool
	}{
		"available":     {available: true},
		"not available": {available: false, expectError: true},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			diags := diag.Diagnostics{}

			assert.Equal(t, tc.expectError, common.FailIfCloudServiceUnavailable(tc.available, cloudOnlyTypeName, &diags))

			if !tc.expectError {
				assert.Empty(t, diags)
				return
			}
			require.Equal(t, 1, diags.ErrorsCount(), "%v", diags)
			assert.Equal(t, common.CLOUD_NOT_YET_AVAILABLE_SUMMARY, diags[0].Summary())
			assert.Equal(t,
				"sonatyperepo_cloud_example is not yet available on Nexus Repository Cloud in this version of the provider. Remove it from your configuration.",
				diags[0].Detail(),
			)
		})
	}
}

// TestFailPlanIfNotCloud covers creating, updating, keeping and destroying a resource, in and out of Cloud mode.
func TestFailPlanIfNotCloud(t *testing.T) {
	first, second := "first", "second"

	type change struct{ state, plan *string }
	var (
		create  = change{state: nil, plan: &first}
		update  = change{state: &first, plan: &second}
		keep    = change{state: &first, plan: &first}
		destroy = change{state: &first, plan: nil}
	)

	testCases := map[string]struct {
		cloud       bool
		change      change
		expectError bool
	}{
		"on-prem, create":  {cloud: false, change: create, expectError: true},
		"on-prem, update":  {cloud: false, change: update, expectError: true},
		"on-prem, keep":    {cloud: false, change: keep, expectError: true},
		"on-prem, destroy": {cloud: false, change: destroy},
		"Cloud, create":    {cloud: true, change: create},
		"Cloud, update":    {cloud: true, change: update},
		"Cloud, keep":      {cloud: true, change: keep},
		"Cloud, destroy":   {cloud: true, change: destroy},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			r := common.BaseResource{CloudMode: tc.cloud}
			req := resource.ModifyPlanRequest{
				State: tfsdk.State{Schema: cloudOnlyTestSchema, Raw: cloudOnlyTestValue(tc.change.state)},
				Plan:  tfsdk.Plan{Schema: cloudOnlyTestSchema, Raw: cloudOnlyTestValue(tc.change.plan)},
			}
			resp := &resource.ModifyPlanResponse{Plan: req.Plan}

			r.FailPlanIfNotCloud(cloudOnlyTypeName, req, resp)

			if !tc.expectError {
				assert.Empty(t, resp.Diagnostics)
				return
			}
			require.Equal(t, 1, resp.Diagnostics.ErrorsCount(), "%v", resp.Diagnostics)
			assert.Equal(t, common.CLOUD_ONLY_SUMMARY, resp.Diagnostics[0].Summary())
			assert.Equal(t, cloudOnlyError, resp.Diagnostics[0].Detail())
		})
	}
}
