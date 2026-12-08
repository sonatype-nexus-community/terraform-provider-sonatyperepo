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
	"terraform-provider-sonatyperepo/internal/provider/common"

	"github.com/hashicorp/terraform-plugin-framework/types"

	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

type RepositoryModel struct {
	Name   types.String `tfsdk:"name"`
	Format types.String `tfsdk:"format"`
	Type   types.String `tfsdk:"type"`
	Url    types.String `tfsdk:"url"`
}

type RepositoriesModel struct {
	Repositories []RepositoryModel `tfsdk:"repositories"`
}

type BasicRepositoryModel struct {
	Name        types.String            `tfsdk:"name"`
	Online      types.Bool              `tfsdk:"online"`
	Url         types.String            `tfsdk:"url"`
	Cleanup     *RepositoryCleanupModel `tfsdk:"cleanup"`
	LastUpdated types.String            `tfsdk:"last_updated"`
}

type RepositoryCleanupModel struct {
	PolicyNames []types.String `tfsdk:"policy_names"`
}

func (m *RepositoryCleanupModel) MapFromApi(api *sonatyperepo.CleanupPolicyAttributes) RepositoryCleanupModel {
	if api != nil && len(api.PolicyNames) > 0 {
		m = NewRepositoryCleanupModel()
		mapCleanupFromApi(api, m)
	} else {
		m = nil
	}
	return *m
}

func NewRepositoryCleanupModel() *RepositoryCleanupModel {
	return &RepositoryCleanupModel{
		PolicyNames: make([]types.String, 0),
	}
}

func mapCleanupFromApi(api *sonatyperepo.CleanupPolicyAttributes, m *RepositoryCleanupModel) {
	for _, p := range api.GetPolicyNames() {
		m.PolicyNames = append(m.PolicyNames, types.StringValue(p))
	}
}

func mapCleanupToApi(m *RepositoryCleanupModel, api *sonatyperepo.CleanupPolicyAttributes) {
	if m != nil {
		for _, p := range m.PolicyNames {
			api.PolicyNames = append(api.PolicyNames, p.ValueString())
		}
	}
}

// repositoryStorageModel
// ----------------------------------------
type repositoryStorageModel struct {
	BlobStoreName               types.String `tfsdk:"blob_store_name"`
	StrictContentTypeValidation types.Bool   `tfsdk:"strict_content_type_validation"`
}

// blobStoreNameFromApi returns the blob_store_name of a repository read through
// common.RepositoryManagementService. A repository read from Sonatype Nexus Repository Cloud has
// no blob store (the Cloud API has none), which the read reports as an absent blob store name
// (see common.IsAbsentBlobStoreName): blob_store_name is then null, never that marker value.
func blobStoreNameFromApi(blobStoreName string) types.String {
	if common.IsAbsentBlobStoreName(blobStoreName) {
		return types.StringNull()
	}
	return types.StringValue(blobStoreName)
}

func (m *repositoryStorageModel) MapFromApi(api *sonatyperepo.StorageAttributes) {
	m.BlobStoreName = blobStoreNameFromApi(api.BlobStoreName)
	m.StrictContentTypeValidation = types.BoolValue(api.StrictContentTypeValidation)

}

func (m *repositoryStorageModel) MapToApi(api *sonatyperepo.StorageAttributes) {
	api.BlobStoreName = m.BlobStoreName.ValueString()
	api.StrictContentTypeValidation = m.StrictContentTypeValidation.ValueBool()
}
