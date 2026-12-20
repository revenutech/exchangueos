package bacen_test

import (
	"testing"

	"github.com/revenutech/exchangeos/pkg/bacen"
)

// Non-card IOF-câmbio rates per Decreto 6.306/2007: art. 15-B as worded by
// Decreto 12.499/2025 (in force since 2025-06-11 under the ADC 96 injunction)
// and the art. 16 exemptions. Source: knowledge corpus cambio-bcb,
// fontes/regulacao/14-iof-cambio.md and fontes/paginas/decreto-6306-2007-iof.md.
func TestIOF_Rates_ArtFifteenB(t *testing.T) {
	t.Parallel()
	calc := bacen.NewIOFCalculator()
	cases := []struct {
		opType string
		basis  string
		rate   string
	}{
		{"DEFAULT", "15-B, XXV (other inflows)", "0.0038"},
		{"REMESSA", "15-B, XXIV (other outflows)", "0.035"},
		{"EXPORT", "15-B, I", "0"},
		{"IMPORT", "art. 16, I (exempt: payment of imported goods)", "0"},
		{"TRAVEL_CASH", "15-B, XX (cash purchase)", "0.035"},
		{"LOAN_SHORT", "15-B, XII (loan inflow, average term up to 364 days)", "0.035"},
		{"LOAN", "15-B, XI (other loan inflows and outflows)", "0"},
		{"DIVIDENDS_JCP", "15-B, XIII", "0"},
		{"FOREIGN_INVESTOR_INFLOW", "15-B, XVI", "0"},
		{"FOREIGN_INVESTOR_RETURN", "15-B, XVII", "0"},
		{"FDI_RETURN", "15-B, XVII-A", "0"},
		{"RESIDENT_INVESTMENT_ABROAD", "15-B, XXI-A", "0.011"},
		{"INSURANCE_FOREIGN", "15-B, XXIV (premium paid abroad)", "0.035"},
	}
	for _, tc := range cases {
		t.Run(tc.opType, func(t *testing.T) {
			t.Parallel()
			rate, err := calc.RateFor(tc.opType)
			if err != nil {
				t.Fatalf("RateFor(%s): %v", tc.opType, err)
			}
			if !rate.Equal(dec(tc.rate)) {
				t.Errorf("%s (%s): rate %s, want %s", tc.opType, tc.basis, rate, tc.rate)
			}
		})
	}
}

// Each catalogue code resolves to the art. 15-B / art. 16 rate of the
// operation it names.
func TestIOF_CatalogueCodes_Rates(t *testing.T) {
	t.Parallel()
	calc := bacen.NewIOFCalculator()
	want := map[string]string{
		// outflows with no specific inciso: XXIV
		"15000": "0.035", "15001": "0.035", "15100": "0.035", "15300": "0.035",
		"15400": "0.035", "15500": "0.035", "30000": "0.035", "30002": "0.035",
		"30003": "0.035", "30100": "0.035", "30200": "0.035", "30300": "0.035",
		"60100": "0.035", "60200": "0.035", "60201": "0.035", "90001": "0.035",
		"15200": "0.035",
		// inflows with no specific inciso: XXV
		"30001": "0.0038", "40002": "0.0038", "60000": "0.0038", "90000": "0.0038",
		"15201": "0.0038", "20000": "0.0038", "22001": "0.0038",
		// specific incisos and exemptions
		"10000": "0", "10101": "0", // I
		"10200": "0", "10201": "0", // art. 16, I
		"40001": "0.035",                                       // XX
		"21000": "0.035",                                       // XII (see LOAN_SHORT note in iof.go)
		"21001": "0", "21002": "0", "21100": "0", "21200": "0", // XI
		"20002": "0",     // XIII
		"20100": "0",     // XVI
		"20101": "0",     // XVII
		"20001": "0",     // XVII-A
		"22000": "0.011", // XXI-A
	}
	for code, rate := range want {
		c, ok := bacen.FullByCode(code)
		if !ok {
			t.Errorf("code %s missing from the catalogue", code)
			continue
		}
		got, err := calc.RateFor(c.IOFOpType)
		if err != nil {
			t.Errorf("code %s: RateFor(%s): %v", code, c.IOFOpType, err)
			continue
		}
		if !got.Equal(dec(rate)) {
			t.Errorf("code %s (%s, %s): rate %s, want %s", code, c.DescriptionPT, c.IOFOpType, got, rate)
		}
	}
}

// DEFAULT is the residual INFLOW rate (XXV). No outflow code may fall back to
// it, or the 3.5% of XXIV is silently under-collected.
func TestIOF_NoOutflowCodeUsesInflowResidual(t *testing.T) {
	t.Parallel()
	for code, c := range bacen.AllNatureCodes {
		if c.Direction == "REMESSA" && c.IOFOpType == "DEFAULT" {
			t.Errorf("code %s (%s) is an outflow mapped to DEFAULT (XXV, inflows)", code, c.DescriptionPT)
		}
	}
}
