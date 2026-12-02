package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/revenutech/exchangeos/internal/auth"
	"github.com/revenutech/exchangeos/internal/auth/dpop"
	"github.com/revenutech/exchangeos/internal/config"
	"github.com/revenutech/exchangeos/internal/container"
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

	assert.Len(t, streamChain(nil, nil), 4, "auth + scope + tenant binding + error guard on streams")

	// The dev token carries exchangeos:admin, not the platform scope.
	emit := &grpc.UnaryServerInfo{FullMethod: "/exchangeos.v1.AdminService/EmitSystemEvent"}
	_, err = runUnary(ctx, chain, &pb.EmitSystemEventRequest{}, emit, h)
	assert.Equal(t, codes.PermissionDenied, status.Code(err), "scope check is in the server chain")
}

// IdentityOS review of ed5c61d (MS-024r 1.5): the compliance ownership check
// only holds if the request tenant is the token's. A TenantContext naming
// another bank is refused by the chain before any compliance handler runs.
func TestUnaryChain_ComplianceRefusesForeignTenant(t *testing.T) {
	t.Parallel()
	chain := unaryChain(auth.DevVerifier{}, grpcPublic(false))
	ctx := metadata.NewIncomingContext(t.Context(), metadata.Pairs("authorization", "Bearer dev"))
	ran := false
	h := func(context.Context, any) (any, error) { ran = true; return nil, nil }
	other := &pb.TenantContext{TenantId: uuid.NewString()}

	for method, req := range map[string]any{
		"/exchangeos.v1.ComplianceService/ClassifyOperation": &pb.ClassifyOperationRequest{Tenant: other, TradeId: uuid.NewString()},
		"/exchangeos.v1.ComplianceService/ComputeIOF":        &pb.ComputeIOFRequest{Tenant: other, TradeId: uuid.NewString()},
	} {
		_, err := runUnary(ctx, chain, req, &grpc.UnaryServerInfo{FullMethod: method}, h)
		assert.Equal(t, codes.PermissionDenied, status.Code(err), method)
	}
	assert.False(t, ran, "no compliance handler may run with a foreign tenant")

	// The other side: the token's own tenant reaches the handler, so the test
	// does not pass for a chain that refuses everything.
	own := &pb.ClassifyOperationRequest{Tenant: &pb.TenantContext{TenantId: auth.DevTenantID}, TradeId: uuid.NewString()}
	_, err := runUnary(ctx, chain, own, &grpc.UnaryServerInfo{FullMethod: "/exchangeos.v1.ComplianceService/ClassifyOperation"}, h)
	require.NoError(t, err)
	assert.True(t, ran, "own tenant reaches the compliance handler")
}

// MS-024r 1.7: the server chain refuses a method without a scope rule even for
// a fully scoped token, and leaves the public health check open without one.
func TestUnaryChain_DefaultDenyAndPublic(t *testing.T) {
	t.Parallel()
	chain := unaryChain(auth.DevVerifier{}, grpcPublic(false))
	h := func(context.Context, any) (any, error) { return nil, nil }

	ctx := metadata.NewIncomingContext(t.Context(), metadata.Pairs("authorization", "Bearer dev"))
	_, err := runUnary(ctx, chain, &pb.GetTradeRequest{}, &grpc.UnaryServerInfo{FullMethod: "/exchangeos.v1.TradeService/NoRule"}, h)
	assert.Equal(t, codes.PermissionDenied, status.Code(err))

	_, err = runUnary(t.Context(), chain, nil, &grpc.UnaryServerInfo{FullMethod: "/grpc.health.v1.Health/Check"}, h)
	require.NoError(t, err, "health stays open without a token")
}

// MS-024r 1.7: every HTTP route of the server goes through the scope check.
func TestNewRouter_ScopeOnEveryRoute(t *testing.T) {
	t.Parallel()
	r := newRouter(auth.DevVerifier{}, nil)
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }
	r.GET("/healthz", ok)
	r.GET("/v1/trades/:id", ok)
	r.GET("/v1/no-rule", ok)
	do := func(path, authz string) int {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		if authz != "" {
			req.Header.Set("Authorization", authz)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}
	assert.Equal(t, http.StatusOK, do("/healthz", ""))
	assert.Equal(t, http.StatusOK, do("/v1/trades/x", "Bearer dev"))
	assert.Equal(t, http.StatusForbidden, do("/v1/no-rule", "Bearer dev"), "route without rule refused")
}

// noScopes authenticates as a tenant without any exchangeos scope.
type noScopes struct{}

func (noScopes) Verify(context.Context, string) (auth.Principal, error) {
	return auth.Principal{TenantID: auth.DevTenantID, Subject: "s"}, nil
}

// MS-024r 1.7: the real HTTP server (buildHTTP) refuses an authenticated token
// without the route's scope.
func TestBuildHTTP_ScopeEnforced(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{}
	cfg.Repos.Backend = "memory"
	di, err := container.New(t.Context(), cfg)
	require.NoError(t, err)
	do := func(v auth.Verifier) int {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/refdata/currencies", nil)
		req.Header.Set("Authorization", "Bearer t")
		w := httptest.NewRecorder()
		buildHTTP(cfg, zap.NewNop(), di, false, v, nil).Handler.ServeHTTP(w, req)
		return w.Code
	}
	assert.Equal(t, http.StatusForbidden, do(noScopes{}))
	assert.Equal(t, http.StatusOK, do(auth.DevVerifier{}))
}

type stubStream struct {
	grpc.ServerStream
	ctx context.Context //nolint:containedctx // test stub
}

func (s stubStream) Context() context.Context { return s.ctx }

// MS-024r 1.7: the stream chain leaves the public health Watch open without a token.
func TestStreamChain_PublicWatch(t *testing.T) {
	t.Parallel()
	chain := streamChain(auth.DevVerifier{}, grpcPublic(false))
	info := &grpc.StreamServerInfo{FullMethod: "/grpc.health.v1.Health/Watch"}
	h := func(any, grpc.ServerStream) error { return nil }
	for i := len(chain) - 1; i >= 0; i-- {
		next, ic := h, chain[i]
		h = func(srv any, ss grpc.ServerStream) error { return ic(srv, ss, info, next) }
	}
	require.NoError(t, h(nil, stubStream{ctx: t.Context()}))
}

type boundDev struct{ jkt string }

func (b boundDev) Verify(context.Context, string) (auth.Principal, error) {
	return auth.Principal{TenantID: auth.DevTenantID, Subject: "s", Scopes: []string{auth.ScopeRead}, JKT: b.jkt}, nil
}

// MS-024r 1.8: the server router checks DPoP proofs with the binding it is given.
func TestNewRouter_DPoPBinding(t *testing.T) {
	t.Parallel()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	x := base64.RawURLEncoding.EncodeToString(k.X.FillBytes(make([]byte, 32)))
	y := base64.RawURLEncoding.EncodeToString(k.Y.FillBytes(make([]byte, 32)))
	sum := sha256.Sum256([]byte(`{"crv":"P-256","kty":"EC","x":"` + x + `","y":"` + y + `"}`))
	jkt := base64.RawURLEncoding.EncodeToString(sum[:])

	const base = "https://edge.example/mobile/v1/exchangeos"
	dp, err := dpopBindingFor(envOf(map[string]string{auth.DPoPHTUBaseEnv: base, auth.DPoPStripPrefixEnv: "/v1"}), nil, "memory")
	require.NoError(t, err)
	r := newRouter(boundDev{jkt: jkt}, dp)
	r.GET("/v1/trades/:id", func(c *gin.Context) { c.Status(http.StatusOK) })

	pr := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"jti": "j", "htm": "GET", "htu": base + "/trades/x", "iat": time.Now().Unix(), "ath": dpop.AccessTokenHash("t"),
	})
	pr.Header["typ"] = dpop.TypDPoP
	pr.Header["jwk"] = map[string]any{"kty": "EC", "crv": "P-256", "x": x, "y": y}
	proof, err := pr.SignedString(k)
	require.NoError(t, err)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/trades/x", nil)
	req.Header.Set("Authorization", "Bearer t")
	req.Header.Set("DPoP", proof)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

// MS-024r 1.9 (IdentityOS T3 of 8bf3d78): the server chain ends in the error
// guard, so a handler's bare error never leaves with its text.
func TestUnaryChain_GuardsRawErrors(t *testing.T) {
	t.Parallel()
	chain := unaryChain(auth.DevVerifier{}, grpcPublic(false))
	ctx := metadata.NewIncomingContext(t.Context(), metadata.Pairs("authorization", "Bearer dev"))
	info := &grpc.UnaryServerInfo{FullMethod: "/exchangeos.v1.TradeService/GetTrade"}
	h := func(context.Context, any) (any, error) { return nil, errors.New("SELECT doc FROM t WHERE cpf = '1'") }
	_, err := runUnary(ctx, chain, &pb.GetTradeRequest{Tenant: &pb.TenantContext{}}, info, h)
	st, _ := status.FromError(err)
	assert.Equal(t, codes.Internal, st.Code())
	assert.Equal(t, "internal error", st.Message())
}
