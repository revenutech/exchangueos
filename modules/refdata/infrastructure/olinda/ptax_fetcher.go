// Package olinda — concrete pricing.PTAXFetcher backed by the BACEN OLINDA REST API.
//
// Reference:
//
//	https://olinda.bcb.gov.br/olinda/servico/PTAX/versao/v1/odata
//
// Endpoint used: CotacaoMoedaPeriodo with moeda='USD'. For a normal business
// day it returns the four surveys of Res. BCB 45, art. 2 (one "Abertura" and
// three "Intermediário" bulletins, at the 10h, 11h, 12h and 13h windows) plus
// the published "Fechamento", which is the mean of the four (art. 4) and shares
// the 13h hour with the last survey. CotacaoDolarPeriodo is NOT usable here: it
// returns only the closing rate, one row per day.
package olinda

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/revenutech/exchangeos/pkg/pricing"
)

// DefaultBaseURL is the public OLINDA endpoint. Override in tests.
const DefaultBaseURL = "https://olinda.bcb.gov.br/olinda/servico/PTAX/versao/v1/odata"

// Fetcher implements pricing.PTAXFetcher.
type Fetcher struct {
	BaseURL string
	Client  *http.Client
}

// New returns a fetcher with sensible defaults (10s timeout).
func New() *Fetcher {
	return &Fetcher{
		BaseURL: DefaultBaseURL,
		Client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// FetchPTAX implements pricing.PTAXFetcher.
func (f *Fetcher) FetchPTAX(ctx context.Context, businessDate time.Time) (pricing.PTAX, error) {
	bd := businessDate.UTC()
	if bd.IsZero() {
		return pricing.PTAX{}, fmt.Errorf("olinda: business_date required")
	}
	day := bd.Format("01-02-2006") // OLINDA uses MM-DD-YYYY

	// CotacaoMoedaPeriodo(moeda='USD',dataInicial='MM-DD-YYYY',dataFinalCotacao='MM-DD-YYYY')?...
	rel := fmt.Sprintf(
		"/CotacaoMoedaPeriodo(moeda=@moeda,dataInicial=@dataInicial,dataFinalCotacao=@dataFinalCotacao)"+
			"?@moeda=%s&@dataInicial=%s&@dataFinalCotacao=%s&$top=20&$format=json",
		url.QueryEscape("'USD'"), url.QueryEscape("'"+day+"'"), url.QueryEscape("'"+day+"'"),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.BaseURL+rel, nil)
	if err != nil {
		return pricing.PTAX{}, fmt.Errorf("olinda: build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := f.Client.Do(req)
	if err != nil {
		return pricing.PTAX{}, fmt.Errorf("olinda: request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return pricing.PTAX{}, fmt.Errorf("olinda: http %d", resp.StatusCode)
	}

	var body struct {
		Value []struct {
			CotacaoCompra   decimal.Decimal `json:"cotacaoCompra"`
			CotacaoVenda    decimal.Decimal `json:"cotacaoVenda"`
			DataHoraCotacao string          `json:"dataHoraCotacao"` // "YYYY-MM-DD HH:MM:SS.SSS"
			TipoBoletim     string          `json:"tipoBoletim"`     // Abertura | Intermediário | Fechamento
		} `json:"value"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return pricing.PTAX{}, fmt.Errorf("olinda: decode: %w", err)
	}

	return buildPTAX(bd, body.Value)
}

// buildPTAX maps OLINDA rows into a PTAX struct, one survey per window.
//
// The closing row ("Fechamento"; older payloads say "Fechamento PTAX") is the
// published result, not a survey, so it is skipped. The remaining rows must be
// exactly the four surveys of a normal day, one per window hour 10/11/12/13
// (Res. BCB 45, art. 2, I and II). On differentiated-hours days the BCB sets a
// different number of surveys by communiqué (art. 2, § 1); pricing.PTAX holds
// four windows only, so those days are rejected here instead of being filled
// with the closing rate.
func buildPTAX(businessDate time.Time, rows []struct {
	CotacaoCompra   decimal.Decimal `json:"cotacaoCompra"`
	CotacaoVenda    decimal.Decimal `json:"cotacaoVenda"`
	DataHoraCotacao string          `json:"dataHoraCotacao"`
	TipoBoletim     string          `json:"tipoBoletim"`
}) (pricing.PTAX, error) {
	wantHours := [4]int{10, 11, 12, 13}
	got := [4]*pricing.PTAXWindow{}

	surveys := 0
	for _, r := range rows {
		ts, err := parseOlindaTS(r.DataHoraCotacao)
		if err != nil {
			return pricing.PTAX{}, fmt.Errorf("olinda: parse ts %q: %w", r.DataHoraCotacao, err)
		}
		if isClosingRow(r.TipoBoletim) {
			continue
		}
		surveys++
		idx := -1
		for i, h := range wantHours {
			if ts.Hour() == h {
				idx = i
			}
		}
		if idx < 0 {
			return pricing.PTAX{}, fmt.Errorf("olinda: unexpected survey hour=%d (%q)", ts.Hour(), r.DataHoraCotacao)
		}
		if got[idx] != nil {
			return pricing.PTAX{}, fmt.Errorf("olinda: duplicate survey hour=%d", wantHours[idx])
		}
		got[idx] = &pricing.PTAXWindow{
			Hour: wantHours[idx],
			Bid:  r.CotacaoCompra,
			Ask:  r.CotacaoVenda,
		}
	}
	if surveys != len(wantHours) {
		return pricing.PTAX{}, fmt.Errorf(
			"olinda: got %d surveys on %s, want 4 (differentiated-hours day? Res. BCB 45, art. 2, § 1)",
			surveys, businessDate.Format("2006-01-02"))
	}

	var windows [4]pricing.PTAXWindow
	for i, w := range got {
		if w == nil {
			return pricing.PTAX{}, fmt.Errorf("olinda: missing window hour=%d", wantHours[i])
		}
		windows[i] = *w
	}
	return pricing.PTAX{
		Date:    time.Date(businessDate.Year(), businessDate.Month(), businessDate.Day(), 0, 0, 0, 0, time.UTC),
		Windows: windows,
	}, nil
}

// isClosingRow reports whether a bulletin is the published closing PTAX rather
// than one of the surveys. CotacaoDolarPeriodo rows carry no tipoBoletim at all
// and are closing rates too.
func isClosingRow(tipoBoletim string) bool {
	t := strings.TrimSpace(tipoBoletim)
	return t == "" || strings.HasPrefix(t, "Fechamento")
}

// parseOlindaTS accepts OLINDA's "YYYY-MM-DD HH:MM:SS(.fff)?" format.
func parseOlindaTS(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{
		"2006-01-02 15:04:05.000",
		"2006-01-02 15:04:05",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported timestamp layout: %q", s)
}
