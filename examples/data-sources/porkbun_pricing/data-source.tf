data "porkbun_pricing" "example" {
  tld = "com"
}

# Costs are in US cents.
output "com_renewal_usd" {
  value = data.porkbun_pricing.example.renewal_cost / 100
}
