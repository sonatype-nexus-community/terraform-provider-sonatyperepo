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

// Compile-time check that the Cloud adapter implements the whole interface.
var _ PrivilegeService = (*privilegeServiceCloud)(nil)

// privilegeServiceCloud implements PrivilegeService against the Nexus Repository Cloud API
// client. Requests/responses are bridged to/from V382 shapes, as the V395 and V397 adapters do:
// writes go through cloudWriteBridge and reads through jsonBridge.
//
// Differences from V382:
//   - Cloud's API has no script privileges (/v1/security/privileges/script), so
//     CreateScriptPrivilege and UpdateScriptPrivilege fail without calling the API, as every
//     unsupported method does (see services_cloud_unsupported.go): with an error wrapping
//     errCloudUnsupported and a non-nil *http.Response. The script privilege resource fails its
//     plan in Cloud mode (see cloud_support.go), so it does not reach them.
//     GetAllPrivileges, GetPrivilege and DeletePrivilege are not limited by type.
//   - The Cloud request types declare as required, with a string rather than a *string, the
//     fields V382 leaves optional (name, domain, format, repository, contentSelector, pattern),
//     and require actions. cloudWriteBridge sends a set value unchanged, an unset string as ""
//     and unset actions as [], as the Cloud types require the keys to be present.
//   - The Cloud client's ApiPrivilegeRequest keeps any property it does not declare in
//     AdditionalProperties and writes it back out as a top-level key. jsonBridge drops such
//     keys, which the V382 type would otherwise reject as unknown fields.
type privilegeServiceCloud struct {
	cloudUnsupportedService
	client *sonatyperepoCloud.APIClient
}

func newPrivilegeServiceCloud(client *sonatyperepoCloud.APIClient) *privilegeServiceCloud {
	return &privilegeServiceCloud{
		cloudUnsupportedService: newCloudUnsupportedService("script privileges are", cloudNotSupportedScriptPrivilege),
		client:                  client,
	}
}

func (s *privilegeServiceCloud) GetAllPrivileges(ctx context.Context) ([]sonatyperepoV382.ApiPrivilegeRequest, *http.Response, error) {
	apiCloud, httpResponse, err := s.client.SecurityManagementPrivilegesAPI.GetAllPrivileges(ctx).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	var result []sonatyperepoV382.ApiPrivilegeRequest
	if err := jsonBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return result, httpResponse, nil
}

func (s *privilegeServiceCloud) GetPrivilege(ctx context.Context, privilegeName string) (*sonatyperepoV382.ApiPrivilegeRequest, *http.Response, error) {
	apiCloud, httpResponse, err := s.client.SecurityManagementPrivilegesAPI.GetSecurityPrivileges(ctx, privilegeName).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.ApiPrivilegeRequest
	if err := jsonBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *privilegeServiceCloud) DeletePrivilege(ctx context.Context, privilegeName string) (*http.Response, error) {
	return s.client.SecurityManagementPrivilegesAPI.DeleteSecurityPrivileges(ctx, privilegeName).Execute()
}

func (s *privilegeServiceCloud) CreateApplicationPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeApplicationRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ApiPrivilegeApplicationRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.SecurityManagementPrivilegesAPI.CreateApplicationPrivilege(ctx).ApiPrivilegeApplicationRequest(cloudBody).Execute()
}

func (s *privilegeServiceCloud) UpdateApplicationPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeApplicationRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ApiPrivilegeApplicationRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.SecurityManagementPrivilegesAPI.UpdateApplicationPrivilege(ctx, privilegeName).ApiPrivilegeApplicationRequest(cloudBody).Execute()
}

func (s *privilegeServiceCloud) CreateRepositoryAdminPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeRepositoryAdminRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ApiPrivilegeRepositoryAdminRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.SecurityManagementPrivilegesAPI.CreateRepositoryAdminPrivilege(ctx).ApiPrivilegeRepositoryAdminRequest(cloudBody).Execute()
}

func (s *privilegeServiceCloud) UpdateRepositoryAdminPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeRepositoryAdminRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ApiPrivilegeRepositoryAdminRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.SecurityManagementPrivilegesAPI.UpdateRepositoryAdminPrivilege(ctx, privilegeName).ApiPrivilegeRepositoryAdminRequest(cloudBody).Execute()
}

func (s *privilegeServiceCloud) CreateRepositoryContentSelectorPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeRepositoryContentSelectorRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ApiPrivilegeRepositoryContentSelectorRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.SecurityManagementPrivilegesAPI.CreateRepositoryContentSelectorPrivilege(ctx).ApiPrivilegeRepositoryContentSelectorRequest(cloudBody).Execute()
}

func (s *privilegeServiceCloud) UpdateRepositoryContentSelectorPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeRepositoryContentSelectorRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ApiPrivilegeRepositoryContentSelectorRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.SecurityManagementPrivilegesAPI.UpdateRepositoryContentSelectorPrivilege(ctx, privilegeName).ApiPrivilegeRepositoryContentSelectorRequest(cloudBody).Execute()
}

func (s *privilegeServiceCloud) CreateRepositoryViewPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeRepositoryViewRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ApiPrivilegeRepositoryViewRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.SecurityManagementPrivilegesAPI.CreateRepositoryViewPrivilege(ctx).ApiPrivilegeRepositoryViewRequest(cloudBody).Execute()
}

func (s *privilegeServiceCloud) UpdateRepositoryViewPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeRepositoryViewRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ApiPrivilegeRepositoryViewRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.SecurityManagementPrivilegesAPI.UpdateRepositoryViewPrivilege(ctx, privilegeName).ApiPrivilegeRepositoryViewRequest(cloudBody).Execute()
}

func (s *privilegeServiceCloud) CreateScriptPrivilege(_ context.Context, _ sonatyperepoV382.ApiPrivilegeScriptRequest) (*http.Response, error) {
	return s.fail()
}

func (s *privilegeServiceCloud) UpdateScriptPrivilege(_ context.Context, _ string, _ sonatyperepoV382.ApiPrivilegeScriptRequest) (*http.Response, error) {
	return s.fail()
}

func (s *privilegeServiceCloud) CreateWildcardPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeWildcardRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ApiPrivilegeWildcardRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.SecurityManagementPrivilegesAPI.CreateWildcardPrivilege(ctx).ApiPrivilegeWildcardRequest(cloudBody).Execute()
}

func (s *privilegeServiceCloud) UpdateWildcardPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeWildcardRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ApiPrivilegeWildcardRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.SecurityManagementPrivilegesAPI.UpdateWildcardPrivilege(ctx, privilegeName).ApiPrivilegeWildcardRequest(cloudBody).Execute()
}
