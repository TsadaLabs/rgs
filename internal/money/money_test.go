package money

import "testing"

func TestWalletUnits(t *testing.T) {
	for s, tc := range map[string]struct {
		scale int
		units int64
	}{
		"10": {0, 10000000}, "0.01": {2, 10000}, "0.00": {2, 0}, "0.000001": {6, 1}, "9007199254.740991": {6, MaxUnits},
	} {
		n, err := Parse(s, tc.scale)
		back, e := Format(n, tc.scale)
		if err != nil || e != nil || n != tc.units || back != s {
			t.Fatal(s, n, back)
		}
	}
	for _, s := range []string{"-1.00", "0.1", "1e2", "0.001", "1.", "+1.00", "00.00", "9007199254.75", " 0.00"} {
		if _, err := Parse(s, 2); err == nil {
			t.Fatal(s)
		}
	}
	if _, err := Parse("9007199254.740992", 6); err == nil {
		t.Fatal("JS overflow")
	}
	for _, scale := range []int{-1, 7} {
		if _, err := Format(0, scale); err == nil {
			t.Fatal(scale)
		}
	}
}

func TestCalculate(t *testing.T) {
	for _, tc := range []struct {
		base       int64
		cost       string
		payout     uint64
		scale      int
		debit, win int64
	}{
		{1000000, "5", 750, 2, 5000000, 7500000},
		{1000000, "1.25", 0, 2, 1250000, 0},
		{MaxUnits, "1", 100, 6, MaxUnits, MaxUnits},
		{1, "1.1", 100, 6, 0, 0}, {10000, "1", 25, 2, 0, 0},
		{MaxUnits, "2", 0, 6, 0, 0}, {MaxUnits, "1", ^uint64(0), 6, 0, 0},
		{-1, "1", 100, 6, 0, 0}, {0, "1", 1, 2, 0, 0}, {1, "0.5", 1, 6, 0, 0}, {1, "1/1", 1, 6, 0, 0},
	} {
		d, w, err := Calculate(tc.base, tc.cost, tc.payout, tc.scale)
		if (err != nil) != (tc.debit == 0) || d != tc.debit || w != tc.win {
			t.Fatal(tc, d, w, err)
		}
	}
}
