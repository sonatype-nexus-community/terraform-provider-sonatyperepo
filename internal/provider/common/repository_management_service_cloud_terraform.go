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

// Terraform repositories on Sonatype Nexus Repository Cloud, bridged as
// repository_management_service_cloud_maven.go describes. Gaps:
//   - Cloud's Terraform hosted repository has no component attributes, so a read leaves
//     Component nil and a V382 component.proprietaryComponents is dropped.
//   - The V382 Terraform proxy request has no terraform attributes, so Cloud's
//     terraform.requireAuthentication is never sent; a read does return it.
//   - The interface takes and returns no firewall mode for Terraform proxy, as for the V397
//     adapter, so Cloud's firewall.mode is not sent and not read.
//
// Cloud declares the Terraform group's terraform attributes and the Terraform proxy's httpClient
// optional, but the V382 types require them. A read without one gets an empty one instead of
// failing to decode ("no value given for required property ..."): a group with no
// requireAuthentication, or a proxy with no blocked, autoBlock, connection or authentication.

func (s *repositoryManagementServiceCloud) CreateTerraformGroupRepository(ctx context.Context, body sonatyperepoV382.TerraformGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.TerraformGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesTerraformGroup(ctx).TerraformGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetTerraformGroupRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.TerraformGroupApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetTerraformGroupRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	if apiCloud.Terraform == nil {
		apiCloud.Terraform = &sonatyperepoCloud.TerraformAttributes{}
	}
	var result sonatyperepoV382.TerraformGroupApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateTerraformGroupRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.TerraformGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.TerraformGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateTerraformGroupRepository(ctx, repositoryName).TerraformGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateTerraformHostedRepository(ctx context.Context, body sonatyperepoV382.TerraformHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.TerraformHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesTerraformHosted(ctx).TerraformHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetTerraformHostedRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.TerraformHostedRepositoryApiRequest, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetTerraformHostedRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.TerraformHostedRepositoryApiRequest
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateTerraformHostedRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.TerraformHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.TerraformHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateTerraformHostedRepository(ctx, repositoryName).TerraformHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateTerraformProxyRepository(ctx context.Context, body sonatyperepoV382.TerraformProxyRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.TerraformProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	return s.client.RepositoryManagementAPI.CreateRepositoriesTerraformProxy(ctx).TerraformProxyRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetTerraformProxyRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.TerraformProxyApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetTerraformProxyRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	if apiCloud.HttpClient == nil {
		apiCloud.HttpClient = &sonatyperepoCloud.HttpClientAttributesWithPreemptiveAuth{}
	}
	var result sonatyperepoV382.TerraformProxyApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateTerraformProxyRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.TerraformProxyRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.TerraformProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	return s.client.RepositoryManagementAPI.UpdateTerraformProxyRepository(ctx, repositoryName).TerraformProxyRepositoryApiRequest(cloudBody).Execute()
}
