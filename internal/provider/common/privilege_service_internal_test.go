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
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
	sonatyperepoV395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"
	sonatyperepoV397 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v397"
)

// TestNewServicesPrivilegeClientGenerations checks which client generation sends each
// PrivilegeService request on-premise. The operations the privilege resources use go through the
// V382 client on every NXRM version, as the resources sent them before they used the service, and
// GetAllPrivileges keeps the client generation matching the version.
func TestNewServicesPrivilegeClientGenerations(t *testing.T) {
	var mu sync.Mutex
	var received []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		received = append(received, r.Method+" "+r.URL.Path)
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/v1/security/privileges"):
			_, _ = w.Write([]byte(`[]`))
		case r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"type":"wildcard","name":"example-privilege","description":"Example privilege","readOnly":false,"pattern":"nexus:*"}`))
		case r.Method == http.MethodPost:
			w.WriteHeader(http.StatusCreated)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	t.Cleanup(server.Close)

	// Each client generation has its own base path, so the request path names the client that sent it.
	configV382 := sonatyperepoV382.NewConfiguration()
	configV382.Servers = sonatyperepoV382.ServerConfigurations{{URL: server.URL + "/v382"}}
	configV395 := sonatyperepoV395.NewConfiguration()
	configV395.Servers = sonatyperepoV395.ServerConfigurations{{URL: server.URL + "/v395"}}
	configV397 := sonatyperepoV397.NewConfiguration()
	configV397.Servers = sonatyperepoV397.ServerConfigurations{{URL: server.URL + "/v397"}}
	clientV382 := sonatyperepoV382.NewAPIClient(configV382)
	clientV395 := sonatyperepoV395.NewAPIClient(configV395)
	clientV397 := sonatyperepoV397.NewAPIClient(configV397)

	ctx := context.Background()
	name := "example-privilege"
	operations := []struct {
		name string
		call func(s PrivilegeService) (*http.Response, error)
		path string
	}{
		{"GetPrivilege", func(s PrivilegeService) (*http.Response, error) {
			_, httpResponse, err := s.GetPrivilege(ctx, name)
			return httpResponse, err
		}, "GET /v1/security/privileges/example-privilege"},
		{"DeletePrivilege", func(s PrivilegeService) (*http.Response, error) {
			return s.DeletePrivilege(ctx, name)
		}, "DELETE /v1/security/privileges/example-privilege"},
		{"CreateApplicationPrivilege", func(s PrivilegeService) (*http.Response, error) {
			return s.CreateApplicationPrivilege(ctx, sonatyperepoV382.ApiPrivilegeApplicationRequest{Name: &name})
		}, "POST /v1/security/privileges/application"},
		{"UpdateApplicationPrivilege", func(s PrivilegeService) (*http.Response, error) {
			return s.UpdateApplicationPrivilege(ctx, name, sonatyperepoV382.ApiPrivilegeApplicationRequest{Name: &name})
		}, "PUT /v1/security/privileges/application/example-privilege"},
		{"CreateRepositoryAdminPrivilege", func(s PrivilegeService) (*http.Response, error) {
			return s.CreateRepositoryAdminPrivilege(ctx, sonatyperepoV382.ApiPrivilegeRepositoryAdminRequest{Name: &name})
		}, "POST /v1/security/privileges/repository-admin"},
		{"UpdateRepositoryAdminPrivilege", func(s PrivilegeService) (*http.Response, error) {
			return s.UpdateRepositoryAdminPrivilege(ctx, name, sonatyperepoV382.ApiPrivilegeRepositoryAdminRequest{Name: &name})
		}, "PUT /v1/security/privileges/repository-admin/example-privilege"},
		{"CreateRepositoryContentSelectorPrivilege", func(s PrivilegeService) (*http.Response, error) {
			return s.CreateRepositoryContentSelectorPrivilege(ctx, sonatyperepoV382.ApiPrivilegeRepositoryContentSelectorRequest{Name: &name})
		}, "POST /v1/security/privileges/repository-content-selector"},
		{"UpdateRepositoryContentSelectorPrivilege", func(s PrivilegeService) (*http.Response, error) {
			return s.UpdateRepositoryContentSelectorPrivilege(ctx, name, sonatyperepoV382.ApiPrivilegeRepositoryContentSelectorRequest{Name: &name})
		}, "PUT /v1/security/privileges/repository-content-selector/example-privilege"},
		{"CreateRepositoryViewPrivilege", func(s PrivilegeService) (*http.Response, error) {
			return s.CreateRepositoryViewPrivilege(ctx, sonatyperepoV382.ApiPrivilegeRepositoryViewRequest{Name: &name})
		}, "POST /v1/security/privileges/repository-view"},
		{"UpdateRepositoryViewPrivilege", func(s PrivilegeService) (*http.Response, error) {
			return s.UpdateRepositoryViewPrivilege(ctx, name, sonatyperepoV382.ApiPrivilegeRepositoryViewRequest{Name: &name})
		}, "PUT /v1/security/privileges/repository-view/example-privilege"},
		{"CreateScriptPrivilege", func(s PrivilegeService) (*http.Response, error) {
			return s.CreateScriptPrivilege(ctx, sonatyperepoV382.ApiPrivilegeScriptRequest{Name: &name})
		}, "POST /v1/security/privileges/script"},
		{"UpdateScriptPrivilege", func(s PrivilegeService) (*http.Response, error) {
			return s.UpdateScriptPrivilege(ctx, name, sonatyperepoV382.ApiPrivilegeScriptRequest{Name: &name})
		}, "PUT /v1/security/privileges/script/example-privilege"},
		{"CreateWildcardPrivilege", func(s PrivilegeService) (*http.Response, error) {
			return s.CreateWildcardPrivilege(ctx, sonatyperepoV382.ApiPrivilegeWildcardRequest{Name: &name})
		}, "POST /v1/security/privileges/wildcard"},
		{"UpdateWildcardPrivilege", func(s PrivilegeService) (*http.Response, error) {
			return s.UpdateWildcardPrivilege(ctx, name, sonatyperepoV382.ApiPrivilegeWildcardRequest{Name: &name})
		}, "PUT /v1/security/privileges/wildcard/example-privilege"},
	}

	versions := []struct {
		name               string
		version            SystemVersion
		getAllPrivilegesBy string
	}{
		{"3.93", SystemVersion{Major: 3, Minor: 93}, "/v382"},
		{"3.95", SystemVersion{Major: 3, Minor: 95}, "/v395"},
		{"3.98", SystemVersion{Major: 3, Minor: 98}, "/v397"},
	}

	for _, version := range versions {
		service := NewServices(version.version, clientV382, clientV395, clientV397).Privilege

		for _, operation := range operations {
			t.Run(version.name+" "+operation.name, func(t *testing.T) {
				mu.Lock()
				received = nil
				mu.Unlock()

				httpResponse, err := operation.call(service)

				require.NoError(t, err)
				require.NotNil(t, httpResponse)
				mu.Lock()
				defer mu.Unlock()
				method, path, _ := strings.Cut(operation.path, " ")
				assert.Equal(t, []string{method + " /v382" + path}, received)
			})
		}

		t.Run(version.name+" GetAllPrivileges", func(t *testing.T) {
			mu.Lock()
			received = nil
			mu.Unlock()

			_, _, err := service.GetAllPrivileges(ctx)

			require.NoError(t, err)
			mu.Lock()
			defer mu.Unlock()
			assert.Equal(t, []string{"GET " + version.getAllPrivilegesBy + "/v1/security/privileges"}, received)
		})
	}
}
