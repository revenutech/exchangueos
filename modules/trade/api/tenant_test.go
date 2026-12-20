//go:build grpcgen

package api_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	tradeapi "github.com/revenutech/exchangeos/modules/trade/api"
	tradeapp "github.com/revenutech/exchangeos/modules/trade/application"
	tradedomain "github.com/revenutech/exchangeos/modules/trade/domain"
	trademem "github.com/revenutech/exchangeos/modules/trade/infrastructure/memory"
	pb "github.com/revenutech/exchangeos/proto/gen/exchangeos/v1"
)

// MS-024r 1.2 (IdentityOS T3 review of d0a3e29, point 1): GetTrade,
// CancelTrade and SettleTrade act only on the caller's own trade; another
// tenant's trade gives NotFound, the same as an absent one.
func TestTrade_OtherTenantIsNotFound(t *testing.T) {
	ctx := context.Background()
	svc := tradeapp.NewService(trademem.NewTradeRepo(), trademem.NewNoopPublisher(), nil) // bilateral only: no CLS eligibility needed
	srv := tradeapi.NewGRPCServer(svc)
	ownerID := uuid.New()
	owner := &pb.TenantContext{TenantId: ownerID.String()}
	now := time.Now().UTC()
	// Seeded through the service: the gRPC CreateTrade passes the proto enum
	// name ("TRADE_TYPE_SPOT") to the domain, which expects "SPOT" — a defect
	// that predates MS-024r 1.2 and is reported separately.
	trade, err := svc.BookTrade(ctx, tradeapp.BookTradeRequest{
		TenantID: ownerID, ExternalRef: "ref-1",
		Type: tradedomain.TradeTypeSpot, Venue: tradedomain.VenueBilateral,
		BuyerBIC: "CHASUS33", SellerBIC: "DEUTDEFF",
		BoughtCurrency: "EUR", BoughtAmount: decimal.RequireFromString("1000"),
		SoldCurrency: "USD", SoldAmount: decimal.RequireFromString("1080"),
		DealRate:  decimal.RequireFromString("1.08"),
		TradeDate: now, ValueDate: now.AddDate(0, 0, 2),
	})
	if err != nil {
		t.Fatalf("BookTrade: %v", err)
	}
	id := trade.ID().String()
	other := &pb.TenantContext{TenantId: uuid.New().String()}

	if _, err := srv.GetTrade(ctx, &pb.GetTradeRequest{Tenant: other, TradeId: id}); status.Code(err) != codes.NotFound {
		t.Fatalf("GetTrade other tenant: want NotFound, got %v", err)
	}
	if _, err := srv.CancelTrade(ctx, &pb.CancelTradeRequest{Tenant: other, TradeId: id, Reason: "x"}); status.Code(err) != codes.NotFound {
		t.Fatalf("CancelTrade other tenant: want NotFound, got %v", err)
	}
	if _, err := srv.SettleTrade(ctx, &pb.SettleTradeRequest{Tenant: other, TradeId: id}); status.Code(err) != codes.NotFound {
		t.Fatalf("SettleTrade other tenant: want NotFound, got %v", err)
	}
	if _, err := srv.GetTrade(ctx, &pb.GetTradeRequest{Tenant: owner, TradeId: id}); err != nil {
		t.Fatalf("owner GetTrade: %v", err)
	}
}
