package api_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/revenutech/exchangeos/proto/gen/exchangeos/v1"
)

const (
	memberBIC = "DEUTDEFF"
	usd       = "USD"
)

// MS-024r 1.2 (IdentityOS T3 review of d0a3e29, point 1): a caller of another
// tenant gets NotFound for a cycle it does not own — the same answer as for an
// absent cycle — and can neither read, close nor pay into it.
func TestSettlement_OtherTenantCycleIsNotFound(t *testing.T) {
	srv, owner, cycleID := seedNetReportFixture(t)
	other := &pb.TenantContext{TenantId: uuid.New().String()}
	ctx := context.Background()

	_, err := srv.GetNetReport(ctx, &pb.GetNetReportRequest{Tenant: other, CycleId: cycleID.String(), MemberBic: memberBIC})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("GetNetReport other tenant: want NotFound, got %v", err)
	}
	_, err = srv.CloseCycle(ctx, &pb.CloseCycleRequest{Tenant: other, CycleId: cycleID.String()})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("CloseCycle other tenant: want NotFound, got %v", err)
	}
	_, err = srv.SubmitPayIn(ctx, &pb.SubmitPayInRequest{Tenant: other, Instruction: &pb.PayInInstruction{
		CycleId: cycleID.String(), TenantId: owner.String(), Currency: usd,
		Amount: &pb.Money{Amount: "1", Currency: usd},
	}})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("SubmitPayIn into another tenant's cycle: want NotFound, got %v", err)
	}

	if _, err := srv.GetNetReport(ctx, &pb.GetNetReportRequest{
		Tenant: &pb.TenantContext{TenantId: owner.String()}, CycleId: cycleID.String(), MemberBic: memberBIC,
	}); err != nil {
		t.Fatalf("owner must still read its cycle: %v", err)
	}
}
