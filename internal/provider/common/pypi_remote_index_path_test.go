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

package common

import (
	"testing"

	"github.com/stretchr/testify/assert"

	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
	sonatyperepoV397 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v397"
)

// GH-590

func TestSupportsPypiRemoteIndexPath(t *testing.T) {
	tests := []struct {
		version  SystemVersion
		expected bool
	}{
		{SystemVersion{Major: 3, Minor: 93, Patch: 2, Build: 1}, false},
		{SystemVersion{Major: 3, Minor: 96, Patch: 0, Build: 9}, false},
		{SystemVersion{Major: 3, Minor: 97, Patch: 0, Build: 0}, true},
		{SystemVersion{Major: 3, Minor: 97, Patch: 0, Build: 13}, true},
		{SystemVersion{Major: 3, Minor: 99, Patch: 0, Build: 15}, true},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.expected, tt.version.SupportsPypiRemoteIndexPath(), tt.version.SemVerString())
	}
}

func TestSetPypiSuffixFromIndexPath(t *testing.T) {
	cpu := "/cpu"

	dst := sonatyperepoV397.PypiProxyRepositoryApiRequest{}
	setPypiSuffixFromIndexPath(&dst, sonatyperepoV382.PypiProxyRepositoryApiRequest{
		Pypi: &sonatyperepoV382.PyPiProxyAttributes{IndexPath: &cpu},
	})
	if assert.NotNil(t, dst.Pypi) && assert.NotNil(t, dst.Pypi.Suffix) {
		assert.Equal(t, "/cpu", *dst.Pypi.Suffix)
	}

	// Nothing to send leaves the request untouched
	dst = sonatyperepoV397.PypiProxyRepositoryApiRequest{}
	setPypiSuffixFromIndexPath(&dst, sonatyperepoV382.PypiProxyRepositoryApiRequest{
		Pypi: &sonatyperepoV382.PyPiProxyAttributes{},
	})
	assert.Nil(t, dst.Pypi)
}

func TestWithoutPypiIndexPath(t *testing.T) {
	cpu := "/cpu"
	original := sonatyperepoV382.PypiProxyRepositoryApiRequest{
		Pypi: &sonatyperepoV382.PyPiProxyAttributes{IndexPath: &cpu, RemoveQuarantined: true},
	}

	stripped := withoutPypiIndexPath(original)

	assert.Nil(t, stripped.Pypi.IndexPath)
	assert.True(t, stripped.Pypi.RemoveQuarantined)
	// The caller's request is not modified
	assert.NotNil(t, original.Pypi.IndexPath)

	assert.Nil(t, withoutPypiIndexPath(sonatyperepoV382.PypiProxyRepositoryApiRequest{}).Pypi)
}
