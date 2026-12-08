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

	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
	sonatyperepoV395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"
)

// PrivilegeService abstracts the Security Management Privileges API across NXRM API client generations.
// Every method's request/response shape is expressed in terms of the V382 generated types -- the
// vocabulary the internal/provider/model package's mapping methods are already written against.
type PrivilegeService interface {
	// GetAllPrivileges retrieves a list of all privileges.
	GetAllPrivileges(ctx context.Context) ([]sonatyperepoV382.ApiPrivilegeRequest, *http.Response, error)
	// GetPrivilege retrieves the privilege named privilegeName, whatever its type.
	GetPrivilege(ctx context.Context, privilegeName string) (*sonatyperepoV382.ApiPrivilegeRequest, *http.Response, error)
	// DeletePrivilege deletes the privilege named privilegeName, whatever its type.
	DeletePrivilege(ctx context.Context, privilegeName string) (*http.Response, error)

	// Create<Type>Privilege creates a privilege of that type, and Update<Type>Privilege updates the
	// privilege of that type named privilegeName.
	CreateApplicationPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeApplicationRequest) (*http.Response, error)
	UpdateApplicationPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeApplicationRequest) (*http.Response, error)
	CreateRepositoryAdminPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeRepositoryAdminRequest) (*http.Response, error)
	UpdateRepositoryAdminPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeRepositoryAdminRequest) (*http.Response, error)
	CreateRepositoryContentSelectorPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeRepositoryContentSelectorRequest) (*http.Response, error)
	UpdateRepositoryContentSelectorPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeRepositoryContentSelectorRequest) (*http.Response, error)
	CreateRepositoryViewPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeRepositoryViewRequest) (*http.Response, error)
	UpdateRepositoryViewPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeRepositoryViewRequest) (*http.Response, error)
	// CreateScriptPrivilege and UpdateScriptPrivilege fail on Sonatype Nexus Repository Cloud, whose API has
	// no script privileges.
	CreateScriptPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeScriptRequest) (*http.Response, error)
	UpdateScriptPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeScriptRequest) (*http.Response, error)
	CreateWildcardPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeWildcardRequest) (*http.Response, error)
	UpdateWildcardPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeWildcardRequest) (*http.Response, error)
}

// privilegeServiceV382 implements PrivilegeService against NXRM API client V382 (targets NXRM < 3.94.0).
// The V395 and V397 adapters embed it for every method except GetAllPrivileges; see privilegeServiceV395.
type privilegeServiceV382 struct {
	client *sonatyperepoV382.APIClient
}

func (s *privilegeServiceV382) GetAllPrivileges(ctx context.Context) ([]sonatyperepoV382.ApiPrivilegeRequest, *http.Response, error) {
	return s.client.SecurityManagementPrivilegesAPI.GetAllPrivileges(ctx).Execute()
}

func (s *privilegeServiceV382) GetPrivilege(ctx context.Context, privilegeName string) (*sonatyperepoV382.ApiPrivilegeRequest, *http.Response, error) {
	return s.client.SecurityManagementPrivilegesAPI.GetPrivilege(ctx, privilegeName).Execute()
}

func (s *privilegeServiceV382) DeletePrivilege(ctx context.Context, privilegeName string) (*http.Response, error) {
	return s.client.SecurityManagementPrivilegesAPI.DeletePrivilege(ctx, privilegeName).Execute()
}

func (s *privilegeServiceV382) CreateApplicationPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeApplicationRequest) (*http.Response, error) {
	return s.client.SecurityManagementPrivilegesAPI.CreateApplicationPrivilege(ctx).Body(body).Execute()
}

func (s *privilegeServiceV382) UpdateApplicationPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeApplicationRequest) (*http.Response, error) {
	return s.client.SecurityManagementPrivilegesAPI.UpdateApplicationPrivilege(ctx, privilegeName).Body(body).Execute()
}

func (s *privilegeServiceV382) CreateRepositoryAdminPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeRepositoryAdminRequest) (*http.Response, error) {
	return s.client.SecurityManagementPrivilegesAPI.CreateRepositoryAdminPrivilege(ctx).Body(body).Execute()
}

func (s *privilegeServiceV382) UpdateRepositoryAdminPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeRepositoryAdminRequest) (*http.Response, error) {
	return s.client.SecurityManagementPrivilegesAPI.UpdateRepositoryAdminPrivilege(ctx, privilegeName).Body(body).Execute()
}

func (s *privilegeServiceV382) CreateRepositoryContentSelectorPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeRepositoryContentSelectorRequest) (*http.Response, error) {
	return s.client.SecurityManagementPrivilegesAPI.CreateRepositoryContentSelectorPrivilege(ctx).Body(body).Execute()
}

func (s *privilegeServiceV382) UpdateRepositoryContentSelectorPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeRepositoryContentSelectorRequest) (*http.Response, error) {
	return s.client.SecurityManagementPrivilegesAPI.UpdateRepositoryContentSelectorPrivilege(ctx, privilegeName).Body(body).Execute()
}

func (s *privilegeServiceV382) CreateRepositoryViewPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeRepositoryViewRequest) (*http.Response, error) {
	return s.client.SecurityManagementPrivilegesAPI.CreateRepositoryViewPrivilege(ctx).Body(body).Execute()
}

func (s *privilegeServiceV382) UpdateRepositoryViewPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeRepositoryViewRequest) (*http.Response, error) {
	return s.client.SecurityManagementPrivilegesAPI.UpdateRepositoryViewPrivilege(ctx, privilegeName).Body(body).Execute()
}

func (s *privilegeServiceV382) CreateScriptPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeScriptRequest) (*http.Response, error) {
	return s.client.SecurityManagementPrivilegesAPI.CreateScriptPrivilege(ctx).Body(body).Execute()
}

func (s *privilegeServiceV382) UpdateScriptPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeScriptRequest) (*http.Response, error) {
	return s.client.SecurityManagementPrivilegesAPI.UpdateScriptPrivilege(ctx, privilegeName).Body(body).Execute()
}

func (s *privilegeServiceV382) CreateWildcardPrivilege(ctx context.Context, body sonatyperepoV382.ApiPrivilegeWildcardRequest) (*http.Response, error) {
	return s.client.SecurityManagementPrivilegesAPI.CreateWildcardPrivilege(ctx).Body(body).Execute()
}

func (s *privilegeServiceV382) UpdateWildcardPrivilege(ctx context.Context, privilegeName string, body sonatyperepoV382.ApiPrivilegeWildcardRequest) (*http.Response, error) {
	return s.client.SecurityManagementPrivilegesAPI.UpdateWildcardPrivilege(ctx, privilegeName).Body(body).Execute()
}

// privilegeServiceV395 implements PrivilegeService against NXRM API client V395 (targets NXRM 3.94.0+).
//
// Only GetAllPrivileges uses the V395 client. Every other method is the embedded V382 adapter's: the
// privilege resources have always read, created, updated and deleted privileges with the V382 client
// on every NXRM version, and going through this service does not change the requests they send.
type privilegeServiceV395 struct {
	privilegeServiceV382

	client *sonatyperepoV395.APIClient
}

func (s *privilegeServiceV395) GetAllPrivileges(ctx context.Context) ([]sonatyperepoV382.ApiPrivilegeRequest, *http.Response, error) {
	apiV395, httpResponse, err := s.client.SecurityManagementPrivilegesAPI.GetAllPrivileges(ctx).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	var result []sonatyperepoV382.ApiPrivilegeRequest
	if err := jsonBridge(apiV395, &result); err != nil {
		return nil, httpResponse, err
	}
	return result, httpResponse, nil
}
