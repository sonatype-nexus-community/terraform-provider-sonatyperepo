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
)

// OCI group, hosted and proxy repositories on Sonatype Nexus Repository Cloud, following
// repository_management_service_cloud_maven.go but bridging the local OCI types in
// repository_oci_types.go, as the V397 adapter does. Cloud's oci, ociProxy and cosign attributes
// match those types field for field. Where Cloud's OCI API differs:
//   - storage.blobStoreName is never sent, and a read has no blob store name (see
//     IsAbsentBlobStoreName). Group and proxy storage also has no writePolicy, so
//     Storage.WritePolicy is never sent and a read leaves it nil.
//   - Proxy httpClient.authentication.preemptive is not part of Cloud's OCI proxy API. It is
//     never sent, and a read leaves it nil.
//   - The proxy routing rule is sent as both routingRule and routingRuleName, and the inline
//     firewall mode as firewall.mode, the same way as the V397 adapter does.
//   - Cloud requires group.memberNames, so cloudWriteBridge sends a group with no member names
//     as an empty memberNames list (see setMissingRequiredLists).

func (s *repositoryManagementServiceCloud) CreateOciGroupRepository(ctx context.Context, body OciGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.OciGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesOciGroup(ctx).OciGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetOciGroupRepository(ctx context.Context, repositoryName string) (*OciGroupApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetOciGroupRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result OciGroupApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateOciGroupRepository(ctx context.Context, repositoryName string, body OciGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.OciGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateOciGroupRepository(ctx, repositoryName).OciGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateOciHostedRepository(ctx context.Context, body OciHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.OciHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesOciHosted(ctx).OciHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetOciHostedRepository(ctx context.Context, repositoryName string) (*OciHostedApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetOciHostedRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result OciHostedApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateOciHostedRepository(ctx context.Context, repositoryName string, body OciHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.OciHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateOciHostedRepository(ctx, repositoryName).OciHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateOciProxyRepository(ctx context.Context, body OciProxyRepositoryApiRequest, firewallMode *FirewallMode) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.OciProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	if firewallMode != nil {
		cloudBody.Firewall = &sonatyperepoCloud.FirewallAttributes{Mode: (*string)(firewallMode)}
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesOciProxy(ctx).OciProxyRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetOciProxyRepository(ctx context.Context, repositoryName string) (*OciProxyApiRepository, *FirewallMode, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetOciProxyRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, nil, httpResponse, err
	}
	var firewallMode *FirewallMode
	if apiCloud.Firewall != nil && apiCloud.Firewall.Mode != nil {
		firewallMode = (*FirewallMode)(apiCloud.Firewall.Mode)
	}
	var result OciProxyApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, nil, httpResponse, err
	}
	return &result, firewallMode, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateOciProxyRepository(ctx context.Context, repositoryName string, body OciProxyRepositoryApiRequest, firewallMode *FirewallMode) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.OciProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	if firewallMode != nil {
		cloudBody.Firewall = &sonatyperepoCloud.FirewallAttributes{Mode: (*string)(firewallMode)}
	}
	return s.client.RepositoryManagementAPI.UpdateOciProxyRepository(ctx, repositoryName).OciProxyRepositoryApiRequest(cloudBody).Execute()
}
