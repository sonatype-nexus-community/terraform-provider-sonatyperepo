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

// npm repository methods the Cloud adapter does not implement yet. Replace this file with
// repository_management_service_cloud_npm.go, following repository_management_service_cloud_maven.go.

func (s *repositoryManagementServiceCloud) CreateNpmGroupRepository(_ context.Context, _ sonatyperepoV382.NpmGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("npm", "group")
}

func (s *repositoryManagementServiceCloud) GetNpmGroupRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiGroupDeployRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("npm", "group")
}

func (s *repositoryManagementServiceCloud) UpdateNpmGroupRepository(_ context.Context, _ string, _ sonatyperepoV382.NpmGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("npm", "group")
}

func (s *repositoryManagementServiceCloud) CreateNpmHostedRepository(_ context.Context, _ sonatyperepoV382.NpmHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("npm", "hosted")
}

func (s *repositoryManagementServiceCloud) GetNpmHostedRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiHostedRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("npm", "hosted")
}

func (s *repositoryManagementServiceCloud) UpdateNpmHostedRepository(_ context.Context, _ string, _ sonatyperepoV382.NpmHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("npm", "hosted")
}

func (s *repositoryManagementServiceCloud) CreateNpmProxyRepository(_ context.Context, _ sonatyperepoV382.NpmProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("npm", "proxy")
}

func (s *repositoryManagementServiceCloud) GetNpmProxyRepository(_ context.Context, _ string) (*sonatyperepoV382.NpmProxyApiRepository, *FirewallMode, *http.Response, error) {
	return nil, nil, nil, cloudNotYetImplemented("npm", "proxy")
}

func (s *repositoryManagementServiceCloud) UpdateNpmProxyRepository(_ context.Context, _ string, _ sonatyperepoV382.NpmProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("npm", "proxy")
}
