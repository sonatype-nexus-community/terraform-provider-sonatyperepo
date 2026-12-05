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

// PyPI repository methods the Cloud adapter does not implement yet. Replace this file with
// repository_management_service_cloud_pypi.go, following repository_management_service_cloud_maven.go.

func (s *repositoryManagementServiceCloud) CreatePypiGroupRepository(_ context.Context, _ sonatyperepoV382.PypiGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("PyPI", "group")
}

func (s *repositoryManagementServiceCloud) GetPypiGroupRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiGroupDeployRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("PyPI", "group")
}

func (s *repositoryManagementServiceCloud) UpdatePypiGroupRepository(_ context.Context, _ string, _ sonatyperepoV382.PypiGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("PyPI", "group")
}

func (s *repositoryManagementServiceCloud) CreatePypiHostedRepository(_ context.Context, _ sonatyperepoV382.PypiHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("PyPI", "hosted")
}

func (s *repositoryManagementServiceCloud) GetPypiHostedRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiHostedRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("PyPI", "hosted")
}

func (s *repositoryManagementServiceCloud) UpdatePypiHostedRepository(_ context.Context, _ string, _ sonatyperepoV382.PypiHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("PyPI", "hosted")
}

func (s *repositoryManagementServiceCloud) CreatePypiProxyRepository(_ context.Context, _ sonatyperepoV382.PypiProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("PyPI", "proxy")
}

func (s *repositoryManagementServiceCloud) GetPypiProxyRepository(_ context.Context, _ string) (*sonatyperepoV382.PyPiProxyApiRepository, *FirewallMode, *http.Response, error) {
	return nil, nil, nil, cloudNotYetImplemented("PyPI", "proxy")
}

func (s *repositoryManagementServiceCloud) UpdatePypiProxyRepository(_ context.Context, _ string, _ sonatyperepoV382.PypiProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("PyPI", "proxy")
}
