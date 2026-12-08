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

// Swift repositories on Sonatype Nexus Repository Cloud, bridged as repository_management_service_cloud_maven.go
// describes. RepositoryManagementService declares no Swift hosted methods, so Cloud's Swift hosted
// API is not used. Gaps on Swift proxy:
//   - The interface takes and returns no firewall mode for Swift proxy, as for the V397 adapter, so
//     Cloud's firewall.mode is not sent and not read.
//   - Cloud's httpClient.autoBlockStatusCodes has no V382 equivalent, so it is not sent and is
//     dropped on read.
//   - Cloud's httpClient.authentication has no preemptive, as on-premise (see GH-493), so a V382
//     preemptive is dropped.

func (s *repositoryManagementServiceCloud) CreateSwiftGroupRepository(ctx context.Context, body sonatyperepoV382.SwiftGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.SwiftGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.CreateRepositoriesSwiftGroup(ctx).SwiftGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetSwiftGroupRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.SwiftGroupApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetSwiftGroupRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.SwiftGroupApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateSwiftGroupRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.SwiftGroupRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.SwiftGroupRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RepositoryManagementAPI.UpdateSwiftGroupRepository(ctx, repositoryName).SwiftGroupRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) CreateSwiftProxyRepository(ctx context.Context, body sonatyperepoV382.SwiftProxyRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.SwiftProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	return s.client.RepositoryManagementAPI.CreateRepositoriesSwiftProxy(ctx).SwiftProxyRepositoryApiRequest(cloudBody).Execute()
}

func (s *repositoryManagementServiceCloud) GetSwiftProxyRepository(ctx context.Context, repositoryName string) (*sonatyperepoV382.SwiftProxyApiRepository, *http.Response, error) {
	apiCloud, httpResponse, err := cloudRepositoryRead(s.client.RepositoryManagementAPI.GetSwiftProxyRepository(ctx, repositoryName).Execute())
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.SwiftProxyApiRepository
	if err := cloudReadBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *repositoryManagementServiceCloud) UpdateSwiftProxyRepository(ctx context.Context, repositoryName string, body sonatyperepoV382.SwiftProxyRepositoryApiRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.SwiftProxyRepositoryApiRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	cloudBody.RoutingRuleName = body.RoutingRule
	return s.client.RepositoryManagementAPI.UpdateSwiftProxyRepository(ctx, repositoryName).SwiftProxyRepositoryApiRequest(cloudBody).Execute()
}
