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

// contentSelectorServiceCloud implements ContentSelectorService against the Nexus Repository
// Cloud API client. Requests/responses are bridged to/from V382 shapes via JSON, as the V395 and
// V397 adapters do. The Cloud content selectors API has the same operations and fields as V397's.
//
// Field differences:
//   - ContentSelectorApiCreateRequest.Name and Expression, and
//     ContentSelectorApiUpdateRequest.Expression, are string on Cloud and *string on V382.
//     Unlike the V397 adapter, no patching is needed after cloudWriteBridge: a set value has
//     the same JSON on both sides, and the bridge backfills an unset one as "", because the
//     Cloud request types require the key to be present.
type contentSelectorServiceCloud struct {
	client *sonatyperepoCloud.APIClient
}

func (s *contentSelectorServiceCloud) CreateContentSelector(ctx context.Context, body sonatyperepoV382.ContentSelectorApiCreateRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ContentSelectorApiCreateRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}

	return s.client.ContentSelectorsAPI.CreateSecurityContentSelectors(ctx).ContentSelectorApiCreateRequest(cloudBody).Execute()
}

func (s *contentSelectorServiceCloud) GetContentSelector(ctx context.Context, name string) (*sonatyperepoV382.ContentSelectorApiResponse, *http.Response, error) {
	apiCloud, httpResponse, err := s.client.ContentSelectorsAPI.GetSecurityContentSelectors(ctx, name).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.ContentSelectorApiResponse
	if err := jsonBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *contentSelectorServiceCloud) UpdateContentSelector(ctx context.Context, name string, body sonatyperepoV382.ContentSelectorApiUpdateRequest) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.ContentSelectorApiUpdateRequest
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}

	return s.client.ContentSelectorsAPI.UpdateSecurityContentSelectors(ctx, name).ContentSelectorApiUpdateRequest(cloudBody).Execute()
}

func (s *contentSelectorServiceCloud) DeleteContentSelector(ctx context.Context, name string) (*http.Response, error) {
	return s.client.ContentSelectorsAPI.DeleteSecurityContentSelectors(ctx, name).Execute()
}

func (s *contentSelectorServiceCloud) GetContentSelectors(ctx context.Context) ([]sonatyperepoV382.ContentSelectorApiResponse, *http.Response, error) {
	apiCloud, httpResponse, err := s.client.ContentSelectorsAPI.ListSecurityContentSelectors(ctx).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	var result []sonatyperepoV382.ContentSelectorApiResponse
	if err := jsonBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return result, httpResponse, nil
}
