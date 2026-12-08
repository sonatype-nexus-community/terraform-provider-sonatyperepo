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

// routingRuleServiceCloud implements RoutingRuleService against the Sonatype Nexus Repository Cloud API
// client. The Cloud routing rules API has the same operations as V397's, so requests and
// responses are bridged to and from V382 shapes via JSON in the same way. The one difference is
// includeQueryParameters, which only Cloud's routing rules have and so has no V382 field: it is
// never sent, which leaves it to Cloud (whose API documents a default of true), and it is dropped
// from every read.
type routingRuleServiceCloud struct {
	client *sonatyperepoCloud.APIClient
}

func (s *routingRuleServiceCloud) CreateRoutingRule(ctx context.Context, body sonatyperepoV382.RoutingRuleXO) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.RoutingRuleXO
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RoutingRulesAPI.CreateRoutingRules(ctx).RoutingRuleXO(cloudBody).Execute()
}

func (s *routingRuleServiceCloud) GetRoutingRule(ctx context.Context, name string) (*sonatyperepoV382.RoutingRuleXO, *http.Response, error) {
	apiCloud, httpResponse, err := s.client.RoutingRulesAPI.GetRoutingRules(ctx, name).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.RoutingRuleXO
	if err := jsonBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *routingRuleServiceCloud) UpdateRoutingRule(ctx context.Context, name string, body sonatyperepoV382.RoutingRuleXO) (*http.Response, error) {
	var cloudBody sonatyperepoCloud.RoutingRuleXO
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}
	return s.client.RoutingRulesAPI.UpdateRoutingRules(ctx, name).RoutingRuleXO(cloudBody).Execute()
}

func (s *routingRuleServiceCloud) DeleteRoutingRule(ctx context.Context, name string) (*http.Response, error) {
	return s.client.RoutingRulesAPI.DeleteRoutingRules(ctx, name).Execute()
}

func (s *routingRuleServiceCloud) GetRoutingRules(ctx context.Context) ([]sonatyperepoV382.RoutingRuleXO, *http.Response, error) {
	apiCloud, httpResponse, err := s.client.RoutingRulesAPI.ListRoutingRules(ctx).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	var result []sonatyperepoV382.RoutingRuleXO
	if err := jsonBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return result, httpResponse, nil
}
