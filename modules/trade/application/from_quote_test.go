package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	qdomain "github.com/revenutech/exchangeos/modules/quote/domain"
	"github.com/revenutech/exchangeos/modules/trade/application"
	"github.com/revenutech/exchangeos/modules/trade/domain"
)

var tenant = uuid.New()

func acceptedView(venue string) application.AcceptedQuoteView {
	return application.AcceptedQuoteView{
		TenantID:    tenant,
		BuyerBIC:    "DEUTDEFF",
		SellerBIC:   "CHASUS33",
		BaseCCY:     "EUR",
		QuoteCCY:    "USD",
		NotionalCCY: "EUR",
		Notional:    decimal.NewFromInt(1_000_000),
		DealRate:    dec("1.08"),
		Venue:       venue,
		AcceptedAt:  time.Date(2026, 5, 22, 14, 0, 0, 0, time.UTC),
	}
}

func handle(t *testing.T, venue string) (error, int) {
	t.Helper()
	svc, _, pub := newSvc(t)
	h := &application.QuoteAcceptedHandler{
		Trades: svc,
		QuoteLookup: func(context.Context, uuid.UUID) (application.AcceptedQuoteView, error) {
			return acceptedView(venue), nil
		},
	}
	err := h.Handle(context.Background(), qdomain.EventQuoteAccepted{QuoteID: uuid.New(), AcceptedAt: time.Now().UTC()})
	return err, len(pub.Published)
}

// A quote's venue maps to the trade's settlement venue. Known names map one to
// one; CLS also accepts the CLS Bank BIC.
func TestQuoteAccepted_KnownVenues(t *testing.T) {
	for venue, want := range map[string]domain.SettlementVenue{
		"CLS": domain.VenueCLS, "CLSBUS33": domain.VenueCLS, "cls": domain.VenueCLS,
		"BILATERAL": domain.VenueBilateral, " bilateral ": domain.VenueBilateral,
		"CFETS": domain.VenueCFETS, "INTERNAL": domain.VenueBilateral,
	} {
		t.Run(venue, func(t *testing.T) {
			svc, repo, pub := newSvc(t)
			h := &application.QuoteAcceptedHandler{
				Trades: svc,
				QuoteLookup: func(context.Context, uuid.UUID) (application.AcceptedQuoteView, error) {
					return acceptedView(venue), nil
				},
			}
			if err := h.Handle(context.Background(), qdomain.EventQuoteAccepted{QuoteID: uuid.New(), AcceptedAt: time.Now().UTC()}); err != nil {
				t.Fatalf("Handle: %v", err)
			}
			trades, err := repo.List(context.Background(), tenant, "", time.Time{}, time.Time{}, 10)
			if err != nil || len(trades) != 1 || len(pub.Published) != 1 {
				t.Fatalf("trades=%d events=%d err=%v, want 1/1", len(trades), len(pub.Published), err)
			}
			if trades[0].Venue() != want {
				t.Errorf("venue %q: got %s, want %s", venue, trades[0].Venue(), want)
			}
		})
	}
}

// An unknown or empty venue must not become a bilateral trade: settling a CLS
// or câmara trade bilaterally moves money on the wrong rail. The handler
// refuses it and books nothing.
func TestQuoteAccepted_UnknownVenue_Rejected(t *testing.T) {
	for _, venue := range []string{"", "B3", "CAMARA", "SWIFT"} {
		t.Run("venue="+venue, func(t *testing.T) {
			err, n := handle(t, venue)
			if err == nil {
				t.Fatalf("venue %q: want error, got nil", venue)
			}
			if !errors.Is(err, application.ErrInvalidInput) {
				t.Errorf("venue %q: want ErrInvalidInput, got %v", venue, err)
			}
			if n != 0 {
				t.Errorf("venue %q: %d trades published, want 0", venue, n)
			}
		})
	}
}
