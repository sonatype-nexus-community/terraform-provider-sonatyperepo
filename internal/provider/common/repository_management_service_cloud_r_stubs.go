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

// R repository methods the Cloud adapter does not implement yet. Replace this file with
// repository_management_service_cloud_r.go, following repository_management_service_cloud_maven.go.

func (s *repositoryManagementServiceCloud) CreateRGroupRepository(_ context.Context, _ sonatyperepoV382.RGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("R", "group")
}

func (s *repositoryManagementServiceCloud) GetRGroupRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiGroupRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("R", "group")
}

func (s *repositoryManagementServiceCloud) UpdateRGroupRepository(_ context.Context, _ string, _ sonatyperepoV382.RGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("R", "group")
}

func (s *repositoryManagementServiceCloud) CreateRHostedRepository(_ context.Context, _ sonatyperepoV382.RHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("R", "hosted")
}

func (s *repositoryManagementServiceCloud) GetRHostedRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiHostedRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("R", "hosted")
}

func (s *repositoryManagementServiceCloud) UpdateRHostedRepository(_ context.Context, _ string, _ sonatyperepoV382.RHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("R", "hosted")
}

func (s *repositoryManagementServiceCloud) CreateRProxyRepository(_ context.Context, _ sonatyperepoV382.RProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("R", "proxy")
}

func (s *repositoryManagementServiceCloud) GetRProxyRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiProxyRepository, *FirewallMode, *http.Response, error) {
	return nil, nil, nil, cloudNotYetImplemented("R", "proxy")
}

func (s *repositoryManagementServiceCloud) UpdateRProxyRepository(_ context.Context, _ string, _ sonatyperepoV382.RProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("R", "proxy")
}
