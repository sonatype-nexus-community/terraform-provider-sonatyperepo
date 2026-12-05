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

// Yum repository methods the Cloud adapter does not implement yet. Replace this file with
// repository_management_service_cloud_yum.go, following repository_management_service_cloud_maven.go.

func (s *repositoryManagementServiceCloud) CreateYumGroupRepository(_ context.Context, _ sonatyperepoV382.YumGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Yum", "group")
}

func (s *repositoryManagementServiceCloud) GetYumGroupRepository(_ context.Context, _ string) (*sonatyperepoV382.YumGroupApiRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Yum", "group")
}

func (s *repositoryManagementServiceCloud) UpdateYumGroupRepository(_ context.Context, _ string, _ sonatyperepoV382.YumGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Yum", "group")
}

func (s *repositoryManagementServiceCloud) CreateYumHostedRepository(_ context.Context, _ sonatyperepoV382.YumHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Yum", "hosted")
}

func (s *repositoryManagementServiceCloud) GetYumHostedRepository(_ context.Context, _ string) (*sonatyperepoV382.YumHostedApiRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Yum", "hosted")
}

func (s *repositoryManagementServiceCloud) UpdateYumHostedRepository(_ context.Context, _ string, _ sonatyperepoV382.YumHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Yum", "hosted")
}

func (s *repositoryManagementServiceCloud) CreateYumProxyRepository(_ context.Context, _ sonatyperepoV382.YumProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Yum", "proxy")
}

func (s *repositoryManagementServiceCloud) GetYumProxyRepository(_ context.Context, _ string) (*sonatyperepoV382.YumProxyApiRepository, *FirewallMode, *http.Response, error) {
	return nil, nil, nil, cloudNotYetImplemented("Yum", "proxy")
}

func (s *repositoryManagementServiceCloud) UpdateYumProxyRepository(_ context.Context, _ string, _ sonatyperepoV382.YumProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Yum", "proxy")
}
