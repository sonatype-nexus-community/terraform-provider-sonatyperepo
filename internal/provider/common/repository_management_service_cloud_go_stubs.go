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

// Go repository methods the Cloud adapter does not implement yet. Replace this file with
// repository_management_service_cloud_go.go, following repository_management_service_cloud_maven.go.

func (s *repositoryManagementServiceCloud) CreateGoGroupRepository(_ context.Context, _ sonatyperepoV382.GolangGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Go", "group")
}

func (s *repositoryManagementServiceCloud) GetGoGroupRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiGroupRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Go", "group")
}

func (s *repositoryManagementServiceCloud) UpdateGoGroupRepository(_ context.Context, _ string, _ sonatyperepoV382.GolangGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Go", "group")
}

func (s *repositoryManagementServiceCloud) CreateGoHostedRepository(_ context.Context, _ sonatyperepoV382.GolangHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Go", "hosted")
}

func (s *repositoryManagementServiceCloud) GetGoHostedRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiHostedRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Go", "hosted")
}

func (s *repositoryManagementServiceCloud) UpdateGoHostedRepository(_ context.Context, _ string, _ sonatyperepoV382.GolangHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Go", "hosted")
}

func (s *repositoryManagementServiceCloud) CreateGoProxyRepository(_ context.Context, _ sonatyperepoV382.GolangProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Go", "proxy")
}

func (s *repositoryManagementServiceCloud) GetGoProxyRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiProxyRepository, *FirewallMode, *http.Response, error) {
	return nil, nil, nil, cloudNotYetImplemented("Go", "proxy")
}

func (s *repositoryManagementServiceCloud) UpdateGoProxyRepository(_ context.Context, _ string, _ sonatyperepoV382.GolangProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Go", "proxy")
}
