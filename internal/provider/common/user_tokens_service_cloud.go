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

// userTokensServiceCloud implements UserTokensService against the Sonatype Nexus Repository Cloud API
// client. Requests/responses are bridged to/from V382 shapes via JSON, as the V395 and V397
// adapters do. Cloud's UserTokensApiModel has the same fields as V382's.
type userTokensServiceCloud struct {
	client *sonatyperepoCloud.APIClient
}

func (s *userTokensServiceCloud) ServiceStatus(ctx context.Context) (*sonatyperepoV382.UserTokensApiModel, *http.Response, error) {
	cloudResponse, httpResponse, err := s.client.SecurityManagementUserTokensAPI.ListSecurityUserTokens(ctx).Execute()
	if err != nil {
		return nil, httpResponse, err
	}

	// Bridge Cloud response to V382 shape
	var v382Response sonatyperepoV382.UserTokensApiModel
	if err := jsonBridge(cloudResponse, &v382Response); err != nil {
		return nil, httpResponse, err
	}

	return &v382Response, httpResponse, nil
}

func (s *userTokensServiceCloud) SetServiceStatus(ctx context.Context, body sonatyperepoV382.UserTokensApiModel) (*sonatyperepoV382.UserTokensApiModel, *http.Response, error) {
	// Bridge V382 request to Cloud shape
	var cloudBody sonatyperepoCloud.UserTokensApiModel
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, nil, err
	}

	cloudResponse, httpResponse, err := s.client.SecurityManagementUserTokensAPI.UpdateSecurityUserTokens(ctx).UserTokensApiModel(cloudBody).Execute()
	if err != nil {
		return nil, httpResponse, err
	}

	// Bridge Cloud response to V382 shape
	var v382Response sonatyperepoV382.UserTokensApiModel
	if err := jsonBridge(cloudResponse, &v382Response); err != nil {
		return nil, httpResponse, err
	}

	return &v382Response, httpResponse, nil
}

// NewUserTokensServiceCloud creates a Sonatype Nexus Repository Cloud UserTokensService adapter.
func NewUserTokensServiceCloud(client *sonatyperepoCloud.APIClient) UserTokensService {
	return &userTokensServiceCloud{client: client}
}
