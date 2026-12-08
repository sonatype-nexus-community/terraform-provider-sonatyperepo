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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
)

// TestWithAuthCloudClient checks that the provider's credentials reach Sonatype Nexus Repository Cloud as
// basic auth, e.g. a service account name and its token, through the same context every other
// client uses.
func TestWithAuthCloudClient(t *testing.T) {
	tests := []struct {
		name     string
		ctx      func() context.Context
		wantAuth bool
	}{
		{
			name: "with provider credentials",
			ctx: func() context.Context {
				return WithAuth(context.Background(), sonatyperepo.BasicAuth{UserName: "example-account", Password: "example-token"})
			},
			wantAuth: true,
		},
		{
			name: "through an AuthContext",
			ctx: func() context.Context {
				authCtx := NewAuthContext(sonatyperepo.BasicAuth{UserName: "example-account", Password: "example-token"})
				return WithAuthContext(context.Background(), authCtx)
			},
			wantAuth: true,
		},
		{
			name:     "without credentials",
			ctx:      context.Background,
			wantAuth: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotUser, gotPassword string
			var gotAuth bool
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotUser, gotPassword, gotAuth = r.BasicAuth()
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`[]`))
			}))
			defer server.Close()

			configuration := sonatyperepoCloud.NewConfiguration()
			configuration.Servers = sonatyperepoCloud.ServerConfigurations{{URL: server.URL}}
			service := &repositoryManagementServiceCloud{client: sonatyperepoCloud.NewAPIClient(configuration)}

			_, _, err := service.ListRepositories(tc.ctx())

			require.NoError(t, err)
			assert.Equal(t, tc.wantAuth, gotAuth)
			if tc.wantAuth {
				assert.Equal(t, "example-account", gotUser)
				assert.Equal(t, "example-token", gotPassword)
			}
		})
	}
}
