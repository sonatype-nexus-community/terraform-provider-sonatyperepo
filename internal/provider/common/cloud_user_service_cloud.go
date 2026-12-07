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

// cloudUserServiceCloud implements CloudUserService against the Nexus Repository Cloud API client. Users are
// bridged to V382 shapes via JSON, as the other Cloud adapters do.
//
// Field differences:
//   - ApiUser.EmailAddress, FirstName and LastName are NullableString on Cloud and *string on V382, and Source and
//     UserId are string on Cloud and *string on V382. jsonBridge handles both: a null value stays unset.
type cloudUserServiceCloud struct {
	client *sonatyperepoCloud.APIClient
}

// NewCloudUserServiceCloud creates a Nexus Repository Cloud CloudUserService adapter.
func NewCloudUserServiceCloud(client *sonatyperepoCloud.APIClient) CloudUserService {
	return &cloudUserServiceCloud{client: client}
}

func (s *cloudUserServiceCloud) ListUsers(ctx context.Context) ([]sonatyperepoV382.ApiUser, *http.Response, error) {
	return s.listUsers(ctx, "")
}

// GetUser lists the users matching userId and picks out the one with exactly that user ID and the source reported
// for realm. The userId filter of the list is a search term rather than an exact match, so the user ID is checked
// here. The source filter is not sent, so the source check does not depend on how the API applies it.
func (s *cloudUserServiceCloud) GetUser(ctx context.Context, realm string, userId string) (*sonatyperepoV382.ApiUser, *http.Response, error) {
	source, ok := CloudUserSourceForRealm(realm)
	if !ok {
		return nil, nil, unknownCloudUserRealmError(realm)
	}

	users, httpResponse, err := s.listUsers(ctx, userId)
	if err != nil {
		return nil, httpResponse, err
	}
	for i := range users {
		if users[i].GetUserId() == userId && users[i].GetSource() == source {
			return &users[i], httpResponse, nil
		}
	}
	return nil, httpResponse, nil
}

// DeleteUser sends realm itself as the realm, not the source reported for its users, which the API refuses.
func (s *cloudUserServiceCloud) DeleteUser(ctx context.Context, realm string, userId string) (*http.Response, error) {
	if _, ok := CloudUserSourceForRealm(realm); !ok {
		return nil, unknownCloudUserRealmError(realm)
	}
	return s.client.SecurityManagementUsersAPI.DeleteSecurityUsers(ctx, userId).Realm(realm).Execute()
}

func (s *cloudUserServiceCloud) GetRoles(ctx context.Context, userId string) ([]string, *http.Response, error) {
	return cloudUserRoles(s.client.SecurityManagementUserRolesAPI.GetSecurityUsersRoles(ctx, userId).Execute())
}

func (s *cloudUserServiceCloud) ReplaceRoles(ctx context.Context, userId string, roles []string) ([]string, *http.Response, error) {
	return cloudUserRoles(s.client.SecurityManagementUserRolesAPI.UpdateSecurityUsersRoles(ctx, userId).ApiUserRolesRequest(cloudUserRolesRequest(roles)).Execute())
}

func (s *cloudUserServiceCloud) AddRoles(ctx context.Context, userId string, roles []string) ([]string, *http.Response, error) {
	return cloudUserRoles(s.client.SecurityManagementUserRolesAPI.UpdateSecurityUsersRolesAdd(ctx, userId).ApiUserRolesRequest(cloudUserRolesRequest(roles)).Execute())
}

func (s *cloudUserServiceCloud) RemoveRoles(ctx context.Context, userId string, roles []string) ([]string, *http.Response, error) {
	return cloudUserRoles(s.client.SecurityManagementUserRolesAPI.UpdateSecurityUsersRolesRemove(ctx, userId).ApiUserRolesRequest(cloudUserRolesRequest(roles)).Execute())
}

func (s *cloudUserServiceCloud) GetStatus(ctx context.Context, userId string) (string, *http.Response, error) {
	user, httpResponse, err := s.client.SecurityManagementOAuth2UsersAPI.GetSecurityOauth2Users(ctx, userId).Execute()
	if err != nil {
		return "", httpResponse, err
	}
	return user.GetStatus(), httpResponse, nil
}

// UpdateStatus sends only the user ID and the status: the API updates nothing else, so no other field is sent.
func (s *cloudUserServiceCloud) UpdateStatus(ctx context.Context, userId string, status string) (*http.Response, error) {
	return s.client.SecurityManagementOAuth2UsersAPI.UpdateSecurityOauth2Users(ctx, userId).OAuth2UserXO(*sonatyperepoCloud.NewOAuth2UserXO(status, userId)).Execute()
}

func (s *cloudUserServiceCloud) listUsers(ctx context.Context, userId string) ([]sonatyperepoV382.ApiUser, *http.Response, error) {
	req := s.client.SecurityManagementUsersAPI.ListSecurityUsers(ctx)
	// See userServiceV382.GetUsers: an empty filter value must be omitted, not passed through.
	if userId != "" {
		req = req.UserId(userId)
	}
	apiCloud, httpResponse, err := req.Execute()
	if err != nil {
		return nil, httpResponse, err
	}

	var result []sonatyperepoV382.ApiUser
	if err := jsonBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return result, httpResponse, nil
}

// cloudUserRolesRequest is the request body for roles. The API requires the roles key, so nil is sent as an empty
// list rather than null.
func cloudUserRolesRequest(roles []string) sonatyperepoCloud.ApiUserRolesRequest {
	if roles == nil {
		roles = []string{}
	}
	return *sonatyperepoCloud.NewApiUserRolesRequest(roles)
}

// cloudUserRoles returns the roles in a user roles response.
func cloudUserRoles(response *sonatyperepoCloud.ApiUserRolesResponse, httpResponse *http.Response, err error) ([]string, *http.Response, error) {
	if err != nil {
		return nil, httpResponse, err
	}
	return response.GetRoles(), httpResponse, nil
}
