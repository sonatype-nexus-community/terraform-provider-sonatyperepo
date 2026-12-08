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

// Yum repositories on Sonatype Nexus Repository Cloud, bridged as repository_management_service_cloud_maven.go
// describes. A Yum proxy read sets the V382 RoutingRuleName, from Cloud's routingRuleName, and
// leaves the V382 RoutingRule nil, as a V397 read does. Cloud's Yum proxy httpClient.authentication
// has no preemptive, as on-premise (see GH-493), so a V382 preemptive is dropped.

func (s *repositoryManagementServiceCloud) CreateYumGroupRepository(ctx context.Context, body sonatyperepoV382.YumGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.YumGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesYumGroup(ctx).YumGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetYumGroupRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.YumGroupApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetYumGroupRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.YumGroupApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateYumGroupRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.YumGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.YumGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateYumGroupRepository(ctx, repositoryName).YumGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateYumHostedRepository(ctx context.Context, body sonatyperepoV382.YumHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.YumHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesYumHosted(ctx).YumHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetYumHostedRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.YumHostedApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetYumHostedRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.YumHostedApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateYumHostedRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.YumHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.YumHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateYumHostedRepository(ctx, repositoryName).YumHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateYumProxyRepository(ctx context.Context, body sonatyperepoV382.YumProxyRepositoryApiRequest, firewallMode *FirewallMode) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.YumProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	if firewallMode != nil {
		cloudBody.Firewall = &sonatyperepoCloud.FirewallAttributes{Mode: (*string)(firewallMode)}
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesYumProxy(ctx).YumProxyRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetYumProxyRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.YumProxyApiRepository, *FirewallMode, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetYumProxyRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, nil, httpResponse, err
	}
	var firewallMode *FirewallMode
	if apiCloud.Firewall != nil {
		firewallMode = (*FirewallMode)(apiCloud.Firewall.Mode)
	}
	var result sonatyperepoV382.YumProxyApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, nil, httpResponse, err
	}
	return &result, firewallMode, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateYumProxyRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.YumProxyRepositoryApiRequest, firewallMode *FirewallMode) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.YumProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	if firewallMode != nil {
		cloudBody.Firewall = &sonatyperepoCloud.FirewallAttributes{Mode: (*string)(firewallMode)}
	}
	return s.client.RepositoryManagementAPI.UpdateYumProxyRepository(ctx, repositoryName).YumProxyRepositoryApiRequest(cloudBody).Execute()
}
