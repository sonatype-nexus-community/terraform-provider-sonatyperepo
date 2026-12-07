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
	"fmt"
	"net/http"
	"os"

	sonatyperepoV382 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
	sonatyperepoV395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"
)

// errCloudUnsupported is wrapped by every service method whose API Nexus Repository Cloud does not have, so callers
// and tests can recognise it with errors.Is.
var errCloudUnsupported = errors.New("not supported on Nexus Repository Cloud")

// cloudUnsupportedError is the error of a service method whose API Nexus Repository Cloud does not have, for example
// "blob stores are not supported on Nexus Repository Cloud: its REST API has no blob store endpoints". subject ends
// with its verb. support is how the Nexus Repository Cloud support registry classifies the resources that use the
// service, so the error gives the same reason as the plan check (see FailPlanIfNotSupportedOnCloud).
func cloudUnsupportedError(subject string, support CloudSupport) error {
	return fmt.Errorf("%s %w: %s", subject, errCloudUnsupported, support.Reason)
}

// cloudUnsupportedResponse is the HTTP response that a service method whose API Nexus Repository Cloud does not have
// returns with its error. No request is sent. The response exists so that a caller that reads the status code of a
// failed call, as most resources do to spot a 404, never dereferences a nil response. Its status, 501 Not
// Implemented, is not one that any caller treats as "not found", so a resource is not silently dropped from state.
func cloudUnsupportedResponse() *http.Response {
	return &http.Response{
		Status:     fmt.Sprintf("%d %s", http.StatusNotImplemented, http.StatusText(http.StatusNotImplemented)),
		StatusCode: http.StatusNotImplemented,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     http.Header{},
		Body:       http.NoBody,
	}
}

// cloudUnsupportedService is embedded in the Nexus Repository Cloud adapter of a service whose API Cloud does not
// have, or only partly has. Each unsupported method returns fail(), without calling the API.
type cloudUnsupportedService struct {
	err error
}

func newCloudUnsupportedService(subject string, support CloudSupport) cloudUnsupportedService {
	return cloudUnsupportedService{err: cloudUnsupportedError(subject, support)}
}

func (s cloudUnsupportedService) fail() (*http.Response, error) {
	return cloudUnsupportedResponse(), s.err
}

// The adapters below are the Nexus Repository Cloud adapters of the services whose API Cloud does not have at all.
// NewServicesCloud sets them so that no Services field is nil in Cloud mode: a resource that reaches one (for example
// when it refreshes or deletes a resource that is in state but not supported on Cloud) gets an error, not a nil
// pointer dereference. The resources that use them are classified as not supported in the Nexus Repository Cloud
// support registry, so their plans fail before they are created or updated.

// Compile-time checks that each adapter implements the whole interface.
var (
	_ BlobStoreService       = (*blobStoreServiceCloud)(nil)
	_ SamlService            = (*samlServiceCloud)(nil)
	_ RealmsService          = (*realmsServiceCloud)(nil)
	_ AnonymousAccessService = (*anonymousAccessServiceCloud)(nil)
	_ SsrfProtectionService  = (*ssrfProtectionServiceCloud)(nil)
	_ CertificatesService    = (*certificatesServiceCloud)(nil)
	_ LicenseService         = (*licenseServiceCloud)(nil)
	_ HttpSettingsService    = (*httpSettingsServiceCloud)(nil)
	_ OAuth2Service          = (*oauth2ServiceCloud)(nil)
)

// blobStoreServiceCloud implements BlobStoreService for Nexus Repository Cloud, which has no blob store API.
type blobStoreServiceCloud struct {
	cloudUnsupportedService
}

func newBlobStoreServiceCloud() *blobStoreServiceCloud {
	return &blobStoreServiceCloud{newCloudUnsupportedService("blob stores are", cloudNotSupportedBlobStores)}
}

func (s *blobStoreServiceCloud) CreateS3BlobStore(_ context.Context, _ sonatyperepoV382.S3BlobStoreApiModel) (*http.Response, error) {
	return s.fail()
}

func (s *blobStoreServiceCloud) GetS3BlobStore(_ context.Context, _ string) (*sonatyperepoV382.S3BlobStoreApiModel, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

func (s *blobStoreServiceCloud) UpdateS3BlobStore(_ context.Context, _ string, _ sonatyperepoV382.S3BlobStoreApiModel) (*http.Response, error) {
	return s.fail()
}

func (s *blobStoreServiceCloud) CreateFileBlobStore(_ context.Context, _ sonatyperepoV382.FileBlobStoreApiCreateRequest) (*http.Response, error) {
	return s.fail()
}

func (s *blobStoreServiceCloud) GetFileBlobStoreConfiguration(_ context.Context, _ string) (*sonatyperepoV382.FileBlobStoreApiModel, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

func (s *blobStoreServiceCloud) UpdateFileBlobStore(_ context.Context, _ string, _ sonatyperepoV382.FileBlobStoreApiUpdateRequest) (*http.Response, error) {
	return s.fail()
}

func (s *blobStoreServiceCloud) CreateGroupBlobStore(_ context.Context, _ sonatyperepoV382.GroupBlobStoreApiCreateRequest) (*http.Response, error) {
	return s.fail()
}

func (s *blobStoreServiceCloud) GetGroupBlobStoreConfiguration(_ context.Context, _ string) (*sonatyperepoV382.GroupBlobStoreApiModel, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

func (s *blobStoreServiceCloud) UpdateGroupBlobStore(_ context.Context, _ string, _ sonatyperepoV382.GroupBlobStoreApiUpdateRequest) (*http.Response, error) {
	return s.fail()
}

func (s *blobStoreServiceCloud) CreateBlobStore1(_ context.Context, _ sonatyperepoV382.AzureBlobStoreApiModel) (*http.Response, error) {
	return s.fail()
}

func (s *blobStoreServiceCloud) GetBlobStore1(_ context.Context, _ string) (*sonatyperepoV382.AzureBlobStoreApiModel, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

func (s *blobStoreServiceCloud) UpdateBlobStore1(_ context.Context, _ string, _ sonatyperepoV382.AzureBlobStoreApiModel) (*http.Response, error) {
	return s.fail()
}

func (s *blobStoreServiceCloud) CreateBlobStore2(_ context.Context, _ sonatyperepoV382.GoogleCloudBlobstoreApiModel) (*http.Response, error) {
	return s.fail()
}

func (s *blobStoreServiceCloud) GetBlobStore2(_ context.Context, _ string) (*sonatyperepoV382.GoogleCloudBlobstoreApiModel, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

func (s *blobStoreServiceCloud) UpdateBlobStore2(_ context.Context, _ string, _ sonatyperepoV382.GoogleCloudBlobstoreApiModel) (*http.Response, error) {
	return s.fail()
}

func (s *blobStoreServiceCloud) ListBlobStores(_ context.Context) ([]sonatyperepoV382.GenericBlobStoreApiResponse, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

// samlServiceCloud implements SamlService for Nexus Repository Cloud, which has no SAML API.
type samlServiceCloud struct {
	cloudUnsupportedService
}

func newSamlServiceCloud() *samlServiceCloud {
	return &samlServiceCloud{newCloudUnsupportedService("SAML configuration is", cloudNotSupportedSaml)}
}

func (s *samlServiceCloud) GetSamlConfiguration(_ context.Context) (*sonatyperepoV382.SamlConfigurationXO, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

func (s *samlServiceCloud) PutSamlConfiguration(_ context.Context, _ sonatyperepoV382.SamlConfigurationXO) (*http.Response, error) {
	return s.fail()
}

func (s *samlServiceCloud) DeleteSamlConfiguration(_ context.Context) (*http.Response, error) {
	return s.fail()
}

// realmsServiceCloud implements RealmsService for Nexus Repository Cloud, which has no security realm API.
type realmsServiceCloud struct {
	cloudUnsupportedService
}

func newRealmsServiceCloud() *realmsServiceCloud {
	return &realmsServiceCloud{newCloudUnsupportedService("security realms are", cloudNotSupportedRealms)}
}

func (s *realmsServiceCloud) GetActiveRealms(_ context.Context) ([]string, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

func (s *realmsServiceCloud) SetActiveRealms(_ context.Context, _ []string) (*http.Response, error) {
	return s.fail()
}

// anonymousAccessServiceCloud implements AnonymousAccessService for Nexus Repository Cloud, which has no anonymous
// access API.
type anonymousAccessServiceCloud struct {
	cloudUnsupportedService
}

func newAnonymousAccessServiceCloud() *anonymousAccessServiceCloud {
	return &anonymousAccessServiceCloud{newCloudUnsupportedService("anonymous access settings are", cloudNotSupportedAnonymousAccess)}
}

func (s *anonymousAccessServiceCloud) GetAnonymousAccessSettings(_ context.Context) (*sonatyperepoV382.AnonymousAccessSettingsXO, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

func (s *anonymousAccessServiceCloud) UpdateAnonymousAccessSettings(_ context.Context, _ sonatyperepoV382.AnonymousAccessSettingsXO) (*sonatyperepoV382.AnonymousAccessSettingsXO, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

// ssrfProtectionServiceCloud implements SsrfProtectionService for Nexus Repository Cloud, which has no SSRF
// protection API.
type ssrfProtectionServiceCloud struct {
	cloudUnsupportedService
}

func newSsrfProtectionServiceCloud() *ssrfProtectionServiceCloud {
	return &ssrfProtectionServiceCloud{newCloudUnsupportedService("SSRF protection settings are", cloudNotSupportedSsrfProtection)}
}

func (s *ssrfProtectionServiceCloud) GetSsrfProtectionConfiguration(_ context.Context) (*sonatyperepoV382.SsrfProtectionConfigurationXO, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

func (s *ssrfProtectionServiceCloud) UpdateSsrfProtectionConfiguration(_ context.Context, _ sonatyperepoV382.SsrfProtectionConfigurationXO) (*http.Response, error) {
	return s.fail()
}

// certificatesServiceCloud implements CertificatesService for Nexus Repository Cloud, which has no SSL truststore API.
type certificatesServiceCloud struct {
	cloudUnsupportedService
}

func newCertificatesServiceCloud() *certificatesServiceCloud {
	return &certificatesServiceCloud{newCloudUnsupportedService("SSL truststore certificates are", cloudNotSupportedSslTruststore)}
}

func (s *certificatesServiceCloud) AddCertificate(_ context.Context, _ string) (*sonatyperepoV382.ApiCertificate, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

func (s *certificatesServiceCloud) GetTrustStoreCertificates(_ context.Context) ([]sonatyperepoV382.ApiCertificate, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

func (s *certificatesServiceCloud) RemoveCertificate(_ context.Context, _ string) (*http.Response, error) {
	return s.fail()
}

// licenseServiceCloud implements LicenseService for Nexus Repository Cloud, which has no product license API.
type licenseServiceCloud struct {
	cloudUnsupportedService
}

func newLicenseServiceCloud() *licenseServiceCloud {
	return &licenseServiceCloud{newCloudUnsupportedService("product licenses are", cloudNotSupportedProductLicense)}
}

func (s *licenseServiceCloud) GetLicenseStatus(_ context.Context) (*sonatyperepoV382.ApiLicenseDetailsXO, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

func (s *licenseServiceCloud) RemoveLicense(_ context.Context) (*http.Response, error) {
	return s.fail()
}

func (s *licenseServiceCloud) SetLicense(_ context.Context, _ *os.File) (*sonatyperepoV382.ApiLicenseDetailsXO, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

// httpSettingsServiceCloud implements HttpSettingsService for Nexus Repository Cloud, which has no HTTP settings API.
type httpSettingsServiceCloud struct {
	cloudUnsupportedService
}

func newHttpSettingsServiceCloud() *httpSettingsServiceCloud {
	return &httpSettingsServiceCloud{newCloudUnsupportedService("HTTP settings are", cloudNotSupportedHttpSettings)}
}

func (s *httpSettingsServiceCloud) GetHttpSettings(_ context.Context) (*sonatyperepoV382.HttpSettingsXo, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

func (s *httpSettingsServiceCloud) ResetHttpSettings(_ context.Context) (*http.Response, error) {
	return s.fail()
}

func (s *httpSettingsServiceCloud) UpdateHttpSettings(_ context.Context, _ sonatyperepoV382.HttpSettingsXo) (*http.Response, error) {
	return s.fail()
}

// oauth2ServiceCloud implements OAuth2Service for Nexus Repository Cloud, which has no OAuth2 configuration API.
type oauth2ServiceCloud struct {
	cloudUnsupportedService
}

func newOAuth2ServiceCloud() *oauth2ServiceCloud {
	return &oauth2ServiceCloud{newCloudUnsupportedService("OAuth2 configuration is", cloudNotSupportedOAuth2)}
}

func (s *oauth2ServiceCloud) GetOAuth2Configuration(_ context.Context) (*sonatyperepoV395.OAuth2OidcConfigurationXO, *http.Response, error) {
	httpResponse, err := s.fail()
	return nil, httpResponse, err
}

func (s *oauth2ServiceCloud) PutOAuth2Configuration(_ context.Context, _ sonatyperepoV395.OAuth2OidcConfigurationXO) (*http.Response, error) {
	return s.fail()
}

func (s *oauth2ServiceCloud) DeleteOAuth2Configuration(_ context.Context) (*http.Response, error) {
	return s.fail()
}
