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
	"testing"

	"terraform-provider-sonatyperepo/internal/provider/common"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	cloudOnlyTypeName = "cloud_example"
	cloudOnlyError    = "sonatyperepo_cloud_example is only supported on Sonatype Nexus Repository Cloud, and the provider is not in Cloud mode (see `cloud_mode` in the provider configuration). Remove it from your configuration."
)

func TestCloudOnlyMessage(t *testing.T) {
	assert.Equal(t, cloudOnlyError, common.CloudOnlyMessage(cloudOnlyTypeName))
}

// TestFailIfNotCloud covers a resource in and out of Cloud mode.
func TestFailIfNotCloud(t *testing.T) {
	testCases := map[string]struct {
		cloud       bool
		expectError bool
	}{
		"Cloud mode": {cloud: true},
		"on-prem":    {cloud: false, expectError: true},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			r := common.BaseResource{CloudMode: tc.cloud}
			diags := diag.Diagnostics{}

			assert.Equal(t, tc.expectError, r.FailIfNotCloud(cloudOnlyTypeName, &diags))

			if !tc.expectError {
				assert.Empty(t, diags)
				return
			}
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
				"sonatyperepo_cloud_example is not yet available on Sonatype Nexus Repository Cloud in this version of the provider. Remove it from your configuration.",
				diags[0].Detail(),
			)
		})
	}
}
