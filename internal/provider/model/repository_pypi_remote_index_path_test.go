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

package model

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"

	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

// GH-590

func TestPyPiProxyAttributesMapFromApi(t *testing.T) {
	cpu := "/cpu"
	empty := ""

	tests := []struct {
		name     string
		held     types.String
		api      *string
		expected string
	}{
		{"API value wins over plan", types.StringValue("/simple"), &cpu, "/cpu"},
		{"API value used on import", types.StringNull(), &cpu, "/cpu"},
		{"no API value keeps the plan (NXRM before 3.97, Cloud)", types.StringValue("/cpu"), nil, "/cpu"},
		{"empty API value keeps the plan", types.StringValue("/cpu"), &empty, "/cpu"},
		{"no API value on import defaults to /simple", types.StringNull(), nil, "/simple"},
		{"no API value with unknown plan defaults to /simple", types.StringUnknown(), nil, "/simple"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := PyPiProxyAttributesModel{RemoteIndexPath: tt.held}
			m.MapFromApi(&sonatyperepo.PyPiProxyAttributes{IndexPath: tt.api})
			assert.Equal(t, tt.expected, m.RemoteIndexPath.ValueString())
		})
	}
}

func TestPyPiProxyAttributesMapToApi(t *testing.T) {
	m := PyPiProxyAttributesModel{RemoteIndexPath: types.StringValue("/cpu")}
	api := sonatyperepo.PyPiProxyAttributes{}
	m.MapToApi(&api)
	if assert.NotNil(t, api.IndexPath) {
		assert.Equal(t, "/cpu", *api.IndexPath)
	}

	for _, unset := range []types.String{types.StringNull(), types.StringUnknown()} {
		m = PyPiProxyAttributesModel{RemoteIndexPath: unset}
		api = sonatyperepo.PyPiProxyAttributes{}
		m.MapToApi(&api)
		assert.Nil(t, api.IndexPath)
	}
}
