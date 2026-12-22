package provider

import "testing"

func TestUsdToCents(t *testing.T) {
	t.Parallel()

	for price, want := range map[string]int64{
		"0.00":         0,
		"11.81":        1181,
		"5":            500,
		"1000.5":       100050,
		"2,060.25":     206025,
		"1,234,567.89": 123456789,
	} {
		if got, err := usdToCents(price); err != nil || got != want {
			t.Errorf("usdToCents(%q) = %d, %v; want %d", price, got, err, want)
		}
	}

	for _, price := range []string{"", "free", "-1.00", "1/2", "1e3", "2,06.25", ",100", "1.234,56", "99999999999999999999"} {
		if got, err := usdToCents(price); err == nil {
			t.Errorf("usdToCents(%q) = %d, want an error", price, got)
		}
	}
}
