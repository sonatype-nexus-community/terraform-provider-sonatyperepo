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
	"bytes"
	"context"
	"io"
	"net/http"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepoV397 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v397"
)

// serviceAccountTokenServiceCloud implements ServiceAccountTokenService against the Sonatype Nexus
// Repository Cloud API client. ServiceAccountTokenService is expressed in V397 types (the only
// on-premise generation with this API), so requests/responses are bridged to/from V397 shapes
// via JSON. The Cloud service account token API has the same operations and fields as V397's.
//
// Field differences:
//   - ServiceAccountCreateXO.Description and ExpirationDays are NullableString/NullableInt32 on
//     Cloud and *string/*int32 on V397. jsonBridge handles both directions: an unset V397 value
//     is omitted, and so stays unset (and unsent) on Cloud.
type serviceAccountTokenServiceCloud struct {
	client *sonatyperepoCloud.APIClient
}

// NewServiceAccountTokenServiceCloud creates a Sonatype Nexus Repository Cloud ServiceAccountTokenService
// adapter.
func NewServiceAccountTokenServiceCloud(client *sonatyperepoCloud.APIClient) ServiceAccountTokenService {
	return &serviceAccountTokenServiceCloud{client: client}
}

func (s *serviceAccountTokenServiceCloud) CreateServiceAccountToken(ctx context.Context, body sonatyperepoV397.ServiceAccountCreateXO) (*sonatyperepoV397.ServiceAccountCreatedXO, *http.Response, error) {
	var cloudBody sonatyperepoCloud.ServiceAccountCreateXO
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, nil, err
	}

	apiCloud, httpResponse, err := s.client.SecurityManagementServiceAccountTokensAPI.CreateSecurityServiceAccountTokens(ctx).ServiceAccountCreateXO(cloudBody).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV397.ServiceAccountCreatedXO
	if err := jsonBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

// ListServiceAccountTokens lists all service account tokens.
//
// Like V397's, the Cloud client declares the list response as a single ServiceAccountXO, so its
// typed result is not used: the body is decoded with decodeServiceAccountTokenList, which
// accepts a JSON array (what on-premise NXRM returns), a single object (what the specification
// describes) or an empty body. The generated client leaves the response body readable whether or
// not its own decode succeeded. ServiceAccountXO has no custom decoder in V397, so properties
// V397 does not declare are ignored.
func (s *serviceAccountTokenServiceCloud) ListServiceAccountTokens(ctx context.Context) ([]sonatyperepoV397.ServiceAccountXO, *http.Response, error) {
	_, httpResponse, err := s.client.SecurityManagementServiceAccountTokensAPI.ListSecurityServiceAccountTokens(ctx).Execute()

	// A genuine failure (no response, or a non-2xx status) is returned as-is. A 2xx response
	// with an error can only be the client's failure to decode an array, described above.
	if httpResponse == nil || httpResponse.StatusCode < 200 || httpResponse.StatusCode >= 300 {
		return nil, httpResponse, err
	}

	body, readErr := io.ReadAll(httpResponse.Body)
	if readErr != nil {
		return nil, httpResponse, readErr
	}
	httpResponse.Body = io.NopCloser(bytes.NewReader(body))

	tokens, decodeErr := decodeServiceAccountTokenList(body)
	if decodeErr != nil {
		return nil, httpResponse, decodeErr
	}
	return tokens, httpResponse, nil
}

func (s *serviceAccountTokenServiceCloud) DeleteServiceAccountToken(ctx context.Context, id string) (*http.Response, error) {
	return s.client.SecurityManagementServiceAccountTokensAPI.DeleteSecurityServiceAccountTokens(ctx, id).Execute()
}
