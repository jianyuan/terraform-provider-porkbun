package apiclient

import (
	"bytes"
	"encoding/json"
)

// UnmarshalJSON accepts the empty array the API returns in place of an object
// when a TLD has no coupons.
func (p *GetPricingGet200JSONResponseBody_Pricing) UnmarshalJSON(data []byte) error {
	type plain GetPricingGet200JSONResponseBody_Pricing
	*p = GetPricingGet200JSONResponseBody_Pricing{}
	aux := struct {
		*plain
		Coupons json.RawMessage `json:"coupons"`
	}{plain: (*plain)(p)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if len(aux.Coupons) == 0 || bytes.Equal(aux.Coupons, []byte("[]")) {
		return nil
	}
	return json.Unmarshal(aux.Coupons, &p.Coupons)
}
