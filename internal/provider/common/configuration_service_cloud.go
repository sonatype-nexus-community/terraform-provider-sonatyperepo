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
	"net/http"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

// The ConfigurationService methods whose API the Sonatype Nexus Repository Cloud API does not have fail with
// these errors, which wrap errCloudUnsupported.
var (
	errCloudEmailUnsupported = fmt.Errorf("email server configuration is %w", errCloudUnsupported)
	errCloudLdapUnsupported  = fmt.Errorf("LDAP configuration is %w", errCloudUnsupported)
)

// configurationServiceCloud implements ConfigurationService against the Sonatype Nexus Repository Cloud
// API client. Of the three APIs ConfigurationService covers, Cloud only has the IQ Connection
// (Sonatype Repository Firewall) one:
//   - Email and LDAP: the Cloud API has neither, so their methods return errCloudEmailUnsupported
//     or errCloudLdapUnsupported, and cloudUnsupportedResponse, without calling the API.
//   - IQ Connection: the Cloud model is smaller than V382's IqConnectionXo. A write can only set
//     enabled, username, password and showLink; url, authenticationType, timeoutSeconds,
//     properties, useTrustStoreForUrl and failOpenModeEnabled have no Cloud equivalent and are
//     dropped. A read also returns url (which the Cloud API has no way to set), hasFirewall and
//     licensedSolutions; the fields Cloud does not have are left at their zero value
//     (authenticationType is "", the others nil).
//
// Like the V395 and V397 adapters, IQ Connection requests and responses are bridged to and from
// V382 shapes via JSON, since the internal/provider/model package's mapping methods are written in
// terms of V382 types.
type configurationServiceCloud struct {
	client *sonatyperepoCloud.APIClient
}

// Email API - not available on Sonatype Nexus Repository Cloud

func (s *configurationServiceCloud) SetEmailConfiguration(_ context.Context, _ sonatyperepoV382.ApiEmailConfiguration) (*http.Response, error) {
	return cloudUnsupportedResponse(), errCloudEmailUnsupported
}

func (s *configurationServiceCloud) GetEmailConfiguration(_ context.Context) (*sonatyperepoV382.ApiEmailConfiguration, *http.Response, error) {
	return nil, cloudUnsupportedResponse(), errCloudEmailUnsupported
}

func (s *configurationServiceCloud) DeleteEmailConfiguration(_ context.Context) (*http.Response, error) {
	return cloudUnsupportedResponse(), errCloudEmailUnsupported
}

// LDAP API - not available on Sonatype Nexus Repository Cloud

func (s *configurationServiceCloud) CreateLdapServer(_ context.Context, _ sonatyperepoV382.CreateLdapServerXo) (*http.Response, error) {
	return cloudUnsupportedResponse(), errCloudLdapUnsupported
}

func (s *configurationServiceCloud) GetLdapServer(_ context.Context, _ string) (*sonatyperepoV382.ReadLdapServerXo, *http.Response, error) {
	return nil, cloudUnsupportedResponse(), errCloudLdapUnsupported
}

func (s *configurationServiceCloud) UpdateLdapServer(_ context.Context, _ string, _ sonatyperepoV382.UpdateLdapServerXo) (*http.Response, error) {
	return cloudUnsupportedResponse(), errCloudLdapUnsupported
}

func (s *configurationServiceCloud) DeleteLdapServer(_ context.Context, _ string) (*http.Response, error) {
	return cloudUnsupportedResponse(), errCloudLdapUnsupported
}

// IQ Connection API implementation - Cloud

func (s *configurationServiceCloud) GetIqConnectionConfiguration(ctx context.Context) (*sonatyperepoV382.IqConnectionXo, *http.Response, error) {
	apiCloud, httpResponse, err := s.client.ManageSonatypeRepositoryFirewallConfigurationAPI.ListIq(ctx).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.IqConnectionXo
	if err := jsonBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *configurationServiceCloud) UpdateIqConnectionConfiguration(ctx context.Context, body sonatyperepoV382.IqConnectionXo) (*sonatyperepoV382.IqConnectionXo, *http.Response, error) {
	var cloudBody sonatyperepoCloud.MTIQTenantConnectionInput
	if err := cloudWriteBridge(body, &cloudBody); err != nil {
		return nil, nil, err
	}
	apiCloud, httpResponse, err := s.client.ManageSonatypeRepositoryFirewallConfigurationAPI.UpdateIq(ctx).MTIQTenantConnectionInput(cloudBody).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	// The Cloud client returns no configuration for a response without a body (for example
	// 204 No Content, which callers accept as success). Bridging that would fail, because V382
	// requires authenticationType, so report the successful write without a configuration.
	if apiCloud == nil {
		return nil, httpResponse, nil
	}
	var result sonatyperepoV382.IqConnectionXo
	if err := jsonBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}

func (s *configurationServiceCloud) DisableIq(ctx context.Context) (*http.Response, error) {
	return s.client.ManageSonatypeRepositoryFirewallConfigurationAPI.CreateIqDisable(ctx).Execute()
}

func (s *configurationServiceCloud) VerifyIqConnection(ctx context.Context) (*sonatyperepoV382.IqConnectionVerificationXo, *http.Response, error) {
	apiCloud, httpResponse, err := s.client.ManageSonatypeRepositoryFirewallConfigurationAPI.CreateIqVerifyConnection(ctx).Execute()
	if err != nil {
		return nil, httpResponse, err
	}
	var result sonatyperepoV382.IqConnectionVerificationXo
	if err := jsonBridge(apiCloud, &result); err != nil {
		return nil, httpResponse, err
	}
	return &result, httpResponse, nil
}
