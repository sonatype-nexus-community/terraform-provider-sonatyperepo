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
	"errors"
	"io"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
)

// TestNewServicesCloud guards which Nexus Repository Cloud adapter each service has. Every
// Services field must be listed here, so a service added to Services fails this test until it
// is classified for Cloud. No field may be nil: a service whose API Cloud does not have still
// gets an adapter (see services_cloud_unsupported.go).
func TestNewServicesCloud(t *testing.T) {
	expected := map[string]any{
		"Status":               &statusServiceCloud{},
		"Task":                 &taskServiceCloud{},
		"Repository":           &repositoryManagementServiceCloud{},
		"BlobStore":            &blobStoreServiceCloud{},
		"Capability":           &capabilityServiceCloud{},
		"Privilege":            &privilegeServiceCloud{},
		"ContentSelector":      &contentSelectorServiceCloud{},
		"Role":                 &roleServiceCloud{},
		"User":                 &userServiceCloud{},
		"Configuration":        &configurationServiceCloud{},
		"RoutingRule":          &routingRuleServiceCloud{},
		"CleanupPolicy":        &cleanupPolicyServiceCloud{},
		"Saml":                 &samlServiceCloud{},
		"Realms":               &realmsServiceCloud{},
		"AnonymousAccess":      &anonymousAccessServiceCloud{},
		"SsrfProtection":       &ssrfProtectionServiceCloud{},
		"UserTokens":           &userTokensServiceCloud{},
		"Certificates":         &certificatesServiceCloud{},
		"License":              &licenseServiceCloud{},
		"HttpSettings":         &httpSettingsServiceCloud{},
		"OAuth2":               &oauth2ServiceCloud{},
		"ServiceAccountTokens": &serviceAccountTokenServiceCloud{},
		"CloudUsers":           &cloudUserServiceCloud{},
	}

	client := sonatyperepoCloud.NewAPIClient(sonatyperepoCloud.NewConfiguration())
	services := reflect.ValueOf(NewServicesCloud(client))
	servicesType := services.Type()

	classified := make(map[string]bool, len(expected))
	for name := range expected {
		classified[name] = true
	}
	for i := 0; i < servicesType.NumField(); i++ {
		name := servicesType.Field(i).Name
		require.True(t, classified[name], "Services.%s is not classified for Nexus Repository Cloud", name)
		delete(classified, name)

		field := services.Field(i)
		require.False(t, field.IsNil(), "Services.%s must not be nil for Nexus Repository Cloud", name)
		assert.IsType(t, expected[name], field.Interface(), "Services.%s", name)
	}
	assert.Empty(t, classified, "classified services that Services does not have")

	repository := services.FieldByName("Repository").Interface().(*repositoryManagementServiceCloud)
	assert.Same(t, client, repository.client, "the Cloud adapter uses the client it was given")
	assert.Same(t, client, services.FieldByName("Status").Interface().(*statusServiceCloud).client, "Status")
	assert.Same(t, client, services.FieldByName("Task").Interface().(*taskServiceCloud).client, "Task")
	assert.Same(t, client, services.FieldByName("Capability").Interface().(*capabilityServiceCloud).client, "Capability")
	assert.Same(t, client, services.FieldByName("User").Interface().(*userServiceCloud).client, "User")
}

// cloudServiceMethodCall is what calling one method of a NewServicesCloud service returned. A
// method that needs real arguments can panic on zero ones; it then has no results, and
// panicked is set. An unsupported method never panics, because it ignores its arguments.
type cloudServiceMethodCall struct {
	results  []reflect.Value
	err      error
	requests []cloudRequest
	panicked bool
}

// callCloudServiceMethod calls method on service with args, recovering from a panic.
func callCloudServiceMethod(service reflect.Value, method string, args []reflect.Value) (call cloudServiceMethodCall) {
	defer func() {
		if recover() != nil {
			call = cloudServiceMethodCall{panicked: true}
		}
	}()
	results := service.MethodByName(method).Call(args)
	err, _ := results[len(results)-1].Interface().(error)
	return cloudServiceMethodCall{results: results[:len(results)-1], err: err}
}

// callCloudServiceMethods calls every method of every NewServicesCloud service, each against
// its own fake Nexus Repository Cloud server that answers 404, with zero arguments (see
// cloudTestArgument). The result is keyed by service, then method name.
func callCloudServiceMethods(t *testing.T) map[string]map[string]cloudServiceMethodCall {
	t.Helper()
	contextType := reflect.TypeOf((*context.Context)(nil)).Elem()
	servicesType := reflect.TypeOf(Services{})

	calls := map[string]map[string]cloudServiceMethodCall{}
	for i := 0; i < servicesType.NumField(); i++ {
		field := servicesType.Field(i)
		calls[field.Name] = map[string]cloudServiceMethodCall{}
		for j := 0; j < field.Type.NumMethod(); j++ {
			method := field.Type.Method(j)
			repository, fake := newCloudRepositoryTestService(t, func(_ cloudRequest) (int, string) {
				return http.StatusNotFound, `{}`
			})
			service := reflect.ValueOf(NewServicesCloud(repository.client)).FieldByName(field.Name)

			args := make([]reflect.Value, method.Type.NumIn())
			for k := range args {
				if in := method.Type.In(k); in == contextType {
					args[k] = reflect.ValueOf(context.Background())
				} else {
					args[k] = cloudTestArgument(in)
				}
			}
			call := callCloudServiceMethod(service, method.Name, args)
			call.requests = fake.received()
			calls[field.Name][method.Name] = call
		}
	}
	return calls
}

// TestCloudUnsupportedMethods checks every service method that Nexus Repository Cloud has no API
// for, whichever adapter it is on: it fails with an error wrapping errCloudUnsupported, sends no
// request, and returns a non-nil *http.Response, so a caller that reads the status code of the
// failed call cannot dereference nil. It also pins which methods are unsupported, so a service
// cannot lose its Cloud API unnoticed.
func TestCloudUnsupportedMethods(t *testing.T) {
	wholly := []string{"BlobStore", "Saml", "Realms", "AnonymousAccess", "SsrfProtection", "Certificates", "License", "HttpSettings", "OAuth2"}
	partly := map[string][]string{
		"Configuration": {"CreateLdapServer", "DeleteEmailConfiguration", "DeleteLdapServer", "GetEmailConfiguration", "GetLdapServer", "SetEmailConfiguration", "UpdateLdapServer"},
		"Status":        {"ClusterNodeCount"},
		"User":          {"ChangePassword", "CreateUser", "UpdateUser"},
	}
	httpResponseType := reflect.TypeOf((*http.Response)(nil))

	calls := callCloudServiceMethods(t)
	for _, name := range wholly {
		require.Contains(t, calls, name)
		partly[name] = nil
		for method := range calls[name] {
			partly[name] = append(partly[name], method)
		}
	}

	for service, methods := range calls {
		var unsupported []string
		for method, call := range methods {
			if !errors.Is(call.err, errCloudUnsupported) {
				continue
			}
			unsupported = append(unsupported, method)
			t.Run(service+"."+method, func(t *testing.T) {
				assert.Empty(t, call.requests, "an unsupported method must not call the API")
				for _, result := range call.results {
					if result.Type() == httpResponseType {
						require.False(t, result.IsNil(), "an unsupported method returns an HTTP response")
						assertCloudUnsupportedResponse(t, result.Interface().(*http.Response))
						continue
					}
					assert.True(t, result.IsZero(), "an unsupported method returns nothing but its response and error")
				}
			})
		}
		sort.Strings(unsupported)
		sort.Strings(partly[service])
		assert.Equal(t, partly[service], unsupported, "the methods of Services.%s that are unsupported on Nexus Repository Cloud", service)
	}
}

// TestCloudUnsupportedErrors checks that the error of each wholly unsupported service gives the
// reason the Nexus Repository Cloud support registry gives for the resources that use it.
func TestCloudUnsupportedErrors(t *testing.T) {
	tests := map[string]struct {
		service  cloudUnsupportedService
		expected string
	}{
		"BlobStore":       {newBlobStoreServiceCloud().cloudUnsupportedService, "blob stores are not supported on Nexus Repository Cloud: its REST API has no blob store endpoints"},
		"Saml":            {newSamlServiceCloud().cloudUnsupportedService, "SAML configuration is not supported on Nexus Repository Cloud: its REST API has no SAML endpoints"},
		"Realms":          {newRealmsServiceCloud().cloudUnsupportedService, "security realms are not supported on Nexus Repository Cloud: its REST API has no security realm endpoints"},
		"AnonymousAccess": {newAnonymousAccessServiceCloud().cloudUnsupportedService, "anonymous access settings are not supported on Nexus Repository Cloud: its REST API has no anonymous access endpoint"},
		"SsrfProtection":  {newSsrfProtectionServiceCloud().cloudUnsupportedService, "SSRF protection settings are not supported on Nexus Repository Cloud: its REST API has no SSRF protection endpoint"},
		"Certificates":    {newCertificatesServiceCloud().cloudUnsupportedService, "SSL truststore certificates are not supported on Nexus Repository Cloud: its REST API has no SSL truststore endpoints"},
		"License":         {newLicenseServiceCloud().cloudUnsupportedService, "product licenses are not supported on Nexus Repository Cloud: its REST API has no product license endpoints"},
		"HttpSettings":    {newHttpSettingsServiceCloud().cloudUnsupportedService, "HTTP settings are not supported on Nexus Repository Cloud: its REST API has no HTTP settings endpoint"},
		"OAuth2":          {newOAuth2ServiceCloud().cloudUnsupportedService, "OAuth2 configuration is not supported on Nexus Repository Cloud: its REST API has no OAuth2 configuration endpoint"},
		"User":            {newUserServiceCloud(nil).cloudUnsupportedService, "creating and updating users is not supported on Nexus Repository Cloud: its REST API cannot create or update users"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			httpResponse, err := tc.service.fail()
			assert.EqualError(t, err, tc.expected)
			assert.ErrorIs(t, err, errCloudUnsupported)
			assertCloudUnsupportedResponse(t, httpResponse)
		})
	}
}

// assertCloudUnsupportedResponse checks the response an unsupported service method returns:
// 501 Not Implemented with an empty body, which no caller mistakes for "not found".
func assertCloudUnsupportedResponse(t *testing.T, httpResponse *http.Response) {
	t.Helper()
	require.NotNil(t, httpResponse)
	assert.Equal(t, http.StatusNotImplemented, httpResponse.StatusCode)
	assert.Equal(t, "501 Not Implemented", httpResponse.Status)
	require.NotNil(t, httpResponse.Body)
	body, err := io.ReadAll(httpResponse.Body)
	require.NoError(t, err)
	assert.Empty(t, body)
	assert.NoError(t, httpResponse.Body.Close())
}

// cloudServicesUsedByResource names the Services fields that each resource uses, by type name
// without the provider prefix. cloudServicesUsedByDataSource does the same for data sources.
func cloudServicesUsedByResource(typeName string) []string {
	switch {
	case strings.HasPrefix(typeName, "repository_"):
		// Configuration verifies the IQ Connection before a proxy repository enables its firewall
		return []string{"Repository", "Configuration"}
	case strings.HasPrefix(typeName, "capability_"):
		return []string{"Capability"}
	case strings.HasPrefix(typeName, "task_"):
		return []string{"Task"}
	}
	return map[string][]string{
		"cleanup_policy":                 {"CleanupPolicy"},
		"cloud_user_roles":               {"CloudUsers"},
		"content_selector":               {"ContentSelector"},
		"role":                           {"Role"},
		"routing_rule":                   {"RoutingRule"},
		"security_service_account_token": {"ServiceAccountTokens"},
		// Create also calls the generated V382 client directly to enable user tokens; that call
		// moves onto the UserTokens service separately
		"security_user_tokens": {"UserTokens"},
		"system_iq_connection": {"Configuration"},
		"user":                 {"User"},
	}[typeName]
}

func cloudServicesUsedByDataSource(typeName string) []string {
	return map[string][]string{
		"capabilities":         {"Capability"},
		"cloud_user":           {"CloudUsers"},
		"cloud_users":          {"CloudUsers"},
		"content_selector":     {"ContentSelector"},
		"content_selectors":    {"ContentSelector"},
		"privileges":           {"Privilege"},
		"repositories":         {"Repository"},
		"roles":                {"Role"},
		"routing_rule":         {"RoutingRule"},
		"routing_rules":        {"RoutingRule"},
		"security_user_tokens": {"UserTokens"},
		"task":                 {"Task"},
		"tasks":                {"Task"},
		"users":                {"User"},
	}[typeName]
}

// cloudServiceExemptions are the resources supported on Nexus Repository Cloud that do not use
// a service, with the reason.
var cloudServiceExemptions = map[string]string{
	"privilege_application":                 "calls the generated V382 client directly; it moves onto the Privilege service separately",
	"privilege_repository_admin":            "calls the generated V382 client directly; it moves onto the Privilege service separately",
	"privilege_repository_content_selector": "calls the generated V382 client directly; it moves onto the Privilege service separately",
	"privilege_repository_view":             "calls the generated V382 client directly; it moves onto the Privilege service separately",
	"privilege_wildcard":                    "calls the generated V382 client directly; it moves onto the Privilege service separately",
}

// TestCloudSupportedTypesHaveCloudServices checks, for every resource and data source that the
// Nexus Repository Cloud support registry lets run on Cloud (Supported, or OnlyCreateAndUpdate,
// which still reads and deletes), that each service it uses has a Cloud adapter with at least
// one method that calls the Cloud API. A type that uses no service must be exempted with a
// reason in cloudServiceExemptions.
func TestCloudSupportedTypesHaveCloudServices(t *testing.T) {
	calls := callCloudServiceMethods(t)
	usesCloudAPI := func(service string) bool {
		for _, call := range calls[service] {
			if !errors.Is(call.err, errCloudUnsupported) {
				return true
			}
		}
		return false
	}

	check := func(t *testing.T, typeName string, support CloudSupport, services []string) {
		if !support.Supported && !support.OnlyCreateAndUpdate {
			assert.NotContains(t, cloudServiceExemptions, typeName, "only a type that runs on Nexus Repository Cloud needs an exemption")
			return
		}
		if reason, ok := cloudServiceExemptions[typeName]; ok {
			assert.NotEmpty(t, reason)
			assert.Empty(t, services, "an exempted type uses no service")
			return
		}
		require.NotEmpty(t, services, "list the services sonatyperepo_%s uses, or exempt it with a reason", typeName)
		for _, service := range services {
			require.Contains(t, calls, service, "Services.%s does not exist", service)
			assert.True(t, usesCloudAPI(service), "sonatyperepo_%s runs on Nexus Repository Cloud but Services.%s has no Cloud API", typeName, service)
		}
	}

	for typeName, support := range CloudSupportResources() {
		t.Run("resource "+typeName, func(t *testing.T) {
			check(t, typeName, support, cloudServicesUsedByResource(typeName))
		})
	}
	for typeName, support := range CloudSupportDataSources() {
		t.Run("data source "+typeName, func(t *testing.T) {
			check(t, typeName, support, cloudServicesUsedByDataSource(typeName))
		})
	}
	for typeName := range cloudServiceExemptions {
		_, ok := CloudSupportForResource(typeName)
		assert.True(t, ok, "exempted resource %s is not in the Nexus Repository Cloud support registry", typeName)
	}
}
