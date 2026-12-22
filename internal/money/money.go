// Package money converts exact wallet decimals to game units (millionths).
package money

import (
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

const MaxUnits int64 = 1<<53 - 1

var ErrAmount = errors.New("invalid or unrepresentable amount")
var decimal = regexp.MustCompile(`^(0|[1-9][0-9]*)(\.[0-9]+)?$`)
var quantum = [...]int64{1000000, 100000, 10000, 1000, 100, 10, 1}

// Parse requires the agreed number of decimal places, including trailing zeros.
func Parse(s string, scale int) (int64, error) {
	if scale < 0 || scale > 6 || len(s) > 17 || !decimal.MatchString(s) {
		return 0, ErrAmount
	}
	whole, fraction, _ := strings.Cut(s, ".")
	if len(fraction) != scale {
		return 0, ErrAmount
	}
	minor, err := strconv.ParseInt(whole+fraction, 10, 64)
	if err != nil || minor > MaxUnits/quantum[scale] {
		return 0, ErrAmount
	}
	return minor * quantum[scale], nil
}

func Format(units int64, scale int) (string, error) {
	if scale < 0 || scale > 6 || units < 0 || units > MaxUnits || units%quantum[scale] != 0 {
		return "", ErrAmount
	}
	if scale == 0 {
		return strconv.FormatInt(units/1000000, 10), nil
	}
	return fmt.Sprintf("%d.%0*d", units/1000000, scale, units%1000000/quantum[scale]), nil
}

// Calculate applies mode cost and payout independently to the base bet.
// Intermediates can exceed int64 even when the exact result fits.
func Calculate(base int64, cost string, payoutHundredths uint64, scale int) (debit, win int64, err error) {
	if _, err := Format(base, scale); err != nil || base == 0 || len(cost) > 32 || !decimal.MatchString(cost) {
		return 0, 0, ErrAmount
	}
	factor, ok := new(big.Rat).SetString(cost)
	if !ok || factor.Cmp(big.NewRat(1, 1)) < 0 {
		return 0, 0, ErrAmount
	}
	multiply := func(r *big.Rat) (int64, error) {
		result := new(big.Rat).Mul(big.NewRat(base, 1), r)
		if !result.IsInt() || !result.Num().IsInt64() {
			return 0, ErrAmount
		}
		n := result.Num().Int64()
		_, err := Format(n, scale)
		return n, err
	}
	debit, err = multiply(factor)
	if err != nil {
		return 0, 0, err
	}
	win, err = multiply(new(big.Rat).SetFrac(new(big.Int).SetUint64(payoutHundredths), big.NewInt(100)))
	if err != nil {
		return 0, 0, err
	}
	return debit, win, nil
}
