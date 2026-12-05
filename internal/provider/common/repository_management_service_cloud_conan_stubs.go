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

	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

// Conan repository methods the Cloud adapter does not implement yet. Replace this file with
// repository_management_service_cloud_conan.go, following repository_management_service_cloud_maven.go.

func (s *repositoryManagementServiceCloud) CreateConanGroupRepository(_ context.Context, _ sonatyperepoV382.ConanGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Conan", "group")
}

func (s *repositoryManagementServiceCloud) GetConanGroupRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiGroupDeployRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Conan", "group")
}

func (s *repositoryManagementServiceCloud) UpdateConanGroupRepository(_ context.Context, _ string, _ sonatyperepoV382.ConanGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Conan", "group")
}

func (s *repositoryManagementServiceCloud) CreateConanHostedRepository(_ context.Context, _ sonatyperepoV382.ConanHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Conan", "hosted")
}

func (s *repositoryManagementServiceCloud) GetConanHostedRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiHostedRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Conan", "hosted")
}

func (s *repositoryManagementServiceCloud) UpdateConanHostedRepository(_ context.Context, _ string, _ sonatyperepoV382.ConanHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Conan", "hosted")
}

func (s *repositoryManagementServiceCloud) CreateConanProxyRepository(_ context.Context, _ sonatyperepoV382.ConanProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Conan", "proxy")
}

func (s *repositoryManagementServiceCloud) GetConanProxyRepository(_ context.Context, _ string) (*sonatyperepoV382.ConanProxyApiRepository, *FirewallMode, *http.Response, error) {
	return nil, nil, nil, cloudNotYetImplemented("Conan", "proxy")
}

func (s *repositoryManagementServiceCloud) UpdateConanProxyRepository(_ context.Context, _ string, _ sonatyperepoV382.ConanProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Conan", "proxy")
}
