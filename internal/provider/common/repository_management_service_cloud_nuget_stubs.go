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

// NuGet repository methods the Cloud adapter does not implement yet. Replace this file with
// repository_management_service_cloud_nuget.go, following repository_management_service_cloud_maven.go.

func (s *repositoryManagementServiceCloud) CreateNugetGroupRepository(_ context.Context, _ sonatyperepoV382.NugetGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("NuGet", "group")
}

func (s *repositoryManagementServiceCloud) GetNugetGroupRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiGroupRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("NuGet", "group")
}

func (s *repositoryManagementServiceCloud) UpdateNugetGroupRepository(_ context.Context, _ string, _ sonatyperepoV382.NugetGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("NuGet", "group")
}

func (s *repositoryManagementServiceCloud) CreateNugetHostedRepository(_ context.Context, _ sonatyperepoV382.NugetHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("NuGet", "hosted")
}

func (s *repositoryManagementServiceCloud) GetNugetHostedRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiHostedRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("NuGet", "hosted")
}

func (s *repositoryManagementServiceCloud) UpdateNugetHostedRepository(_ context.Context, _ string, _ sonatyperepoV382.NugetHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("NuGet", "hosted")
}

func (s *repositoryManagementServiceCloud) CreateNugetProxyRepository(_ context.Context, _ sonatyperepoV382.NugetProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("NuGet", "proxy")
}

func (s *repositoryManagementServiceCloud) GetNugetProxyRepository(_ context.Context, _ string) (*sonatyperepoV382.NugetProxyApiRepository, *FirewallMode, *http.Response, error) {
	return nil, nil, nil, cloudNotYetImplemented("NuGet", "proxy")
}

func (s *repositoryManagementServiceCloud) UpdateNugetProxyRepository(_ context.Context, _ string, _ sonatyperepoV382.NugetProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("NuGet", "proxy")
}
