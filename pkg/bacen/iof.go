package bacen

import (
	"errors"
	"fmt"

	"github.com/shopspring/decimal"
)

// IOF-câmbio rates (as fractions) by operation type, per Decreto 6.306/2007:
// art. 15-B as worded by Decreto 12.499/2025 (in force since 2025-06-11 under
// the ADC 96 injunction) and the art. 16 exemptions. See the knowledge corpus
// cambio-bcb, fontes/regulacao/14-iof-cambio.md (table of incisos).
//
// The base is the amount in reais (art. 14) and the rate is the one in force on
// the settlement date (arts. 11 and 15-B, § 3).
const (
	IOFDefault    = "0.0038" // art. 15-B, XXV: other inflows
	IOFOutflow    = "0.0350" // art. 15-B, XXIV: other outflows
	IOFExport     = "0.0000" // art. 15-B, I: export receipts
	IOFImport     = "0.0000" // art. 16, I: exempt, payment of imported goods
	IOFTravelCash = "0.0350" // art. 15-B, XX: purchase of foreign cash

	// IOFLoan is the art. 15-B, XII rate: inflow of an external loan with a
	// minimum average term of up to 364 days. Other loan inflows and outflows
	// are XI (zero). The nature code alone does not tell the term, so the
	// catalogue keeps the loan inflow code (21000) on XII; a caller that knows
	// the term is longer must use LOAN.
	IOFLoan      = "0.0350"
	IOFLoanOther = "0.0000" // art. 15-B, XI

	IOFDividendsJCP             = "0.0000"   // art. 15-B, XIII
	IOFForeignInvestorInflow    = "0.0000"   // art. 15-B, XVI (financial and capital markets)
	IOFForeignInvestorReturn    = "0.0000"   // art. 15-B, XVII
	IOFFDIReturn                = "0.0000"   // art. 15-B, XVII-A (equity interests in Brazil)
	IOFResidentInvestmentAbroad = "0.0110"   // art. 15-B, XXI-A
	IOFInsurance                = IOFOutflow // premium paid abroad: no specific inciso, XXIV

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
		"DEFAULT":     decimal.RequireFromString(IOFDefault),
		"REMESSA":     decimal.RequireFromString(IOFOutflow),
		"EXPORT":      decimal.RequireFromString(IOFExport),
		"IMPORT":      decimal.RequireFromString(IOFImport),
		"TRAVEL_CASH": decimal.RequireFromString(IOFTravelCash),

		"LOAN_SHORT":        decimal.RequireFromString(IOFLoan),
		"LOAN":              decimal.RequireFromString(IOFLoanOther),
		"INSURANCE_FOREIGN": decimal.RequireFromString(IOFInsurance),

		"DIVIDENDS_JCP":              decimal.RequireFromString(IOFDividendsJCP),
		"FOREIGN_INVESTOR_INFLOW":    decimal.RequireFromString(IOFForeignInvestorInflow),
		"FOREIGN_INVESTOR_RETURN":    decimal.RequireFromString(IOFForeignInvestorReturn),
		"FDI_RETURN":                 decimal.RequireFromString(IOFFDIReturn),
		"RESIDENT_INVESTMENT_ABROAD": decimal.RequireFromString(IOFResidentInvestmentAbroad),

		// INVESTMENT is ambiguous (each investment flow has its own inciso) and the
		// catalogue no longer uses it. It is kept for callers of the old name at the
		// residual inflow rate (XXV); prefer the specific types above.
		"INVESTMENT": decimal.RequireFromString(IOFDefault),

		"TRAVEL_CARD":                 decimal.RequireFromString(IOFPrepaidCard),
		"CREDIT_CARD":                 decimal.RequireFromString(IOFCardPurchase),
		"DEBIT_CARD":                  decimal.RequireFromString(IOFCardPurchase),
		"CARD_WITHDRAWAL":             decimal.RequireFromString(IOFCardWithdrawal),
		"CARD_PURCHASE_PUBLIC_ENTITY": decimal.RequireFromString(IOFCardPurchasePublicEntity),
		"CARD_FOREIGN_ISSUED_INBOUND": decimal.RequireFromString(IOFCardForeignIssuedInbound),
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
