package bacen_test

import (
	"testing"

	"github.com/shopspring/decimal"

	"github.com/revenutech/exchangeos/pkg/bacen"
)

// Card rates per Decreto 6.306/2007, art. 15-B, as worded by Decreto
// 12.499/2025 (in force since 2025-06-11 under the ADC 96 injunction).
// Source: knowledge corpus cambio-bcb, fontes/regulacao/14-iof-cambio.md
// (table of incisos) and fontes/regulacao/21-cartoes-de-uso-internacional.md.
func TestIOF_Cards_ArtFifteenB(t *testing.T) {
	t.Parallel()
	calc := bacen.NewIOFCalculator()
	cases := []struct {
		opType string
		inciso string
		rate   string
		amount string // on BRL 1,000.00
	}{
		{"CREDIT_CARD", "VII", "0.035", "35.00"},
		{"DEBIT_CARD", "VII", "0.035", "35.00"},
		{"CARD_WITHDRAWAL", "IX", "0.035", "35.00"},
		{"TRAVEL_CARD", "X", "0.035", "35.00"},
		{"CARD_PURCHASE_PUBLIC_ENTITY", "VIII", "0", "0"},
		{"CARD_FOREIGN_ISSUED_INBOUND", "V", "0", "0"},
	}
	for _, tc := range cases {
		t.Run(tc.opType, func(t *testing.T) {
			t.Parallel()
			rate, amt, err := calc.Compute(tc.opType, decimal.NewFromInt(1000))
			if err != nil {
				t.Fatalf("Compute(%s): %v", tc.opType, err)
			}
			if !rate.Equal(dec(tc.rate)) {
				t.Errorf("%s (art. 15-B, %s): rate %s, want %s", tc.opType, tc.inciso, rate, tc.rate)
			}
			if !amt.Equal(dec(tc.amount)) {
				t.Errorf("%s (art. 15-B, %s): amount %s, want %s", tc.opType, tc.inciso, amt, tc.amount)
			}
		})
	}
}

// Code 50001 (debit card purchases) must use the card rate, not the 0.38%
// default: a purchase abroad by debit card is an obligation of the issuer of a
// cross-border arrangement, art. 15-B, VII.
func TestIOF_DebitCardCode_UsesCardRate(t *testing.T) {
	t.Parallel()
	c, ok := bacen.FullByCode("50001")
	if !ok {
		t.Fatal("code 50001 missing from the catalogue")
	}
	if c.IOFOpType != "DEBIT_CARD" {
		t.Fatalf("50001 IOFOpType = %q, want DEBIT_CARD", c.IOFOpType)
	}
	rate, err := bacen.NewIOFCalculator().RateFor(c.IOFOpType)
	if err != nil {
		t.Fatalf("RateFor: %v", err)
	}
	if !rate.Equal(dec("0.035")) {
		t.Errorf("50001 rate %s, want 0.035", rate)
	}
}
