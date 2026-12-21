locals {
  contact = {
    first_name         = "Ada"
    last_name          = "Lovelace"
    address1           = "1 Countess Rd"
    city               = "London"
    postal_code        = "NW5 1AA"
    country            = "GB"
    phone              = "2071234567"
    phone_country_code = "44"
    email              = "ada@example.com"
  }
}

resource "porkbun_domain_contacts" "example" {
  domain = "jiancodes.com"

  registrant = local.contact
  admin      = local.contact
  tech       = local.contact
  billing    = local.contact
}
