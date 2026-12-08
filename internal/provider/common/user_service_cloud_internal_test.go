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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newUserServiceCloudForTest returns the UserService Cloud adapter on the client of
// newCloudUserTestService, so the user tests share its fake server and fixtures.
func newUserServiceCloudForTest(t *testing.T, status int, body string) (*userServiceCloud, func() []cloudUserRequest) {
	t.Helper()
	cloudUsers, received := newCloudUserTestService(t, status, body)
	return newUserServiceCloud(cloudUsers.client), received
}

func TestUserServiceCloudGetUsers(t *testing.T) {
	tests := map[string]struct {
		userId        string
		source        string
		expectedQuery string
	}{
		"no filter":          {expectedQuery: ""},
		"user ID":            {userId: cloudUserId, expectedQuery: "userId=jane.doe%40example.com"},
		"user ID and source": {userId: cloudUserId, source: "OAuth2", expectedQuery: "source=OAuth2&userId=jane.doe%40example.com"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			service, received := newUserServiceCloudForTest(t, http.StatusOK, cloudUserListBody)

			users, httpResponse, err := service.GetUsers(context.Background(), tc.userId, tc.source)

			require.NoError(t, err)
			require.NotNil(t, httpResponse)
			assert.Equal(t, []cloudUserRequest{{Method: http.MethodGet, Path: cloudUsersPath, Query: tc.expectedQuery}}, received())
			require.Len(t, users, 2)
			assertCloudExampleUser(t, &users[1])
		})
	}
}

func TestUserServiceCloudGetUsersError(t *testing.T) {
	service, _ := newUserServiceCloudForTest(t, http.StatusForbidden, `{}`)

	users, httpResponse, err := service.GetUsers(context.Background(), "", "")

	require.Error(t, err)
	assert.Nil(t, users)
	require.NotNil(t, httpResponse)
	assert.Equal(t, http.StatusForbidden, httpResponse.StatusCode)
}

func TestUserServiceCloudDeleteUser(t *testing.T) {
	service, received := newUserServiceCloudForTest(t, http.StatusNoContent, ``)

	httpResponse, err := service.DeleteUser(context.Background(), cloudUserId)

	require.NoError(t, err)
	require.NotNil(t, httpResponse)
	assert.Equal(t, []cloudUserRequest{{Method: http.MethodDelete, Path: cloudUserPath}}, received(), "no realm is sent")
}
