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

// APT repositories on Sonatype Nexus Repository Cloud, following repository_management_service_cloud_maven.go.
// APT has no group type, on Cloud or in RepositoryManagementService. Where the Cloud API differs
// from the V382 shapes:
//   - Reads have no blob store name (see IsAbsentBlobStoreName).
//   - Proxy storage has no writePolicy, and proxy httpClient.authentication has no preemptive.
//     Both are dropped on write and left nil on read.
//   - The proxy routing rule is routingRuleName, not the V382 request's routingRule, so it is copied
//     across explicitly, as the V397 adapter does.
//   - Cloud's proxy has an inline firewall.mode, but these methods take no FirewallMode (as on
//     V397), so it is never sent and is ignored on read.

func (s *repositoryManagementServiceCloud) CreateAptHostedRepository(ctx context.Context, body sonatyperepoV382.AptHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.AptHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesAptHosted(ctx).AptHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetAptHostedRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.AptHostedApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetAptHostedRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.AptHostedApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateAptHostedRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.AptHostedRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.AptHostedRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateAptHostedRepository(ctx, repositoryName).AptHostedRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateAptProxyRepository(ctx context.Context, body sonatyperepoV382.AptProxyRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.AptProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	return s.client.RepositoryManagementAPI.CreateRepositoriesAptProxy(ctx).AptProxyRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetAptProxyRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.AptProxyApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetAptProxyRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.AptProxyApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateAptProxyRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.AptProxyRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.AptProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	return s.client.RepositoryManagementAPI.UpdateAptProxyRepository(ctx, repositoryName).AptProxyRepositoryApiRequest(cloudBody).Execute()
}
