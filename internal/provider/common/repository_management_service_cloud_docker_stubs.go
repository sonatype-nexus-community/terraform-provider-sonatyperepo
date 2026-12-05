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

// Docker repository methods the Cloud adapter does not implement yet. Replace this file with
// repository_management_service_cloud_docker.go, following repository_management_service_cloud_maven.go.

func (s *repositoryManagementServiceCloud) CreateDockerGroupRepository(_ context.Context, _ sonatyperepoV382.DockerGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Docker", "group")
}

func (s *repositoryManagementServiceCloud) GetDockerGroupRepository(_ context.Context, _ string) (*sonatyperepoV382.DockerGroupApiRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Docker", "group")
}

func (s *repositoryManagementServiceCloud) UpdateDockerGroupRepository(_ context.Context, _ string, _ sonatyperepoV382.DockerGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Docker", "group")
}

func (s *repositoryManagementServiceCloud) CreateDockerHostedRepository(_ context.Context, _ sonatyperepoV382.DockerHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Docker", "hosted")
}

func (s *repositoryManagementServiceCloud) GetDockerHostedRepository(_ context.Context, _ string) (*sonatyperepoV382.DockerHostedApiRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Docker", "hosted")
}

func (s *repositoryManagementServiceCloud) UpdateDockerHostedRepository(_ context.Context, _ string, _ sonatyperepoV382.DockerHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Docker", "hosted")
}

func (s *repositoryManagementServiceCloud) CreateDockerProxyRepository(_ context.Context, _ sonatyperepoV382.DockerProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Docker", "proxy")
}

func (s *repositoryManagementServiceCloud) GetDockerProxyRepository(_ context.Context, _ string) (*sonatyperepoV382.DockerProxyApiRepository, *FirewallMode, *http.Response, error) {
	return nil, nil, nil, cloudNotYetImplemented("Docker", "proxy")
}

func (s *repositoryManagementServiceCloud) UpdateDockerProxyRepository(_ context.Context, _ string, _ sonatyperepoV382.DockerProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Docker", "proxy")
}
