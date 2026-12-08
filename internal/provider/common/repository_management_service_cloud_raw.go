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

// Raw repositories on Sonatype Nexus Repository Cloud, bridged as repository_management_service_cloud_maven.go
// describes, except for the raw attributes. Cloud's API declares raw as an object with no
// properties, so none of the V382 raw attributes (contentDisposition, forwardQueryParameters,
// excludedQueryParameters) has a Cloud equivalent:
//   - A request sends an empty raw object (see cloudRawRequestAttributes), so the V382 raw
//     attributes are dropped, as maven.contentDisposition is.
//   - A read decodes whatever raw holds, as for any attribute Cloud's API does not declare, so
//     the V382 raw attributes are empty unless the response carries them. Cloud's API lets a
//     response leave raw out, which the V382 types reject ("no value given for required property
//     raw"), so a read without raw gets an empty one (see withCloudRawAttributes).
//
// Cloud's Raw proxy httpClient.authentication has no preemptive, as on-premise (see GH-493), so a
// V382 preemptive is dropped.

// cloudRawRequestAttributes returns the raw attributes sent to Sonatype Nexus Repository Cloud: none. The
// Cloud client holds raw as a free-form map, which jsonBridge passes through whole rather than
// pruning, so each Raw request replaces it outright.
func cloudRawRequestAttributes() map[string]interface{} {
	return map[string]interface{}{}
}

// withCloudRawAttributes returns raw, the raw attributes of a Raw repository read from Sonatype Nexus
// Repository Cloud, or an empty set if the response has none.
func withCloudRawAttributes(raw map[string]interface{}) map[string]interface{} {
	if raw == nil {
		return map[string]interface{}{}
	}
	return raw
}

func (s *repositoryManagementServiceCloud) CreateRawGroupRepository(ctx context.Context, body sonatyperepoV382.RawGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.RawGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.Raw = cloudRawRequestAttributes()
	return s.client.RepositoryManagementAPI.CreateRepositoriesRawGroup(ctx).RawGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetRawGroupRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.RawGroupApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetRawGroupRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	apiCloud.Raw = withCloudRawAttributes(apiCloud.Raw)
	var result sonatyperepoV382.RawGroupApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateRawGroupRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.RawGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.RawGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.Raw = cloudRawRequestAttributes()
	return s.client.RepositoryManagementAPI.UpdateRawGroupRepository(ctx, repositoryName).RawGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateRawHostedRepository(ctx context.Context, body sonatyperepoV382.RawHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.RawHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.Raw = cloudRawRequestAttributes()
	return s.client.RepositoryManagementAPI.CreateRepositoriesRawHosted(ctx).RawHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetRawHostedRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.RawHostedApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetRawHostedRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	apiCloud.Raw = withCloudRawAttributes(apiCloud.Raw)
	var result sonatyperepoV382.RawHostedApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateRawHostedRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.RawHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.RawHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.Raw = cloudRawRequestAttributes()
	return s.client.RepositoryManagementAPI.UpdateRawHostedRepository(ctx, repositoryName).RawHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateRawProxyRepository(ctx context.Context, body sonatyperepoV382.RawProxyRepositoryApiRequest, firewallMode *FirewallMode) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.RawProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.Raw = cloudRawRequestAttributes()
	cloudBody.RoutingRuleName = body.RoutingRule
	if firewallMode != nil {
		cloudBody.Firewall = &sonatyperepoCloud.FirewallAttributes{Mode: (*string)(firewallMode)}
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesRawProxy(ctx).RawProxyRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetRawProxyRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.RawProxyApiRepository, *FirewallMode, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetRawProxyRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, nil, httpResponse, err
	}
	var firewallMode *FirewallMode
	if apiCloud.Firewall != nil {
		firewallMode = (*FirewallMode)(apiCloud.Firewall.Mode)
	}
	apiCloud.Raw = withCloudRawAttributes(apiCloud.Raw)
	var result sonatyperepoV382.RawProxyApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, nil, httpResponse, err
	}
	return &result, firewallMode, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateRawProxyRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.RawProxyRepositoryApiRequest, firewallMode *FirewallMode) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.RawProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.Raw = cloudRawRequestAttributes()
	cloudBody.RoutingRuleName = body.RoutingRule
	if firewallMode != nil {
		cloudBody.Firewall = &sonatyperepoCloud.FirewallAttributes{Mode: (*string)(firewallMode)}
	}
	return s.client.RepositoryManagementAPI.UpdateRawProxyRepository(ctx, repositoryName).RawProxyRepositoryApiRequest(cloudBody).Execute()
}
