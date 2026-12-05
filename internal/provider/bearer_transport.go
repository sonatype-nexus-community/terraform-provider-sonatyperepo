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
)

// redacted replaces a secret wherever a value holding one is formatted.
const redacted = "[REDACTED]"

// bearerTokenTransport sends every request with "Authorization: Bearer <token>".
//
// The generated API clients (every generation) add HTTP Basic authentication from the request
// context, and do so even when the username and password are empty. Setting the header here, at
// the last step before the request leaves the provider, replaces whatever the client added, so
// the bearer token always wins and no Basic credentials are sent alongside it.
type bearerTokenTransport struct {
	Base  http.RoundTripper
	token string
}

// RoundTrip sends a copy of req carrying the bearer token. A RoundTripper must not modify the
// request it is given: the retry in retry_transport.go clones the original to send it again.
func (t *bearerTokenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	authenticated := req.Clone(req.Context())
	authenticated.Header.Set("Authorization", "Bearer "+t.token)
	return t.Base.RoundTrip(authenticated)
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
// through. With a bearer token it wraps base to send that token; otherwise it returns base
// unchanged, and the clients authenticate with HTTP Basic from the request context as before.
func authenticatingTransport(base http.RoundTripper, bearerToken string) http.RoundTripper {
	if bearerToken == "" {
		return base
	}
	return &bearerTokenTransport{Base: base, token: bearerToken}
}
