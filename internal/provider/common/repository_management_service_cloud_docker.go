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

// Docker group, hosted and proxy repositories on Sonatype Nexus Repository Cloud, following
// repository_management_service_cloud_maven.go: requests go through cloudWriteBridge, responses
// through cloudReadBridge. Where Cloud's Docker API differs from the V382 types:
//   - storage.blobStoreName is never sent, and a read has no blob store name (see
//     IsAbsentBlobStoreName). Group and proxy storage also has no writePolicy, so
//     Storage.WritePolicy is never sent and a read leaves it nil.
//   - docker.forceBasicAuth is not part of Cloud's Docker attributes. It is never sent, and a
//     read leaves Docker.ForceBasicAuth false.
//   - Proxy httpClient.authentication.preemptive is not part of Cloud's Docker proxy API. It is
//     never sent, and a read leaves it nil.
//   - Cloud's dockerProxy also has ecrAuth and layerDownloadTimeoutMinutes, which the V382 types
//     do not. As with the V397 adapter, a read drops them and a write never sends them.
//   - Cloud requires dockerProxy.indexType, which V382 leaves optional; docker_proxy.index_type
//     has a default, so the provider always sets it.
//   - Cloud names the proxy routing rule routingRuleName (V382: routingRule), and takes the
//     inline firewall mode as firewall.mode, both set the same way as the V397 adapter does.
//   - Cloud requires group.memberNames, so cloudWriteBridge sends a group with no member names
//     as an empty memberNames list (see setMissingRequiredLists).

func (s *repositoryManagementServiceCloud) CreateDockerGroupRepository(ctx context.Context, body sonatyperepoV382.DockerGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.DockerGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesDockerGroup(ctx).DockerGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetDockerGroupRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.DockerGroupApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetDockerGroupRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.DockerGroupApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateDockerGroupRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.DockerGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.DockerGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateDockerGroupRepository(ctx, repositoryName).DockerGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateDockerHostedRepository(ctx context.Context, body sonatyperepoV382.DockerHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.DockerHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesDockerHosted(ctx).DockerHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetDockerHostedRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.DockerHostedApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetDockerHostedRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.DockerHostedApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateDockerHostedRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.DockerHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.DockerHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateDockerHostedRepository(ctx, repositoryName).DockerHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateDockerProxyRepository(ctx context.Context, body sonatyperepoV382.DockerProxyRepositoryApiRequest, firewallMode *FirewallMode) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.DockerProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	if firewallMode != nil {
		cloudBody.Firewall = &sonatyperepoCloud.FirewallAttributes{Mode: (*string)(firewallMode)}
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesDockerProxy(ctx).DockerProxyRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetDockerProxyRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.DockerProxyApiRepository, *FirewallMode, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetDockerProxyRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, nil, httpResponse, err
	}
	var firewallMode *FirewallMode
	if apiCloud.Firewall != nil && apiCloud.Firewall.Mode != nil {
		firewallMode = (*FirewallMode)(apiCloud.Firewall.Mode)
	}
	var result sonatyperepoV382.DockerProxyApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, nil, httpResponse, err
	}
	return &result, firewallMode, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateDockerProxyRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.DockerProxyRepositoryApiRequest, firewallMode *FirewallMode) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.DockerProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	if firewallMode != nil {
		cloudBody.Firewall = &sonatyperepoCloud.FirewallAttributes{Mode: (*string)(firewallMode)}
	}
	return s.client.RepositoryManagementAPI.UpdateDockerProxyRepository(ctx, repositoryName).DockerProxyRepositoryApiRequest(cloudBody).Execute()
}
