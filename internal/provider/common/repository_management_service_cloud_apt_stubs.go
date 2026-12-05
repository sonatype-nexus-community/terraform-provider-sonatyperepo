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

// APT repository methods the Cloud adapter does not implement yet. Replace this file with
// repository_management_service_cloud_apt.go, following repository_management_service_cloud_maven.go.

func (s *repositoryManagementServiceCloud) CreateAptHostedRepository(_ context.Context, _ sonatyperepoV382.AptHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("APT", "hosted")
}

func (s *repositoryManagementServiceCloud) GetAptHostedRepository(_ context.Context, _ string) (*sonatyperepoV382.AptHostedApiRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("APT", "hosted")
}

func (s *repositoryManagementServiceCloud) UpdateAptHostedRepository(_ context.Context, _ string, _ sonatyperepoV382.AptHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("APT", "hosted")
}

func (s *repositoryManagementServiceCloud) CreateAptProxyRepository(_ context.Context, _ sonatyperepoV382.AptProxyRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("APT", "proxy")
}

func (s *repositoryManagementServiceCloud) GetAptProxyRepository(_ context.Context, _ string) (*sonatyperepoV382.AptProxyApiRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("APT", "proxy")
}

func (s *repositoryManagementServiceCloud) UpdateAptProxyRepository(_ context.Context, _ string, _ sonatyperepoV382.AptProxyRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("APT", "proxy")
}
