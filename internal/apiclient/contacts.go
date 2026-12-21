package apiclient

import (
	"bytes"
	"encoding/json"
)

// UnmarshalJSON accepts the empty array the API returns in place of an object
// when a domain has no contacts.
func (c *DomainGetContacts200JSONResponseBody_Contacts) UnmarshalJSON(data []byte) error {
	type plain DomainGetContacts200JSONResponseBody_Contacts
	*c = DomainGetContacts200JSONResponseBody_Contacts{}
	if bytes.Equal(data, []byte("[]")) {
		return nil
	}
	return json.Unmarshal(data, (*plain)(c))
}
