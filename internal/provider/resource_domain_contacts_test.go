package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/jianyuan/terraform-provider-porkbun/internal/acctest"
)

// Covers the data source too: a separate test would race on the same domain's contacts.
func TestAccDomainContactsResource(t *testing.T) {
	rn := "porkbun_domain_contacts.test"
	dsn := "data.porkbun_domain_contacts.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccDomainContactsResourceConfig("Ada", `state = "New Jersey"`, "us"),
				ExpectError: regexp.MustCompile("two-letter upper-case country code"),
			},
			{
				Config: testAccDomainContactsResourceConfig("Ada", `
		last_name = "Lovelace"
		state     = "New Jersey"`, "US"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("domain"), knownvalue.StringExact(acctest.TestDomain)),
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("registrant").AtMapKey("last_name"), knownvalue.StringExact("Lovelace")),
					statecheck.ExpectKnownValue(dsn, tfjsonpath.New("registrant").AtMapKey("first_name"), knownvalue.StringExact("Ada")),
					statecheck.ExpectKnownValue(dsn, tfjsonpath.New("billing").AtMapKey("state"), knownvalue.StringExact("New Jersey")),
				},
			},
			{
				// Removing optional fields clears them.
				Config: testAccDomainContactsResourceConfig("Grace", "", "US"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(dsn, tfjsonpath.New("registrant").AtMapKey("first_name"), knownvalue.StringExact("Grace")),
					statecheck.ExpectKnownValue(dsn, tfjsonpath.New("registrant").AtMapKey("last_name"), knownvalue.StringExact("")),
					statecheck.ExpectKnownValue(dsn, tfjsonpath.New("registrant").AtMapKey("state"), knownvalue.StringExact("")),
				},
			},
			{
				ResourceName:                         rn,
				ImportState:                          true,
				ImportStateId:                        acctest.TestDomain,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "domain",
			},
		},
	})
}

func testAccDomainContactsResourceConfig(firstName, optional, country string) string {
	return fmt.Sprintf(`
locals {
	contact = {
		first_name         = "%[2]s"
		address1           = "1 Main St"
		city               = "Newark"
		postal_code        = "07102"
		country            = "%[4]s"
		phone              = "9735550100"
		phone_country_code = "1"
		email              = "ada@example.com"
		%[3]s
	}
}

resource "porkbun_domain_contacts" "test" {
	domain     = "%[1]s"
	registrant = local.contact
	admin      = local.contact
	tech       = local.contact
	billing    = local.contact
}

data "porkbun_domain_contacts" "test" {
	domain = porkbun_domain_contacts.test.domain

	depends_on = [porkbun_domain_contacts.test]
}
`, acctest.TestDomain, firstName, optional, country)
}
