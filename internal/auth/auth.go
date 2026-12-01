// Package auth authenticates every HTTP and gRPC call of the module
// (MS-024r 1.2, RTSK.024.2302.01; CIS-APP-01; Annex X CT 2.4).
//
// The tenant and the subject come only from the verified token, never from a
// header or the body. Without a configured Verifier every call is refused
// (fail closed). The production Verifier is JWKSVerifier (jwks.go), over the
// trusted issuers of revenu-common authn (mirror line RTSK.080.917.01).
package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// Principal is the verified caller.
type Principal struct {
	TenantID string
	Subject  string
	Scopes   []string
	// JKT is the token's cnf.jkt (RFC 9449): non-empty, the token is bound to
	// a DPoP key and is only accepted with a proof of that key (MS-024r 1.8).
	JKT string
}

// HasScope reports whether the principal carries scope.
func (p Principal) HasScope(scope string) bool {
	for _, s := range p.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}

// Verifier turns a raw bearer token into a Principal, or fails.
type Verifier interface {
	Verify(ctx context.Context, token string) (Principal, error)
}

// ErrNoVerifier is returned when no verifier is configured; it always refuses.
var ErrNoVerifier = errors.New("auth: no token verifier configured")

// ErrNoToken is returned when the call carries no bearer token.
var ErrNoToken = errors.New("auth: missing bearer token")

type ctxKey struct{}

// WithPrincipal stores p in ctx.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

// FromContext returns the principal of an authenticated call.
func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}

// bearer extracts the token from an "Authorization: Bearer <t>" value.
func bearer(v string) (string, bool) {
	scheme, tok, ok := strings.Cut(strings.TrimSpace(v), " ")
	if !ok || !strings.EqualFold(scheme, "bearer") {
		return "", false
	}
	tok = strings.TrimSpace(tok)
	return tok, tok != ""
}

func authenticate(ctx context.Context, v Verifier, header string) (Principal, error) {
	if v == nil {
		return Principal{}, ErrNoVerifier
	}
	tok, ok := bearer(header)
	if !ok {
		return Principal{}, ErrNoToken
	}
	p, err := v.Verify(ctx, tok)
	if err != nil {
		return Principal{}, err
	}
	if p.TenantID == "" {
		return Principal{}, errors.New("auth: token without tenant")
	}
	return p, nil
}

// ─── HTTP ──────────────────────────────────────────────────────────────────

// PublicHTTPPaths are reachable without a token (probes only).
var PublicHTTPPaths = map[string]bool{"/healthz": true, "/readyz": true, "/version": true}

// Gin returns a middleware that answers 401 to any call outside public
// without a valid token. The body never says why (no oracle for the caller).
//
// A DPoP-bound token (cnf.jkt) also needs a valid proof of its key in the
// DPoP header (MS-024r 1.8); with dp nil, bound tokens are refused.
func Gin(v Verifier, public map[string]bool, dp *DPoPBinding) gin.HandlerFunc {
	return func(c *gin.Context) {
		if public[c.Request.URL.Path] {
			c.Next()
			return
		}
		header := c.GetHeader("Authorization")
		p, err := authenticate(c.Request.Context(), v, header)
		if err == nil && p.JKT != "" {
			err = ErrDPoP
			if dp != nil {
				tok, _ := bearer(header)
				err = dp.Check(c.Request.Context(), c.Request, p, tok)
			}
		}
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthenticated"})
			return
		}
		c.Request = c.Request.WithContext(WithPrincipal(c.Request.Context(), p))
		c.Next()
	}
}

// ─── gRPC ──────────────────────────────────────────────────────────────────

// PublicGRPCMethods are reachable without a token: the health service only.
var PublicGRPCMethods = map[string]bool{
	"/grpc.health.v1.Health/Check": true,
	"/grpc.health.v1.Health/Watch": true,
}

// ReflectionMethods are added to the public set only when reflection is on,
// which devsurface allows in dev/test only.
var ReflectionMethods = []string{
	"/grpc.reflection.v1.ServerReflection/ServerReflectionInfo",
	"/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo",
}

func grpcAuth(ctx context.Context, v Verifier) (context.Context, error) {
	var header string
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if vals := md.Get("authorization"); len(vals) > 0 {
			header = vals[0]
		}
	}
	p, err := authenticate(ctx, v, header)
	// DPoP proves an HTTP method and URI; gRPC has neither, so a DPoP-bound
	// token is refused here rather than accepted as a bearer (MS-024r 1.8).
	if err != nil || p.JKT != "" {
		return nil, status.Error(codes.Unauthenticated, "unauthenticated")
	}
	return WithPrincipal(ctx, p), nil
}

// UnaryInterceptor refuses unary calls outside public without a valid token.
func UnaryInterceptor(v Verifier, public map[string]bool) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		if public[info.FullMethod] {
			return h(ctx, req)
		}
		ctx, err := grpcAuth(ctx, v)
		if err != nil {
			return nil, err
		}
		return h(ctx, req)
	}
}

// StreamInterceptor refuses streams outside public without a valid token.
func StreamInterceptor(v Verifier, public map[string]bool) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, h grpc.StreamHandler) error {
		if public[info.FullMethod] {
			return h(srv, ss)
		}
		ctx, err := grpcAuth(ss.Context(), v)
		if err != nil {
			return err
		}
		return h(srv, &principalStream{ServerStream: ss, ctx: ctx})
	}
}

type principalStream struct {
	grpc.ServerStream
	ctx context.Context //nolint:containedctx // carries the principal to the handler
}

func (s *principalStream) Context() context.Context { return s.ctx }

// ─── dev ───────────────────────────────────────────────────────────────────

// DevTenantID is the deterministic tenant of seeds/00_tenants_dev.sql.
const DevTenantID = "00000000-0000-5000-8000-000000000001"

// DevVerifier accepts any non-empty token as the dev tenant, with the read,
// write and bank-admin scopes (never the platform one). It is wired only when
// devsurface allows EXCHANGEOS_AUTH_DEV_BYPASS (dev/test).
type DevVerifier struct{}

// Verify implements Verifier.
func (DevVerifier) Verify(context.Context, string) (Principal, error) {
	return Principal{TenantID: DevTenantID, Subject: "dev", Scopes: []string{ScopeRead, ScopeWrite, ScopeAdmin}}, nil
}
