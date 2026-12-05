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
	"context"
	"net/http"
)

// OCI repository methods the Cloud adapter does not implement yet. Replace this file with
// repository_management_service_cloud_oci.go, following repository_management_service_cloud_maven.go.

func (s *repositoryManagementServiceCloud) CreateOciGroupRepository(_ context.Context, _ OciGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("OCI", "group")
}

func (s *repositoryManagementServiceCloud) GetOciGroupRepository(_ context.Context, _ string) (*OciGroupApiRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("OCI", "group")
}

func (s *repositoryManagementServiceCloud) UpdateOciGroupRepository(_ context.Context, _ string, _ OciGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("OCI", "group")
}

func (s *repositoryManagementServiceCloud) CreateOciHostedRepository(_ context.Context, _ OciHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("OCI", "hosted")
}

func (s *repositoryManagementServiceCloud) GetOciHostedRepository(_ context.Context, _ string) (*OciHostedApiRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("OCI", "hosted")
}

func (s *repositoryManagementServiceCloud) UpdateOciHostedRepository(_ context.Context, _ string, _ OciHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("OCI", "hosted")
}

func (s *repositoryManagementServiceCloud) CreateOciProxyRepository(_ context.Context, _ OciProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("OCI", "proxy")
}

func (s *repositoryManagementServiceCloud) GetOciProxyRepository(_ context.Context, _ string) (*OciProxyApiRepository, *FirewallMode, *http.Response, error) {
	return nil, nil, nil, cloudNotYetImplemented("OCI", "proxy")
}

func (s *repositoryManagementServiceCloud) UpdateOciProxyRepository(_ context.Context, _ string, _ OciProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("OCI", "proxy")
}
