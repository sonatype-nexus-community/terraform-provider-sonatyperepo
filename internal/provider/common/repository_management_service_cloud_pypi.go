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

// PyPI group, hosted and proxy repositories on Sonatype Nexus Repository Cloud, following
// repository_management_service_cloud_maven.go. As on the V397 adapter, the V382 routingRule is
// sent as routingRuleName and the inline firewall mode as firewall.mode. On Cloud:
//   - A read has no blob store name (see IsAbsentBlobStoreName).
//   - storage.writePolicy on group and proxy repositories has no Cloud equivalent: it is not
//     sent, and a read leaves it nil.
//   - httpClient.authentication.preemptive is sent on a proxy write, but a proxy read does not
//     return it, so it is nil.
//   - pypi.removeQuarantined has no Cloud equivalent. The Cloud API documents its
//     pypi.removeQuarantinedVersions as deprecated in favour of firewall.mode (from which it is
//     derived on responses), so neither is mapped: PCCS is set and read through the firewall
//     mode, and a read leaves pypi.removeQuarantined false.
//   - pypi.indexPath is not sent, and Cloud's pypi.suffix (its remote index path) is dropped on
//     read, as on the V397 adapter: the provider sets neither, so a read leaves
//     pypi.indexPath nil.
//   - A proxy read may omit pypi, which the V382 type requires; see GetPypiProxyRepository.

func (s *repositoryManagementServiceCloud) CreatePypiGroupRepository(ctx context.Context, body sonatyperepoV382.PypiGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.PypiGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesPypiGroup(ctx).PypiGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetPypiGroupRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.SimpleApiGroupDeployRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetPypiGroupRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.SimpleApiGroupDeployRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdatePypiGroupRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.PypiGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.PypiGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdatePypiGroupRepository(ctx, repositoryName).PypiGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreatePypiHostedRepository(ctx context.Context, body sonatyperepoV382.PypiHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.PypiHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesPypiHosted(ctx).PypiHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetPypiHostedRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.SimpleApiHostedRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetPypiHostedRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.SimpleApiHostedRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdatePypiHostedRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.PypiHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.PypiHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdatePypiHostedRepository(ctx, repositoryName).PypiHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreatePypiProxyRepository(ctx context.Context, body sonatyperepoV382.PypiProxyRepositoryApiRequest, firewallMode *FirewallMode) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.PypiProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	if firewallMode != nil {
		cloudBody.Firewall = &sonatyperepoCloud.FirewallAttributes{Mode: (*string)(firewallMode)}
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesPypiProxy(ctx).PypiProxyRepositoryApiRequest(cloudBody).Execute()
}

// GetPypiProxyRepository reads a PyPI proxy repository. The Cloud API documents pypi as optional
// on a proxy read, while the V382 type requires it and would reject a read without it; such a
// read decodes as empty PyPI attributes instead, so pypi.removeQuarantined is false.
func (s *repositoryManagementServiceCloud) GetPypiProxyRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.PyPiProxyApiRepository, *FirewallMode, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetPypiProxyRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, nil, httpResponse, err
	}
	if apiCloud.Pypi == nil {
		apiCloud.Pypi = &sonatyperepoCloud.PyPiProxyAttributes{}
	}
	var result sonatyperepoV382.PyPiProxyApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, nil, httpResponse, err
	}
	var firewallMode *FirewallMode
	if apiCloud.Firewall != nil && apiCloud.Firewall.Mode != nil {
		firewallMode = (*FirewallMode)(apiCloud.Firewall.Mode)
	}
	return &result, firewallMode, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdatePypiProxyRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.PypiProxyRepositoryApiRequest, firewallMode *FirewallMode) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.PypiProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	if firewallMode != nil {
		cloudBody.Firewall = &sonatyperepoCloud.FirewallAttributes{Mode: (*string)(firewallMode)}
	}
	return s.client.RepositoryManagementAPI.UpdatePypiProxyRepository(ctx, repositoryName).PypiProxyRepositoryApiRequest(cloudBody).Execute()
}
