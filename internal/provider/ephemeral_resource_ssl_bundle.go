package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jianyuan/terraform-plugin-framework-utils/fwschema"
	"github.com/jianyuan/terraform-provider-porkbun/internal/apiclient"
	"github.com/jianyuan/terraform-provider-porkbun/internal/fwdiag"
)

func NewSSLBundleEphemeralResource() ephemeral.EphemeralResource {
	return &SSLBundleEphemeralResource{}
}

var _ ephemeral.EphemeralResourceWithConfigure = &SSLBundleEphemeralResource{}

type SSLBundleEphemeralResource struct {
	baseEphemeralResource
}

type SSLBundleEphemeralResourceModel struct {
	Domain           types.String `tfsdk:"domain"`
	CertificateChain types.String `tfsdk:"certificate_chain"`
	PrivateKey       types.String `tfsdk:"private_key"`
	PublicKey        types.String `tfsdk:"public_key"`
}

func (r *SSLBundleEphemeralResource) Metadata(ctx context.Context, req ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ssl_bundle"
}

func (r *SSLBundleEphemeralResource) Schema(ctx context.Context, req ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = fwschema.Describe(ctx, schema.Schema{
		MarkdownDescription: "Retrieve the SSL certificate bundle Porkbun issued for a domain. Being ephemeral, the private key is never written to plan or state.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "The domain name to retrieve the SSL bundle for.",
				Required:            true,
			},
			"certificate_chain": schema.StringAttribute{
				MarkdownDescription: "The PEM-encoded certificate chain (certificate and intermediates).",
				Computed:            true,
			},
			"private_key": schema.StringAttribute{
				MarkdownDescription: "The PEM-encoded private key.",
				Computed:            true,
				Sensitive:           true,
			},
			"public_key": schema.StringAttribute{
				MarkdownDescription: "The PEM-encoded public key.",
				Computed:            true,
			},
		},
	}, fwschema.DefaultSteps()...)
}

func (r *SSLBundleEphemeralResource) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	var data SSLBundleEphemeralResourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	httpResp, err := r.client.GetSslRetrieveWithResponse(ctx, data.Domain.ValueString(), nil)
	if err != nil {
		resp.Diagnostics.Append(fwdiag.NewClientReadError(err))
		return
	} else if !apiclient.IsOK(httpResp) {
		resp.Diagnostics.Append(fwdiag.NewClientReadHTTPResponseError(httpResp))
		return
	}

	data.CertificateChain = types.StringPointerValue(httpResp.JSON200.Certificatechain)
	data.PrivateKey = types.StringPointerValue(httpResp.JSON200.Privatekey)
	data.PublicKey = types.StringPointerValue(httpResp.JSON200.Publickey)

	resp.Diagnostics.Append(resp.Result.Set(ctx, &data)...)
}
