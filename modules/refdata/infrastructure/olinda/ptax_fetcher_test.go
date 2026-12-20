package olinda_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/revenutech/exchangeos/modules/refdata/infrastructure/olinda"
)

// realResponse20261218 is the verbatim CotacaoMoedaPeriodo(moeda='USD') answer
// for 2026-12-18, collected from olinda.bcb.gov.br on 2026-12-20 and kept in the
// knowledge corpus (cambio-bcb, fontes/paginas/bcb-olinda-ptax-usd-20261218.md).
// Four surveys (Abertura + 3 Intermediário) plus the published "Fechamento",
// which shares the 13h hour with the last survey. Published PTAX: compra
// 5.68010, venda 5.68070 = the means of the four surveys (Res. BCB 45, art. 4).
const realResponse20261218 = `{"@odata.context":"https://was-p.bcnet.bcb.gov.br/olinda/servico/PTAX/versao/v1/odata$metadata#_CotacaoMoedaPeriodo","value":[` +
	`{"paridadeCompra":1.00000,"paridadeVenda":1.00000,"cotacaoCompra":5.67870,"cotacaoVenda":5.67930,"dataHoraCotacao":"2026-12-18 10:07:14.446275","tipoBoletim":"Abertura"},` +
	`{"paridadeCompra":1.00000,"paridadeVenda":1.00000,"cotacaoCompra":5.67890,"cotacaoVenda":5.67950,"dataHoraCotacao":"2026-12-18 11:08:14.141668","tipoBoletim":"Intermediário"},` +
	`{"paridadeCompra":1.00000,"paridadeVenda":1.00000,"cotacaoCompra":5.68800,"cotacaoVenda":5.68860,"dataHoraCotacao":"2026-12-18 12:09:12.757134","tipoBoletim":"Intermediário"},` +
	`{"paridadeCompra":1.00000,"paridadeVenda":1.00000,"cotacaoCompra":5.67480,"cotacaoVenda":5.67540,"dataHoraCotacao":"2026-12-18 13:04:25.175397","tipoBoletim":"Intermediário"},` +
	`{"paridadeCompra":1.00000,"paridadeVenda":1.00000,"cotacaoCompra":5.68010,"cotacaoVenda":5.68070,"dataHoraCotacao":"2026-12-18 13:04:25.465995","tipoBoletim":"Fechamento"}]}`

// dolarPeriodoResponse20261218 is what the old endpoint (CotacaoDolarPeriodo)
// returns for the same day: only the closing PTAX, with no tipoBoletim.
const dolarPeriodoResponse20261218 = `{"value":[{"cotacaoCompra":5.68010,"cotacaoVenda":5.68070,"dataHoraCotacao":"2026-12-18 13:04:25.465995"}]}`

var day20261218 = time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)

func newServer(t *testing.T, body string, status int) (*httptest.Server, *olinda.Fetcher) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.RawQuery, "dataInicial") {
			t.Errorf("missing dataInicial in query: %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &olinda.Fetcher{
		BaseURL: srv.URL,
		Client:  srv.Client(),
	}
}

func TestFetcher_RealResponse_ReproducesPublishedPTAX(t *testing.T) {
	t.Parallel()
	_, f := newServer(t, realResponse20261218, http.StatusOK)

	p, err := f.FetchPTAX(context.Background(), day20261218)
	if err != nil {
		t.Fatalf("FetchPTAX: %v", err)
	}
	if !p.Date.Equal(day20261218) {
		t.Errorf("date: got %v want %v", p.Date, day20261218)
	}
	wantHours := [4]int{10, 11, 12, 13}
	for i, w := range p.Windows {
		if w.Hour != wantHours[i] {
			t.Errorf("window[%d].hour: got %d want %d", i, w.Hour, wantHours[i])
		}
	}
	// The 13h window is the last survey, not the published closing row.
	if got := p.Windows[3].Bid.String(); got != "5.6748" {
		t.Errorf("window[3].bid: got %s want 5.6748 (the 13h survey, not the Fechamento row)", got)
	}

	bid, err := p.BidFixing()
	if err != nil {
		t.Fatalf("BidFixing: %v", err)
	}
	ask, err := p.AskFixing()
	if err != nil {
		t.Fatalf("AskFixing: %v", err)
	}
	if bid.String() != "5.6801" || ask.String() != "5.6807" {
		t.Errorf("fixing: got compra %s venda %s, want the published 5.6801 / 5.6807", bid, ask)
	}
}

func TestFetcher_ClosingRowOnly_IsRejected(t *testing.T) {
	t.Parallel()
	_, f := newServer(t, dolarPeriodoResponse20261218, http.StatusOK)
	_, err := f.FetchPTAX(context.Background(), day20261218)
	// The only row is the closing rate, never a survey: nothing to average.
	if err == nil || !strings.Contains(err.Error(), "got 0 surveys") {
		t.Fatalf("expected a survey-count error, got %v", err)
	}
}

func TestFetcher_LegacyClosingLabel_IsExcluded(t *testing.T) {
	t.Parallel()
	body := strings.Replace(realResponse20261218, `"tipoBoletim":"Fechamento"`, `"tipoBoletim":"Fechamento PTAX"`, 1)
	_, f := newServer(t, body, http.StatusOK)
	p, err := f.FetchPTAX(context.Background(), day20261218)
	if err != nil {
		t.Fatalf("FetchPTAX: %v", err)
	}
	if got := p.Windows[3].Bid.String(); got != "5.6748" {
		t.Errorf("window[3].bid: got %s want 5.6748", got)
	}
}

func TestFetcher_TooFewSurveys(t *testing.T) {
	t.Parallel()
	// A differentiated-hours day (Res. BCB 45, art. 2, § 1) can have fewer surveys.
	body := `{"value":[
        {"cotacaoCompra":5.1,"cotacaoVenda":5.11,"dataHoraCotacao":"2026-12-24 10:05:00.000","tipoBoletim":"Abertura"},
        {"cotacaoCompra":5.1,"cotacaoVenda":5.11,"dataHoraCotacao":"2026-12-24 11:05:00.000","tipoBoletim":"Intermediário"},
        {"cotacaoCompra":5.1,"cotacaoVenda":5.11,"dataHoraCotacao":"2026-12-24 11:05:01.000","tipoBoletim":"Fechamento"}
    ]}`
	_, f := newServer(t, body, http.StatusOK)
	_, err := f.FetchPTAX(context.Background(), time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC))
	if err == nil || !strings.Contains(err.Error(), "got 2 surveys") {
		t.Fatalf("expected survey-count error, got %v", err)
	}
}

func TestFetcher_DuplicateHour(t *testing.T) {
	t.Parallel()
	body := `{"value":[
        {"cotacaoCompra":5.1,"cotacaoVenda":5.11,"dataHoraCotacao":"2026-05-22 10:00:00.000","tipoBoletim":"Abertura"},
        {"cotacaoCompra":5.1,"cotacaoVenda":5.11,"dataHoraCotacao":"2026-05-22 11:00:00.000","tipoBoletim":"Intermediário"},
        {"cotacaoCompra":5.1,"cotacaoVenda":5.11,"dataHoraCotacao":"2026-05-22 12:00:00.000","tipoBoletim":"Intermediário"},
        {"cotacaoCompra":5.1,"cotacaoVenda":5.11,"dataHoraCotacao":"2026-05-22 12:30:00.000","tipoBoletim":"Intermediário"}
    ]}`
	_, f := newServer(t, body, http.StatusOK)
	_, err := f.FetchPTAX(context.Background(), time.Date(2026, 5, 22, 0, 0, 0, 0, time.UTC))
	if err == nil || !strings.Contains(err.Error(), "duplicate survey hour=12") {
		t.Fatalf("expected duplicate-hour error, got %v", err)
	}
}

func TestFetcher_HTTPError(t *testing.T) {
	t.Parallel()
	_, f := newServer(t, `{"value":[]}`, http.StatusInternalServerError)
	_, err := f.FetchPTAX(context.Background(), time.Date(2026, 5, 22, 0, 0, 0, 0, time.UTC))
	if err == nil || !strings.Contains(err.Error(), "http 500") {
		t.Fatalf("expected http 500 error, got %v", err)
	}
}

func TestFetcher_ZeroDate(t *testing.T) {
	t.Parallel()
	f := olinda.New()
	_, err := f.FetchPTAX(context.Background(), time.Time{})
	if err == nil || !strings.Contains(err.Error(), "business_date") {
		t.Fatalf("expected business_date error, got %v", err)
	}
}

func TestFetcher_BadTimestamp(t *testing.T) {
	t.Parallel()
	body := `{"value":[
        {"cotacaoCompra":5.1,"cotacaoVenda":5.11,"dataHoraCotacao":"not-a-time","tipoBoletim":"Abertura"}
    ]}`
	_, f := newServer(t, body, http.StatusOK)
	_, err := f.FetchPTAX(context.Background(), time.Date(2026, 5, 22, 0, 0, 0, 0, time.UTC))
	if err == nil || !strings.Contains(err.Error(), "parse ts") {
		t.Fatalf("expected parse ts error, got %v", err)
	}
}

// The fetcher must ask for CotacaoMoedaPeriodo with moeda='USD': it is the
// resource that returns the four surveys (CotacaoDolarPeriodo returns only the
// closing rate).
func TestFetcher_URLFormat(t *testing.T) {
	t.Parallel()
	var capturedURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedURL = r.URL.String()
		_, _ = w.Write([]byte(`{"value":[]}`))
	}))
	t.Cleanup(srv.Close)
	f := &olinda.Fetcher{BaseURL: srv.URL, Client: srv.Client()}

	_, _ = f.FetchPTAX(context.Background(), time.Date(2026, 5, 22, 0, 0, 0, 0, time.UTC))

	for _, want := range []string{
		"CotacaoMoedaPeriodo(moeda=@moeda,dataInicial=@dataInicial,dataFinalCotacao=@dataFinalCotacao)",
		"@moeda=%27USD%27",
		"@dataInicial=%2705-22-2026%27",
		"@dataFinalCotacao=%2705-22-2026%27",
		"$format=json",
	} {
		if !strings.Contains(capturedURL, want) {
			t.Errorf("URL missing %q\nfull: %s", want, capturedURL)
		}
	}
	if strings.Contains(capturedURL, "CotacaoDolarPeriodo") {
		t.Errorf("URL still uses CotacaoDolarPeriodo: %s", capturedURL)
	}
}
