package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/jianyuan/terraform-plugin-framework-utils/fwschema"
	"github.com/jianyuan/terraform-provider-porkbun/internal/apiclient"
	"github.com/jianyuan/terraform-provider-porkbun/internal/fwdiag"
)

func NewDomainContactsDataSource() datasource.DataSource {
	return &DomainContactsDataSource{}
}

var _ datasource.DataSource = &DomainContactsDataSource{}

type DomainContactsDataSource struct {
	baseDataSource
}

func (d *DomainContactsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domain_contacts"
}

func (d *DomainContactsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	field := func(description string, sensitive bool) schema.StringAttribute {
		return schema.StringAttribute{MarkdownDescription: description, Computed: true, Sensitive: sensitive}
	}
	contact := func(description string) schema.SingleNestedAttribute {
		return schema.SingleNestedAttribute{
			MarkdownDescription: description + " Null if the domain has none.",
			Computed:            true,
			Attributes: map[string]schema.Attribute{
				"first_name":         field("First name.", true),
				"last_name":          field("Last name.", true),
				"organization":       field("Organization.", true),
				"address1":           field("First line of the address.", true),
				"address2":           field("Second line of the address.", true),
				"address3":           field("Third line of the address.", true),
				"city":               field("City.", true),
				"state":              field("State or province.", false),
				"postal_code":        field("Postal code.", true),
				"country":            field("ISO 3166-1 alpha-2 country code.", false),
				"phone":              field("National phone number, digits only.", true),
				"phone_country_code": field("Numeric international calling code.", false),
				"fax":                field("Fax number.", true),
				"email":              field("Email address.", true),
			},
		}
	}

	resp.Schema = fwschema.Describe(ctx, schema.Schema{
		MarkdownDescription: "Get the registrant, admin, tech and billing contacts of a domain.\n\n" +
			"~> Contact details are personal data. They are hidden in Terraform output but stored in plain text in the state file.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "The domain name to retrieve the contacts for.",
				Required:            true,
			},
			"registrant": contact("The registrant (owner) contact."),
			"admin":      contact("The administrative contact."),
			"tech":       contact("The technical contact."),
			"billing":    contact("The billing contact."),
		},
	}, fwschema.DefaultSteps()...)
}

func (d *DomainContactsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DomainContactsModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	httpResp, err := d.client.DomainGetContactsWithResponse(ctx, data.Domain.ValueString())
	if err != nil {
		resp.Diagnostics.Append(fwdiag.NewClientReadError(err))
		return
	} else if !apiclient.IsOK(httpResp) {
		resp.Diagnostics.Append(fwdiag.NewClientReadHTTPResponseError(httpResp))
		return
	} else if httpResp.JSON200.Contacts == nil {
		resp.Diagnostics.AddError("Client error", "Unable to read, got no contacts")
		return
	}

	data.FromAPI(*httpResp.JSON200.Contacts)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
