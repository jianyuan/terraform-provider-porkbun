package apiclient

import (
	"encoding/json"
	"testing"
)

func TestDomainGetContactsUnmarshal(t *testing.T) {
	t.Parallel()

	var empty DomainGetContacts200JSONResponseBody
	if err := json.Unmarshal([]byte(`{"status":"SUCCESS","contacts":[]}`), &empty); err != nil {
		t.Fatal(err)
	}
	if empty.Contacts == nil || empty.Contacts.Registrant != nil {
		t.Fatalf("want empty contacts, got %+v", empty.Contacts)
	}

	var full DomainGetContacts200JSONResponseBody
	if err := json.Unmarshal([]byte(`{"status":"SUCCESS","contacts":{"registrant":{"firstName":"Ada"}}}`), &full); err != nil {
		t.Fatal(err)
	}
	if full.Contacts.Registrant == nil || *full.Contacts.Registrant.FirstName != "Ada" {
		t.Fatalf("registrant not decoded: %+v", full.Contacts)
	}
}
