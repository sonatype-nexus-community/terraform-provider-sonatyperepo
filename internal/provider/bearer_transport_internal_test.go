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

package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"terraform-provider-sonatyperepo/internal/provider/common"

	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
	sonatyperepoV395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"
	sonatyperepoV397 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v397"
)

const (
	testBearerToken         = "test-bearer-token-value"
	wantBearerAuthorization = "Bearer " + testBearerToken
	testBasicUsername       = "basic-user"
	testBasicPassword       = "basic-password"
	authorizationHeader     = "Authorization"
	// testServerURL is the configured server URL of the tests that send no request over the network.
	testServerURL = "https://nexus.example.com"
	// noAuthorization is what authorizationRecorder records for a request sent without credentials.
	noAuthorization = "<none>"
)

// authorizationRecorder is a test server that records the Authorization header(s) of each
// request, joined with "|" when there is more than one, or noAuthorization when there is none.
// handler answers the request; nil answers every request with 200.
type authorizationRecorder struct {
	*httptest.Server
	mu   sync.Mutex
	seen []string
}

func newAuthorizationRecorder(t *testing.T, handler http.HandlerFunc) *authorizationRecorder {
	t.Helper()
	r := &authorizationRecorder{}
	r.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		values := req.Header.Values(authorizationHeader)
		header := noAuthorization
		if len(values) > 0 {
			header = values[0]
			for _, v := range values[1:] {
				header += "|" + v
			}
		}
		r.mu.Lock()
		r.seen = append(r.seen, header)
		r.mu.Unlock()
		if handler != nil {
			handler(w, req)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(r.Close)
	return r
}

func (r *authorizationRecorder) authorizations() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.seen...)
}

// roundTripFunc adapts a function to http.RoundTripper.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestBearerTokenTransportSetsAuthorizationHeader(t *testing.T) {
	cases := map[string]struct {
		prepare func(req *http.Request)
	}{
		"a request without an Authorization header": {
			prepare: func(*http.Request) {},
		},
		"Basic credentials added by an API client are replaced": {
			prepare: func(req *http.Request) { req.SetBasicAuth(testBasicUsername, testBasicPassword) },
		},
		"empty Basic credentials added by an API client are replaced": {
			prepare: func(req *http.Request) { req.SetBasicAuth("", "") },
		},
		"several Authorization values are replaced by exactly one": {
			prepare: func(req *http.Request) {
				req.Header.Add(authorizationHeader, "Basic Zm9vOmJhcg==")
				req.Header.Add(authorizationHeader, "Bearer another-token")
			},
		},
		"an Authorization header set directly in the header map is replaced": {
			prepare: func(req *http.Request) { req.Header["authorization"] = []string{"Basic Zm9vOmJhcg=="} },
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var sent *http.Request
			transport := authenticatingTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
				sent = req
				return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: req}, nil
			}), testServerURL, testBearerToken)
			req, err := http.NewRequest(http.MethodGet, testServerURL+writablePath, nil)
			require.NoError(t, err)
			tc.prepare(req)
			before := req.Header.Clone()

			resp, err := transport.RoundTrip(req)
			require.NoError(t, err)
			_ = resp.Body.Close()

			require.NotNil(t, sent)
			assert.Equal(t, []string{wantBearerAuthorization}, sent.Header.Values(authorizationHeader))
			assert.Equal(t, wantBearerAuthorization, authorizationOf(sent), "under any spelling of the header name")
			_, _, hasBasic := sent.BasicAuth()
			assert.False(t, hasBasic, "no Basic credentials may be sent alongside the bearer token")
			assert.Equal(t, before, req.Header, "the caller's request must not be modified")
		})
	}
}

func TestAuthenticatingTransport(t *testing.T) {
	base := &http.Transport{}

	t.Run("no bearer token leaves the transport unchanged", func(t *testing.T) {
		assert.Same(t, base, authenticatingTransport(base, testServerURL, ""),
			"HTTP Basic credentials must go through the base transport untouched")
	})
	t.Run("a bearer token wraps the transport", func(t *testing.T) {
		bearer, isBearer := authenticatingTransport(base, testServerURL, testBearerToken).(*bearerTokenTransport)
		require.True(t, isBearer)
		assert.Equal(t, testBearerToken, bearer.token)
		assert.Equal(t, bearerTokenScope{host: "nexus.example.com"}, bearer.scope)
		assert.Same(t, base, bearer.Base)
	})
}

// TestBearerTokenWinsOverClientBasicAuth sends a request through each generated API client
// generation exactly as resources do - with HTTP Basic credentials in the request context - and
// checks the server receives only the bearer token.
func TestBearerTokenWinsOverClientBasicAuth(t *testing.T) {
	generations := map[string]func(serverURL string, httpClient *http.Client, ctx context.Context) error{
		"V382": func(serverURL string, httpClient *http.Client, ctx context.Context) error {
			configuration := sonatyperepo.NewConfiguration()
			configuration.Servers = sonatyperepo.ServerConfigurations{{URL: serverURL + "/service/rest"}}
			configuration.HTTPClient = httpClient
			_, err := sonatyperepo.NewAPIClient(configuration).StatusAPI.IsWritable(ctx).Execute()
			return err
		},
		"V395": func(serverURL string, httpClient *http.Client, ctx context.Context) error {
			configuration := sonatyperepoV395.NewConfiguration()
			configuration.Servers = sonatyperepoV395.ServerConfigurations{{URL: serverURL + "/service/rest"}}
			configuration.HTTPClient = httpClient
			_, err := sonatyperepoV395.NewAPIClient(configuration).StatusAPI.ListStatusWritable(ctx).Execute()
			return err
		},
		"V397": func(serverURL string, httpClient *http.Client, ctx context.Context) error {
			configuration := sonatyperepoV397.NewConfiguration()
			configuration.Servers = sonatyperepoV397.ServerConfigurations{{URL: serverURL + "/service/rest"}}
			configuration.HTTPClient = httpClient
			_, err := sonatyperepoV397.NewAPIClient(configuration).StatusAPI.ListStatusWritable(ctx).Execute()
			return err
		},
	}
	contextAuth := map[string]sonatyperepo.BasicAuth{
		"empty Basic credentials in the context": {},
		"Basic credentials in the context":       {UserName: testBasicUsername, Password: testBasicPassword},
	}

	for generation, call := range generations {
		for authName, auth := range contextAuth {
			t.Run(generation+" with "+authName, func(t *testing.T) {
				server := newAuthorizationRecorder(t, nil)
				httpClient := &http.Client{Transport: &MiddlewareTransport{
					Base: authenticatingTransport(http.DefaultTransport, server.URL, testBearerToken),
				}}

				err := call(server.URL, httpClient, common.WithAuth(context.Background(), auth))

				require.NoError(t, err)
				assert.Equal(t, []string{wantBearerAuthorization}, server.authorizations(), "one entry per request the server received")
			})
		}
	}
}

func TestBearerTokenIsSentOnEveryRepositoryRetry(t *testing.T) {
	noRetryDelays(t)
	var attempts atomic.Int32
	server := newAuthorizationRecorder(t, func(w http.ResponseWriter, _ *http.Request) {
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(transientStarted))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	client := &http.Client{Transport: &MiddlewareTransport{
		Base: authenticatingTransport(http.DefaultTransport, server.URL, testBearerToken),
	}}
	req, err := http.NewRequest(http.MethodDelete, server.URL+deletePath, nil)
	require.NoError(t, err)
	req.SetBasicAuth("", "")

	resp, err := client.Do(req)
	require.NoError(t, err)
	_ = resp.Body.Close()

	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	assert.Equal(t, []string{wantBearerAuthorization, wantBearerAuthorization}, server.authorizations(),
		"the retried request must carry the bearer token too")
}

func TestBearerTokenTransportIsRedactedWhenFormatted(t *testing.T) {
	transport := &bearerTokenTransport{Base: http.DefaultTransport, scope: newBearerTokenScope(testServerURL), token: testBearerToken}

	values := map[string]any{
		"the transport":          transport,
		"the transport by value": *transport,
	}
	for name, value := range values {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
			t.Run(name+" formatted with "+verb, func(t *testing.T) {
				formatted := fmt.Sprintf(verb, value)

				assert.NotContains(t, formatted, testBearerToken)
			})
		}
	}
	assert.Contains(t, fmt.Sprintf("%v", transport), redacted)
}
