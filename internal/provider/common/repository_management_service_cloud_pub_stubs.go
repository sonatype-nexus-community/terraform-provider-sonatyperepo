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

// Pub repository methods the Cloud adapter does not implement yet. Replace this file with
// repository_management_service_cloud_pub.go, following repository_management_service_cloud_maven.go.

func (s *repositoryManagementServiceCloud) CreatePubGroupRepository(_ context.Context, _ sonatyperepoV382.PubGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Pub", "group")
}

func (s *repositoryManagementServiceCloud) GetPubGroupRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiGroupRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Pub", "group")
}

func (s *repositoryManagementServiceCloud) UpdatePubGroupRepository(_ context.Context, _ string, _ sonatyperepoV382.PubGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Pub", "group")
}

func (s *repositoryManagementServiceCloud) CreatePubHostedRepository(_ context.Context, _ sonatyperepoV382.PubHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Pub", "hosted")
}

func (s *repositoryManagementServiceCloud) GetPubHostedRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiHostedRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Pub", "hosted")
}

func (s *repositoryManagementServiceCloud) UpdatePubHostedRepository(_ context.Context, _ string, _ sonatyperepoV382.PubHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Pub", "hosted")
}

func (s *repositoryManagementServiceCloud) CreatePubProxyRepository(_ context.Context, _ sonatyperepoV382.PubProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Pub", "proxy")
}

func (s *repositoryManagementServiceCloud) GetPubProxyRepository(_ context.Context, _ string) (*sonatyperepoV382.SimpleApiProxyRepository, *FirewallMode, *http.Response, error) {
	return nil, nil, nil, cloudNotYetImplemented("Pub", "proxy")
}

func (s *repositoryManagementServiceCloud) UpdatePubProxyRepository(_ context.Context, _ string, _ sonatyperepoV382.PubProxyRepositoryApiRequest, _ *FirewallMode) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Pub", "proxy")
}
