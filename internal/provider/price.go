package provider

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

// The API writes prices of 1,000 USD and above with thousands separators.
var usdPattern = regexp.MustCompile(`^([0-9]+|[0-9]{1,3}(,[0-9]{3})+)(\.[0-9]+)?$`)

// usdToCents converts a decimal USD price from the API, such as "2,060.25", to US cents.
func usdToCents(price string) (int64, error) {
	if !usdPattern.MatchString(price) {
		return 0, fmt.Errorf("%q is not a price", price)
	}

	rat, ok := new(big.Rat).SetString(strings.ReplaceAll(price, ",", ""))
	if !ok {
		return 0, fmt.Errorf("%q is not a price", price)
	}
	rat.Mul(rat, big.NewRat(100, 1))

	cents := new(big.Int).Div(rat.Num(), rat.Denom())
	if !cents.IsInt64() {
		return 0, fmt.Errorf("%q is not a price", price)
	}
	return cents.Int64(), nil
}
