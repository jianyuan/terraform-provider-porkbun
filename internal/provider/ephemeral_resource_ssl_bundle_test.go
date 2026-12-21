package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/echoprovider"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/jianyuan/terraform-provider-porkbun/internal/acctest"
)

func TestAccSSLBundleEphemeralResource(t *testing.T) {
	t.Parallel()

	rn := "echo.test"

	resource.Test(t, resource.TestCase{
		PreCheck: func() { acctest.PreCheck(t) },
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_10_0),
		},
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"porkbun": testAccProtoV6ProviderFactories["porkbun"],
			"echo":    echoprovider.NewProviderServer(),
		},
		Steps: []resource.TestStep{
			{
				Config: testAccSSLBundleEphemeralResourceConfig(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("data").AtMapKey("domain"), knownvalue.StringExact(acctest.TestDomain)),
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("data").AtMapKey("certificate_chain"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("data").AtMapKey("private_key"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(rn, tfjsonpath.New("data").AtMapKey("public_key"), knownvalue.NotNull()),
				},
			},
		},
	})
}

func testAccSSLBundleEphemeralResourceConfig() string {
	return fmt.Sprintf(`
ephemeral "porkbun_ssl_bundle" "test" {
	domain = "%[1]s"
}

provider "echo" {
	data = ephemeral.porkbun_ssl_bundle.test
}

resource "echo" "test" {}
`, acctest.TestDomain)
}
