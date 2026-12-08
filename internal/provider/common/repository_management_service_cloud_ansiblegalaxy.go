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

// Ansible Galaxy repositories on Sonatype Nexus Repository Cloud, following
// repository_management_service_cloud_maven.go. Where the Cloud API differs from the V382 shapes:
//   - Reads have no blob store name (see IsAbsentBlobStoreName).
//   - Group and proxy storage has no writePolicy, and proxy httpClient.authentication has no
//     preemptive. Both are dropped on write and left nil on read.
//   - The proxy routing rule is routingRuleName, not the V382 request's routingRule, so it is copied
//     across explicitly, as the V397 adapter does.
//   - Cloud's proxy has an inline firewall.mode, but these methods take no FirewallMode (as on
//     V397), so it is never sent and is ignored on read.

func (s *repositoryManagementServiceCloud) CreateAnsiblegalaxyGroupRepository(ctx context.Context, body sonatyperepoV382.AnsibleGalaxyGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.AnsibleGalaxyGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesAnsiblegalaxyGroup(ctx).AnsibleGalaxyGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetAnsiblegalaxyGroupRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.AnsibleGalaxyGroupApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetAnsiblegalaxyGroupRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.AnsibleGalaxyGroupApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateAnsiblegalaxyGroupRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.AnsibleGalaxyGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.AnsibleGalaxyGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateAnsiblegalaxyGroupRepository(ctx, repositoryName).AnsibleGalaxyGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateAnsiblegalaxyHostedRepository(ctx context.Context, body sonatyperepoV382.AnsibleGalaxyHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.AnsibleGalaxyHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesAnsiblegalaxyHosted(ctx).AnsibleGalaxyHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetAnsiblegalaxyHostedRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.AnsibleGalaxyHostedApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetAnsiblegalaxyHostedRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.AnsibleGalaxyHostedApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateAnsiblegalaxyHostedRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.AnsibleGalaxyHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.AnsibleGalaxyHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateAnsiblegalaxyHostedRepository(ctx, repositoryName).AnsibleGalaxyHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateAnsiblegalaxyProxyRepository(ctx context.Context, body sonatyperepoV382.AnsibleGalaxyProxyRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.AnsibleGalaxyProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	return s.client.RepositoryManagementAPI.CreateRepositoriesAnsiblegalaxyProxy(ctx).AnsibleGalaxyProxyRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetAnsiblegalaxyProxyRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.AnsibleGalaxyProxyApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetAnsiblegalaxyProxyRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.AnsibleGalaxyProxyApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateAnsiblegalaxyProxyRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.AnsibleGalaxyProxyRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.AnsibleGalaxyProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	return s.client.RepositoryManagementAPI.UpdateAnsiblegalaxyProxyRepository(ctx, repositoryName).AnsibleGalaxyProxyRepositoryApiRequest(cloudBody).Execute()
}
