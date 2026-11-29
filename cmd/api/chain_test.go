package main

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/revenutech/exchangeos/internal/auth"
	pb "github.com/revenutech/exchangeos/proto/gen/exchangeos/v1"
)

// runUnary composes the server's unary chain in order, as grpc does.
func runUnary(ctx context.Context, chain []grpc.UnaryServerInterceptor, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
	for i := len(chain) - 1; i >= 0; i-- {
		next, ic := h, chain[i]
		h = func(ctx context.Context, r any) (any, error) { return ic(ctx, r, info, next) }
	}
	return h(ctx, req)
}

// The server chain must bind the tenant after authenticating (IdentityOS T3
// review of d0a3e29, point 1): a valid dev token cannot reach another tenant.
func TestUnaryChain_BindsTenantAfterAuth(t *testing.T) {
	t.Parallel()
	chain := unaryChain(auth.DevVerifier{}, grpcPublic(false))
	info := &grpc.UnaryServerInfo{FullMethod: "/exchangeos.v1.TradeService/GetTrade"}
	ctx := metadata.NewIncomingContext(t.Context(), metadata.Pairs("authorization", "Bearer dev"))
	ran := false
	h := func(context.Context, any) (any, error) { ran = true; return nil, nil }

	_, err := runUnary(ctx, chain, &pb.GetTradeRequest{Tenant: &pb.TenantContext{TenantId: uuid.NewString()}}, info, h)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
	assert.False(t, ran)

	req := &pb.GetTradeRequest{Tenant: &pb.TenantContext{}}
	_, err = runUnary(ctx, chain, req, info, h)
	require.NoError(t, err)
	assert.Equal(t, auth.DevTenantID, req.GetTenant().GetTenantId())

	assert.Len(t, streamChain(nil, nil), 3, "auth + scope + tenant binding on streams")

	// The dev token carries exchangeos:admin, not the platform scope.
	emit := &grpc.UnaryServerInfo{FullMethod: "/exchangeos.v1.AdminService/EmitSystemEvent"}
	_, err = runUnary(ctx, chain, &pb.EmitSystemEventRequest{}, emit, h)
	assert.Equal(t, codes.PermissionDenied, status.Code(err), "scope check is in the server chain")
}
