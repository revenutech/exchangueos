package bacen

import (
	"errors"
	"fmt"

	"github.com/shopspring/decimal"
)

// IOF-câmbio rates (as fractions) by operation type.
//
// Card rates follow Decreto 6.306/2007, art. 15-B, as worded by Decreto
// 12.499/2025 (in force since 2025-06-11 under the ADC 96 injunction); see the
// knowledge corpus cambio-bcb, fontes/regulacao/14-iof-cambio.md:
//
//	0.0350  VII   purchases abroad through a cross-border arrangement (credit or debit card)
//	0.0000  VIII  the same, when the user is the Union, a state, a municipality, the DF or their foundations and autarchies
//	0.0350  IX    withdrawals abroad through a cross-border arrangement
//	0.0350  X     prepaid international card loads and traveller's cheques
//	0.0000  V     inflows covering spending in Brazil with a card issued abroad
//
// The non-card rates below were NOT reviewed against Decreto 12.499 in this
// change. The corpus gives different values for several of them (e.g. cash
// purchase, inciso XX, 3.5%; outflows not covered elsewhere, inciso XXIV,
// 3.5%; external loans, inciso XII, 3.5%); fixing them is a separate change.
const (
	IOFExport     = "0.0000"
	IOFDefault    = "0.0038"
	IOFTravelCash = "0.0110"
	IOFLoan       = "0.0638"
	IOFInsurance  = "0.0625"

	IOFCardPurchase             = "0.0350" // art. 15-B, VII
	IOFCardPurchasePublicEntity = "0.0000" // art. 15-B, VIII
	IOFCardWithdrawal           = "0.0350" // art. 15-B, IX
	IOFPrepaidCard              = "0.0350" // art. 15-B, X
	IOFCardForeignIssuedInbound = "0.0000" // art. 15-B, V

	// IOFCreditCard is kept for callers of the old name; it is the art. 15-B, VII rate.
	IOFCreditCard = IOFCardPurchase
)

// ErrUnknown signals that no rule matched.
var ErrUnknown = errors.New("bacen: unknown")

// IOFCalculator computes IOF for an FX operation.
type IOFCalculator struct {
	rates map[string]decimal.Decimal
}

// NewIOFCalculator returns a calculator seeded with the canonical rate map.
// Override / extend via `extra`.
func NewIOFCalculator(extra ...map[string]decimal.Decimal) *IOFCalculator {
	rates := map[string]decimal.Decimal{
		"EXPORT":          decimal.RequireFromString(IOFExport),
		"DEFAULT":         decimal.RequireFromString(IOFDefault),
		"REMESSA":         decimal.RequireFromString(IOFDefault),
		"IMPORT":          decimal.RequireFromString(IOFDefault),
		"TRAVEL_CASH":     decimal.RequireFromString(IOFTravelCash),
		"TRAVEL_CARD":     decimal.RequireFromString(IOFPrepaidCard),
		"CREDIT_CARD":     decimal.RequireFromString(IOFCardPurchase),
		"DEBIT_CARD":      decimal.RequireFromString(IOFCardPurchase),
		"CARD_WITHDRAWAL": decimal.RequireFromString(IOFCardWithdrawal),

		"CARD_PURCHASE_PUBLIC_ENTITY": decimal.RequireFromString(IOFCardPurchasePublicEntity),
		"CARD_FOREIGN_ISSUED_INBOUND": decimal.RequireFromString(IOFCardForeignIssuedInbound),
		"LOAN_SHORT":                  decimal.RequireFromString(IOFLoan),
		"INSURANCE_FOREIGN":           decimal.RequireFromString(IOFInsurance),
		"INVESTMENT":                  decimal.RequireFromString(IOFDefault),
	}
	for _, m := range extra {
		for k, v := range m {
			rates[k] = v
		}
	}
	return &IOFCalculator{rates: rates}
}

// RateFor returns the IOF rate for the operation type. Returns ErrUnknown on miss.
func (c *IOFCalculator) RateFor(opType string) (decimal.Decimal, error) {
	r, ok := c.rates[opType]
	if !ok {
		return decimal.Zero, fmt.Errorf("%w: operation type %q", ErrUnknown, opType)
	}
	return r, nil
}

// Compute returns the IOF amount = notional × rate, rounded with banker's
// rounding to 2 decimals (tax money precision).
func (c *IOFCalculator) Compute(opType string, notional decimal.Decimal) (rate decimal.Decimal, amount decimal.Decimal, err error) {
	if !notional.IsPositive() {
		return decimal.Zero, decimal.Zero, fmt.Errorf("bacen: notional must be > 0")
	}
	r, err := c.RateFor(opType)
	if err != nil {
		return decimal.Zero, decimal.Zero, err
	}
	return r, notional.Mul(r).RoundBank(2), nil
}
