package wallet

import (
	"testing"

	"github.com/TsadaLabs/rgs/internal/signing"
)

func TestReceiptAndDestination(t *testing.T) {
	for _, s := range []string{
		`{"status":"applied","status":"rejected"}`,
		`{"balance":"0.00","Balance":"1.00"}`,
		`{"balance":1.0}`, `{"balance":"100.00"}{}`,
	} {
		if decodeReceipt([]byte(s), new(Receipt)) {
			t.Fatal("ambiguous response")
		}
	}
	for _, s := range []string{"http://test.invalid/v1/wallet", "https://test.invalid/v1/wallet?next=1", "https://test.invalid/other"} {
		if _, err := New(s, nil, "", signing.Profile{}); err == nil {
			t.Fatal("invalid destination")
		}
	}
}
