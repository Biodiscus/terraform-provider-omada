package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/Biodiscus/terraform-provider-omada/internal/omada"
)

const (
	caCertificateTypeName     = "ca"
	clientCertificateTypeName = "client"
)

type certificateAPI interface {
	CreateCertificate(ctx context.Context, certificate omada.Certificate) (string, error)
	GetCertificate(ctx context.Context, id string) (omada.Certificate, error)
	UpdateCertificate(ctx context.Context, id string, certificate omada.Certificate) error
	DeleteCertificate(ctx context.Context, id string) error
}

type certificateResource struct {
	api certificateAPI
}

type certificateModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Type        types.String `tfsdk:"type"`
	Certificate types.String `tfsdk:"certificate"`
	PrivateKey  types.String `tfsdk:"private_key"`
}

func NewCertificateResource() resource.Resource {
	return &certificateResource{}
}

func (r *certificateResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_certificate"
}

func (r *certificateResource) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	response.Schema = schema.Schema{
		Description: "A certificate profile, for example the CA and client certificate of a RadSec RADIUS profile. " +
			"The controller never returns the certificate or the key, so a change made outside OpenTofu is not detected, " +
			"and after an import the next apply uploads the configured certificate again.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{Required: true, Description: "At most 32 characters."},
			"type": schema.StringAttribute{
				Required:      true,
				Description:   "Either \"ca\" or \"client\". Changing it replaces the certificate profile.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"certificate": schema.StringAttribute{Required: true, Description: "The certificate in PEM format."},
			"private_key": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "The private key of a client certificate in PEM format, without a password. Required for type \"client\", not allowed for type \"ca\".",
			},
		},
	}
}

func (r *certificateResource) Configure(_ context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
	if api, isConfigured := configureAPI[certificateAPI](request.ProviderData, &response.Diagnostics); isConfigured {
		r.api = api
	}
}

func (r *certificateResource) ValidateConfig(ctx context.Context, request resource.ValidateConfigRequest, response *resource.ValidateConfigResponse) {
	var config certificateModel
	response.Diagnostics.Append(request.Config.Get(ctx, &config)...)
	if response.Diagnostics.HasError() || config.Type.IsUnknown() {
		return
	}
	certificateFromModel(config, &response.Diagnostics)
}

func (r *certificateResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var plan certificateModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	certificate := certificateFromModel(plan, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	id, err := r.api.CreateCertificate(ctx, certificate)
	if err != nil {
		response.Diagnostics.AddError("Cannot create certificate", err.Error())
		return
	}
	plan.ID = types.StringValue(id)
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *certificateResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var state certificateModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}

	certificate, err := r.api.GetCertificate(ctx, state.ID.ValueString())
	if isNotFound(err) {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("Cannot read certificate", err.Error())
		return
	}
	response.Diagnostics.Append(response.State.Set(ctx, modelFromCertificate(certificate, state))...)
}

func (r *certificateResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var plan, state certificateModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &plan)...)
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	certificate := certificateFromModel(plan, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}

	if err := r.api.UpdateCertificate(ctx, state.ID.ValueString(), certificate); err != nil {
		response.Diagnostics.AddError("Cannot update certificate", err.Error())
		return
	}
	plan.ID = state.ID
	response.Diagnostics.Append(response.State.Set(ctx, plan)...)
}

func (r *certificateResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var state certificateModel
	response.Diagnostics.Append(request.State.Get(ctx, &state)...)
	if response.Diagnostics.HasError() {
		return
	}
	if err := r.api.DeleteCertificate(ctx, state.ID.ValueString()); err != nil {
		response.Diagnostics.AddError("Cannot delete certificate", err.Error())
	}
}

func (r *certificateResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
}

func certificateFromModel(model certificateModel, diagnostics *diag.Diagnostics) omada.Certificate {
	certificate := omada.Certificate{
		Name:           model.Name.ValueString(),
		CertificatePEM: model.Certificate.ValueString(),
		PrivateKeyPEM:  model.PrivateKey.ValueString(),
	}
	hasPrivateKey := !model.PrivateKey.IsNull()

	switch model.Type.ValueString() {
	case caCertificateTypeName:
		certificate.Type = omada.CertificateTypeCA
		if hasPrivateKey {
			diagnostics.AddAttributeError(path.Root("private_key"), "Unexpected private key", `A certificate of type "ca" has no private key.`)
		}
	case clientCertificateTypeName:
		certificate.Type = omada.CertificateTypeClient
		if !hasPrivateKey {
			diagnostics.AddAttributeError(path.Root("private_key"), "Missing private key", `A certificate of type "client" needs a private key.`)
		}
	default:
		diagnostics.AddAttributeError(path.Root("type"), "Invalid type",
			fmt.Sprintf("type must be %q or %q, got %q.", caCertificateTypeName, clientCertificateTypeName, model.Type.ValueString()))
	}
	return certificate
}

// The certificate and the private key come from the earlier state, because the controller never returns them.
func modelFromCertificate(certificate omada.Certificate, knownModel certificateModel) certificateModel {
	return certificateModel{
		ID:          types.StringValue(certificate.ID),
		Name:        types.StringValue(certificate.Name),
		Type:        types.StringValue(certificateTypeName(certificate.Type)),
		Certificate: knownModel.Certificate,
		PrivateKey:  knownModel.PrivateKey,
	}
}

func certificateTypeName(certificateType omada.CertificateType) string {
	if certificateType == omada.CertificateTypeCA {
		return caCertificateTypeName
	}
	return clientCertificateTypeName
}
