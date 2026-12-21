package provider

import (
	"context"
	"net/http"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jianyuan/terraform-plugin-framework-utils/fwschema"
	"github.com/jianyuan/terraform-provider-porkbun/internal/apiclient"
	"github.com/jianyuan/terraform-provider-porkbun/internal/fwdiag"
)

type DomainContactsResourceModel struct {
	DomainContactsModel
	UseAddressAsEntered types.Bool `tfsdk:"use_address_as_entered"`
}

func NewDomainContactsResource() resource.Resource {
	return &DomainContactsResource{}
}

var _ resource.Resource = &DomainContactsResource{}
var _ resource.ResourceWithConfigure = &DomainContactsResource{}
var _ resource.ResourceWithImportState = &DomainContactsResource{}

type DomainContactsResource struct {
	baseResource
}

func (r *DomainContactsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domain_contacts"
}

func (r *DomainContactsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	required := func(description string, sensitive bool, validators ...validator.String) schema.StringAttribute {
		return schema.StringAttribute{
			MarkdownDescription: description,
			Required:            true,
			Sensitive:           sensitive,
			Validators:          append([]validator.String{stringvalidator.LengthAtLeast(1)}, validators...),
		}
	}
	optional := func(description string, sensitive bool) schema.StringAttribute {
		return schema.StringAttribute{
			MarkdownDescription: description,
			Optional:            true,
			Computed:            true,
			Sensitive:           sensitive,
			Default:             stringdefault.StaticString(""),
		}
	}
	// The API silently rewrites these fields, so anything but the stored form would
	// show up as a permanent diff.
	matches := func(pattern, message string) validator.String {
		return stringvalidator.RegexMatches(regexp.MustCompile(pattern), message)
	}
	contact := func(description string) schema.SingleNestedAttribute {
		return schema.SingleNestedAttribute{
			MarkdownDescription: description,
			Required:            true,
			Attributes: map[string]schema.Attribute{
				"first_name":         required("First name.", true),
				"last_name":          optional("Last name.", true),
				"organization":       optional("Organization.", true),
				"address1":           required("First line of the address.", true),
				"address2":           optional("Second line of the address.", true),
				"address3":           optional("Third line of the address.", true),
				"city":               required("City.", true),
				"state":              optional("State or province. Use the full official name, such as `New Jersey`. Porkbun expands abbreviations like `NJ`, which then show up as a diff on every plan.", false),
				"postal_code":        required("Postal code.", true),
				"country":            required("ISO 3166-1 alpha-2 country code in upper case, such as `GB`.", false, matches(`^[A-Z]{2}$`, "must be a two-letter upper-case country code")),
				"phone":              required("National phone number, digits only.", true, matches(`^[0-9]+$`, "must contain only digits")),
				"phone_country_code": required("Numeric international calling code without the `+`, such as `44`.", false, matches(`^[0-9]+$`, "must contain only digits")),
				"fax":                optional("Fax number.", true),
				"email":              required("Email address in lower case.", true, matches(`^[^A-Z\s]+@[^A-Z\s]+$`, "must be a lower-case email address")),
			},
		}
	}

	resp.Schema = fwschema.Describe(ctx, schema.Schema{
		MarkdownDescription: "Manages the registrant, admin, tech and billing contacts of a domain.\n\n" +
			"Changing the registrant's name, organization or email makes Porkbun send a confirmation or notice email to the new registrant.\n\n" +
			"A domain's contacts cannot be deleted, so `terraform destroy` only drops the resource from state and leaves the contacts as they are.\n\n" +
			"~> Contact details are personal data. They are hidden in Terraform output but stored in plain text in the state file.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "The domain to manage the contacts for.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"registrant": contact("The registrant (owner) contact."),
			"admin":      contact("The administrative contact."),
			"tech":       contact("The technical contact."),
			"billing":    contact("The billing contact."),
			"use_address_as_entered": schema.BoolAttribute{
				MarkdownDescription: "Keep the registrant address exactly as written when Porkbun's address validation suggests a correction. Some TLDs, such as `.uk`, `.us` and `.de`, validate it. When unset or `false`, the apply fails with `ADDRESS_VALIDATION_REQUIRED` and the suggested address.",
				Optional:            true,
			},
		},
	}, fwschema.DefaultSteps()...)
}

// apply sends all four contacts. Create and update are the same call.
func (r *DomainContactsResource) apply(ctx context.Context, data DomainContactsResourceModel) (diags diag.Diagnostics) {
	body := apiclient.DomainUpdateContactsJSONRequestBody{
		Contacts: &apiclient.DomainUpdateContactsJSONBody_Contacts{
			Registrant: data.Registrant.toAPI(),
			Admin:      data.Admin.toAPI(),
			Tech:       data.Tech.toAPI(),
			Billing:    data.Billing.toAPI(),
		},
	}
	if data.UseAddressAsEntered.ValueBool() {
		body.AddressValidationChoice = new(apiclient.DomainUpdateContactsJSONBodyAddressValidationChoice("use_as_entered"))
	}

	httpResp, err := r.client.DomainUpdateContactsWithResponse(ctx, data.Domain.ValueString(), nil, body)
	if err != nil {
		diags.Append(fwdiag.NewClientUpdateError(err))
		return
	} else if !apiclient.IsOK(httpResp) {
		diags.Append(fwdiag.NewClientUpdateHTTPResponseError(httpResp))
		return
	}

	if changed := httpResp.JSON200.RegistrantChanged; changed != nil && *changed {
		diags.AddWarning(
			"Registrant changed",
			"The registrant of "+data.Domain.ValueString()+" changed. Porkbun sent a confirmation or notice email to the new registrant, who may need to act on it.",
		)
	}
	return
}

func (r *DomainContactsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data DomainContactsResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(r.apply(ctx, data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DomainContactsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data DomainContactsResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	httpResp, err := r.client.DomainGetContactsWithResponse(ctx, data.Domain.ValueString())
	if err != nil {
		resp.Diagnostics.Append(fwdiag.NewClientReadError(err))
		return
	} else if httpResp.StatusCode() == http.StatusNotFound ||
		// This endpoint reports an unknown domain as a 400.
		(httpResp.JSON400 != nil && httpResp.JSON400.Code != nil && *httpResp.JSON400.Code == "DOMAIN_NOT_FOUND") {
		resp.State.RemoveResource(ctx)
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

func (r *DomainContactsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data DomainContactsResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(r.apply(ctx, data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DomainContactsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning("Not Supported", "Delete is not supported for this resource. The domain keeps its current contacts.")
}

func (r *DomainContactsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("domain"), req, resp)
}
