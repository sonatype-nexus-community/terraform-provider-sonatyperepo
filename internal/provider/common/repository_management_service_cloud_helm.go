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

// Helm group, hosted and proxy repositories on Sonatype Nexus Repository Cloud, following
// repository_management_service_cloud_maven.go. As on the V397 adapter, a proxy request's
// routingRule is sent as routingRuleName. A read has no blob store name (see
// IsAbsentBlobStoreName). Fields the Cloud API does not have, dropped on write and left empty
// on read:
//   - httpClient.authentication.preemptive (proxy)
//   - storage.writePolicy (group and proxy)
//
// Cloud Helm proxies do have firewall.mode, but the Helm proxy methods of
// RepositoryManagementService carry no *FirewallMode (as on the V397 adapter), so it is never
// sent and is dropped from a read.

func (s *repositoryManagementServiceCloud) CreateHelmGroupRepository(ctx context.Context, body sonatyperepoV382.HelmGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.HelmGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesHelmGroup(ctx).HelmGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetHelmGroupRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.SimpleApiGroupRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetHelmGroupRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.SimpleApiGroupRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateHelmGroupRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.HelmGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.HelmGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateHelmGroupRepository(ctx, repositoryName).HelmGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateHelmHostedRepository(ctx context.Context, body sonatyperepoV382.HelmHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.HelmHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesHelmHosted(ctx).HelmHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetHelmHostedRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.SimpleApiHostedRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetHelmHostedRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.SimpleApiHostedRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateHelmHostedRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.HelmHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.HelmHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateHelmHostedRepository(ctx, repositoryName).HelmHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateHelmProxyRepository(ctx context.Context, body sonatyperepoV382.HelmProxyRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.HelmProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	return s.client.RepositoryManagementAPI.CreateRepositoriesHelmProxy(ctx).HelmProxyRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetHelmProxyRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.SimpleApiProxyRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetHelmProxyRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.SimpleApiProxyRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateHelmProxyRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.HelmProxyRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.HelmProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	return s.client.RepositoryManagementAPI.UpdateHelmProxyRepository(ctx, repositoryName).HelmProxyRepositoryApiRequest(cloudBody).Execute()
}
