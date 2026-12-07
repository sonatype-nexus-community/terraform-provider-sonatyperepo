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
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"terraform-provider-sonatyperepo/internal/provider/common"
)

// nexusServer is the configured server URL of the redirect chains that are not sent over the
// network.
const nexusServer = "https://nexus.example.com"

func wantBasicAuthorization() string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(testBasicUsername+":"+testBasicPassword))
}

// authorizationOf joins the Authorization header(s) of req, under any spelling of the name, like
// authorizationRecorder does.
func authorizationOf(req *http.Request) string {
	var values []string
	for name, v := range req.Header {
		if strings.EqualFold(name, authorizationHeader) {
			values = append(values, v...)
		}
	}
	if len(values) == 0 {
		return noAuthorization
	}
	return strings.Join(values, "|")
}

func mustParseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	require.NoError(t, err)
	return u
}

// onAnotherHost returns the URL of the same test server reached as "localhost", a host name that
// is not the host of the URL the test server reports and the provider is configured with.
func onAnotherHost(t *testing.T, serverURL string) string {
	t.Helper()
	u := mustParseURL(t, serverURL)
	require.NotEqual(t, "localhost", u.Hostname())
	u.Host = net.JoinHostPort("localhost", u.Port())
	return u.String()
}

// repeated returns a slice of n times value.
func repeated(value string, n int) []string {
	values := make([]string, n)
	for i := range values {
		values[i] = value
	}
	return values
}

func TestBearerTokenScopeIncludes(t *testing.T) {
	cases := map[string]struct {
		serverURL  string
		requestURL string
		want       bool
	}{
		"the server URL itself":                         {nexusServer, nexusServer + writablePath, true},
		"a server URL with a path":                      {"https://nexus.example.com/nexus/", "https://nexus.example.com/other/path", true},
		"the default port given in the request":         {nexusServer, "https://nexus.example.com:443/x", true},
		"another port":                                  {nexusServer, "https://nexus.example.com:8443/x", true},
		"another port than the server's explicit one":   {"http://nexus.example.com:8081", "http://nexus.example.com:8082/x", true},
		"a host in another case":                        {nexusServer, "https://NEXUS.Example.COM/x", true},
		"a server URL in another case":                  {"HTTPS://Nexus.Example.COM", "https://nexus.example.com/x", true},
		"a trailing dot in the request":                 {nexusServer, "https://nexus.example.com./x", true},
		"a trailing dot in the server URL":              {"https://nexus.example.com.", "https://nexus.example.com/x", true},
		"a trailing dot in both, in another case":       {"https://Nexus.Example.com.", "https://nexus.example.COM./x", true},
		"an IPv6 address":                               {"https://[::1]:8443", "https://[::1]:8443/x", true},
		"an IPv6 address on another port":               {"https://[::1]:8443", "https://[::1]:9443/x", true},
		"plain http to a server configured with http":   {"http://nexus.example.com:8081", "http://nexus.example.com:8081/x", true},
		"an upgrade from http to https":                 {"http://nexus.example.com:8081", "https://nexus.example.com/x", true},
		"an IP address for a server configured with it": {"http://127.0.0.1:8081", "http://127.0.0.1:8082/x", true},

		"another host":                                    {nexusServer, "https://sso.example.net/login", false},
		"a subdomain of the server's host":                {nexusServer, "https://login.nexus.example.com/x", false},
		"the parent domain of the server's host":          {nexusServer, "https://example.com/x", false},
		"a host name that only starts with the server's":  {nexusServer, "https://nexus.example.com.evil.net/x", false},
		"a host name that only ends with the server's":    {nexusServer, "https://evilnexus.example.com/x", false},
		"two trailing dots":                               {nexusServer, "https://nexus.example.com../x", false},
		"a downgrade from https to http":                  {nexusServer, "http://nexus.example.com/x", false},
		"a downgrade to http on the https port":           {nexusServer, "http://nexus.example.com:443/x", false},
		"a downgrade to http on another port":             {"https://nexus.example.com:8443", "http://nexus.example.com:8081/x", false},
		"an upgrade to another host":                      {"http://nexus.example.com", "https://sso.example.net/x", false},
		"another scheme":                                  {nexusServer, "ftp://nexus.example.com/x", false},
		"another scheme, to a server configured as http":  {"http://nexus.example.com", "ftp://nexus.example.com/x", false},
		"the server's host as userinfo in the request":    {nexusServer, "https://nexus.example.com@sso.example.net/x", false},
		"an IP address for a server configured by name":   {nexusServer, "https://127.0.0.1/x", false},
		"localhost for a server configured by IP address": {"http://127.0.0.1:8081", "http://localhost:8081/x", false},
		"a server URL that cannot be parsed":              {"https://nexus.example.com:port", "https://nexus.example.com/x", false},
		"a server URL without a host":                     {"/service/rest", "https://nexus.example.com/x", false},
		"a server URL whose host is only a dot":           {"https://./", "https://./x", false},
		"an empty server URL":                             {"", "https://nexus.example.com/x", false},
		"a request URL without a host":                    {nexusServer, "/x", false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			scope := newBearerTokenScope(tc.serverURL)

			assert.Equal(t, tc.want, scope.includes(mustParseURL(t, tc.requestURL)))
		})
	}

	t.Run("a nil URL", func(t *testing.T) {
		assert.False(t, newBearerTokenScope(nexusServer).includes(nil))
	})
}

// TestBearerTokenTransportScopesEachRequest sends a single request through the bearer token
// transport and checks what it passes on: the token in scope, no Authorization header at all out
// of scope, and the caller's request never modified.
func TestBearerTokenTransportScopesEachRequest(t *testing.T) {
	emptyBasic := func(req *http.Request) { req.SetBasicAuth("", "") }
	cases := map[string]struct {
		requestURL string
		// prepare adds the Authorization header(s) the request has before the transport.
		prepare func(req *http.Request)
		want    string
	}{
		"a request to the server":                 {requestURL: nexusServer + writablePath, prepare: emptyBasic, want: wantBearerAuthorization},
		"a request to another port on the server": {requestURL: "https://nexus.example.com:8443" + writablePath, prepare: emptyBasic, want: wantBearerAuthorization},
		"a request to another host":               {requestURL: "https://sso.example.net/login", prepare: emptyBasic, want: noAuthorization},
		"a request to a subdomain":                {requestURL: "https://login.nexus.example.com/login", prepare: emptyBasic, want: noAuthorization},
		"a request over plain http":               {requestURL: "http://nexus.example.com" + writablePath, prepare: emptyBasic, want: noAuthorization},
		"a request to another host with Basic credentials": {
			requestURL: "https://sso.example.net/login",
			prepare:    func(req *http.Request) { req.SetBasicAuth(testBasicUsername, testBasicPassword) },
			want:       noAuthorization,
		},
		"a request to another host with several Authorization values": {
			requestURL: "https://sso.example.net/login",
			prepare: func(req *http.Request) {
				req.Header.Add(authorizationHeader, "Basic Zm9vOmJhcg==")
				req.Header.Add(authorizationHeader, "Bearer another-token")
			},
			want: noAuthorization,
		},
		"a request to another host with an Authorization header set directly in the map": {
			requestURL: "https://sso.example.net/login",
			prepare:    func(req *http.Request) { req.Header["authorization"] = []string{"Basic Zm9vOmJhcg=="} },
			want:       noAuthorization,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var sent *http.Request
			transport := authenticatingTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
				sent = req
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: http.NoBody, Request: req}, nil
			}), nexusServer, testBearerToken)
			req, err := http.NewRequest(http.MethodGet, tc.requestURL, nil)
			require.NoError(t, err)
			tc.prepare(req)
			before := req.Header.Clone()

			resp, err := transport.RoundTrip(req)
			require.NoError(t, err)
			_ = resp.Body.Close()

			require.NotNil(t, sent)
			assert.Equal(t, tc.want, authorizationOf(sent))
			assert.Equal(t, before, req.Header, "the caller's request must not be modified")
		})
	}
}

// fakeNetwork answers each request without a network: with a redirect to redirects[url] when
// there is one, and with 200 otherwise. Like http.Transport it sets the response's Request, which
// links the requests of a redirect chain. It records each request it receives.
type fakeNetwork struct {
	redirects map[string]string
	status    int
	mu        sync.Mutex
	hops      []hop
}

type hop struct {
	method        string
	url           string
	authorization string
	body          string
}

func (n *fakeNetwork) RoundTrip(req *http.Request) (*http.Response, error) {
	var body string
	if req.Body != nil {
		read, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		body = string(read)
	}
	n.mu.Lock()
	n.hops = append(n.hops, hop{method: req.Method, url: req.URL.String(), authorization: authorizationOf(req), body: body})
	n.mu.Unlock()

	resp := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: http.NoBody, Request: req}
	if location, ok := n.redirects[req.URL.String()]; ok {
		resp.StatusCode = n.status
		resp.Header.Set("Location", location)
	}
	return resp, nil
}

func (n *fakeNetwork) received() []hop {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]hop(nil), n.hops...)
}

// redirectChain is a request and the redirects it follows.
type redirectChain struct {
	// serverURL is the configured server URL, nexusServer if empty.
	serverURL string
	// method is the request method, GET if empty.
	method string
	body   string
	// status is the status of each redirect, 302 if 0.
	status int
	// chain is the URL of each request: the first is sent, each next is the Location the
	// previous one is redirected to.
	chain []string
	// bearer is, for each request of chain, whether it carries the bearer token.
	bearer []bool
}

func (c redirectChain) server() string {
	if c.serverURL == "" {
		return nexusServer
	}
	return c.serverURL
}

// follow sends the first request of the chain, prepared by prepare, with Go's http.Client
// through the transport that transport builds on top of a fakeNetwork that redirects along the
// chain, and returns the requests the network received.
func (c redirectChain) follow(t *testing.T, transport func(network http.RoundTripper) http.RoundTripper, prepare func(req *http.Request)) []hop {
	t.Helper()
	method, status := c.method, c.status
	if method == "" {
		method = http.MethodGet
	}
	if status == 0 {
		status = http.StatusFound
	}
	network := &fakeNetwork{redirects: map[string]string{}, status: status}
	for i := 0; i+1 < len(c.chain); i++ {
		network.redirects[c.chain[i]] = c.chain[i+1]
	}
	var body io.Reader
	if c.body != "" {
		body = strings.NewReader(c.body)
	}
	req, err := http.NewRequest(method, c.chain[0], body)
	require.NoError(t, err)
	prepare(req)

	resp, err := (&http.Client{Transport: transport(network)}).Do(req)
	require.NoError(t, err)
	_ = resp.Body.Close()

	received := network.received()
	require.Len(t, received, len(c.chain), "every request of the chain is sent")
	return received
}

// redirectChains are the redirect chains the redirect tests follow, with both kinds of
// credentials.
func redirectChains() map[string]redirectChain {
	const server = nexusServer
	return map[string]redirectChain{
		"a redirect to another path on the server": {
			chain:  []string{server + writablePath, server + "/nexus" + writablePath},
			bearer: []bool{true, true},
		},
		"a redirect with the default port given explicitly": {
			chain:  []string{server + writablePath, "https://nexus.example.com:443/nexus" + writablePath},
			bearer: []bool{true, true},
		},
		"a redirect to the server's host in another case": {
			chain:  []string{server + writablePath, "https://NEXUS.Example.com/nexus" + writablePath},
			bearer: []bool{true, true},
		},
		"a redirect to the server's host with a trailing dot": {
			chain:  []string{server + writablePath, "https://nexus.example.com./nexus" + writablePath},
			bearer: []bool{true, true},
		},
		"a redirect from a server URL with a trailing dot, in another case, to the host without it": {
			serverURL: "https://Nexus.Example.com.",
			chain:     []string{"https://Nexus.Example.com." + writablePath, server + "/nexus" + writablePath},
			bearer:    []bool{true, true},
		},
		"a redirect to another port on the server's host": {
			chain:  []string{server + writablePath, "https://nexus.example.com:8443" + writablePath},
			bearer: []bool{true, true},
		},
		"an upgrade from http to https on the server's host": {
			serverURL: "http://nexus.example.com:8081",
			chain:     []string{"http://nexus.example.com:8081" + writablePath, server + writablePath},
			bearer:    []bool{true, true},
		},
		"a redirect to another host": {
			chain:  []string{server + writablePath, "https://sso.example.net/login"},
			bearer: []bool{true, false},
		},
		"a redirect to a subdomain of the server's host": {
			chain:  []string{server + writablePath, "https://login.nexus.example.com/login"},
			bearer: []bool{true, false},
		},
		"a redirect to the parent domain of the server's host": {
			chain:  []string{server + writablePath, "https://example.com/login"},
			bearer: []bool{true, false},
		},
		"a redirect to a look-alike host name": {
			chain:  []string{server + writablePath, "https://nexus.example.com.evil.net" + writablePath},
			bearer: []bool{true, false},
		},
		"a redirect to a host name that ends with the server's": {
			chain:  []string{server + writablePath, "https://evilnexus.example.com" + writablePath},
			bearer: []bool{true, false},
		},
		"a downgrade from https to http on the server's host": {
			chain:  []string{server + writablePath, "http://nexus.example.com" + writablePath},
			bearer: []bool{true, false},
		},
		"a downgrade from https to http on another port": {
			chain:  []string{server + writablePath, "http://nexus.example.com:8081" + writablePath},
			bearer: []bool{true, false},
		},
		"a chain that stays on the server, then leaves it": {
			chain:  []string{server + writablePath, server + "/nexus" + writablePath, "https://sso.example.net/login"},
			bearer: []bool{true, true, false},
		},
		"a chain that leaves the server and comes back": {
			chain:  []string{server + writablePath, "https://sso.example.net/login", server + "/nexus" + writablePath},
			bearer: []bool{true, false, false},
		},
		"a chain that leaves for a subdomain and comes back": {
			chain:  []string{server + writablePath, "https://login.nexus.example.com/login", server + "/nexus" + writablePath},
			bearer: []bool{true, false, false},
		},
		"a chain that downgrades to http and comes back": {
			chain:  []string{server + writablePath, "http://nexus.example.com/a", server + "/nexus" + writablePath},
			bearer: []bool{true, false, false},
		},
		"a chain through another port on the server's host and back": {
			chain:  []string{server + writablePath, "https://nexus.example.com:8443/a", server + "/nexus" + writablePath},
			bearer: []bool{true, true, true},
		},
		"a chain that upgrades to https, then returns to the configured http": {
			serverURL: "http://nexus.example.com",
			chain:     []string{"http://nexus.example.com" + writablePath, server + writablePath, "http://nexus.example.com/nexus" + writablePath},
			bearer:    []bool{true, true, true},
		},
		"an update redirected with its body to another host": {
			method: http.MethodPut,
			body:   `{"name":"my-repo"}`,
			status: http.StatusTemporaryRedirect,
			chain:  []string{server + updatePath, "https://sso.example.net" + updatePath},
			bearer: []bool{true, false},
		},
		"an update redirected with its body to the server": {
			method: http.MethodPut,
			body:   `{"name":"my-repo"}`,
			status: http.StatusPermanentRedirect,
			chain:  []string{server + updatePath, server + "/nexus" + updatePath},
			bearer: []bool{true, true},
		},
	}
}

// TestBearerTokenIsNotSentAcrossRedirects follows redirect chains with Go's http.Client through
// the provider's transports - the MiddlewareTransport on top of the authenticating transport, as
// in createRealClient and createCloudClient - and checks which requests of each chain carry the
// bearer token. No request carries any other Authorization header.
func TestBearerTokenIsNotSentAcrossRedirects(t *testing.T) {
	for name, tc := range redirectChains() {
		t.Run(name, func(t *testing.T) {
			require.Len(t, tc.bearer, len(tc.chain))
			method := tc.method
			if method == "" {
				method = http.MethodGet
			}

			got := tc.follow(t, func(network http.RoundTripper) http.RoundTripper {
				return &MiddlewareTransport{Base: authenticatingTransport(network, tc.server(), testBearerToken)}
			}, func(req *http.Request) { req.SetBasicAuth("", "") })

			want := make([]hop, len(tc.chain))
			for i, u := range tc.chain {
				want[i] = hop{method: method, url: u, authorization: noAuthorization, body: tc.body}
				if tc.bearer[i] {
					want[i].authorization = wantBearerAuthorization
				}
			}
			assert.Equal(t, want, got)
		})
	}
}

// TestBasicCredentialsFollowGoRedirectRules follows the same redirect chains with HTTP Basic
// credentials, once with a plain Go http.Client and once through the provider's transports: the
// provider must send exactly what Go's http.Client sends, on every request of every chain. The
// bearer token scope must not change how Basic credentials are sent.
func TestBasicCredentialsFollowGoRedirectRules(t *testing.T) {
	basic := func(req *http.Request) { req.SetBasicAuth(testBasicUsername, testBasicPassword) }
	for name, tc := range redirectChains() {
		t.Run(name, func(t *testing.T) {
			withGo := tc.follow(t, func(network http.RoundTripper) http.RoundTripper { return network }, basic)
			withProvider := tc.follow(t, func(network http.RoundTripper) http.RoundTripper {
				return &MiddlewareTransport{Base: authenticatingTransport(network, tc.server(), "")}
			}, basic)

			assert.Equal(t, withGo, withProvider)
		})
	}
}

// TestRedirectedRepositoryRetryIsSentWithoutTheBearerToken redirects a repository delete to
// another host, which rejects it with a transient state error, so the MiddlewareTransport sends
// it again: neither attempt may carry the bearer token.
func TestRedirectedRepositoryRetryIsSentWithoutTheBearerToken(t *testing.T) {
	noRetryDelays(t)
	var attempts atomic.Int32
	other := newAuthorizationRecorder(t, func(w http.ResponseWriter, _ *http.Request) {
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(transientStarted))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	location := onAnotherHost(t, other.URL)
	origin := newAuthorizationRecorder(t, func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, location+req.URL.RequestURI(), http.StatusTemporaryRedirect)
	})
	client := &http.Client{Transport: &MiddlewareTransport{
		Base: authenticatingTransport(http.DefaultTransport, origin.URL, testBearerToken),
	}}
	req, err := http.NewRequest(http.MethodDelete, origin.URL+deletePath, nil)
	require.NoError(t, err)
	req.SetBasicAuth("", "")

	resp, err := client.Do(req)
	require.NoError(t, err)
	_ = resp.Body.Close()

	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
	assert.Equal(t, []string{wantBearerAuthorization}, origin.authorizations())
	assert.Equal(t, []string{noAuthorization, noAuthorization}, other.authorizations(),
		"neither the redirected request nor its retry may carry the bearer token")
}

// TestBearerTokenIsNotSentAfterARedirectChainLeavesTheServer follows a redirect chain over the
// network - from the server to another host, and back to the server - so the requests of the
// chain are linked by http.Transport itself. Only the first request may carry the bearer token.
func TestBearerTokenIsNotSentAfterARedirectChainLeavesTheServer(t *testing.T) {
	var originURL atomic.Value
	other := newAuthorizationRecorder(t, func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, originURL.Load().(string)+"/end", http.StatusFound)
	})
	location := onAnotherHost(t, other.URL)
	origin := newAuthorizationRecorder(t, func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/start" {
			http.Redirect(w, req, location+"/bounce", http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	originURL.Store(origin.URL)
	client := &http.Client{Transport: &MiddlewareTransport{
		Base: authenticatingTransport(http.DefaultTransport, origin.URL, testBearerToken),
	}}
	req, err := http.NewRequest(http.MethodGet, origin.URL+"/start", nil)
	require.NoError(t, err)
	req.SetBasicAuth("", "")

	resp, err := client.Do(req)
	require.NoError(t, err)
	_ = resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, []string{wantBearerAuthorization, noAuthorization}, origin.authorizations(),
		"the request redirected back to the server must not carry the bearer token")
	assert.Equal(t, []string{noAuthorization}, other.authorizations())
}

// configureGeneration is a provider configuration of the end-to-end redirect tests: a client
// generation, chosen by the Server header the fixture answers with, or Cloud mode.
type configureGeneration struct {
	serverHeader string
	cloud        bool
}

var configureGenerations = map[string]configureGeneration{
	"V382 client generation": {serverHeader: "Nexus/3.93.0-01 (PRO)"},
	"V395 client generation": {serverHeader: "Nexus/3.95.0-01 (PRO)"},
	"V397 client generation": {serverHeader: "Nexus/3.98.0-01 (PRO)"},
	"Cloud mode":             {cloud: true},
}

func (g configureGeneration) fixture() http.HandlerFunc {
	if g.cloud {
		return cloudFixture()
	}
	return nexusFixture(g.serverHeader)
}

// block returns the provider block with credentials, and cloud_mode on in Cloud mode.
func (g configureGeneration) block(credentials map[string]string) map[string]string {
	block := map[string]string{}
	for k, v := range credentials {
		block[k] = v
	}
	if g.cloud {
		block["cloud_mode"] = "on"
	}
	return block
}

// requests is the number of requests configureThroughRedirects sends: Cloud mode sends no
// cluster status check.
func (g configureGeneration) requests() int {
	if g.cloud {
		return 3
	}
	return 4
}

// basicAuthorizations is the Authorization header of each request configureThroughRedirects
// sends with username and password: the start-up writable check is sent without the request
// context's Basic credentials (see TestConfigureAuthenticatesEveryRequest).
func (g configureGeneration) basicAuthorizations() []string {
	want := repeated(wantBasicAuthorization(), g.requests())
	want[0] = noAuthorization
	return want
}

// configureThroughRedirects configures the provider against originURL, and then sends a request
// through the client and the domain services, as TestConfigureAuthenticatesEveryRequest does.
func configureThroughRedirects(t *testing.T, originURL string, block map[string]string) {
	t.Helper()
	setCredentialEnvironment(t, nil)
	values := map[string]string{"url": originURL}
	for k, v := range block {
		values[k] = v
	}
	ctx := context.Background()
	p := &SonatypeRepoProvider{version: "test"}
	resp := &provider.ConfigureResponse{}

	p.Configure(ctx, configureRequest(t, p, values), resp)

	require.False(t, resp.Diagnostics.HasError(), "unexpected errors: %v", diagnosticSummaries(resp.Diagnostics))
	ds, ok := resp.ResourceData.(common.SonatypeDataSourceData)
	require.True(t, ok)
	_, err := ds.Client.StatusAPI.IsWritable(ds.AuthContext(ctx)).Execute()
	require.NoError(t, err)
	_, err = ds.Services.Status.IsWritable(ds.AuthContext(ctx))
	require.NoError(t, err)
}

// redirectTargets are where the end-to-end redirect tests redirect every request to: the second
// test server, reached on another host, or on another port of the server's host.
var redirectTargets = map[string]struct {
	location func(t *testing.T, other *authorizationRecorder) string
	// sameHost is whether location is on the configured server's host.
	sameHost bool
}{
	"another host": {
		location: func(t *testing.T, other *authorizationRecorder) string { return onAnotherHost(t, other.URL) },
	},
	"another port on the server's host": {
		location: func(_ *testing.T, other *authorizationRecorder) string { return other.URL },
		sameHost: true,
	},
}

// redirectEverything starts the server the provider is configured with, which redirects every
// request to location(other), keeping its path and query.
func redirectEverything(t *testing.T, other *authorizationRecorder, location func(t *testing.T, other *authorizationRecorder) string) *authorizationRecorder {
	t.Helper()
	target := location(t, other)
	return newAuthorizationRecorder(t, func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, target+req.URL.RequestURI(), http.StatusFound)
	})
}

// TestConfigureDoesNotSendTheBearerTokenAcrossRedirects configures the provider with a bearer
// token - with the real client construction of Configure - against a server that redirects every
// request to a second server, which answers like Sonatype Nexus Repository. The second server
// must not receive any Authorization header when it is on another host, and receives the bearer
// token when it is only on another port of the server's host.
func TestConfigureDoesNotSendTheBearerTokenAcrossRedirects(t *testing.T) {
	for generationName, generation := range configureGenerations {
		for targetName, target := range redirectTargets {
			t.Run(generationName+", a redirect to "+targetName, func(t *testing.T) {
				other := newAuthorizationRecorder(t, generation.fixture())
				origin := redirectEverything(t, other, target.location)

				configureThroughRedirects(t, origin.URL, generation.block(map[string]string{"bearer_token": testBearerToken}))

				want := repeated(wantBearerAuthorization, generation.requests())
				assert.Equal(t, want, origin.authorizations(), "the configured server receives the bearer token")
				wantOther := repeated(noAuthorization, generation.requests())
				if target.sameHost {
					wantOther = want
				}
				assert.Equal(t, wantOther, other.authorizations(), "the server redirected to")
			})
		}
	}
}

// basicAuthorizationForwardedByGo sends one request with Basic credentials through a plain Go
// http.Client to a server that redirects it to location, and returns the Authorization header the
// server redirected to receives.
func basicAuthorizationForwardedByGo(t *testing.T, location func(t *testing.T, other *authorizationRecorder) string) string {
	t.Helper()
	other := newAuthorizationRecorder(t, nil)
	origin := redirectEverything(t, other, location)
	req, err := http.NewRequest(http.MethodGet, origin.URL+writablePath, nil)
	require.NoError(t, err)
	req.SetBasicAuth(testBasicUsername, testBasicPassword)

	resp, err := (&http.Client{}).Do(req)
	require.NoError(t, err)
	_ = resp.Body.Close()

	received := other.authorizations()
	require.Len(t, received, 1)
	return received[0]
}

// TestConfigureKeepsGoRedirectRulesForBasicCredentials configures the provider with username and
// password - with the real client construction of Configure - against a server that redirects
// every request to a second server. The second server must receive the Basic credentials exactly
// when a plain Go http.Client forwards them: on a redirect to another port of the same host, but
// not to another host.
func TestConfigureKeepsGoRedirectRulesForBasicCredentials(t *testing.T) {
	for generationName, generation := range configureGenerations {
		for targetName, target := range redirectTargets {
			t.Run(generationName+", a redirect to "+targetName, func(t *testing.T) {
				forwardedByGo := basicAuthorizationForwardedByGo(t, target.location)
				if target.sameHost {
					require.Equal(t, wantBasicAuthorization(), forwardedByGo,
						"Go's http.Client keeps Basic credentials on a redirect to another port of the same host")
				}
				other := newAuthorizationRecorder(t, generation.fixture())
				origin := redirectEverything(t, other, target.location)

				configureThroughRedirects(t, origin.URL, generation.block(map[string]string{
					"username": testBasicUsername, "password": testBasicPassword,
				}))

				want := generation.basicAuthorizations()
				assert.Equal(t, want, origin.authorizations(), "the configured server receives the Basic credentials")
				wantOther := make([]string, len(want))
				for i, authorization := range want {
					wantOther[i] = noAuthorization
					if authorization != noAuthorization {
						wantOther[i] = forwardedByGo
					}
				}
				assert.Equal(t, wantOther, other.authorizations(), "the server redirected to receives what Go forwards")
			})
		}
	}
}

// TestConfigureKeepsCredentialsOnRedirectsToTheServer configures the provider against a server
// that redirects every request to another path on itself: both requests carry the credentials,
// bearer token and Basic alike.
func TestConfigureKeepsCredentialsOnRedirectsToTheServer(t *testing.T) {
	const prefix = "/moved"
	credentials := map[string]struct {
		block map[string]string
		want  func(g configureGeneration) []string
	}{
		"bearer token": {
			block: map[string]string{"bearer_token": testBearerToken},
			want:  func(g configureGeneration) []string { return repeated(wantBearerAuthorization, g.requests()) },
		},
		"username and password": {
			block: map[string]string{"username": testBasicUsername, "password": testBasicPassword},
			want:  configureGeneration.basicAuthorizations,
		},
	}
	for generationName, generation := range configureGenerations {
		for credentialsName, creds := range credentials {
			t.Run(generationName+" with "+credentialsName, func(t *testing.T) {
				fixture := generation.fixture()
				server := newAuthorizationRecorder(t, func(w http.ResponseWriter, req *http.Request) {
					if !strings.HasPrefix(req.URL.Path, prefix+"/") {
						http.Redirect(w, req, prefix+req.URL.RequestURI(), http.StatusFound)
						return
					}
					fixture(w, req)
				})

				configureThroughRedirects(t, server.URL, generation.block(creds.block))

				want := make([]string, 0, 2*generation.requests())
				for _, authorization := range creds.want(generation) {
					want = append(want, authorization, authorization)
				}
				assert.Equal(t, want, server.authorizations(), "each request and its redirect carry the same credentials")
			})
		}
	}
}
