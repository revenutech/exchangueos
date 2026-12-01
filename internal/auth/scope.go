package auth

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Scopes the gRPC surface demands (MS-024r 1.2, IdentityOS T3 review of
// 8488a5b). The names are proposals pending the IdentityOS scope catalogue.
const (
	// ScopeAdmin is the bank-level admin scope (same as the HTTP admin API).
	ScopeAdmin = "exchangeos:admin"
	// ScopePlatform is for calls whose effect is global to every bank.
	ScopePlatform = "exchangeos:platform-admin"
)

// ScopeRule demands Scope for every method whose full name starts with
// Prefix. An exact method name is a prefix of itself.
type ScopeRule struct {
	Prefix string
	Scope  string
}

// GRPCScopeRules are the scope rules of the gRPC surface; the most specific
// rule must come first.
var GRPCScopeRules = []ScopeRule{
	{Prefix: "/exchangeos.v1.AdminService/EmitSystemEvent", Scope: ScopePlatform},
	{Prefix: "/exchangeos.v1.AdminService/", Scope: ScopeAdmin},
}

// requiredScope returns the scope method needs, or "" when none.
func requiredScope(rules []ScopeRule, method string) string {
	for _, r := range rules {
		if strings.HasPrefix(method, r.Prefix) {
			return r.Scope
		}
	}
	return ""
}

func checkScope(ctx context.Context, rules []ScopeRule, method string) error {
	need := requiredScope(rules, method)
	if need == "" {
		return nil
	}
	p, ok := FromContext(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "unauthenticated")
	}
	if !p.HasScope(need) {
		return status.Error(codes.PermissionDenied, "forbidden")
	}
	return nil
}

// ScopeUnaryInterceptor runs after authentication and refuses a call whose
// method needs a scope the token does not carry (PermissionDenied).
func ScopeUnaryInterceptor(rules []ScopeRule) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		if err := checkScope(ctx, rules, info.FullMethod); err != nil {
			return nil, err
		}
		return h(ctx, req)
	}
}

// ScopeStreamInterceptor is ScopeUnaryInterceptor for streams.
func ScopeStreamInterceptor(rules []ScopeRule) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, h grpc.StreamHandler) error {
		if err := checkScope(ss.Context(), rules, info.FullMethod); err != nil {
			return err
		}
		return h(srv, ss)
	}
}
