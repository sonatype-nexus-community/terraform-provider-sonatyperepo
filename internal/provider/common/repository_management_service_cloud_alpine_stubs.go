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

// Alpine repository methods the Cloud adapter does not implement yet. Replace this file with
// repository_management_service_cloud_alpine.go, following repository_management_service_cloud_maven.go.

func (s *repositoryManagementServiceCloud) CreateAlpineGroupRepository(_ context.Context, _ sonatyperepoV382.AlpineGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Alpine", "group")
}

func (s *repositoryManagementServiceCloud) GetAlpineGroupRepository(_ context.Context, _ string) (*sonatyperepoV382.AlpineGroupApiRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Alpine", "group")
}

func (s *repositoryManagementServiceCloud) UpdateAlpineGroupRepository(_ context.Context, _ string, _ sonatyperepoV382.AlpineGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Alpine", "group")
}

func (s *repositoryManagementServiceCloud) CreateAlpineHostedRepository(_ context.Context, _ sonatyperepoV382.AlpineHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Alpine", "hosted")
}

func (s *repositoryManagementServiceCloud) GetAlpineHostedRepository(_ context.Context, _ string) (*sonatyperepoV382.AlpineHostedApiRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Alpine", "hosted")
}

func (s *repositoryManagementServiceCloud) UpdateAlpineHostedRepository(_ context.Context, _ string, _ sonatyperepoV382.AlpineHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Alpine", "hosted")
}

func (s *repositoryManagementServiceCloud) CreateAlpineProxyRepository(_ context.Context, _ sonatyperepoV382.AlpineProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Alpine", "proxy")
}

func (s *repositoryManagementServiceCloud) GetAlpineProxyRepository(_ context.Context, _ string) (*sonatyperepoV382.AlpineProxyApiRepository, *FirewallMode, *http.Response, error) {
	return nil, nil, nil, cloudNotYetImplemented("Alpine", "proxy")
}

func (s *repositoryManagementServiceCloud) UpdateAlpineProxyRepository(_ context.Context, _ string, _ sonatyperepoV382.AlpineProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Alpine", "proxy")
}
