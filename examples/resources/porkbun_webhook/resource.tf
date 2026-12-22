resource "porkbun_webhook" "example" {
  url    = "https://example.com/porkbun/webhook"
  events = ["domain.registered", "dns.*"]
}

# Change secret_version to rotate the signing secret.
resource "porkbun_webhook" "rotated" {
  url            = "https://example.com/porkbun/rotated"
  secret_version = "2"
}
