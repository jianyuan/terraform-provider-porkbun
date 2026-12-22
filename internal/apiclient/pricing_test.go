package apiclient

import (
	"encoding/json"
	"testing"
)

func TestGetPricingUnmarshal(t *testing.T) {
	t.Parallel()

	var body GetPricingGet200JSONResponseBody
	if err := json.Unmarshal([]byte(`{"status":"SUCCESS","pricing":{
		"net":{"registration":"12.52","coupons":[]},
		"com":{"registration":"11.81","coupons":{"registration":{"code":"SAVE","amount":1}}}
	}}`), &body); err != nil {
		t.Fatal(err)
	}

	net, com := (*body.Pricing)["net"], (*body.Pricing)["com"]
	if net.Registration == nil || *net.Registration != "12.52" || net.Coupons != nil {
		t.Errorf("net decoded wrongly: %+v", net)
	}
	if com.Registration == nil || *com.Registration != "11.81" || com.Coupons == nil || *(*com.Coupons)["registration"].Code != "SAVE" {
		t.Errorf("com decoded wrongly: %+v", com)
	}
}
