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

// Cargo repository methods the Cloud adapter does not implement yet. Replace this file with
// repository_management_service_cloud_cargo.go, following repository_management_service_cloud_maven.go.

func (s *repositoryManagementServiceCloud) CreateCargoGroupRepository(_ context.Context, _ sonatyperepoV382.CargoGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Cargo", "group")
}

func (s *repositoryManagementServiceCloud) GetCargoGroupRepository(_ context.Context, _ string) (*sonatyperepoV382.CargoGroupApiRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Cargo", "group")
}

func (s *repositoryManagementServiceCloud) UpdateCargoGroupRepository(_ context.Context, _ string, _ sonatyperepoV382.CargoGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Cargo", "group")
}

func (s *repositoryManagementServiceCloud) CreateCargoHostedRepository(_ context.Context, _ sonatyperepoV382.CargoHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Cargo", "hosted")
}

func (s *repositoryManagementServiceCloud) GetCargoHostedRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiHostedRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Cargo", "hosted")
}

func (s *repositoryManagementServiceCloud) UpdateCargoHostedRepository(_ context.Context, _ string, _ sonatyperepoV382.CargoHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Cargo", "hosted")
}

func (s *repositoryManagementServiceCloud) CreateCargoProxyRepository(_ context.Context, _ sonatyperepoV382.CargoProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Cargo", "proxy")
}

func (s *repositoryManagementServiceCloud) GetCargoProxyRepository(_ context.Context, _ string) (*sonatyperepoV382.CargoProxyApiRepository, *FirewallMode, *http.Response, error) {
	return nil, nil, nil, cloudNotYetImplemented("Cargo", "proxy")
}

func (s *repositoryManagementServiceCloud) UpdateCargoProxyRepository(_ context.Context, _ string, _ sonatyperepoV382.CargoProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Cargo", "proxy")
}
