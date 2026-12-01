package auth

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// IdentityOS T3 review of 8488a5b: the gRPC AdminService demands the admin
// scope, and the global EmitSystemEvent the platform scope.
func TestScopeUnaryInterceptor(t *testing.T) {
	t.Parallel()
	const (
		emit = "/exchangeos.v1.AdminService/EmitSystemEvent"
		eod  = "/exchangeos.v1.AdminService/TriggerEOD"
		get  = "/exchangeos.v1.TradeService/GetTrade"
	)
	ic := ScopeUnaryInterceptor(GRPCScopeRules)
	call := func(p *Principal, method string) error {
		ctx := t.Context()
		if p != nil {
			ctx = WithPrincipal(ctx, *p)
		}
		_, err := ic(ctx, nil, &grpc.UnaryServerInfo{FullMethod: method}, func(context.Context, any) (any, error) { return nil, nil })
		return err
	}
	plain := &Principal{TenantID: tenantA}
	admin := &Principal{TenantID: tenantA, Scopes: []string{ScopeAdmin}}
	platform := &Principal{TenantID: tenantA, Scopes: []string{ScopePlatform}}

	assert.Equal(t, codes.PermissionDenied, status.Code(call(plain, eod)), "admin method without scope")
	require.NoError(t, call(admin, eod))
	assert.Equal(t, codes.PermissionDenied, status.Code(call(admin, emit)), "bank admin cannot emit a platform event")
	require.NoError(t, call(platform, emit))
	assert.Equal(t, codes.Unauthenticated, status.Code(call(nil, eod)))
	require.NoError(t, call(plain, get), "other services need no extra scope")

	si := ScopeStreamInterceptor(GRPCScopeRules)
	err := si(nil, fakeStream{ctx: WithPrincipal(t.Context(), *plain)}, &grpc.StreamServerInfo{FullMethod: eod}, func(any, grpc.ServerStream) error { return nil })
	assert.Equal(t, codes.PermissionDenied, status.Code(err))
}
