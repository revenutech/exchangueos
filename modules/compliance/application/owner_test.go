package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/revenutech/exchangeos/modules/compliance/application"
	"github.com/revenutech/exchangeos/modules/compliance/infrastructure/memory"
	"github.com/revenutech/exchangeos/pkg/bacen"
)

// ownerMap owns exactly the listed (tenant, trade) pairs.
type ownerMap map[uuid.UUID]uuid.UUID // trade → tenant

func (m ownerMap) OwnsTrade(_ context.Context, tenant, trade uuid.UUID) (bool, error) {
	owner, ok := m[trade]
	return ok && owner == tenant, nil
}

type ownerErr struct{}

func (ownerErr) OwnsTrade(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return false, errors.New("trade store down")
}

func complianceWith(o application.TradeOwners) (*application.Service, *memory.ClassificationRepo, *memory.IOFRepo) {
	cls, iof := memory.NewClassificationRepo(), memory.NewIOFRepo()
	svc := application.NewService(bacen.NewClassifier(), bacen.NewIOFCalculator(), cls, iof,
		memory.NewReportRepo(), memory.NewScreeningRepo(), &fakeScreener{})
	if o != nil {
		svc = svc.WithTradeOwners(o)
	}
	return svc, cls, iof
}

// MS-024r 1.5 (RTSK.024.2307.01): bank A cannot write a classification or an
// IOF computation pointing at bank B's trade; it gets ErrNotFound — the same
// as an absent trade — and nothing is stored. Unwired ownership refuses all.
func TestCompliance_TradeOwnerChecked(t *testing.T) {
	ctx := context.Background()
	bankA, bankB, tradeB := uuid.New(), uuid.New(), uuid.New()
	notional := decimal.NewFromInt(10_000)

	svc, cls, iof := complianceWith(ownerMap{tradeB: bankB})
	if _, err := svc.ClassifyOperation(ctx, bankA, tradeB, "10001"); !errors.Is(err, application.ErrNotFound) {
		t.Fatalf("classify other bank's trade: want ErrNotFound, got %v", err)
	}
	if _, err := svc.ComputeIOF(ctx, bankA, tradeB, "DEFAULT", notional, "USD"); !errors.Is(err, application.ErrNotFound) {
		t.Fatalf("IOF on other bank's trade: want ErrNotFound, got %v", err)
	}
	if _, err := cls.GetByTrade(ctx, tradeB); err == nil {
		t.Fatal("classification stored for another bank's trade")
	}
	if _, err := iof.GetByTrade(ctx, tradeB); err == nil {
		t.Fatal("IOF stored for another bank's trade")
	}
	if _, err := svc.ClassifyOperation(ctx, bankB, tradeB, "10001"); err != nil {
		t.Fatalf("owner classify: %v", err)
	}

	unwired, _, _ := complianceWith(nil)
	if _, err := unwired.ClassifyOperation(ctx, bankB, tradeB, "10001"); !errors.Is(err, application.ErrNotFound) {
		t.Fatalf("unwired ownership must fail closed, got %v", err)
	}

	broken, _, _ := complianceWith(ownerErr{})
	if _, err := broken.ComputeIOF(ctx, bankB, tradeB, "DEFAULT", notional, "USD"); err == nil {
		t.Fatal("ownership lookup error must not be ignored")
	}
}
