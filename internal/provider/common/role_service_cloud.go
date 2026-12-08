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

// roleServiceCloud implements RoleService against the Sonatype Nexus Repository Cloud API client.
// Requests/responses are bridged to/from V382 shapes via JSON, as the V395 and V397 adapters do.
// The Cloud roles API has the same operations and fields as V397's.
//
// Field differences:
//   - RoleXORequest.Id and Name are string on Cloud and *string on V382. Unlike the V397
//     adapter, no patching is needed after cloudWriteBridge: a set value has the same JSON on
//     both sides, and the bridge backfills an unset one as "", because Cloud's RoleXORequest
//     requires the key to be present.
//   - The optional source query parameter is never sent, as on-premise, so the API's default
//     source applies.
type roleServiceCloud struct {
	client *sonatyperepoCloud.APIClient
}

func (s *roleServiceCloud) CreateRole(ctx context.Context, body sonatyperepoV382.RoleXORequest) (*sonatyperepoV382.RoleXOResponse, *http.Response, error) {
	var cloudBody sonatyperepoCloud.RoleXORequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, nil, err
	}

	apiCloud, httpResponse, err := s.client.SecurityManagementRolesAPI.CreateSecurityRoles(ctx).RoleXORequest(cloudBody).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.RoleXOResponse
	if err := jsonBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *roleServiceCloud) GetRole(ctx context.Context, id string) (*sonatyperepoV382.RoleXOResponse, *http.Response, error) {
	apiCloud, httpResponse, err := s.client.SecurityManagementRolesAPI.GetSecurityRoles(ctx, id).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.RoleXOResponse
	if err := jsonBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *roleServiceCloud) UpdateRole(ctx context.Context, id string, body sonatyperepoV382.RoleXORequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.RoleXORequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}

	return s.client.SecurityManagementRolesAPI.UpdateSecurityRoles(ctx, id).RoleXORequest(cloudBody).Execute()
}

func (s *roleServiceCloud) DeleteRole(ctx context.Context, id string) (*http.Response, error) {
	return s.client.SecurityManagementRolesAPI.DeleteSecurityRoles(ctx, id).Execute()
}

func (s *roleServiceCloud) GetRoles(ctx context.Context) ([]sonatyperepoV382.RoleXOResponse, *http.Response, error) {
	apiCloud, httpResponse, err := s.client.SecurityManagementRolesAPI.ListSecurityRoles(ctx).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	var result []sonatyperepoV382.RoleXOResponse
	if err := jsonBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return result, httpResponse, nil
}
