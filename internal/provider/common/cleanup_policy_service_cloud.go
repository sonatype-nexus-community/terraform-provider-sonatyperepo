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
	"fmt"
	"io"
	"net/http"
	"reflect"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

// cleanupPolicyServiceCloud implements CleanupPolicyService against the Sonatype Nexus Repository Cloud
// API client. The Cloud cleanup policies API has the same operations and fields as V397's,
// including the 'repositories' field V382 does not have, so this adapter works like the V397
// one: requests are bridged into the Cloud shape, which never sends 'repositories' (on update,
// the API only replaces a policy's repositories when it is provided), and GetByName prunes the
// response body down to V382's shape for the caller to decode.
type cleanupPolicyServiceCloud struct {
	client *sonatyperepoCloud.APIClient
}

func NewCleanupPolicyServiceCloud(client *sonatyperepoCloud.APIClient) CleanupPolicyService {
	return &cleanupPolicyServiceCloud{client: client}
}

func (s *cleanupPolicyServiceCloud) Create(ctx context.Context, body sonatyperepoV382.CleanupPolicyResourceXO) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.CleanupPolicyResourceXO
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}

	return s.client.CleanupPoliciesAPI.CreateCleanupPolicies(ctx).CleanupPolicyResourceXO(cloudBody).Execute()
}

func (s *cleanupPolicyServiceCloud) GetByName(ctx context.Context, name string) (*http.Response, error) {
	_, httpResponse, err := s.client.CleanupPoliciesAPI.GetCleanupPolicies(ctx, name).Execute()
	if err != nil {
		return httpResponse, err
	}

	// Callers decode the body into the V382 CleanupPolicyResourceXO shape, which rejects unknown
	// fields. The Cloud response has 'repositories', which V382's struct doesn't know about, so
	// prune the raw body down to V382's shape here before the caller ever sees it.
	body, readErr := io.ReadAll(httpResponse.Body)
	_ = httpResponse.Body.Close()
	if readErr != nil {
		return httpResponse, fmt.Errorf("could not read response body: %w", readErr)
	}

	pruned, pruneErr := pruneUnknownJSONFields(body, reflect.TypeOf(sonatyperepoV382.CleanupPolicyResourceXO{}))
	if pruneErr != nil {
		httpResponse.Body = io.NopCloser(bytes.NewReader(body))
		return httpResponse, pruneErr
	}

	httpResponse.Body = io.NopCloser(bytes.NewReader(pruned))
	return httpResponse, nil
}

func (s *cleanupPolicyServiceCloud) Update(ctx context.Context, policyName string, body sonatyperepoV382.CleanupPolicyResourceXO) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.CleanupPolicyResourceXO
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}

	return s.client.CleanupPoliciesAPI.UpdateCleanupPolicies(ctx, policyName).CleanupPolicyResourceXO(cloudBody).Execute()
}

func (s *cleanupPolicyServiceCloud) DeleteByName(ctx context.Context, name string) (*http.Response, error) {
	return s.client.CleanupPoliciesAPI.DeleteCleanupPolicies(ctx, name).Execute()
}
