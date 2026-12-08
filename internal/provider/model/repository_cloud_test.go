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

	"terraform-provider-sonatyperepo/internal/provider/common"

	"github.com/hashicorp/terraform-plugin-framework/types"
	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
	"github.com/stretchr/testify/assert"
)

// TestModelRepositoryStorageBlobStoreNameFromApi checks that the blob store name of a repository read from
// Sonatype Nexus Repository Cloud, which has none, maps to a null blob_store_name, for every storage model, and that a
// blob store name read from self-hosted Sonatype Nexus Repository maps unchanged.
func TestModelRepositoryStorageBlobStoreNameFromApi(t *testing.T) {
	tests := []struct {
		name          string
		blobStoreName string
		want          types.String
	}{
		{name: "self-hosted", blobStoreName: TEST_BLOB_STORE_NAME, want: types.StringValue(TEST_BLOB_STORE_NAME)},
		{name: "cloud", blobStoreName: common.CLOUD_ABSENT_BLOB_STORE_NAME, want: types.StringNull()},
	}
	storageModels := map[string]func(blobStoreName string) types.String{
		"group and proxy": func(blobStoreName string) types.String {
			m := &repositoryStorageModel{}
			m.MapFromApi(&sonatyperepo.StorageAttributes{BlobStoreName: blobStoreName})
			return m.BlobStoreName
		},
		"hosted": func(blobStoreName string) types.String {
			m := &repositoryStorageModelHosted{}
			m.MapFromApi(&sonatyperepo.HostedStorageAttributes{BlobStoreName: blobStoreName, WritePolicy: common.WRITE_POLICY_ALLOW})
			return m.BlobStoreName
		},
		"docker and oci hosted": func(blobStoreName string) types.String {
			m := &dockerHostedStorageModel{}
			m.MapFromApi(&sonatyperepo.DockerHostedStorageAttributes{BlobStoreName: blobStoreName, WritePolicy: common.WRITE_POLICY_ALLOW})
			return m.BlobStoreName
		},
		"hosted repository": func(blobStoreName string) types.String {
			m := &RepositoryNpmHostedModel{}
			m.mapSimpleApiHostedRepository(sonatyperepo.SimpleApiHostedRepository{
				Name:    &TEST_HOSTED_REPO_NAME,
				Storage: sonatyperepo.HostedStorageAttributes{BlobStoreName: blobStoreName},
			})
			return m.Storage.BlobStoreName
		},
	}
	for modelName, mapFromApi := range storageModels {
		for _, tt := range tests {
			t.Run(modelName+"/"+tt.name, func(t *testing.T) {
				got := mapFromApi(tt.blobStoreName)
				assert.True(t, tt.want.Equal(got), "got %s, want %s", got, tt.want)
			})
		}
	}
}

// TestModelRepositoryStorageBlobStoreNameRoundTrip checks that a null blob_store_name, as on Nexus Repository
// Cloud, survives a write and a read unchanged.
func TestModelRepositoryStorageBlobStoreNameRoundTrip(t *testing.T) {
	planned := repositoryStorageModel{BlobStoreName: types.StringNull(), StrictContentTypeValidation: types.BoolValue(true)}
	api := &sonatyperepo.StorageAttributes{}
	planned.MapToApi(api)

	read := repositoryStorageModel{}
	read.MapFromApi(api)

	assert.True(t, read.BlobStoreName.IsNull())
	assert.Equal(t, planned, read)
}
