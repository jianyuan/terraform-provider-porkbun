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

func TestAccPricingDataSource(t *testing.T) {
	rn := "data.porkbun_pricing.test"

	config := func(tld string) string {
		return fmt.Sprintf(`
data "porkbun_pricing" "test" {
	tld = %q
}
`, tld)
	}
	atLeast := func(minimum int64) knownvalue.Check {
		return knownvalue.Int64Func(func(v int64) error {
			if v < minimum {
				return fmt.Errorf("got %d cents, want at least %d", v, minimum)
			}
			return nil
		})
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("com"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("tld"), knownvalue.StringExact("com")),
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("registration_cost"), atLeast(100)),
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("renewal_cost"), atLeast(100)),
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("transfer_cost"), atLeast(0)),
				},
			},
			{
				// Priced above 1,000 USD, so the API adds a thousands separator.
				Config: config("cars"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("renewal_cost"), atLeast(100000)),
				},
			},
			{
				Config:      config("notarealtld"),
				ExpectError: regexp.MustCompile("INVALID_TLD"),
			},
		},
	})
}
