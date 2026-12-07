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
var _ UserService = (*userServiceCloud)(nil)

// userServiceCloud implements UserService against the Nexus Repository Cloud API client. The Cloud API lists and
// deletes users but cannot create or update them, so CreateUser, UpdateUser and ChangePassword fail without calling
// the API (the user resource is classified as not supported for creating and updating, so its plans fail first).
// Users are bridged to V382 shapes via JSON, as CloudUserService does.
type userServiceCloud struct {
	cloudUnsupportedService
	client *sonatyperepoCloud.APIClient
}

func newUserServiceCloud(client *sonatyperepoCloud.APIClient) *userServiceCloud {
	return &userServiceCloud{
		cloudUnsupportedService: newCloudUnsupportedService("creating and updating users is", cloudNotSupportedUserWrites),
		client:                  client,
	}
}

func (s *userServiceCloud) CreateUser(_ context.Context, _ sonatyperepoV382.ApiCreateUser) (*sonatyperepoV382.ApiUser, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

func (s *userServiceCloud) GetUsers(ctx context.Context, userId string, source string) ([]sonatyperepoV382.ApiUser, *http.Response, error) {
	return listCloudUsers(ctx, s.client, userId, source)
}

func (s *userServiceCloud) UpdateUser(_ context.Context, _ string, _ sonatyperepoV382.ApiUser) (*http.Response, error) {
	return s.fail()
}

func (s *userServiceCloud) ChangePassword(_ context.Context, _ string, _ string) (*http.Response, error) {
	return s.fail()
}

// DeleteUser sends no realm, as the on-premise adapters do.
func (s *userServiceCloud) DeleteUser(ctx context.Context, userId string) (*http.Response, error) {
	return s.client.SecurityManagementUsersAPI.DeleteSecurityUsers(ctx, userId).Execute()
}

// listCloudUsers lists the users of Nexus Repository Cloud, bridged to V382 shapes. An empty userId or source is not
// sent as a filter (see userServiceV382.GetUsers).
func listCloudUsers(ctx context.Context, client *sonatyperepoCloud.APIClient, userId string, source string) ([]sonatyperepoV382.ApiUser, *http.Response, error) {
	req := client.SecurityManagementUsersAPI.ListSecurityUsers(ctx)
	if userId != "" {
		req = req.UserId(userId)
	}
	if source != "" {
		req = req.Source(source)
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
