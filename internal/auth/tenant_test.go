package auth

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/revenutech/exchangeos/proto/gen/exchangeos/v1"
)

var principalA = Principal{TenantID: tenantA, Subject: "user-a"}

// IdentityOS T3 review of d0a3e29, point 1: the tenant of a gRPC request is
// the token's. Another tenant in the body is refused; an empty one is filled;
// actor_id always becomes the token subject.
func TestBindTenant_TenantContext(t *testing.T) {
	t.Parallel()
	req := &pb.CreateTradeRequest{Tenant: &pb.TenantContext{TenantId: tenantB, ActorId: "forged"}}
	err := BindTenant(req, principalA)
	assert.Equal(t, codes.PermissionDenied, status.Code(err), "another tenant in the body")

	req = &pb.CreateTradeRequest{Tenant: &pb.TenantContext{ActorId: "forged"}}
	require.NoError(t, BindTenant(req, principalA))
	assert.Equal(t, tenantA, req.GetTenant().GetTenantId(), "empty tenant filled from the token")
	assert.Equal(t, "user-a", req.GetTenant().GetActorId(), "actor from the token, not the body")

	req = &pb.CreateTradeRequest{Tenant: &pb.TenantContext{TenantId: "11111111-1111-4111-8111-111111111111"}}
	require.NoError(t, BindTenant(req, Principal{TenantID: "11111111-1111-4111-8111-111111111111"}))

	upper := &pb.GetTradeRequest{Tenant: &pb.TenantContext{TenantId: "AAAAAAAA-1111-4111-8111-111111111111"}}
	require.NoError(t, BindTenant(upper, Principal{TenantID: "aaaaaaaa-1111-4111-8111-111111111111"}), "UUID compared by value")

	bad := &pb.GetTradeRequest{Tenant: &pb.TenantContext{TenantId: "not-a-uuid"}}
	assert.Equal(t, codes.InvalidArgument, status.Code(BindTenant(bad, principalA)))

	assert.Equal(t, codes.Unauthenticated, status.Code(BindTenant(&pb.GetTradeRequest{}, Principal{TenantID: "x"})))
}

// Nested tenant_id fields (PayInInstruction.tenant_id) are bound too.
func TestBindTenant_Nested(t *testing.T) {
	t.Parallel()
	req := &pb.SubmitPayInRequest{
		Tenant:      &pb.TenantContext{TenantId: tenantA},
		Instruction: &pb.PayInInstruction{TenantId: tenantB},
	}
	assert.Equal(t, codes.PermissionDenied, status.Code(BindTenant(req, principalA)))

	req.Instruction.TenantId = ""
	require.NoError(t, BindTenant(req, principalA))
	assert.Equal(t, tenantA, req.GetInstruction().GetTenantId())
}

func TestTenantUnaryInterceptor(t *testing.T) {
	t.Parallel()
	ic := TenantUnaryInterceptor(PublicGRPCMethods)
	ran := false
	h := func(context.Context, any) (any, error) { ran = true; return nil, nil }
	info := &grpc.UnaryServerInfo{FullMethod: "/exchangeos.v1.TradeService/GetTrade"}

	_, err := ic(t.Context(), &pb.GetTradeRequest{}, info, h)
	assert.Equal(t, codes.Unauthenticated, status.Code(err), "no principal")
	assert.False(t, ran)

	ctx := WithPrincipal(t.Context(), principalA)
	_, err = ic(ctx, &pb.GetTradeRequest{Tenant: &pb.TenantContext{TenantId: tenantB}}, info, h)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
	assert.False(t, ran, "handler must not run")

	req := &pb.GetTradeRequest{Tenant: &pb.TenantContext{}}
	_, err = ic(ctx, req, info, h)
	require.NoError(t, err)
	assert.True(t, ran)
	assert.Equal(t, tenantA, req.GetTenant().GetTenantId())

	ran = false
	_, err = ic(t.Context(), nil, &grpc.UnaryServerInfo{FullMethod: healthCheck}, h)
	require.NoError(t, err)
	assert.True(t, ran, "health stays open")
}

type recvStream struct {
	grpc.ServerStream
	ctx context.Context //nolint:containedctx // test double
	msg *pb.StreamQuotesRequest
}

func (s *recvStream) Context() context.Context { return s.ctx }
func (s *recvStream) RecvMsg(m any) error {
	out, _ := m.(*pb.StreamQuotesRequest)
	out.Tenant = &pb.TenantContext{TenantId: s.msg.GetTenant().GetTenantId()}
	return nil
}

func TestTenantStreamInterceptor_BindsReceivedMessages(t *testing.T) {
	t.Parallel()
	ic := TenantStreamInterceptor(PublicGRPCMethods)
	info := &grpc.StreamServerInfo{FullMethod: "/exchangeos.v1.QuoteService/StreamQuotes"}
	ctx := WithPrincipal(t.Context(), principalA)
	ss := &recvStream{ctx: ctx, msg: &pb.StreamQuotesRequest{Tenant: &pb.TenantContext{TenantId: tenantB}}}

	err := ic(nil, ss, info, func(_ any, s grpc.ServerStream) error {
		return s.RecvMsg(&pb.StreamQuotesRequest{})
	})
	assert.Equal(t, codes.PermissionDenied, status.Code(err))

	err = ic(nil, &recvStream{ctx: t.Context()}, info, func(any, grpc.ServerStream) error { return nil })
	assert.Equal(t, codes.Unauthenticated, status.Code(err))
}
