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

// Maven group and proxy repository methods the Cloud adapter does not implement yet. Maven hosted
// is implemented in repository_management_service_cloud_maven.go; move each method there as it
// is implemented, and delete this file once it is empty.

func (s *repositoryManagementServiceCloud) CreateMavenGroupRepository(_ context.Context, _ sonatyperepoV382.MavenGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Maven", "group")
}

func (s *repositoryManagementServiceCloud) GetMavenGroupRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiGroupRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Maven", "group")
}

func (s *repositoryManagementServiceCloud) UpdateMavenGroupRepository(_ context.Context, _ string, _ sonatyperepoV382.MavenGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Maven", "group")
}

func (s *repositoryManagementServiceCloud) CreateMavenProxyRepository(_ context.Context, _ sonatyperepoV382.MavenProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Maven", "proxy")
}

func (s *repositoryManagementServiceCloud) GetMavenProxyRepository(_ context.Context, _ string) (*sonatyperepoV382.MavenProxyApiRepository, *FirewallMode, *http.Response, error) {
	return nil, nil, nil, cloudNotYetImplemented("Maven", "proxy")
}

func (s *repositoryManagementServiceCloud) UpdateMavenProxyRepository(_ context.Context, _ string, _ sonatyperepoV382.MavenProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Maven", "proxy")
}
