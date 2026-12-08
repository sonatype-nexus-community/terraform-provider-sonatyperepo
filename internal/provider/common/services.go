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
	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
	sonatyperepoV395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"
	sonatyperepoV397 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v397"
)

// Services bundles every domain service adapter, resolved once per provider
// configuration to the NXRM API client generation matching the connected server.
type Services struct {
	Status          StatusService
	Task            TaskService
	Repository      RepositoryManagementService
	BlobStore       BlobStoreService
	Capability      CapabilityService
	Privilege       PrivilegeService
	ContentSelector ContentSelectorService
	Role            RoleService
	User            UserService
	Configuration   ConfigurationService
	RoutingRule     RoutingRuleService
	CleanupPolicy   CleanupPolicyService
	Saml            SamlService
	Realms          RealmsService
	AnonymousAccess AnonymousAccessService
	SsrfProtection  SsrfProtectionService
	UserTokens      UserTokensService
	Certificates    CertificatesService
	License         LicenseService
	HttpSettings    HttpSettingsService
	OAuth2          OAuth2Service

	// ServiceAccountTokens only exists from NXRM 3.97.0; older servers get an adapter that returns an error.
	ServiceAccountTokens ServiceAccountTokenService

	// CloudUsers only exists on Sonatype Nexus Repository Cloud, and only NewServicesCloud sets it. It is nil outside Cloud
	// mode, so only Cloud-only resources and data sources may use it, after checking it with
	// FailIfCloudServiceUnavailable.
	CloudUsers CloudUserService
}

// NewServices resolves every domain service to the client generation appropriate for
// the connected NXRM server's version. NXRM 3.97.0 and later use V397; 3.94.0 up to 3.96.x use
// V395; anything older uses V382. This is the only place a version is compared or a concrete
// client type is named.
func NewServices(version SystemVersion, clientV382 *sonatyperepoV382.APIClient, clientV395 *sonatyperepoV395.APIClient, clientV397 *sonatyperepoV397.APIClient) Services {
	// Same int8 reasoning as below: 127 keeps any 3.96.x.y patch/build on V395 and only 3.97.0+
	// selects V397.
	if version.NewerThan(3, 96, 127, 127) {
		return Services{
			Status:          &statusServiceV397{client: clientV397},
			Task:            &taskServiceV397{client: clientV397},
			Repository:      &repositoryManagementServiceV397{client: clientV397},
			BlobStore:       &blobStoreServiceV397{client: clientV397},
			Capability:      &capabilityServiceV397{client: clientV397},
			Privilege:       &privilegeServiceV397{privilegeServiceV382: privilegeServiceV382{client: clientV382}, client: clientV397},
			ContentSelector: &contentSelectorServiceV397{client: clientV397},
			Role:            &roleServiceV397{client: clientV397},
			User:            &userServiceV397{client: clientV397},
			Configuration:   &configurationServiceV397{client: clientV397},
			RoutingRule:     &routingRuleServiceV397{client: clientV397},
			CleanupPolicy:   NewCleanupPolicyServiceV397(clientV397),
			Saml:            NewSamlServiceV397(clientV397),
			Realms:          NewRealmsServiceV397(clientV397),
			AnonymousAccess: NewAnonymousAccessServiceV397(clientV397),
			SsrfProtection:  NewSsrfProtectionServiceV397(clientV397),
			UserTokens:      NewUserTokensServiceV397(clientV397),
			Certificates:    NewCertificatesServiceV397(clientV397),
			License:         NewLicenseServiceV397(clientV397),
			HttpSettings:    NewHttpSettingsServiceV397(clientV397),
			OAuth2:          NewOAuth2ServiceV397(clientV397),

			ServiceAccountTokens: NewServiceAccountTokenServiceV397(clientV397),
		}
	}
	// SystemVersion.Patch/Build are int8 (max 127); 127 is used rather than 999 (which
	// would overflow int8 and wrap negative, defeating the comparison) to ensure any
	// 3.93.x.y patch/build stays on V382 and only 3.94.0+ selects V395.
	if version.NewerThan(3, 93, 127, 127) {
		return Services{
			Status:          &statusServiceV395{client: clientV395},
			Task:            &taskServiceV395{client: clientV395},
			Repository:      &repositoryManagementServiceV395{client: clientV395},
			BlobStore:       &blobStoreServiceV395{client: clientV395},
			Capability:      &capabilityServiceV395{client: clientV395},
			Privilege:       &privilegeServiceV395{privilegeServiceV382: privilegeServiceV382{client: clientV382}, client: clientV395},
			ContentSelector: &contentSelectorServiceV395{client: clientV395},
			Role:            &roleServiceV395{client: clientV395},
			User:            &userServiceV395{client: clientV395},
			Configuration:   &configurationServiceV395{client: clientV395},
			RoutingRule:     &routingRuleServiceV395{client: clientV395},
			CleanupPolicy:   NewCleanupPolicyServiceV395(clientV395),
			Saml:            NewSamlServiceV395(clientV395),
			Realms:          NewRealmsServiceV395(clientV395),
			AnonymousAccess: NewAnonymousAccessServiceV395(clientV395),
			SsrfProtection:  NewSsrfProtectionServiceV395(clientV395),
			UserTokens:      NewUserTokensServiceV395(clientV395),
			Certificates:    NewCertificatesServiceV395(clientV395),
			License:         NewLicenseServiceV395(clientV395),
			HttpSettings:    NewHttpSettingsServiceV395(clientV395),
			OAuth2:          NewOAuth2ServiceV395(clientV395),

			ServiceAccountTokens: NewServiceAccountTokenServiceUnsupported(),
		}
	}
	return Services{
		Status:          &statusServiceV382{client: clientV382},
		Task:            &taskServiceV382{client: clientV382},
		Repository:      &repositoryManagementServiceV382{client: clientV382},
		BlobStore:       &blobStoreServiceV382{client: clientV382},
		Capability:      &capabilityServiceV382{client: clientV382},
		Privilege:       &privilegeServiceV382{client: clientV382},
		ContentSelector: &contentSelectorServiceV382{client: clientV382},
		Role:            &roleServiceV382{client: clientV382},
		User:            &userServiceV382{client: clientV382},
		Configuration:   &configurationServiceV382{client: clientV382},
		RoutingRule:     &routingRuleServiceV382{client: clientV382},
		CleanupPolicy:   NewCleanupPolicyServiceV382(clientV382),
		Saml:            NewSamlServiceV382(clientV382),
		Realms:          NewRealmsServiceV382(clientV382),
		AnonymousAccess: NewAnonymousAccessServiceV382(clientV382),
		SsrfProtection:  NewSsrfProtectionServiceV382(clientV382),
		UserTokens:      NewUserTokensServiceV382(clientV382),
		Certificates:    NewCertificatesServiceV382(clientV382),
		License:         NewLicenseServiceV382(clientV382),
		HttpSettings:    NewHttpSettingsServiceV382(clientV382),
		OAuth2:          NewOAuth2ServiceUnsupported(),

		ServiceAccountTokens: NewServiceAccountTokenServiceUnsupported(),
	}
}

// NewServicesCloud resolves domain services for Sonatype Nexus Repository Cloud, which has its own API
// client instead of one of the on-premise generations above, and so is never chosen by version.
// The provider uses it whenever it runs in Cloud mode.
//
// No service is nil. A service whose API Cloud does not have (for example blob stores) has an
// adapter whose methods fail with an error wrapping errCloudUnsupported, and a non-nil
// *http.Response, without calling the API (see services_cloud_unsupported.go), so a resource
// that reaches it gets an error rather than a nil pointer dereference. TestNewServicesCloud
// classifies every service, and TestCloudSupportedTypesHaveCloudServices checks that every
// resource and data source supported on Cloud uses only services that Cloud has.
func NewServicesCloud(client *sonatyperepoCloud.APIClient) Services {
	return Services{
		Status:          &statusServiceCloud{client: client},
		Task:            &taskServiceCloud{client: client},
		Repository:      &repositoryManagementServiceCloud{client: client},
		BlobStore:       newBlobStoreServiceCloud(),
		Capability:      &capabilityServiceCloud{client: client},
		Privilege:       newPrivilegeServiceCloud(client),
		ContentSelector: &contentSelectorServiceCloud{client: client},
		Role:            &roleServiceCloud{client: client},
		User:            newUserServiceCloud(client),
		Configuration:   &configurationServiceCloud{client: client},
		RoutingRule:     &routingRuleServiceCloud{client: client},
		CleanupPolicy:   NewCleanupPolicyServiceCloud(client),
		Saml:            newSamlServiceCloud(),
		Realms:          newRealmsServiceCloud(),
		AnonymousAccess: newAnonymousAccessServiceCloud(),
		SsrfProtection:  newSsrfProtectionServiceCloud(),
		UserTokens:      NewUserTokensServiceCloud(client),
		Certificates:    newCertificatesServiceCloud(),
		License:         newLicenseServiceCloud(),
		HttpSettings:    newHttpSettingsServiceCloud(),
		OAuth2:          newOAuth2ServiceCloud(),

		ServiceAccountTokens: NewServiceAccountTokenServiceCloud(client),
		CloudUsers:           NewCloudUserServiceCloud(client),
	}
}
