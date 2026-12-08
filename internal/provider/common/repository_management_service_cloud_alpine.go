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

// Alpine repositories on Sonatype Nexus Repository Cloud, following repository_management_service_cloud_maven.go.
// Where the Cloud API differs from the V382 shapes:
//   - Reads have no blob store name (see IsAbsentBlobStoreName).
//   - Group and proxy storage has no writePolicy, and proxy httpClient.authentication has no
//     preemptive. Both are dropped on write and left nil on read.
//   - alpineSigning.keypair is optional in V382 but required by Cloud, so an alpineSigning without
//     a keypair is sent with an empty one, as on V397.
//   - The proxy routing rule is routingRuleName, not the V382 request's routingRule, so it is copied
//     across explicitly, as the V397 adapter does. The V382 proxy read's routingRule is left nil.
//   - The proxy firewall mode is the inline firewall.mode, as on V397.

func (s *repositoryManagementServiceCloud) CreateAlpineGroupRepository(ctx context.Context, body sonatyperepoV382.AlpineGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.AlpineGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesAlpineGroup(ctx).AlpineGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetAlpineGroupRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.AlpineGroupApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetAlpineGroupRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.AlpineGroupApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateAlpineGroupRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.AlpineGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.AlpineGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateAlpineGroupRepository(ctx, repositoryName).AlpineGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateAlpineHostedRepository(ctx context.Context, body sonatyperepoV382.AlpineHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.AlpineHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesAlpineHosted(ctx).AlpineHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetAlpineHostedRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.AlpineHostedApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetAlpineHostedRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.AlpineHostedApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateAlpineHostedRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.AlpineHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.AlpineHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateAlpineHostedRepository(ctx, repositoryName).AlpineHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateAlpineProxyRepository(ctx context.Context, body sonatyperepoV382.AlpineProxyRepositoryApiRequest, firewallMode *FirewallMode) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.AlpineProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	if firewallMode != nil {
		cloudBody.Firewall = &sonatyperepoCloud.FirewallAttributes{Mode: (*string)(firewallMode)}
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesAlpineProxy(ctx).AlpineProxyRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetAlpineProxyRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.AlpineProxyApiRepository, *FirewallMode, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetAlpineProxyRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, nil, httpResponse, err
	}
	var firewallMode *FirewallMode
	if apiCloud.Firewall != nil {
		firewallMode = (*FirewallMode)(apiCloud.Firewall.Mode)
	}
	var result sonatyperepoV382.AlpineProxyApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, nil, httpResponse, err
	}
	return &result, firewallMode, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateAlpineProxyRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.AlpineProxyRepositoryApiRequest, firewallMode *FirewallMode) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.AlpineProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	if firewallMode != nil {
		cloudBody.Firewall = &sonatyperepoCloud.FirewallAttributes{Mode: (*string)(firewallMode)}
	}
	return s.client.RepositoryManagementAPI.UpdateAlpineProxyRepository(ctx, repositoryName).AlpineProxyRepositoryApiRequest(cloudBody).Execute()
}
