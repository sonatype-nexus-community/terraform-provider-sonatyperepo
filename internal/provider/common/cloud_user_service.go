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
	"fmt"
	"maps"
	"net/http"
	"slices"

	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

const (
	// CLOUD_USER_REALM_OAUTH2 is the realm of the users who sign in to Sonatype Nexus Repository Cloud.
	CLOUD_USER_REALM_OAUTH2 string = "OAuth2Realm"
	// CLOUD_USER_SOURCE_OAUTH2 is the source that the users API reports for the users in CLOUD_USER_REALM_OAUTH2.
	CLOUD_USER_SOURCE_OAUTH2 string = "OAuth2"
)

// cloudUserSourcesByRealm maps every realm a Sonatype Nexus Repository Cloud user can be in to the source that the
// users API reports for that realm's users. The two names differ: users are listed with the source "OAuth2", but
// deleting one needs the realm "OAuth2Realm", and the API refuses "OAuth2" as a realm. This is the only place that
// relates the two names.
var cloudUserSourcesByRealm = map[string]string{
	CLOUD_USER_REALM_OAUTH2: CLOUD_USER_SOURCE_OAUTH2,
}

// AllCloudUserRealms returns every realm a Sonatype Nexus Repository Cloud user can be in, sorted.
func AllCloudUserRealms() []string {
	return slices.Sorted(maps.Keys(cloudUserSourcesByRealm))
}

// CloudUserSourceForRealm returns the source that the users API reports for the users in realm, and false if realm
// is not a realm a Sonatype Nexus Repository Cloud user can be in.
func CloudUserSourceForRealm(realm string) (string, bool) {
	source, ok := cloudUserSourcesByRealm[realm]
	return source, ok
}

// unknownCloudUserRealmError is the error for a realm that CloudUserSourceForRealm does not know.
func unknownCloudUserRealmError(realm string) error {
	return fmt.Errorf("unknown Sonatype Nexus Repository Cloud user realm %q: expected one of %q", realm, AllCloudUserRealms())
}

// AllCloudUserSettableStatuses returns every status that CloudUserService.UpdateStatus can set. The users API can
// also report USER_STATUS_CHANGE_PASSWORD, which cannot be set.
func AllCloudUserSettableStatuses() []string {
	return []string{
		USER_STATUS_ACTIVE.String(),
		USER_STATUS_LOCKED.String(),
		USER_STATUS_DISABLED.String(),
	}
}

// CloudUserService manages the existing users of Sonatype Nexus Repository Cloud: their roles and their status. It
// has no on-premise adapter: on-premise users are managed through UserService. Terraform does not create Sonatype Nexus
// Repository Cloud users, so there is no method to create one: inviting users, and creating user records before a
// user first signs in, are out of scope, as are user tokens. Users are expressed in the V382 ApiUser shape, as
// UserService's are, so that the model package's user mapping applies.
//
// Users are addressed by realm and user ID. The role and status methods take only a user ID, because the user roles
// and OAuth2 users APIs do. The status methods apply to users in CLOUD_USER_REALM_OAUTH2, the only realm. The API
// reports a user only once they have signed in for the first time: until then GetUser does not find them and the
// role and status methods fail with 404 Not Found.
//
// sonatyperepo_cloud_user_roles never deletes a user and always replaces the full role set, so DeleteUser, AddRoles
// and RemoveRoles have no caller yet. They are kept, and tested, so that deleting the user on destroy or managing
// roles additively needs no new API code.
type CloudUserService interface {
	// ListUsers returns every user.
	ListUsers(ctx context.Context) ([]sonatyperepoV382.ApiUser, *http.Response, error)
	// GetUser returns the user with exactly userId in realm, or nil and no error if there is none.
	GetUser(ctx context.Context, realm string, userId string) (*sonatyperepoV382.ApiUser, *http.Response, error)
	// DeleteUser deletes the user userId in realm.
	DeleteUser(ctx context.Context, realm string, userId string) (*http.Response, error)
	// GetRoles returns the roles assigned to the user userId.
	GetRoles(ctx context.Context, userId string) ([]string, *http.Response, error)
	// ReplaceRoles assigns exactly roles to the user userId, removing every other role, and returns the roles
	// assigned afterwards. An empty roles removes every role.
	ReplaceRoles(ctx context.Context, userId string, roles []string) ([]string, *http.Response, error)
	// AddRoles adds roles to those assigned to the user userId, and returns the roles assigned afterwards.
	AddRoles(ctx context.Context, userId string, roles []string) ([]string, *http.Response, error)
	// RemoveRoles removes roles from those assigned to the user userId, and returns the roles assigned afterwards.
	// A role the user does not have is ignored.
	RemoveRoles(ctx context.Context, userId string, roles []string) ([]string, *http.Response, error)
	// GetStatus returns the status of the user userId.
	GetStatus(ctx context.Context, userId string) (string, *http.Response, error)
	// UpdateStatus sets the status of the user userId to status, one of AllCloudUserSettableStatuses. Nothing else
	// about the user changes.
	UpdateStatus(ctx context.Context, userId string, status string) (*http.Response, error)
}
