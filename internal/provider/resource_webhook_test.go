package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/jianyuan/terraform-provider-porkbun/internal/acctest"
)

func TestAccWebhookResource(t *testing.T) {
	rn := "porkbun_webhook.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "porkbun_webhook" "test" {
	url = "https://example.com/porkbun/webhook"
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("url"), knownvalue.StringExact("https://example.com/porkbun/webhook")),
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("events"), knownvalue.SetExact([]knownvalue.Check{knownvalue.StringExact("*")})),
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("secret"), knownvalue.NotNull()),
				},
			},
			{
				Config: testAccWebhookResourceConfig("https://example.org/hook", false),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("url"), knownvalue.StringExact("https://example.org/hook")),
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("events"), knownvalue.SetExact([]knownvalue.Check{
						knownvalue.StringExact("domain.registered"),
						knownvalue.StringExact("dns.*"),
					})),
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("enabled"), knownvalue.Bool(false)),
				},
			},
			{
				ResourceName:      rn,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccWebhookResource_createDisabled(t *testing.T) {
	rn := "porkbun_webhook.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWebhookResourceConfig("https://example.com/porkbun/webhook", false),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("enabled"), knownvalue.Bool(false)),
				},
			},
		},
	})
}

func TestAccWebhookResource_rotateSecret(t *testing.T) {
	rn := "porkbun_webhook.test"
	secret := tfjsonpath.New("secret")

	config := func(path, secretVersion string) string {
		return fmt.Sprintf(`
resource "porkbun_webhook" "test" {
	url = "https://example.com/%s"
	%s
}
`, path, secretVersion)
	}
	rotates := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectResourceAction(rn, plancheck.ResourceActionUpdate),
			plancheck.ExpectUnknownValue(rn, secret),
		},
	}

	// Each comparer checks consecutive steps, so a step can end one and start the next.
	rotated := statecheck.CompareValue(compare.ValuesDiffer())
	keptFirst := statecheck.CompareValue(compare.ValuesSame())
	keptLast := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("a", ""),
				ConfigStateChecks: []statecheck.StateCheck{
					rotated.AddStateValue(rn, secret),
				},
			},
			{
				// Setting a version for the first time rotates.
				Config:           config("a", `secret_version = "1"`),
				ConfigPlanChecks: rotates,
				ConfigStateChecks: []statecheck.StateCheck{
					rotated.AddStateValue(rn, secret),
					keptFirst.AddStateValue(rn, secret),
				},
			},
			{
				// Other changes keep the secret.
				Config: config("b", `secret_version = "1"`),
				ConfigStateChecks: []statecheck.StateCheck{
					keptFirst.AddStateValue(rn, secret),
				},
			},
			{
				// Rotating alongside another change applies both.
				Config:           config("c", `secret_version = "2"`),
				ConfigPlanChecks: rotates,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("url"), knownvalue.StringExact("https://example.com/c")),
					rotated.AddStateValue(rn, secret),
					keptLast.AddStateValue(rn, secret),
				},
			},
			{
				// Removing the version keeps the secret.
				Config: config("c", ""),
				ConfigStateChecks: []statecheck.StateCheck{
					keptLast.AddStateValue(rn, secret),
				},
			},
		},
	})
}

func testAccWebhookResourceConfig(url string, enabled bool) string {
	return fmt.Sprintf(`
resource "porkbun_webhook" "test" {
	url     = %q
	events  = ["domain.registered", "dns.*"]
	enabled = %t
}
`, url, enabled)
}
