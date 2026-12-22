package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jianyuan/terraform-plugin-framework-utils/fwschema"
	"github.com/jianyuan/terraform-provider-porkbun/internal/apiclient"
	"github.com/jianyuan/terraform-provider-porkbun/internal/fwdiag"
)

type PricingDataSourceModel struct {
	Tld              types.String `tfsdk:"tld"`
	RegistrationCost types.Int64  `tfsdk:"registration_cost"`
	RenewalCost      types.Int64  `tfsdk:"renewal_cost"`
	TransferCost     types.Int64  `tfsdk:"transfer_cost"`
}

func (m *PricingDataSourceModel) FromAPI(pricing apiclient.GetPricingGet200JSONResponseBody_Pricing) (diags diag.Diagnostics) {
	cents := func(name string, price *string) types.Int64 {
		if price == nil {
			return types.Int64Null()
		}
		v, err := usdToCents(*price)
		if err != nil {
			diags.AddError("Client error", fmt.Sprintf("Unable to read the %s price: %s", name, err))
		}
		return types.Int64Value(v)
	}

	m.RegistrationCost = cents("registration", pricing.Registration)
	m.RenewalCost = cents("renewal", pricing.Renewal)
	m.TransferCost = cents("transfer", pricing.Transfer)
	return
}

func NewPricingDataSource() datasource.DataSource {
	return &PricingDataSource{}
}

var _ datasource.DataSource = &PricingDataSource{}

type PricingDataSource struct {
	baseDataSource
}

func (d *PricingDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_pricing"
}

func (d *PricingDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = fwschema.Describe(ctx, schema.Schema{
		MarkdownDescription: "Get Porkbun's default prices for a TLD, in US cents.\n\n" +
			"These are list prices for the TLD. A particular domain can cost more if it is a premium name or the registry requires more than one year, and less during a promotion.",
		Attributes: map[string]schema.Attribute{
			"tld": schema.StringAttribute{
				MarkdownDescription: "The TLD to price, such as `com` or `co.uk`.",
				Required:            true,
				Validators: []validator.String{
					// An empty filter returns every TLD.
					stringvalidator.LengthAtLeast(1),
				},
			},
			"registration_cost": schema.Int64Attribute{
				MarkdownDescription: "The price to register a domain, in US cents.",
				Computed:            true,
			},
			"renewal_cost": schema.Int64Attribute{
				MarkdownDescription: "The price to renew a domain, in US cents.",
				Computed:            true,
			},
			"transfer_cost": schema.Int64Attribute{
				MarkdownDescription: "The price to transfer a domain to Porkbun, in US cents.",
				Computed:            true,
			},
		},
	}, fwschema.DefaultSteps()...)
}

func (d *PricingDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data PricingDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	httpResp, err := d.client.GetPricingGetWithResponse(ctx, &apiclient.GetPricingGetParams{
		Tld: data.Tld.ValueStringPointer(),
	})
	if err != nil {
		resp.Diagnostics.Append(fwdiag.NewClientReadError(err))
		return
	} else if !apiclient.IsOK(httpResp) {
		resp.Diagnostics.Append(fwdiag.NewClientReadHTTPResponseError(httpResp))
		return
	} else if httpResp.JSON200.Pricing == nil || len(*httpResp.JSON200.Pricing) != 1 {
		resp.Diagnostics.AddError("Client error", fmt.Sprintf("Unable to read, expected prices for exactly one TLD matching %q", data.Tld.ValueString()))
		return
	}

	// The key can differ from the configured TLD, for example in case or punycode.
	for _, pricing := range *httpResp.JSON200.Pricing {
		resp.Diagnostics.Append(data.FromAPI(pricing)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
