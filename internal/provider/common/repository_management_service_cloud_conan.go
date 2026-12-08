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

// Conan group, hosted and proxy repositories on Sonatype Nexus Repository Cloud, following
// repository_management_service_cloud_maven.go. As on the V397 adapter, a proxy request's
// routingRule is sent as routingRuleName and firewallMode as firewall.mode, and a proxy read
// returns firewall.mode as the *FirewallMode. A read has no blob store name (see
// IsAbsentBlobStoreName). Fields the Cloud API does not have, dropped on write and left empty
// on read:
//   - httpClient.authentication.preemptive (proxy)
//   - storage.writePolicy (group and proxy)
//   - routingRule on the proxy read; the rule is read from routingRuleName, as on-premise

func (s *repositoryManagementServiceCloud) CreateConanGroupRepository(ctx context.Context, body sonatyperepoV382.ConanGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ConanGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesConanGroup(ctx).ConanGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetConanGroupRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.SimpleApiGroupDeployRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetConanGroupRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.SimpleApiGroupDeployRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateConanGroupRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.ConanGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ConanGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateConanGroupRepository(ctx, repositoryName).ConanGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateConanHostedRepository(ctx context.Context, body sonatyperepoV382.ConanHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ConanHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesConanHosted(ctx).ConanHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetConanHostedRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.SimpleApiHostedRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetConanHostedRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.SimpleApiHostedRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateConanHostedRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.ConanHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ConanHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateConanHostedRepository(ctx, repositoryName).ConanHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateConanProxyRepository(ctx context.Context, body sonatyperepoV382.ConanProxyRepositoryApiRequest, firewallMode *FirewallMode) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ConanProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	if firewallMode != nil {
		cloudBody.Firewall = &sonatyperepoCloud.FirewallAttributes{Mode: (*string)(firewallMode)}
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesConanProxy(ctx).ConanProxyRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetConanProxyRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.ConanProxyApiRepository, *FirewallMode, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetConanProxyRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, nil, httpResponse, err
	}
	var firewallMode *FirewallMode
	if apiCloud.Firewall != nil {
		firewallMode = (*FirewallMode)(apiCloud.Firewall.Mode)
	}
	var result sonatyperepoV382.ConanProxyApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, nil, httpResponse, err
	}
	return &result, firewallMode, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateConanProxyRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.ConanProxyRepositoryApiRequest, firewallMode *FirewallMode) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ConanProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	if firewallMode != nil {
		cloudBody.Firewall = &sonatyperepoCloud.FirewallAttributes{Mode: (*string)(firewallMode)}
	}
	return s.client.RepositoryManagementAPI.UpdateConanProxyRepository(ctx, repositoryName).ConanProxyRepositoryApiRequest(cloudBody).Execute()
}
