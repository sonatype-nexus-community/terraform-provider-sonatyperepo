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
var _ CapabilityService = (*capabilityServiceCloud)(nil)

// capabilityServiceCloud implements CapabilityService against the Sonatype Nexus Repository Cloud API
// client. The Cloud Capabilities API has the same operations and the same CapabilityDTO fields as
// V397, so, like capabilityServiceV397, it bridges to and from the V382 shape via JSON: requests
// through cloudWriteBridge, responses through jsonBridge (a capability has no blob store, so
// cloudReadBridge is not needed). The capability type is passed through unchanged; the Cloud
// client models it as a free-form string, so whether Cloud accepts a type is up to the API. List
// is retried on a server error like the on-premise adapters (see capabilityListRetryDelays); it
// is a read, so repeating it is safe.
type capabilityServiceCloud struct {
	client *sonatyperepoCloud.APIClient
}

func (s *capabilityServiceCloud) Create(ctx context.Context, body sonatyperepoV382.CapabilityDTO) (*sonatyperepoV382.CapabilityDTO, *http.Response, error) {
	// Bridge the V382-shaped request into Cloud shape
	var cloudBody sonatyperepoCloud.CapabilityDTO
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, nil, err
	}

	apiCloud, httpResponse, err := s.client.CapabilitiesAPI.CreateCapabilities(ctx).CapabilityDTO(cloudBody).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.CapabilityDTO
	if err := jsonBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *capabilityServiceCloud) Update(ctx context.Context, capabilityId string, body sonatyperepoV382.CapabilityDTO) (*http.Response, error) {
	// Bridge the V382-shaped request into Cloud shape
	var cloudBody sonatyperepoCloud.CapabilityDTO
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, err
	}

	return s.client.CapabilitiesAPI.UpdateCapabilities(ctx, capabilityId).CapabilityDTO(cloudBody).Execute()
}

func (s *capabilityServiceCloud) Delete(ctx context.Context, capabilityId string) (*http.Response, error) {
	return s.client.CapabilitiesAPI.DeleteCapabilities(ctx, capabilityId).Execute()
}

func (s *capabilityServiceCloud) List(ctx context.Context) ([]sonatyperepoV382.CapabilityDTO, *http.Response, error) {
	return retryOnServerError(ctx, "Listing capabilities", capabilityListRetryDelays, func() ([]sonatyperepoV382.CapabilityDTO, *http.Response, error) {
		apiCloud, httpResponse, err := s.client.CapabilitiesAPI.ListCapabilities(ctx).Execute()
		if err != nil {
			return nil, httpResponse, err
		}
		var result []sonatyperepoV382.CapabilityDTO
		if err := jsonBridge(apiCloud, &result); err != nil {
			return nil, httpResponse, err
		}
		return result, httpResponse, nil
	})
}
