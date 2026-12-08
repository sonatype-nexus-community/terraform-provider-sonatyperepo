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
	"net/url"
	"os"
	"regexp"
	"strings"
	"terraform-provider-sonatyperepo/internal/provider/blob_store"
	"terraform-provider-sonatyperepo/internal/provider/capability"
	"terraform-provider-sonatyperepo/internal/provider/common"
	"terraform-provider-sonatyperepo/internal/provider/content_selector"
	"terraform-provider-sonatyperepo/internal/provider/privilege"
	"terraform-provider-sonatyperepo/internal/provider/repository"
	"terraform-provider-sonatyperepo/internal/provider/role"
	"terraform-provider-sonatyperepo/internal/provider/system"
	"terraform-provider-sonatyperepo/internal/provider/task"
	"terraform-provider-sonatyperepo/internal/provider/user"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/int32validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	sonatyperepoCloud "github.com/sonatype-nexus-community/nexus-cloud-api-client-go"
	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
	sonatyperepoV395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"
	sonatyperepoV397 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v397"
)

// Ensure SonatypeRepoProvider satisfies various provider interfaces.
var _ provider.Provider = &SonatypeRepoProvider{}

const (
	// userAgentPrefix is prepended to the provider version to form the User-Agent sent by every
	// API client generation.
	userAgentPrefix = "sonatyperepo-terraform/"
	// serverDescription describes the Nexus Repository server in each API client's configuration.
	serverDescription = "Sonatype Nexus Repository Server"
)

// SonatypeRepoProvider defines the provider implementation.
type SonatypeRepoProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// SonatypeRepoProviderModel describes the provider data model.
type SonatypeRepoProviderModel struct {
	Url                         types.String `tfsdk:"url"`
	Username                    types.String `tfsdk:"username"`
	Password                    types.String `tfsdk:"password"`
	BearerToken                 types.String `tfsdk:"bearer_token"`
	ApiBasePath                 types.String `tfsdk:"api_base_path"`
	CloudMode                   types.String `tfsdk:"cloud_mode"`
	ClusterStabilisationDelayMs types.Int32  `tfsdk:"cluster_stabilisation_delay_ms"`
	VersionHint                 types.String `tfsdk:"version_hint"`
}

func (p *SonatypeRepoProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "sonatyperepo"
	resp.Version = p.version
}

func (p *SonatypeRepoProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"url": schema.StringAttribute{
				MarkdownDescription: "Sonatype Nexus Repository Server URL. Can also be set using the `NXRM_SERVER_URL` environment variable. " +
					"A `bearer_token` is only sent to the host of this URL, on any port: a request redirected to another host, " +
					"a subdomain of it included, or from `https` to `http`, is sent without it.",
				Optional: true,
			},
			"username": schema.StringAttribute{
				MarkdownDescription: "Username for Sonatype Nexus Repository Server, requires role/permissions scoped to the resources you wish to manage. Can also be set using the `NXRM_SERVER_USERNAME` environment variable. Cannot be used together with `bearer_token`. " +
					"To authenticate with a Service Account Token, set this to the service account name and `password` to the token.",
				Optional: true,
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "Password for your user for Sonatype Nexus Repository Server. Can also be set using the `NXRM_SERVER_PASSWORD` environment variable. Cannot be used together with `bearer_token`.",
				Optional:            true,
				Sensitive:           true,
			},
			"bearer_token": schema.StringAttribute{
				MarkdownDescription: "Bearer token to authenticate with instead of `username` and `password`, for example a Service Account Token. " +
					"It is sent as `Authorization: Bearer <token>`, only with requests to the host of `url` - see `url` for redirects. " +
					"Supply only the token itself, without the `Bearer ` prefix. " +
					"Can also be set using the `NXRM_SERVER_BEARER_TOKEN` environment variable. Cannot be used together with `username` or `password`.\n\n" +
					"> [!NOTE]\n" +
					"> Bearer-token rate limits apply to requests that authenticate with a bearer token - see [Service Account Tokens](https://help.sonatype.com/en/service-account-tokens.html).",
				Optional:  true,
				Sensitive: true,
			},
			"api_base_path": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Base Path at which the API is present - defaults to `/service/rest`. This only needs to be set if you run Sonatype Nexus Repository at a Base Path that is not `/`.",
			},
			"cloud_mode": schema.StringAttribute{
				MarkdownDescription: "Whether the provider is connecting to Sonatype Nexus Repository Cloud. One of `auto`, `on` or `off` - defaults to `auto`. Can also be set using the `NXRM_CLOUD_MODE` environment variable.\n\n" +
					"Cloud mode is decided by the first of these rules that applies:\n\n" +
					"1. `cloud_mode` in the provider configuration, if set to `on` or `off`.\n" +
					"2. Otherwise the `NXRM_CLOUD_MODE` environment variable, if set to `on` or `off`.\n" +
					"3. Otherwise automatic detection: Cloud mode is on if the host of `url` matches `*.repo.sonatype.app`.\n" +
					"4. Otherwise Cloud mode is off.\n\n" +
					"`off` always wins over automatic detection. `auto`, or not setting a value, moves on to the next rule.\n\n" +
					"In Cloud mode the provider uses the Sonatype Nexus Repository Cloud API. It does not read the version of Sonatype Nexus Repository from the _Server_ HTTP header, ignores `version_hint`, and does not check the cluster status. " +
					"Resources and data sources that Sonatype Nexus Repository Cloud does not support fail with an error: see the Sonatype Nexus Repository Cloud guide. " +
					"Cloud support is early access in v1.23.0.\n\n" +
					"> [!NOTE]\n" +
					"> Only set this to override automatic detection. Setting `on` for a host that does not match `*.repo.sonatype.app` produces a warning.",
				Optional: true,
				Validators: []validator.String{
					stringvalidator.OneOf(common.AllCloudModes()...),
				},
			},
			"cluster_stabilisation_delay_ms": schema.Int32Attribute{
				Optional: true,
				MarkdownDescription: fmt.Sprintf(`Delay after write requests to allow for multi-node Cluster events to be processed by all Nodes before read requests. Only applies when running against a cluster with >1 active node. Has no effect in Cloud mode (see `+"`cloud_mode`"+`), which assumes a single node.

> [!NOTE]
> Only set this if you are experiencing issues - the default value (%d) should suffice for most scenarios.`, common.DEFAULT_CLUSTER_STABILISATION_MS),
				Validators: []validator.Int32{
					int32validator.Between(10, 30000),
				},
			},
			"version_hint": schema.StringAttribute{
				MarkdownDescription: `You can set this to the full version string (e.g. "3.85.0-03 (PRO)" or "3.80.0-06 (OSS)") of Sonatype Nexus Repository that you are connecting to.

Ignored in Cloud mode (see ` + "`cloud_mode`" + `).

> [!NOTE] 
> You can find the full version string in _Admin -> Support -> System Information_.
>				
> By default, this provider will attempt to automatically determine the version of Sonatype Nexus Repository you are connected to - but in some 
> real world cases, a Load Balancer or such may strip the HTTP Header that contians this information (the _Server_ header).

> [!TIP]
> If you receive an error such as ` + "`Plan is not supported for Sonatype Nexus Repository Manager: 0.0.0-0 (PRO=false)`" + ` then you should set 
> this attribute - otherwise, do not supply this attribute.
			`,
				Optional: true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(
						regexp.MustCompile(`^(\d+\.\d+\.\d+-\d+\s\((PRO|OSS)\))?$`),
						`Leave empty, or provide a version string in the format "3.85.0-03 (PRO)".`,
					),
				},
			},
		},
		MarkdownDescription: `Sonatype Nexus Repository must not be in read-only mode in order to use this Provider. This will be checked. 
		
Some resources and features depend on the version of Sonatype Nexus Repository you are running. See individual Data Source and Resource documentaiton for details.`,
	}
}

func (p *SonatypeRepoProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config SonatypeRepoProviderModel

	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	nxrmUrl, apiBasePath, clusterStabilisationDelayMs, versionHint := p.parseConfig(&config)
	credentials := resolveCredentials(credentialsFromConfig(&config), credentialsFromEnvironment())

	p.validateConfig(resp, nxrmUrl, credentials, &config)
	if resp.Diagnostics.HasError() {
		return
	}

	cloudMode := p.resolveCloudMode(ctx, resp, &config, nxrmUrl)
	if resp.Diagnostics.HasError() {
		return
	}

	// Every client generation, the bootstrap client included, sends its requests through this
	// transport, which carries the bearer token when one is configured, only to the host of the
	// server URL, also when a request is redirected
	transport := authenticatingTransport(http.DefaultTransport, nxrmUrl, credentials.bearerToken)

	ds := p.createBootstrapClient(nxrmUrl, credentials.username, credentials.password, apiBasePath, clusterStabilisationDelayMs, transport)
	ds.CloudMode = cloudMode

	if cloudMode {
		p.configureCloud(ctx, resp, nxrmUrl, apiBasePath, transport, &ds, versionHint)
	} else {
		// Do Checks
		p.checkVersion(ctx, &ds, resp, versionHint)
		ds.ClusterNodeCount(ctx, &resp.Diagnostics)

		// Upate to real Client
		p.createRealClient(nxrmUrl, apiBasePath, transport, &ds)
	}

	resp.DataSourceData = ds
	resp.ResourceData = ds
}

// configureCloud finishes Configure in Cloud mode. Sonatype Nexus Repository Cloud has its own API client, so the
// version is not read from the Server header or version_hint and does not choose the client, and the cluster status
// check is skipped. The writable check is sent through the Cloud status service.
func (p *SonatypeRepoProvider) configureCloud(ctx context.Context, resp *provider.ConfigureResponse, nxrmUrl, apiBasePath string, transport http.RoundTripper, ds *common.SonatypeDataSourceData, versionHint *string) {
	if versionHint != nil {
		resp.Diagnostics.AddAttributeWarning(
			path.Root("version_hint"),
			"version_hint is ignored in Cloud mode",
			"Sonatype Nexus Repository Cloud has its own API, so the provider does not use `version_hint` in Cloud mode. Remove `version_hint` from the provider configuration.",
		)
	}

	ds.ClusterNodeCount(ctx, &resp.Diagnostics)
	p.createCloudClient(nxrmUrl, apiBasePath, transport, ds)
	ds.CheckWritableCloud(ctx, &resp.Diagnostics)
}

// parseConfig resolves every setting except the credentials, which resolveCredentials resolves.
func (p *SonatypeRepoProvider) parseConfig(config *SonatypeRepoProviderModel) (string, string, int32, *string) {
	nxrmUrl := os.Getenv("NXRM_SERVER_URL")
	apiBasePath := "/service/rest"
	var clusterStabilisationDelayMs = common.DEFAULT_CLUSTER_STABILISATION_MS
	var versionHint *string

	if !config.Url.IsNull() && len(config.Url.ValueString()) > 0 {
		nxrmUrl = config.Url.ValueString()
	}

	if !config.ApiBasePath.IsNull() && len(config.ApiBasePath.ValueString()) > 0 {
		apiBasePath = config.ApiBasePath.ValueString()
	}

	if !config.ClusterStabilisationDelayMs.IsNull() {
		clusterStabilisationDelayMs = config.ClusterStabilisationDelayMs.ValueInt32()
	}

	if !config.VersionHint.IsNull() && len(config.VersionHint.ValueString()) > 0 {
		v := fmt.Sprintf("Nexus/%s", config.VersionHint.ValueString())
		versionHint = &v
	}

	return nxrmUrl, apiBasePath, clusterStabilisationDelayMs, versionHint
}

func (p *SonatypeRepoProvider) validateConfig(resp *provider.ConfigureResponse, nxrmUrl string, credentials providerCredentials, config *SonatypeRepoProviderModel) {
	// Check for unknown values first - these indicate values that will be resolved later
	// (e.g., from Terraform variables or resource outputs) and we should wait for them
	if config.Url.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("url"),
			"Sonatype Nexus Repository Server URL is unknown",
			"The provider cannot work with an unknown URL. Supply a concrete value in the provider block or via the NXRM_SERVER_URL environment variable.",
		)
	}

	if config.Username.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("username"),
			"Username is unknown",
			"The provider cannot work with an unknown username. Supply a concrete value in the provider block or via the NXRM_SERVER_USERNAME environment variable.",
		)
	}

	if config.Password.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("password"),
			"Password is unknown",
			"The provider cannot work with an unknown password. Supply a concrete value in the provider block or via the NXRM_SERVER_PASSWORD environment variable.",
		)
	}

	if config.BearerToken.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("bearer_token"),
			"Bearer token is unknown",
			"The provider cannot work with an unknown bearer token. Supply a concrete value in the provider block or via the NXRM_SERVER_BEARER_TOKEN environment variable.",
		)
	}

	if config.CloudMode.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("cloud_mode"),
			"Cloud mode is unknown",
			"The provider cannot work with an unknown cloud_mode. Supply a concrete value in the provider block or via the NXRM_CLOUD_MODE environment variable.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Now validate the resolved values
	if len(nxrmUrl) == 0 {
		resp.Diagnostics.AddAttributeError(
			path.Root("url"),
			"Missing Sonatype Nexus Repository Server URL",
			"The provider cannot be configured without a Sonatype Nexus Repository Server URL. Set the `url` attribute in the provider block or set the `NXRM_SERVER_URL` environment variable.",
		)
	} else if _, e := url.ParseRequestURI(nxrmUrl); e != nil {
		resp.Diagnostics.AddAttributeError(
			path.Root("url"),
			"Invalid Sonatype Nexus Repository Server URL",
			"The provider is unable to work without a valid Sonatype Nexus Repository Server URL which should begin http:// or https://",
		)
	}

	resp.Diagnostics.Append(validateCredentials(credentials)...)
}

// resolveCloudMode decides whether the provider runs in Sonatype Nexus Repository Cloud mode and logs why
// (see common.ResolveCloudMode for the precedence rules).
func (p *SonatypeRepoProvider) resolveCloudMode(ctx context.Context, resp *provider.ConfigureResponse, config *SonatypeRepoProviderModel, nxrmUrl string) bool {
	decision, diags := common.ResolveCloudMode(config.CloudMode.ValueString(), os.Getenv(common.CLOUD_MODE_ENV_VAR), nxrmUrl)
	resp.Diagnostics.Append(diags...)
	if diags.HasError() {
		return false
	}

	tflog.Info(ctx, decision.String())
	return decision.Enabled
}

func (p *SonatypeRepoProvider) apiClientConfiguration(nxrmUrl, apiBasePath string) *sonatyperepo.Configuration {
	configuration := sonatyperepo.NewConfiguration()
	configuration.UserAgent = userAgentPrefix + p.version
	configuration.Servers = []sonatyperepo.ServerConfiguration{
		{
			URL:         fmt.Sprintf("%s%s", strings.TrimRight(nxrmUrl, "/"), strings.TrimRight(apiBasePath, "/")),
			Description: serverDescription,
		},
	}
	return configuration
}

func (p *SonatypeRepoProvider) apiClientConfigurationV395(nxrmUrl, apiBasePath string) *sonatyperepoV395.Configuration {
	configuration := sonatyperepoV395.NewConfiguration()
	configuration.UserAgent = userAgentPrefix + p.version
	configuration.Servers = []sonatyperepoV395.ServerConfiguration{
		{
			URL:         fmt.Sprintf("%s%s", strings.TrimRight(nxrmUrl, "/"), strings.TrimRight(apiBasePath, "/")),
			Description: serverDescription,
		},
	}
	return configuration
}

func (p *SonatypeRepoProvider) apiClientConfigurationV397(nxrmUrl, apiBasePath string) *sonatyperepoV397.Configuration {
	configuration := sonatyperepoV397.NewConfiguration()
	configuration.UserAgent = userAgentPrefix + p.version
	configuration.Servers = []sonatyperepoV397.ServerConfiguration{
		{
			URL:         fmt.Sprintf("%s%s", strings.TrimRight(nxrmUrl, "/"), strings.TrimRight(apiBasePath, "/")),
			Description: serverDescription,
		},
	}
	return configuration
}

func (p *SonatypeRepoProvider) apiClientConfigurationCloud(nxrmUrl, apiBasePath string) *sonatyperepoCloud.Configuration {
	configuration := sonatyperepoCloud.NewConfiguration()
	configuration.UserAgent = userAgentPrefix + p.version
	configuration.Servers = []sonatyperepoCloud.ServerConfiguration{
		{
			URL:         fmt.Sprintf("%s%s", strings.TrimRight(nxrmUrl, "/"), strings.TrimRight(apiBasePath, "/")),
			Description: serverDescription,
		},
	}
	return configuration
}

func (p *SonatypeRepoProvider) createBootstrapClient(nxrmUrl, username, password, apiBasePath string, clusterStabilisationDelayMs int32, transport http.RoundTripper) common.SonatypeDataSourceData {
	configuration := p.apiClientConfiguration(nxrmUrl, apiBasePath)
	configuration.HTTPClient = &http.Client{
		Transport: transport,
	}
	client := sonatyperepo.NewAPIClient(configuration)

	return common.SonatypeDataSourceData{
		// Empty when a bearer token is configured: its transport replaces the Basic header the
		// clients then add from the request context
		Auth:                          sonatyperepo.BasicAuth{UserName: username, Password: password},
		BaseUrl:                       strings.TrimRight(nxrmUrl, "/"),
		Client:                        client,
		ClusterSynchronisationDelayMs: clusterStabilisationDelayMs,
	}
}

func (p *SonatypeRepoProvider) createRealClient(nxrmUrl, apiBasePath string, transport http.RoundTripper, ds *common.SonatypeDataSourceData) {
	// 1. Initialize the custom transport, shared by all client generations, on top of the
	// authenticating transport
	customTransport := &MiddlewareTransport{
		Base:                        transport,
		ClusterStabilisationDelayMs: ds.ClusterSynchronisationDelayMs,
		NodeCount:                   ds.NodeCount,
	}
	httpClient := &http.Client{
		Transport: customTransport,
	}

	// 2. V382 client (used for NXRM < 3.94.0)
	configuration := p.apiClientConfiguration(nxrmUrl, apiBasePath)
	configuration.HTTPClient = httpClient
	ds.Client = sonatyperepo.NewAPIClient(configuration)

	// 3. V395 client (used for NXRM 3.94.0 - 3.96.x)
	configurationV395 := p.apiClientConfigurationV395(nxrmUrl, apiBasePath)
	configurationV395.HTTPClient = httpClient
	clientV395 := sonatyperepoV395.NewAPIClient(configurationV395)

	// 4. V397 client (used for NXRM 3.97.0+, including 3.98.x)
	configurationV397 := p.apiClientConfigurationV397(nxrmUrl, apiBasePath)
	configurationV397.HTTPClient = httpClient
	clientV397 := sonatyperepoV397.NewAPIClient(configurationV397)

	// 5. Resolve domain services to the client generation matching the connected server
	ds.Services = common.NewServices(ds.NxrmVersion, ds.Client, clientV395, clientV397)
}

// createCloudClient is createRealClient for Cloud mode: the domain services use the Sonatype Nexus Repository Cloud
// API client, whatever the version. Requests go through the same transport chain as on-prem, so credentials are
// applied in the same way.
func (p *SonatypeRepoProvider) createCloudClient(nxrmUrl, apiBasePath string, transport http.RoundTripper, ds *common.SonatypeDataSourceData) {
	httpClient := &http.Client{
		Transport: &MiddlewareTransport{
			Base:                        transport,
			ClusterStabilisationDelayMs: ds.ClusterSynchronisationDelayMs,
			NodeCount:                   ds.NodeCount,
		},
	}

	// The V382 client stays available to the resources that still call a client directly
	configuration := p.apiClientConfiguration(nxrmUrl, apiBasePath)
	configuration.HTTPClient = httpClient
	ds.Client = sonatyperepo.NewAPIClient(configuration)

	configurationCloud := p.apiClientConfigurationCloud(nxrmUrl, apiBasePath)
	configurationCloud.HTTPClient = httpClient
	ds.Services = common.NewServicesCloud(sonatyperepoCloud.NewAPIClient(configurationCloud))
}

// MiddlewareTransport wraps an existing RoundTripper to inject custom logic
type MiddlewareTransport struct {
	Base                        http.RoundTripper
	ClusterStabilisationDelayMs int32
	NodeCount                   int32
}

func (t *MiddlewareTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// 1. Send the request and wait for the result
	// The Base transport performs the actual network call. A repository update or delete that
	// Nexus rejects with a transient "Invalid state" error is sent again (see retry_transport.go).
	resp, err := t.roundTripWithRepositoryRetry(req)

	// 2. Implement Cluster Synchronisation Delay if a WRITE call and NODE COUNT > 1 (and API call was not in error)
	if req.Method == http.MethodPost || req.Method == http.MethodPut || req.Method == http.MethodDelete {
		if err == nil {
			if t.NodeCount > 1 {
				tflog.Info(req.Context(), fmt.Sprintf("Performing Cluster Synchronisation Delay of %dms", t.ClusterStabilisationDelayMs))
				time.Sleep(time.Millisecond * time.Duration(t.ClusterStabilisationDelayMs))
				tflog.Debug(req.Context(), "Completed Cluster Synchronisation Delay")
			}
		}
	}

	// 3. Return the response to the caller
	return resp, err
}

func (p *SonatypeRepoProvider) checkVersion(ctx context.Context, ds *common.SonatypeDataSourceData, resp *provider.ConfigureResponse, versionHint *string) {
	ds.CheckWritableAndGetVersion(ctx, &resp.Diagnostics, versionHint)
	tflog.Info(ctx, fmt.Sprintf("Detected Sonatype Nexus Repository to be version %s", ds.NxrmVersion.String()))

	if ds.NxrmVersion.OlderThan(3, 79, 1, 0) {
		resp.Diagnostics.AddWarning(
			`You are running against Sonatype Nexus Repository version older than 3.79.1`,
			`This provide has not been validated against versions older than 3.79.1 - things will probably work fine, but proceed with caution.`,
		)
	}
}

func (p *SonatypeRepoProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		blob_store.NewBlobStoreAcsResource,
		blob_store.NewBlobStoreFileResource,
		blob_store.NewBlobStoreGroupResource,
		blob_store.NewBlobStoreS3Resource,
		blob_store.NewBlobStoreGoogleCloudResource,
		capability.NewCapabilityAuditResource,
		capability.NewCapabilityCoreBaseUrlResource,
		capability.NewCapabilityCoreStorageSettingsResource,
		capability.NewCapabilityCustomS3RegionsResource,
		capability.NewCapabilityDefaultRoleResource,
		capability.NewCapabilityFirewallAuditQuarantineResource,
		capability.NewCapabilityHealthcheckResource,
		capability.NewCapabilityOutreachResource,
		capability.NewCapabilitySecurityRutAuthResource,
		capability.NewCapabilityUiBrandingResource,
		capability.NewCapabilityUiSettingsResource,
		capability.NewCapabilityWebhookGlobalResource,
		capability.NewCapabilityWebhookRepositoryResource,
		content_selector.NewContentSelectorResource,
		privilege.NewApplicationPrivilegeResource,
		privilege.NewRepositoryAdminPrivilegeResource,
		privilege.NewRepositoryContentSelectorPrivilegeResource,
		privilege.NewRepositoryViewPrivilegeResource,
		privilege.NewScriptPrivilegeResource,
		privilege.NewWildcardPrivilegeResource,
		repository.NewRepositoryAlpineHostedResource,
		repository.NewRepositoryAlpineProxyResource,
		repository.NewRepositoryAlpineGroupResource,
		repository.NewRepositoryAnsibleGalaxyHostedResource,
		repository.NewRepositoryAnsibleGalaxyProxyResource,
		repository.NewRepositoryAnsibleGalaxyGroupResource,
		repository.NewRepositoryAptHostedResource,
		repository.NewRepositoryAptProxyResource,
		repository.NewRepositoryCargoGroupResource,
		repository.NewRepositoryCargoHostedResource,
		repository.NewRepositoryCargoProxyResource,
		repository.NewRepositoryConanGroupResource,
		repository.NewRepositoryConanHostedResource,
		repository.NewRepositoryConanProxyResource,
		repository.NewRepositoryCocoaPodsProxyResource,
		repository.NewRepositoryComposerProxyResource,
		repository.NewRepositoryCondaProxyResource,
		repository.NewRepositoryDockerGroupResource,
		repository.NewRepositoryDockerHostedResource,
		repository.NewRepositoryDockerProxyResource,
		repository.NewRepositoryGitLfsHostedResource,
		repository.NewRepositoryGoGroupResource,
		repository.NewRepositoryGoHostedResource,
		repository.NewRepositoryGoProxyResource,
		repository.NewRepositoryHelmGroupResource,
		repository.NewRepositoryHelmHostedResource,
		repository.NewRepositoryHelmProxyResource,
		repository.NewRepositoryHuggingFaceProxyResource,
		repository.NewRepositoryMavenGroupResource,
		repository.NewRepositoryMavenHostedResource,
		repository.NewRepositoryMavenProxyResource,
		// Deprecated Maven resources (old names) - maintained for backward compatibility
		repository.NewRepositoryMavenGroupDeprecated,
		repository.NewRepositoryMavenHostedDeprecated,
		repository.NewRepositoryMavenProxyDeprecated,
		repository.NewRepositoryNpmGroupResource,
		repository.NewRepositoryNpmHostedResource,
		repository.NewRepositoryNpmProxyResource,
		repository.NewRepositoryNugetGroupResource,
		repository.NewRepositoryNugetHostedResource,
		repository.NewRepositoryNugetProxyResource,
		repository.NewRepositoryOciGroupResource,
		repository.NewRepositoryOciHostedResource,
		repository.NewRepositoryOciProxyResource,
		repository.NewRepositoryP2ProxyResource,
		repository.NewRepositoryPubGroupResource,
		repository.NewRepositoryPubHostedResource,
		repository.NewRepositoryPubProxyResource,
		repository.NewRepositoryPyPiGroupResource,
		repository.NewRepositoryPyPiHostedResource,
		repository.NewRepositoryPyPiProxyResource,
		repository.NewRepositoryRGroupResource,
		repository.NewRepositoryRHostedResource,
		repository.NewRepositoryRProxyResource,
		repository.NewRepositoryRawGroupResource,
		repository.NewRepositoryRawHostedResource,
		repository.NewRepositoryRawProxyResource,
		repository.NewRepositoryRubyGemsHostedResource,
		repository.NewRepositoryRubyGemsGroupResource,
		repository.NewRepositoryRubyGemsProxyResource,
		// Deprecated RubyGems resources (old names) - maintained for backward compatibility
		repository.NewRepositoryRubyGemsGroupDeprecated,
		repository.NewRepositoryRubyGemsHostedDeprecated,
		repository.NewRepositoryRubyGemsProxyDeprecated,
		repository.NewRepositorySwiftProxyResource,
		repository.NewRepositorySwiftGroupResource,
		repository.NewRepositoryTerraformGroupResource,
		repository.NewRepositoryTerraformHostedResource,
		repository.NewRepositoryTerraformProxyResource,
		repository.NewRepositoryYumGroupResource,
		repository.NewRepositoryYumHostedResource,
		repository.NewRepositoryYumProxyResource,
		repository.NewCleanupPolicyResource,
		repository.NewRoutingRuleResource,
		role.NewRoleResource,
		system.NewAnonymousAccessSystemResource,
		system.NewSystemConfigProductLicenseResource,
		system.NewSystemConfigHttpResource,
		system.NewSystemConfigLdapResource,
		system.NewSystemConfigMailResource,
		system.NewSystemConfigIqConnectionResource,
		system.NewSecurityRealmsResource,
		system.NewSecurityOAuth2Resource,
		system.NewSecuritySamlResource,
		system.NewSecuritySsrfProtectionResource,
		system.NewSecurityUserTokenResource,
		system.NewSecurityServiceAccountTokenResource,
		system.NewSecuritySslTruststoreResource,
		task.NewTaskBlobstoreCompactResource,
		task.NewTaskLicenseExpirationNotificationResource,
		task.NewTaskMalwareRemediatorResource,
		task.NewTaskRepairRebuildBrowseNodesResource,
		task.NewTaskRepositoryDockerGcResource,
		task.NewTaskRepositoryDockerUploadPurgeResource,
		task.NewTaskRepositoryMavenRemoveSnapshotsResource,
		task.NewTaskRepositoryPurgeUnusedResource,
		user.NewCloudUserRolesResource,
		user.NewUserResource,
	}
}

func (p *SonatypeRepoProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		blob_store.BlobStoresDataSource,
		blob_store.BlobStoreAcsDataSource,
		blob_store.BlobStoreFileDataSource,
		blob_store.BlobStoreGroupDataSource,
		blob_store.BlobStoreS3DataSource,
		capability.CapabilitiesDataSource,
		content_selector.ContentSelectorDataSource,
		content_selector.ContentSelectorsDataSource,
		privilege.PrivilegesDataSource,
		repository.RepositoriesDataSource,
		repository.RoutingRuleDataSource,
		repository.RoutingRulesDataSource,
		role.RolesDataSource,
		system.SecurityUserTokenDataSource,
		task.TaskDataSource,
		task.TasksDataSource,
		user.CloudUserDataSource,
		user.CloudUsersDataSource,
		user.UsersDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &SonatypeRepoProvider{
			version: version,
		}
	}
}
