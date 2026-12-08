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

package system

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"terraform-provider-sonatyperepo/internal/provider/common"
	"terraform-provider-sonatyperepo/internal/provider/model"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	tfschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/sonatype-nexus-community/terraform-provider-shared/errors"
	"github.com/sonatype-nexus-community/terraform-provider-shared/schema"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_        resource.Resource                = &securitySslTruststoreResource{}
	_        resource.ResourceWithImportState = &securitySslTruststoreResource{}
	_        resource.ResourceWithModifyPlan  = &securitySslTruststoreResource{}
	pemRegex                                  = regexp.MustCompile(`-----END CERTIFICATE-----\r?\n$`)
)

// securitySslTruststoreResource is the resource implementation.
type securitySslTruststoreResource struct {
	common.BaseResource
}

// NewSecuritySslTruststoreResource is a helper function to simplify the provider implementation.
func NewSecuritySslTruststoreResource() resource.Resource {
	return &securitySslTruststoreResource{}
}

// Metadata returns the resource type name.
func (r *securitySslTruststoreResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_security_ssl_truststore"
}

// ModifyPlan fails the plan in Cloud mode, because Sonatype Nexus Repository Cloud does not support this resource.
func (r *securitySslTruststoreResource) ModifyPlan(_ context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	r.FailPlanIfNotSupportedOnCloud("security_ssl_truststore", req, resp)
}

// Schema defines the schema for the resource.
func (r *securitySslTruststoreResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = tfschema.Schema{
		Description: "Manage SSL certificates in the Nexus truststore.",
		Attributes: map[string]tfschema.Attribute{
			"pem": func() tfschema.StringAttribute {
				attr := schema.ResourceRequiredStringWithValidators(
					"PEM-encoded certificate to add to the truststore",
					stringvalidator.RegexMatches(pemRegex, "PEM data not in expected format - only a single newline character at the end is permissible."),
				)
				attr.PlanModifiers = append(attr.PlanModifiers, stringplanmodifier.RequiresReplace())
				return attr
			}(),
			"id":                          schema.ResourceComputedString("Certificate ID"),
			"fingerprint":                 schema.ResourceComputedString("SHA-1 fingerprint of the certificate"),
			"serial_number":               schema.ResourceComputedString("Serial number of the certificate"),
			"subject_common_name":         schema.ResourceComputedString("Subject common name"),
			"subject_organization":        schema.ResourceComputedString("Subject organization"),
			"subject_organizational_unit": schema.ResourceComputedString("Subject organizational unit"),
			"issuer_common_name":          schema.ResourceComputedString("Issuer common name"),
			"issuer_organization":         schema.ResourceComputedString("Issuer organization"),
			"issuer_organizational_unit":  schema.ResourceComputedString("Issuer organizational unit"),
			"issued_on":                   schema.ResourceComputedInt64("Certificate issued on (epoch milliseconds)"),
			"expires_on":                  schema.ResourceComputedInt64("Certificate expires on (epoch milliseconds)"),
			"last_updated":                schema.ResourceLastUpdated(),
		},
	}
}

// ImportState imports the resource into Terraform state.
func (r *securitySslTruststoreResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// Create creates the resource and sets the initial Terraform state.
func (r *securitySslTruststoreResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan model.SecuritySslTruststoreModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting request data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	// Normalize the PEM value to ensure consistent format
	pemValue := plan.Pem.ValueString()
	pemValue = strings.TrimRight(pemValue, "\n") + "\n"
	plan.Pem = types.StringValue(pemValue)

	apiResponse, httpResponse, err := r.Services.Certificates.AddCertificate(r.AuthContext(ctx), pemValue)

	if err != nil {
		if httpResponse.StatusCode == http.StatusForbidden {
			resp.Diagnostics.AddError(
				"Unauthorized",
				"Your user is unauthorized to access this resource or feature.",
			)
		} else {
			errors.HandleAPIError(
				"Error adding certificate to truststore",
				&err,
				httpResponse,
				&resp.Diagnostics,
			)
		}
		return
	}

	plan.MapFromApi(apiResponse)
	plan.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Read refreshes the Terraform state with the latest data.
func (r *securitySslTruststoreResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state model.SecuritySslTruststoreModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting request data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	ctx = r.AuthContext(ctx)

	apiResponse, httpResponse, err := r.Services.Certificates.GetTrustStoreCertificates(ctx)

	if err != nil {
		if httpResponse.StatusCode == http.StatusForbidden {
			resp.Diagnostics.AddError(
				"Unauthorized",
				"Your user is unauthorized to access this resource or feature.",
			)
		} else {
			errors.HandleAPIError(
				"Error reading truststore certificates",
				&err,
				httpResponse,
				&resp.Diagnostics,
			)
		}
		return
	}

	// Find the certificate by ID
	var found bool
	for _, cert := range apiResponse {
		if cert.Id != nil && *cert.Id == state.Id.ValueString() {
			state.MapFromApi(&cert)
			found = true
			break
		}
	}

	if !found {
		// Certificate was deleted outside of Terraform
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *securitySslTruststoreResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan model.SecuritySslTruststoreModel
	var state model.SecuritySslTruststoreModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// PEM is immutable - compare normalized values
	planPem := strings.TrimRight(plan.Pem.ValueString(), "\n") + "\n"
	statePem := strings.TrimRight(state.Pem.ValueString(), "\n") + "\n"

	if planPem != statePem {
		resp.Diagnostics.AddError(
			"PEM Cannot Be Changed",
			"The PEM certificate cannot be updated. Please delete this resource and create a new one with the different certificate.",
		)
		return
	}

	// No actual changes needed, just update last_updated and normalize PEM
	state.Pem = types.StringValue(planPem)
	state.LastUpdated = types.StringValue(time.Now().Format(time.RFC850))
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Delete deletes the resource and removes the Terraform state on success.
func (r *securitySslTruststoreResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state model.SecuritySslTruststoreModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		tflog.Error(ctx, fmt.Sprintf("Getting state data has errors: %v", resp.Diagnostics.Errors()))
		return
	}

	ctx = r.AuthContext(ctx)

	httpResponse, err := r.Services.Certificates.RemoveCertificate(ctx, state.Id.ValueString())

	if err != nil {
		if httpResponse.StatusCode == http.StatusNotFound {
			// Certificate already removed, nothing to do
			return
		}
		if httpResponse.StatusCode == http.StatusForbidden {
			resp.Diagnostics.AddError(
				"Unauthorized",
				"Your user is unauthorized to access this resource or feature.",
			)
		} else {
			errors.HandleAPIError(
				"Error removing certificate from truststore",
				&err,
				httpResponse,
				&resp.Diagnostics,
			)
		}
		return
	}
}
