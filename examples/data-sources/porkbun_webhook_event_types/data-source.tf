data "porkbun_webhook_event_types" "example" {}

# Subscribe to every domain event except renewals.
resource "porkbun_webhook" "example" {
  url = "https://example.com/porkbun/webhook"
  events = [
    for event in data.porkbun_webhook_event_types.example.event_types : event
    if startswith(event, "domain.") && event != "domain.renewed"
  ]
}
