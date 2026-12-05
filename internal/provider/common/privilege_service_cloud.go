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

// privilegeServiceCloud implements PrivilegeService against the Nexus Repository Cloud API
// client. Responses are bridged to V382 shapes via JSON, as the V395 and V397 adapters do.
//
// Differences from V397:
//   - Cloud's API has no create or update operation for script privileges
//     (/v1/security/privileges/script). This does not affect GetAllPrivileges, which returns
//     whatever Cloud lists.
//   - The Cloud client's ApiPrivilegeRequest keeps any property it does not declare in
//     AdditionalProperties and writes it back out as a top-level key. jsonBridge drops such
//     keys, which the V382 type would otherwise reject as unknown fields.
type privilegeServiceCloud struct {
	client *sonatyperepoCloud.APIClient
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
