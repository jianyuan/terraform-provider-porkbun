package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/jianyuan/terraform-provider-porkbun/internal/apiclient"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

type DomainContactModel struct {
	FirstName        types.String `tfsdk:"first_name"`
	LastName         types.String `tfsdk:"last_name"`
	Organization     types.String `tfsdk:"organization"`
	Address1         types.String `tfsdk:"address1"`
	Address2         types.String `tfsdk:"address2"`
	Address3         types.String `tfsdk:"address3"`
	City             types.String `tfsdk:"city"`
	State            types.String `tfsdk:"state"`
	PostalCode       types.String `tfsdk:"postal_code"`
	Country          types.String `tfsdk:"country"`
	Phone            types.String `tfsdk:"phone"`
	PhoneCountryCode types.String `tfsdk:"phone_country_code"`
	Fax              types.String `tfsdk:"fax"`
	Email            types.String `tfsdk:"email"`
}

func newDomainContactModel(c *apiclient.DomainContact) *DomainContactModel {
	if c == nil {
		return nil
	}

	// Unset fields are "" in both the API and the schema defaults.
	str := func(v *string) types.String {
		if v == nil {
			return types.StringValue("")
		}
		return types.StringValue(*v)
	}

	return &DomainContactModel{
		FirstName:        str(c.FirstName),
		LastName:         str(c.LastName),
		Organization:     str(c.Organization),
		Address1:         str(c.Address1),
		Address2:         str(c.Address2),
		Address3:         str(c.Address3),
		City:             str(c.City),
		State:            str(c.State),
		PostalCode:       str(c.PostalCode),
		Country:          str(c.Country),
		Phone:            str(c.Phone),
		PhoneCountryCode: str(c.PhoneCountryCode),
		Fax:              str(c.Fax),
		Email:            str((*string)(c.Email)),
	}
}

func (m *DomainContactModel) toAPI() *apiclient.DomainContact {
	return &apiclient.DomainContact{
		FirstName:        m.FirstName.ValueStringPointer(),
		LastName:         m.LastName.ValueStringPointer(),
		Organization:     m.Organization.ValueStringPointer(),
		Address1:         m.Address1.ValueStringPointer(),
		Address2:         m.Address2.ValueStringPointer(),
		Address3:         m.Address3.ValueStringPointer(),
		City:             m.City.ValueStringPointer(),
		State:            m.State.ValueStringPointer(),
		PostalCode:       m.PostalCode.ValueStringPointer(),
		Country:          m.Country.ValueStringPointer(),
		Phone:            m.Phone.ValueStringPointer(),
		PhoneCountryCode: m.PhoneCountryCode.ValueStringPointer(),
		Fax:              m.Fax.ValueStringPointer(),
		Email:            (*openapi_types.Email)(m.Email.ValueStringPointer()),
	}
}

type DomainContactsModel struct {
	Domain     types.String        `tfsdk:"domain"`
	Registrant *DomainContactModel `tfsdk:"registrant"`
	Admin      *DomainContactModel `tfsdk:"admin"`
	Tech       *DomainContactModel `tfsdk:"tech"`
	Billing    *DomainContactModel `tfsdk:"billing"`
}

func (m *DomainContactsModel) FromAPI(contacts apiclient.DomainGetContacts200JSONResponseBody_Contacts) {
	m.Registrant = newDomainContactModel(contacts.Registrant)
	m.Admin = newDomainContactModel(contacts.Admin)
	m.Tech = newDomainContactModel(contacts.Tech)
	m.Billing = newDomainContactModel(contacts.Billing)
}
