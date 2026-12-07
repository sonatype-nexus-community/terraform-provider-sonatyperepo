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
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
)

// TestNewServicesCloud guards which services have a Nexus Repository Cloud adapter. Every
// Services field must be listed here, either as a Cloud adapter or as deliberately nil, so a
// service added to Services fails this test until it is classified for Cloud. When a Cloud
// adapter is added, move its field from expectedNil to expectedCloud.
func TestNewServicesCloud(t *testing.T) {
	expectedCloud := map[string]any{
		"Status":               &statusServiceCloud{},
		"Task":                 &taskServiceCloud{},
		"Repository":           &repositoryManagementServiceCloud{},
		"Capability":           &capabilityServiceCloud{},
		"Privilege":            &privilegeServiceCloud{},
		"ContentSelector":      &contentSelectorServiceCloud{},
		"Role":                 &roleServiceCloud{},
		"Configuration":        &configurationServiceCloud{},
		"RoutingRule":          &routingRuleServiceCloud{},
		"CleanupPolicy":        &cleanupPolicyServiceCloud{},
		"UserTokens":           &userTokensServiceCloud{},
		"ServiceAccountTokens": &serviceAccountTokenServiceCloud{},
		"CloudUsers":           &cloudUserServiceCloud{},
	}
	expectedNil := []string{
		"BlobStore",
		"User",
		"Saml",
		"Realms",
		"AnonymousAccess",
		"SsrfProtection",
		"Certificates",
		"License",
		"HttpSettings",
		"OAuth2",
	}

	client := sonatyperepoCloud.NewAPIClient(sonatyperepoCloud.NewConfiguration())
	services := reflect.ValueOf(NewServicesCloud(client))
	servicesType := services.Type()

	classified := make(map[string]bool, len(expectedCloud)+len(expectedNil))
	for name := range expectedCloud {
		classified[name] = true
	}
	for _, name := range expectedNil {
		require.False(t, classified[name], "%s is listed twice", name)
		classified[name] = true
	}

	for i := 0; i < servicesType.NumField(); i++ {
		name := servicesType.Field(i).Name
		require.True(t, classified[name], "Services.%s is not classified for Nexus Repository Cloud", name)
		delete(classified, name)

		field := services.Field(i)
		if want, ok := expectedCloud[name]; ok {
			require.False(t, field.IsNil(), "Services.%s must have a Cloud adapter", name)
			assert.IsType(t, want, field.Interface(), "Services.%s", name)
			continue
		}
		assert.True(t, field.IsNil(), "Services.%s must be nil for Nexus Repository Cloud", name)
	}
	assert.Empty(t, classified, "classified services that Services does not have")

	repository := services.FieldByName("Repository").Interface().(*repositoryManagementServiceCloud)
	assert.Same(t, client, repository.client, "the Cloud adapter uses the client it was given")
	assert.Same(t, client, services.FieldByName("Status").Interface().(*statusServiceCloud).client, "Status")
	assert.Same(t, client, services.FieldByName("Task").Interface().(*taskServiceCloud).client, "Task")
	assert.Same(t, client, services.FieldByName("Capability").Interface().(*capabilityServiceCloud).client, "Capability")
}
