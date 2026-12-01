package container_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/revenutech/exchangeos/internal/container"
	complapp "github.com/revenutech/exchangeos/modules/compliance/application"
	tradeapp "github.com/revenutech/exchangeos/modules/trade/application"
	tradedomain "github.com/revenutech/exchangeos/modules/trade/domain"
)

const (
	ownBuyerBIC  = "CHASUS33"
	ownSellerBIC = "DEUTDEFF"
	ownEUR       = "EUR"
	ownUSD       = "USD"
)

// MS-024r 1.5: the wired compliance service checks the trade's owner through
// the real trade service — another tenant's trade is ErrNotFound.
func TestContainer_ComplianceChecksTradeOwner(t *testing.T) {
	ctx := context.Background()
	c, err := container.New(ctx, newMemCfg())
	if err != nil {
		t.Fatalf("container.New: %v", err)
	}
	defer c.Close()
	owner := uuid.New()
	now := time.Now().UTC()
	tr, err := c.Trade.BookTrade(ctx, tradeapp.BookTradeRequest{
		TenantID: owner, ExternalRef: "ref-own",
		Type: tradedomain.TradeTypeSpot, Venue: tradedomain.VenueBilateral,
		BuyerBIC: ownBuyerBIC, SellerBIC: ownSellerBIC,
		BoughtCurrency: ownEUR, BoughtAmount: decimal.RequireFromString("1000"),
		SoldCurrency: ownUSD, SoldAmount: decimal.RequireFromString("1080"),
		DealRate:  decimal.RequireFromString("1.08"),
		TradeDate: now, ValueDate: now.AddDate(0, 0, 2),
	})
	if err != nil {
		t.Fatalf("BookTrade: %v", err)
	}
	if _, err := c.Compliance.ClassifyOperation(ctx, uuid.New(), tr.ID(), "10001"); !errors.Is(err, complapp.ErrNotFound) {
		t.Fatalf("another tenant: want ErrNotFound, got %v", err)
	}
	if _, err := c.Compliance.ClassifyOperation(ctx, owner, uuid.New(), "10001"); !errors.Is(err, complapp.ErrNotFound) {
		t.Fatalf("absent trade: want ErrNotFound, got %v", err)
	}
	if _, err := c.Compliance.ClassifyOperation(ctx, owner, tr.ID(), "10001"); err != nil {
		t.Fatalf("owner: %v", err)
	}
}
