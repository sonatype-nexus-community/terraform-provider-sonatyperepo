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

package model

import (
	"context"
	"encoding/json"
	"strings"
	"terraform-provider-sonatyperepo/internal/provider/common"

	"github.com/sonatype-nexus-community/terraform-provider-shared/util"

	"github.com/hashicorp/terraform-plugin-framework/types"

	sonatyperepo "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v3"
	sonatyperepoV395 "github.com/sonatype-nexus-community/nexus-repo-api-client-go/v395"
)

type AnonymousAccessModel struct {
	Enabled     types.Bool   `tfsdk:"enabled"`
	RealmName   types.String `tfsdk:"realm_name"`
	UserId      types.String `tfsdk:"user_id"`
	LastUpdated types.String `tfsdk:"last_updated"`
}

// EmailConfigurationModel
// ------------------------------------------
type EmailConfigurationModel struct {
	Enabled                       types.Bool   `tfsdk:"enabled"`
	Host                          types.String `tfsdk:"host"`
	Port                          types.Int64  `tfsdk:"port"`
	Username                      types.String `tfsdk:"username"`
	Password                      types.String `tfsdk:"password"`
	FromAddress                   types.String `tfsdk:"from_address"`
	SubjectPrefix                 types.String `tfsdk:"subject_prefix"`
	StartTLSEnabled               types.Bool   `tfsdk:"start_tls_enabled"`
	StartTLSRequired              types.Bool   `tfsdk:"start_tls_required"`
	SSLOnConnectEnabled           types.Bool   `tfsdk:"ssl_on_connect_enabled"`
	SSLServerIdentityCheckEnabled types.Bool   `tfsdk:"ssl_server_identity_check_enabled"`
	NexusTrustStoreEnabled        types.Bool   `tfsdk:"nexus_trust_store_enabled"`
	LastUpdated                   types.String `tfsdk:"last_updated"`
}

func (m *EmailConfigurationModel) MapFromApi(api *sonatyperepo.ApiEmailConfiguration) {
	m.Enabled = types.BoolPointerValue(api.Enabled)
	m.Host = types.StringPointerValue(api.Host)
	m.Port = types.Int64Value(int64(api.Port))
	if api.Username != nil && *api.Username != "" {
		m.Username = types.StringPointerValue(api.Username)
	}
	// Skip password mapping for security reasons
	m.FromAddress = types.StringPointerValue(api.FromAddress)
	m.SubjectPrefix = types.StringPointerValue(api.SubjectPrefix)
	m.StartTLSEnabled = types.BoolPointerValue(api.StartTlsEnabled)
	m.StartTLSRequired = types.BoolPointerValue(api.StartTlsRequired)
	m.SSLOnConnectEnabled = types.BoolPointerValue(api.SslOnConnectEnabled)
	m.SSLServerIdentityCheckEnabled = types.BoolPointerValue(api.SslServerIdentityCheckEnabled)
	m.NexusTrustStoreEnabled = types.BoolPointerValue(api.NexusTrustStoreEnabled)
}

// IqConnectionModel
// ------------------------------------------
type IqConnectionModel struct {
	Enabled                types.Bool   `tfsdk:"enabled"`
	Url                    types.String `tfsdk:"url"`
	NexusTrustStoreEnabled types.Bool   `tfsdk:"nexus_trust_store_enabled"`
	AuthenticationMethod   types.String `tfsdk:"authentication_method"`
	Username               types.String `tfsdk:"username"`
	Password               types.String `tfsdk:"password"`
	ConnectionTimeout      types.Int32  `tfsdk:"connection_timeout"`
	Properties             types.String `tfsdk:"properties"`
	ShowIQServerLink       types.Bool   `tfsdk:"show_iq_server_link"`
	FailOpenModeEnabled    types.Bool   `tfsdk:"fail_open_mode_enabled"`
	LastUpdated            types.String `tfsdk:"last_updated"`
}

// SecurityRealmsModel
// ------------------------------------------
type SecurityRealmsModel struct {
	Active types.List   `tfsdk:"active"`
	ID     types.String `tfsdk:"id"`
}

// SecuritySamlModel
// ------------------------------------------
type SecuritySamlModel struct {
	IdpMetadata                types.String `tfsdk:"idp_metadata"`
	UsernameAttribute          types.String `tfsdk:"username_attribute"`
	FirstNameAttribute         types.String `tfsdk:"first_name_attribute"`
	LastNameAttribute          types.String `tfsdk:"last_name_attribute"`
	EmailAttribute             types.String `tfsdk:"email_attribute"`
	GroupsAttribute            types.String `tfsdk:"groups_attribute"`
	ValidateResponseSignature  types.Bool   `tfsdk:"validate_response_signature"`
	ValidateAssertionSignature types.Bool   `tfsdk:"validate_assertion_signature"`
	EntityId                   types.String `tfsdk:"entity_id"`
}

func (m *SecuritySamlModel) MapFromApi(api *sonatyperepo.SamlConfigurationXO) {
	if m.EntityId.IsNull() || m.EntityId.IsUnknown() {
		m.EntityId = types.StringNull()
	} else {
		m.EntityId = types.StringPointerValue(api.EntityId)
	}
	m.IdpMetadata = types.StringValue(api.IdpMetadata)
	m.UsernameAttribute = types.StringValue(api.UsernameAttribute)
	m.FirstNameAttribute = types.StringPointerValue(api.FirstNameAttribute)
	m.LastNameAttribute = types.StringPointerValue(api.LastNameAttribute)
	m.EmailAttribute = types.StringPointerValue(api.EmailAttribute)
	m.GroupsAttribute = types.StringPointerValue(api.GroupsAttribute)
	m.ValidateResponseSignature = types.BoolPointerValue(api.ValidateResponseSignature)
	m.ValidateAssertionSignature = types.BoolPointerValue(api.ValidateAssertionSignature)
}

// SecurityOAuth2Model
// ------------------------------------------
type SecurityOAuth2Model struct {
	IdpJwsAlgorithm           types.String `tfsdk:"idp_jws_algorithm"`
	UsernameClaim             types.String `tfsdk:"username_claim"`
	ClientId                  types.String `tfsdk:"client_id"`
	ClientSecret              types.String `tfsdk:"client_secret"`
	IdpAuthorizationUrl       types.String `tfsdk:"idp_authorization_url"`
	IdpTokenUrl               types.String `tfsdk:"idp_token_url"`
	IdpLogoutUrl              types.String `tfsdk:"idp_logout_url"`
	IdpJwksUrl                types.String `tfsdk:"idp_jwks_url"`
	IdpJwks                   types.String `tfsdk:"idp_jwks"`
	FirstNameClaim            types.String `tfsdk:"first_name_claim"`
	LastNameClaim             types.String `tfsdk:"last_name_claim"`
	EmailClaim                types.String `tfsdk:"email_claim"`
	GroupsClaim               types.String `tfsdk:"groups_claim"`
	UseTrustStore             types.Bool   `tfsdk:"use_trust_store"`
	AuthorizationCustomParams types.Map    `tfsdk:"authorization_custom_params"`
	TokenRequestCustomParams  types.Map    `tfsdk:"token_request_custom_params"`
	ExactMatchClaims          types.Map    `tfsdk:"exact_match_claims"`
	LastUpdated               types.String `tfsdk:"last_updated"`
}

// MapFromApi maps API response to model. ClientSecret is deliberately never touched -- the
// API never returns it, so whatever is already in state/plan is left as-is (same convention
// as LdapServerModel.AuthPassword and IqConnectionModel.Password).
func (m *SecurityOAuth2Model) MapFromApi(api *sonatyperepoV395.OAuth2OidcConfigurationXO) {
	m.IdpJwsAlgorithm = types.StringValue(api.IdpJwsAlgorithm)
	m.UsernameClaim = types.StringValue(api.UsernameClaim)
	m.ClientId = types.StringPointerValue(api.ClientId)
	m.IdpAuthorizationUrl = types.StringPointerValue(api.IdpAuthorizationUrl)
	m.IdpTokenUrl = types.StringPointerValue(api.IdpTokenUrl)
	m.IdpLogoutUrl = types.StringPointerValue(api.IdpLogoutUrl)
	m.IdpJwksUrl = types.StringPointerValue(api.IdpJwksUrl)
	m.IdpJwks = types.StringPointerValue(api.IdpJwks)
	m.FirstNameClaim = types.StringPointerValue(api.FirstNameClaim)
	m.LastNameClaim = types.StringPointerValue(api.LastNameClaim)
	m.EmailClaim = types.StringPointerValue(api.EmailClaim)
	m.GroupsClaim = types.StringPointerValue(api.GroupsClaim)
	m.UseTrustStore = types.BoolPointerValue(api.UseTrustStore)
	m.AuthorizationCustomParams = stringMapPtrToMapValue(api.AuthorizationCustomParams)
	m.TokenRequestCustomParams = stringMapPtrToMapValue(api.TokenRequestCustomParams)
	m.ExactMatchClaims = stringMapPtrToMapValue(api.ExactMatchClaims)
}

// MapToApi maps model to API request payload.
func (m *SecurityOAuth2Model) MapToApi(api *sonatyperepoV395.OAuth2OidcConfigurationXO) {
	api.IdpJwsAlgorithm = m.IdpJwsAlgorithm.ValueString()
	api.UsernameClaim = m.UsernameClaim.ValueString()
	api.ClientId = m.ClientId.ValueStringPointer()
	api.ClientSecret = m.ClientSecret.ValueStringPointer()
	api.IdpAuthorizationUrl = m.IdpAuthorizationUrl.ValueStringPointer()
	api.IdpTokenUrl = m.IdpTokenUrl.ValueStringPointer()
	api.IdpLogoutUrl = m.IdpLogoutUrl.ValueStringPointer()
	api.IdpJwksUrl = m.IdpJwksUrl.ValueStringPointer()
	api.IdpJwks = m.IdpJwks.ValueStringPointer()
	api.FirstNameClaim = m.FirstNameClaim.ValueStringPointer()
	api.LastNameClaim = m.LastNameClaim.ValueStringPointer()
	api.EmailClaim = m.EmailClaim.ValueStringPointer()
	api.GroupsClaim = m.GroupsClaim.ValueStringPointer()
	api.UseTrustStore = m.UseTrustStore.ValueBoolPointer()
	api.AuthorizationCustomParams = mapValueToStringMapPtr(m.AuthorizationCustomParams)
	api.TokenRequestCustomParams = mapValueToStringMapPtr(m.TokenRequestCustomParams)
	api.ExactMatchClaims = mapValueToStringMapPtr(m.ExactMatchClaims)
}

// stringMapPtrToMapValue converts an optional API map[string]string into a Terraform Map value.
func stringMapPtrToMapValue(m *map[string]string) types.Map {
	if m == nil {
		return types.MapNull(types.StringType)
	}
	v, _ := types.MapValueFrom(context.Background(), types.StringType, *m)
	return v
}

// mapValueToStringMapPtr converts a Terraform Map value into an optional API map[string]string.
func mapValueToStringMapPtr(m types.Map) *map[string]string {
	if m.IsNull() || m.IsUnknown() {
		return nil
	}
	goMap := make(map[string]string, len(m.Elements()))
	m.ElementsAs(context.Background(), &goMap, false)
	return &goMap
}

func (m *IqConnectionModel) MapFromApi(api *sonatyperepo.IqConnectionXo) {
	m.AuthenticationMethod = types.StringValue(api.AuthenticationType)
	m.Enabled = types.BoolPointerValue(api.Enabled)
	m.NexusTrustStoreEnabled = types.BoolPointerValue(api.UseTrustStoreForUrl)
	m.Url = types.StringPointerValue(api.Url)
	m.Username = types.StringPointerValue(api.Username)
	// Skip password
	m.ConnectionTimeout = types.Int32PointerValue(api.TimeoutSeconds)
	properties := ""
	if api.Properties != nil { // Can be nil during import
		properties = strings.TrimSuffix(*api.Properties, "\n")
	}
	m.Properties = types.StringValue(properties)
	m.ShowIQServerLink = types.BoolPointerValue(api.ShowLink)
	m.FailOpenModeEnabled = types.BoolPointerValue(api.FailOpenModeEnabled)
}

func (m *IqConnectionModel) MapToApi(api *sonatyperepo.IqConnectionXo) {
	api.Enabled = m.Enabled.ValueBoolPointer()
	api.Url = m.Url.ValueStringPointer()
	api.AuthenticationType = m.AuthenticationMethod.ValueString()
	api.Username = m.Username.ValueStringPointer()
	api.Password = m.Password.ValueStringPointer()
	api.TimeoutSeconds = m.ConnectionTimeout.ValueInt32Pointer()
	api.Properties = m.Properties.ValueStringPointer()
	api.ShowLink = m.ShowIQServerLink.ValueBoolPointer()
	api.FailOpenModeEnabled = m.FailOpenModeEnabled.ValueBoolPointer()
	api.UseTrustStoreForUrl = m.NexusTrustStoreEnabled.ValueBoolPointer()
}

// LdapServerModel
// ------------------------------------------
type LdapServerModel struct {
	Id                     types.String `tfsdk:"id"`
	Name                   types.String `tfsdk:"name"`
	Protocol               types.String `tfsdk:"protocol"`
	NexusTrustStoreEnabled types.Bool   `tfsdk:"nexus_trust_store_enabled"`
	Hostname               types.String `tfsdk:"hostname"`
	Port                   types.Int32  `tfsdk:"port"`
	SearchBase             types.String `tfsdk:"search_base"`
	AuthScheme             types.String `tfsdk:"auth_scheme"`
	AuthUsername           types.String `tfsdk:"auth_username"`
	AuthPassword           types.String `tfsdk:"auth_password"`
	AuthRealm              types.String `tfsdk:"auth_realm"`
	ConnectionTimeout      types.Int32  `tfsdk:"connection_timeout"`
	ConnectionRetryDelay   types.Int32  `tfsdk:"connection_retry_delay"`
	MaxConnectionAttempts  types.Int32  `tfsdk:"max_connection_attempts"`
	Order                  types.Int32  `tfsdk:"order"`
	// User Mapping
	UserBaseDn            types.String `tfsdk:"user_base_dn"`
	UserSubtree           types.Bool   `tfsdk:"user_subtree"`
	UserObjectClass       types.String `tfsdk:"user_object_class"`
	UserLdapFilter        types.String `tfsdk:"user_ldap_filter"`
	UserIdAttribute       types.String `tfsdk:"user_id_attribute"`
	UserRealNameAttribute types.String `tfsdk:"user_real_name_attribute"`
	UserEmailAttribute    types.String `tfsdk:"user_email_name_attribute"`
	UserPasswordAttribute types.String `tfsdk:"user_password_attribute"`
	// Group Mapping
	MapLdapGroupsAsRoles  types.Bool   `tfsdk:"map_ldap_groups_to_roles"`
	UserMemberOfAttribute types.String `tfsdk:"user_member_of_attribute"`
	GroupType             types.String `tfsdk:"group_type"`
	GroupBaseDn           types.String `tfsdk:"group_base_dn"`
	GroupSubtree          types.Bool   `tfsdk:"group_subtree"`
	GroupObjectClass      types.String `tfsdk:"group_object_class"`
	GroupIdAttribute      types.String `tfsdk:"group_id_attribute"`
	GroupMemberAttribute  types.String `tfsdk:"group_member_attribute"`
	GroupMemberFormat     types.String `tfsdk:"group_member_format"`
	// Meta for Terraform
	LastUpdated types.String `tfsdk:"last_updated"`
}

func (model *LdapServerModel) FromApiModel(api *sonatyperepo.ReadLdapServerXo) {
	model.Id = types.StringPointerValue(api.Id)
	model.Name = types.StringPointerValue(&api.Name)
	model.Protocol = types.StringPointerValue(&api.Protocol)
	model.Hostname = types.StringPointerValue(&api.Host)
	model.Port = types.Int32PointerValue(&api.Port)
	model.SearchBase = types.StringPointerValue(&api.SearchBase)
	model.AuthScheme = types.StringPointerValue(&api.AuthScheme)
	model.AuthUsername = types.StringPointerValue(api.AuthUsername)
	// model.AuthPassword is write-only - never returned by API, preserve existing value

	// AuthRealm is only sent to NXRM when AuthScheme is DIGEST_MD5 or CRAM_MD5.
	// For other schemes, NXRM returns nil. Preserve the configured value in that case
	// to avoid perpetual drift when user has set auth_realm = "something" for a non-SASL scheme.
	if api.AuthRealm != nil {
		model.AuthRealm = types.StringPointerValue(api.AuthRealm)
	} else if model.AuthScheme.ValueString() != common.AUTH_SCHEME_DIGEST_MD5 && model.AuthScheme.ValueString() != common.AUTH_SCHEME_CRAM_MD5 {
		// AuthRealm is not applicable to this auth scheme - preserve existing configured value
		// (do nothing - keep model.AuthRealm as-is)
	} else {
		// AuthScheme uses AuthRealm but API returned nil - set to null
		model.AuthRealm = types.StringNull()
	}

	model.ConnectionTimeout = types.Int32PointerValue(&api.ConnectionTimeoutSeconds)
	model.ConnectionRetryDelay = types.Int32PointerValue(&api.ConnectionRetryDelaySeconds)
	model.MaxConnectionAttempts = types.Int32PointerValue(&api.MaxIncidentsCount)
	model.Order = types.Int32PointerValue(api.Order)
	model.UserBaseDn = types.StringPointerValue(api.UserBaseDn)
	model.UserSubtree = types.BoolPointerValue(api.UserSubtree)
	model.UserObjectClass = types.StringPointerValue(api.UserObjectClass)
	model.UserLdapFilter = types.StringPointerValue(api.UserLdapFilter)
	model.UserIdAttribute = types.StringPointerValue(api.UserIdAttribute)
	model.UserRealNameAttribute = types.StringPointerValue(api.UserRealNameAttribute)
	model.UserEmailAttribute = types.StringPointerValue(api.UserEmailAddressAttribute)
	model.UserPasswordAttribute = types.StringPointerValue(api.UserPasswordAttribute)
	model.UserMemberOfAttribute = types.StringPointerValue(api.UserMemberOfAttribute)
	model.MapLdapGroupsAsRoles = types.BoolPointerValue(api.LdapGroupsAsRoles)
	model.GroupType = types.StringPointerValue(api.GroupType)
	model.GroupBaseDn = types.StringPointerValue(api.GroupBaseDn)
	model.GroupSubtree = types.BoolPointerValue(api.GroupSubtree)
	model.GroupObjectClass = types.StringPointerValue(api.GroupObjectClass)
	model.GroupIdAttribute = types.StringPointerValue(api.GroupIdAttribute)
	model.GroupMemberAttribute = types.StringPointerValue(api.GroupMemberAttribute)
	model.GroupMemberFormat = types.StringPointerValue(api.GroupMemberFormat)

	// UseTrustStore is only sent when Protocol is LDAPS.
	// For LDAP protocol, NXRM returns nil. Preserve configured value to avoid drift.
	if api.UseTrustStore != nil {
		model.NexusTrustStoreEnabled = types.BoolPointerValue(api.UseTrustStore)
	} else if model.Protocol.ValueString() != common.PROTOCOL_LDAPS {
		// Protocol is LDAP (not LDAPS) - UseTrustStore is not applicable, preserve existing value
		// (do nothing - keep model.NexusTrustStoreEnabled as-is)
	} else {
		// Protocol is LDAPS but API returned nil - set to null
		model.NexusTrustStoreEnabled = types.BoolNull()
	}
}

func (model *LdapServerModel) ToApiCreateModel() *sonatyperepo.CreateLdapServerXo {
	apiModel := sonatyperepo.CreateLdapServerXo{
		Name:                        model.Name.ValueString(),
		Protocol:                    model.Protocol.ValueString(),
		Host:                        model.Hostname.ValueString(),
		Port:                        model.Port.ValueInt32(),
		SearchBase:                  model.SearchBase.ValueString(),
		AuthScheme:                  model.AuthScheme.ValueString(),
		ConnectionTimeoutSeconds:    model.ConnectionTimeout.ValueInt32(),
		ConnectionRetryDelaySeconds: model.ConnectionRetryDelay.ValueInt32(),
		MaxIncidentsCount:           model.MaxConnectionAttempts.ValueInt32(),
		UserBaseDn:                  model.UserBaseDn.ValueStringPointer(),
		UserSubtree:                 model.UserSubtree.ValueBoolPointer(),
		UserObjectClass:             model.UserObjectClass.ValueStringPointer(),
		UserLdapFilter:              model.UserLdapFilter.ValueStringPointer(),
		UserIdAttribute:             model.UserIdAttribute.ValueStringPointer(),
		UserRealNameAttribute:       model.UserRealNameAttribute.ValueStringPointer(),
		UserEmailAddressAttribute:   model.UserEmailAttribute.ValueStringPointer(),
		UserPasswordAttribute:       model.UserPasswordAttribute.ValueStringPointer(),
		UserMemberOfAttribute:       model.UserMemberOfAttribute.ValueStringPointer(),
		LdapGroupsAsRoles:           model.MapLdapGroupsAsRoles.ValueBoolPointer(),
	}
	if apiModel.Protocol == common.PROTOCOL_LDAPS {
		apiModel.UseTrustStore = model.NexusTrustStoreEnabled.ValueBoolPointer()
	}
	if apiModel.AuthScheme != common.AUTH_SCHEME_NONE {
		apiModel.AuthUsername = model.AuthUsername.ValueStringPointer()
		apiModel.AuthPassword = *model.AuthPassword.ValueStringPointer()
	}
	if apiModel.AuthScheme == common.AUTH_SCHEME_DIGEST_MD5 || apiModel.AuthScheme == common.AUTH_SCHEME_CRAM_MD5 {
		apiModel.AuthRealm = model.AuthRealm.ValueStringPointer()
	}
	if model.MapLdapGroupsAsRoles.ValueBool() {
		apiModel.LdapGroupsAsRoles = common.NewTrue()
		apiModel.GroupType = model.GroupType.ValueStringPointer()
		if *apiModel.GroupType == common.LDAP_GROUP_MAPPING_DYNAMIC {
			apiModel.GroupMemberAttribute = model.GroupMemberAttribute.ValueStringPointer()
		}
		if *apiModel.GroupType == common.LDAP_GROUP_MAPPING_STATIC {
			apiModel.GroupBaseDn = model.GroupBaseDn.ValueStringPointer()
			apiModel.GroupSubtree = model.GroupSubtree.ValueBoolPointer()
			apiModel.GroupObjectClass = model.GroupObjectClass.ValueStringPointer()
			apiModel.GroupIdAttribute = model.GroupIdAttribute.ValueStringPointer()
			apiModel.GroupMemberAttribute = model.GroupMemberAttribute.ValueStringPointer()
			apiModel.GroupMemberFormat = model.GroupMemberFormat.ValueStringPointer()
		}
	} else {
		apiModel.LdapGroupsAsRoles = common.NewFalse()
	}

	return &apiModel
}

func (model *LdapServerModel) ToApiUpdateModel() *sonatyperepo.UpdateLdapServerXo {
	creatModel := model.ToApiCreateModel()
	temp, _ := json.Marshal(creatModel)
	var updateModel sonatyperepo.UpdateLdapServerXo
	_ = json.Unmarshal(temp, &updateModel)
	updateModel.Id = model.Id.ValueStringPointer()
	return &updateModel
}

// SecurityUserTokenModel
// ------------------------------------------
type SecurityUserTokenModelDS struct {
	Enabled           types.Bool  `tfsdk:"enabled"`
	ExpirationDays    types.Int32 `tfsdk:"expiration_days"`
	ExpirationEnabled types.Bool  `tfsdk:"expiration_enabled"`
	ProtectContent    types.Bool  `tfsdk:"protect_content"`
}

func (m *SecurityUserTokenModelDS) MapFromApi(api *sonatyperepo.UserTokensApiModel) {
	m.Enabled = types.BoolPointerValue(api.Enabled)
	m.ExpirationDays = types.Int32PointerValue(api.ExpirationDays)
	m.ExpirationEnabled = types.BoolPointerValue(api.ExpirationEnabled)
	m.ProtectContent = types.BoolPointerValue(api.ProtectContent)
}

type SecurityUserTokenModel struct {
	Enabled           types.Bool   `tfsdk:"enabled"`
	ExpirationDays    types.Int32  `tfsdk:"expiration_days"`
	ExpirationEnabled types.Bool   `tfsdk:"expiration_enabled"`
	ProtectContent    types.Bool   `tfsdk:"protect_content"`
	LastUpdated       types.String `tfsdk:"last_updated"`
}

func (m *SecurityUserTokenModel) MapFromApi(api *sonatyperepo.UserTokensApiModel) {
	m.Enabled = types.BoolPointerValue(api.Enabled)
	m.ExpirationDays = types.Int32PointerValue(api.ExpirationDays)
	m.ExpirationEnabled = types.BoolPointerValue(api.ExpirationEnabled)
	m.ProtectContent = types.BoolPointerValue(api.ProtectContent)
}

func (m *SecurityUserTokenModel) MapToApi(api *sonatyperepo.UserTokensApiModel) {
	api.Enabled = m.Enabled.ValueBoolPointer()
	// Set ExpirationDays to default value if not specified, to satisfy API's minimum value requirement
	if !m.ExpirationDays.IsNull() && !m.ExpirationDays.IsUnknown() {
		api.ExpirationDays = m.ExpirationDays.ValueInt32Pointer()
	} else {
		defaultValue := common.SECURITY_USER_TOKEN_DEFAULT_EXPIRATION_DAYS
		api.ExpirationDays = &defaultValue
	}
	api.ExpirationEnabled = m.ExpirationEnabled.ValueBoolPointer()
	api.ProtectContent = m.ProtectContent.ValueBoolPointer()
}

// ProxyAuthSettingsModel
// ------------------------------------------
type ProxyAuthSettingsModel struct {
	Enabled    types.Bool   `tfsdk:"enabled"`
	Username   types.String `tfsdk:"username"`
	Password   types.String `tfsdk:"password"`
	NtlmHost   types.String `tfsdk:"ntlm_host"`
	NtlmDomain types.String `tfsdk:"ntlm_domain"`
}

func (m *ProxyAuthSettingsModel) MapToApi(api *sonatyperepo.AuthSettingsXo) {
	api.Enabled = m.Enabled.ValueBool()
	api.Username = m.Username.ValueString()
	// Only send password if it's not null (user provided it)
	if !m.Password.IsNull() && !m.Password.IsUnknown() {
		api.Password = m.Password.ValueString()
	}
	api.NtlmHost = m.NtlmHost.ValueString()
	api.NtlmDomain = m.NtlmDomain.ValueString()
}

func (m *ProxyAuthSettingsModel) MapFromApi(api *sonatyperepo.AuthSettingsXo) {
	m.Enabled = types.BoolValue(api.Enabled)
	m.Username = types.StringValue(api.Username)
	// Don't update password from API response
	m.NtlmHost = types.StringValue(api.NtlmHost)
	m.NtlmDomain = types.StringValue(api.NtlmDomain)
}

// ProxySettingsModel
// ------------------------------------------
type ProxySettingsModel struct {
	Enabled        types.Bool              `tfsdk:"enabled"`
	Host           types.String            `tfsdk:"host"`
	Port           types.Int32             `tfsdk:"port"`
	Authentication *ProxyAuthSettingsModel `tfsdk:"authentication"`
}

func (m *ProxySettingsModel) MapToApi(api *sonatyperepo.ProxySettingsXo) {
	api.Enabled = m.Enabled.ValueBool()
	api.Host = m.Host.ValueString()
	api.Port = util.Int32ToString(m.Port.ValueInt32())
	if m.Authentication != nil {
		api.AuthInfo = *sonatyperepo.NewAuthSettingsXoWithDefaults()
		m.Authentication.MapToApi(&api.AuthInfo)
	}
}

func (m *ProxySettingsModel) MapFromApi(api *sonatyperepo.ProxySettingsXo) {
	m.Enabled = types.BoolValue(api.Enabled)
	m.Host = types.StringValue(api.Host)
	port, err := util.StringToInt32(api.Port)
	if err != nil {
		port = 0
	}
	m.Port = types.Int32Value(port)
	if m.Authentication == nil {
		m.Authentication = &ProxyAuthSettingsModel{}
	}
	if api.AuthInfo.GetUsername() != "" {
		m.Authentication.MapFromApi(&api.AuthInfo)
	}
}

// HttpConfigurationModel
// ------------------------------------------
type HttpConfigurationModel struct {
	HttpProxy     *ProxySettingsModel `tfsdk:"http_proxy"`
	HttpsProxy    *ProxySettingsModel `tfsdk:"https_proxy"`
	NonProxyHosts []types.String      `tfsdk:"non_proxy_hosts"`
	Retries       types.Int32         `tfsdk:"retries"`
	Timeout       types.Int32         `tfsdk:"timeout"`
	UserAgent     types.String        `tfsdk:"user_agent"`
	LastUpdated   types.String        `tfsdk:"last_updated"`
}

func (m *HttpConfigurationModel) MapToApi(api *sonatyperepo.HttpSettingsXo) {
	httpProxy := sonatyperepo.NewProxySettingsXoWithDefaults()
	m.HttpProxy.MapToApi(httpProxy)
	api.HttpProxy = *sonatyperepo.NewNullableProxySettingsXo(httpProxy)

	httpsProxy := sonatyperepo.NewProxySettingsXoWithDefaults()
	m.HttpsProxy.MapToApi(httpsProxy)
	api.HttpsProxy = *sonatyperepo.NewNullableProxySettingsXo(httpsProxy)

	api.NonProxyHosts = make([]string, 0)
	for _, host := range m.NonProxyHosts {
		api.NonProxyHosts = append(api.NonProxyHosts, host.ValueString())
	}

	api.Retries = m.Retries.ValueInt32()
	api.Timeout = m.Timeout.ValueInt32()
	if m.UserAgent.IsNull() {
		api.UserAgent = *sonatyperepo.NewNullableString(util.StringToPtr(""))
	} else {
		api.UserAgent = *sonatyperepo.NewNullableString(m.UserAgent.ValueStringPointer())
	}
}

func (m *HttpConfigurationModel) MapFromApi(api *sonatyperepo.HttpSettingsXo) {
	if api.HttpProxy.IsSet() && api.HttpProxy.Get() != nil {
		httpProxy := api.HttpProxy.Get()
		if httpProxy.GetHost() != "" && httpProxy.GetPort() != "" {
			if m.HttpProxy == nil {
				m.HttpProxy = &ProxySettingsModel{}
			}
			m.HttpProxy.MapFromApi(api.HttpProxy.Get())
		}
	}
	if api.HttpsProxy.IsSet() && api.HttpsProxy.Get() != nil {
		httpsProxy := api.HttpsProxy.Get()
		if httpsProxy.GetHost() != "" && httpsProxy.GetPort() != "" {
			if m.HttpsProxy == nil {
				m.HttpsProxy = &ProxySettingsModel{}
			}
			m.HttpsProxy.MapFromApi(api.HttpsProxy.Get())
		}
	}
	m.NonProxyHosts = make([]types.String, len(api.NonProxyHosts))
	for i, host := range api.NonProxyHosts {
		m.NonProxyHosts[i] = types.StringValue(host)
	}
	m.Retries = types.Int32Value(api.Retries)
	m.Timeout = types.Int32Value(api.Timeout)

	if api.UserAgent.IsSet() {
		m.UserAgent = types.StringValue(api.GetUserAgent())
	} else {
		m.UserAgent = types.StringValue("")
	}
}
