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

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

// Git LFS hosted repositories on Sonatype Nexus Repository Cloud, following
// repository_management_service_cloud_maven.go. A read has no blob store name (see
// IsAbsentBlobStoreName); every other field has the same name and shape as on V382.

func (s *repositoryManagementServiceCloud) CreateGitlfsHostedRepository(ctx context.Context, body sonatyperepoV382.GitLfsHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.GitLfsHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesGitlfsHosted(ctx).GitLfsHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetGitlfsHostedRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.SimpleApiHostedRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetGitlfsHostedRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.SimpleApiHostedRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateGitlfsHostedRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.GitLfsHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.GitLfsHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateGitlfsHostedRepository(ctx, repositoryName).GitLfsHostedRepositoryApiRequest(cloudBody).Execute()
}
