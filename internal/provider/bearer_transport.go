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
	"net/http"
	"net/url"
	"strings"
)

const (
	// redacted replaces a secret wherever a value holding one is formatted.
	redacted = "[REDACTED]"
	// authorizationHeaderName is the request header that carries the credentials.
	authorizationHeaderName = "Authorization"
	schemeHTTP              = "http"
	schemeHTTPS             = "https"
)

// bearerTokenScope is where the bearer token is sent: the host of the configured server URL.
//
// The bearer token is added beneath Go's http.Client, so without a scope it would be sent with
// every request, including each hop of a redirect, wherever the redirect points. A request is in
// scope when:
//
//   - its host is the server's host, compared case-insensitively and ignoring a trailing dot, on
//     any port - the rule Go's http.Client applies to credentials is host-based too; a subdomain,
//     a parent domain or a look-alike host is not the server's host; and
//   - it is not sent over plain http when the server URL uses https.
//
// HTTP Basic credentials are not affected: the API clients add them, and Go's http.Client decides
// on its own rules whether a redirected request keeps them.
type bearerTokenScope struct {
	// host is the normalised host of the server URL (see normaliseHost). It is empty when the URL
	// cannot be parsed or has no host, and then nothing is in scope.
	host string
	// allowPlainHTTP is true when the server URL uses plain http, so a request over http may
	// carry the token. Otherwise only https requests may.
	allowPlainHTTP bool
}

// newBearerTokenScope returns the scope of the configured server URL.
func newBearerTokenScope(serverURL string) bearerTokenScope {
	u, err := url.Parse(serverURL)
	if err != nil {
		return bearerTokenScope{}
	}
	return bearerTokenScope{
		host:           normaliseHost(u.Hostname()),
		allowPlainHTTP: strings.EqualFold(u.Scheme, schemeHTTP),
	}
}

// normaliseHost lower-cases host and removes one trailing dot, so "Nexus.Example.com." and
// "nexus.example.com" compare equal.
func normaliseHost(host string) string {
	return strings.ToLower(strings.TrimSuffix(host, "."))
}

// includes reports whether a single request to u is in scope (see bearerTokenScope).
func (s bearerTokenScope) includes(u *url.URL) bool {
	if u == nil || s.host == "" || normaliseHost(u.Hostname()) != s.host {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case schemeHTTPS:
		return true
	case schemeHTTP:
		return s.allowPlainHTTP
	default:
		return false
	}
}

// allows reports whether the bearer token may be sent with req: req and every request of the
// redirect chain that led to it are in scope. Once a redirect leaves the scope, no later request
// of that chain carries the token, even one that returns to the server.
func (s bearerTokenScope) allows(req *http.Request) bool {
	// Relies on resp.Request chaining: http.Client sets req.Response, http.Transport sets its Request.
	for hop := req; hop != nil; hop = previousHop(hop) {
		if !s.includes(hop.URL) {
			return false
		}
	}
	return true
}

// previousHop returns the request that was redirected to req, or nil if req was not the result of
// a redirect.
func previousHop(req *http.Request) *http.Request {
	if req.Response == nil {
		return nil
	}
	return req.Response.Request
}

// bearerTokenTransport sends every request that its scope allows (see bearerTokenScope) with
// "Authorization: Bearer <token>", and every other request without an Authorization header.
//
// The generated API clients (every generation) add HTTP Basic authentication from the request
// context, and do so even when the username and password are empty. Setting the header here, at
// the last step before the request leaves the provider, replaces whatever the client added, so
// the bearer token always wins and no Basic credentials are sent alongside it. The bearer token is
// the only credential when one is configured, so a request out of scope is sent with none.
type bearerTokenTransport struct {
	Base  http.RoundTripper
	scope bearerTokenScope
	token string
}

// RoundTrip sends a copy of req, carrying the bearer token if the scope allows it and no
// Authorization header otherwise. A RoundTripper must not modify the request it is given: the
// retry in retry_transport.go clones the original to send it again.
func (t *bearerTokenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	sent := req.Clone(req.Context())
	removeAuthorization(sent.Header)
	if t.scope.allows(req) {
		sent.Header.Set(authorizationHeaderName, "Bearer "+t.token)
	}
	return t.Base.RoundTrip(sent)
}

// removeAuthorization deletes every Authorization header from header, whatever the spelling of
// its name: a name set directly in the map, rather than through Header.Set or Header.Add, is not
// canonicalised, and is sent as it is.
func removeAuthorization(header http.Header) {
	for name := range header {
		if strings.EqualFold(name, authorizationHeaderName) {
			delete(header, name)
		}
	}
}

// String keeps the token out of logs and error messages, whatever formatting verb is used. It
// has a value receiver so that formatting the transport by value is redacted too.
func (t bearerTokenTransport) String() string {
	return "bearerTokenTransport{token: " + redacted + "}"
}

// GoString keeps the token out of %#v formatting.
func (t bearerTokenTransport) GoString() string {
	return t.String()
}

// authenticatingTransport returns the transport every API client generation sends its requests
// through. With a bearer token it wraps base to send that token, only to the host of serverURL
// (see bearerTokenScope). Otherwise it returns base unchanged, and the clients authenticate with
// HTTP Basic from the request context as before.
func authenticatingTransport(base http.RoundTripper, serverURL, bearerToken string) http.RoundTripper {
	if bearerToken == "" {
		return base
	}
	return &bearerTokenTransport{Base: base, scope: newBearerTokenScope(serverURL), token: bearerToken}
}
