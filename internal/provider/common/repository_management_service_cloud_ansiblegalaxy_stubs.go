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

// Ansible Galaxy repository methods the Cloud adapter does not implement yet. Replace this file with
// repository_management_service_cloud_ansiblegalaxy.go, following repository_management_service_cloud_maven.go.

func (s *repositoryManagementServiceCloud) CreateAnsiblegalaxyGroupRepository(_ context.Context, _ sonatyperepoV382.AnsibleGalaxyGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Ansible Galaxy", "group")
}

func (s *repositoryManagementServiceCloud) GetAnsiblegalaxyGroupRepository(_ context.Context, _ string) (*sonatyperepoV382.AnsibleGalaxyGroupApiRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Ansible Galaxy", "group")
}

func (s *repositoryManagementServiceCloud) UpdateAnsiblegalaxyGroupRepository(_ context.Context, _ string, _ sonatyperepoV382.AnsibleGalaxyGroupRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Ansible Galaxy", "group")
}

func (s *repositoryManagementServiceCloud) CreateAnsiblegalaxyHostedRepository(_ context.Context, _ sonatyperepoV382.AnsibleGalaxyHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Ansible Galaxy", "hosted")
}

func (s *repositoryManagementServiceCloud) GetAnsiblegalaxyHostedRepository(_ context.Context, _ string) (*sonatyperepoV382.AnsibleGalaxyHostedApiRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Ansible Galaxy", "hosted")
}

func (s *repositoryManagementServiceCloud) UpdateAnsiblegalaxyHostedRepository(_ context.Context, _ string, _ sonatyperepoV382.AnsibleGalaxyHostedRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Ansible Galaxy", "hosted")
}

func (s *repositoryManagementServiceCloud) CreateAnsiblegalaxyProxyRepository(_ context.Context, _ sonatyperepoV382.AnsibleGalaxyProxyRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Ansible Galaxy", "proxy")
}

func (s *repositoryManagementServiceCloud) GetAnsiblegalaxyProxyRepository(_ context.Context, _ string) (*sonatyperepoV382.AnsibleGalaxyProxyApiRepository, *http.Response, error) {
	return nil, nil, cloudNotYetImplemented("Ansible Galaxy", "proxy")
}

func (s *repositoryManagementServiceCloud) UpdateAnsiblegalaxyProxyRepository(_ context.Context, _ string, _ sonatyperepoV382.AnsibleGalaxyProxyRepositoryApiRequest) (*http.Response, error) {
	return nil, cloudNotYetImplemented("Ansible Galaxy", "proxy")
}
