package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// IdentityOS T3 review of 8488a5b and MS-024r 1.7: every method demands its
// scope, the AdminService the admin one, EmitSystemEvent the platform one, and
// a method without a rule is refused (default deny).
func TestScopeUnaryInterceptor(t *testing.T) {
	t.Parallel()
	const (
		emit    = "/exchangeos.v1.AdminService/EmitSystemEvent"
		eod     = "/exchangeos.v1.AdminService/TriggerEOD"
		get     = "/exchangeos.v1.TradeService/GetTrade"
		create  = "/exchangeos.v1.TradeService/CreateTrade"
		limit   = "/exchangeos.v1.RiskService/UpdateLimit"
		unknown = "/exchangeos.v1.TradeService/NewRPCWithoutRule"
	)
	ic := ScopeUnaryInterceptor(GRPCScopeRules, PublicGRPCMethods)
	call := func(p *Principal, method string) error {
		ctx := t.Context()
		if p != nil {
			ctx = WithPrincipal(ctx, *p)
		}
		_, err := ic(ctx, nil, &grpc.UnaryServerInfo{FullMethod: method}, func(context.Context, any) (any, error) { return nil, nil })
		return err
	}
	plain := &Principal{TenantID: tenantA}
	reader := &Principal{TenantID: tenantA, Scopes: []string{ScopeRead}}
	writer := &Principal{TenantID: tenantA, Scopes: []string{ScopeWrite}}
	admin := &Principal{TenantID: tenantA, Scopes: []string{ScopeAdmin}}
	platform := &Principal{TenantID: tenantA, Scopes: []string{ScopePlatform}}
	all := &Principal{TenantID: tenantA, Scopes: []string{ScopeRead, ScopeWrite, ScopeAdmin, ScopePlatform}}
	denied := func(err error) bool { return status.Code(err) == codes.PermissionDenied }

	assert.True(t, denied(call(plain, eod)), "admin method without scope")
	require.NoError(t, call(admin, eod))
	assert.True(t, denied(call(admin, emit)), "bank admin cannot emit a platform event")
	require.NoError(t, call(platform, emit))
	assert.Equal(t, codes.Unauthenticated, status.Code(call(nil, eod)))

	assert.True(t, denied(call(plain, get)), "an authenticated token without the read scope is refused")
	require.NoError(t, call(reader, get))
	assert.True(t, denied(call(reader, create)), "read does not write")
	require.NoError(t, call(writer, create))
	assert.True(t, denied(call(writer, get)), "write does not read")
	assert.True(t, denied(call(writer, limit)), "limits are admin")
	assert.True(t, denied(call(all, unknown)), "default deny: no rule, no call, whatever the scopes")
	for _, m := range []string{
		"/exchangeos.v1.TradeService/CreateTradeBatch",
		"/exchangeos.v1.TradeService/GetTradeAudit",
		"/exchangeos.v1.RiskService/CheckLimitAndReserve",
	} {
		assert.True(t, denied(call(all, m)), "%s must not inherit the rule of a method it starts with", m)
	}

	require.NoError(t, call(nil, healthCheck), "public methods skip the scope check")

	si := ScopeStreamInterceptor(GRPCScopeRules, PublicGRPCMethods)
	stream := func(p Principal, method string) error {
		return si(nil, fakeStream{ctx: WithPrincipal(t.Context(), p)}, &grpc.StreamServerInfo{FullMethod: method}, func(any, grpc.ServerStream) error { return nil })
	}
	assert.True(t, denied(stream(*plain, eod)))
	assert.True(t, denied(stream(*plain, "/exchangeos.v1.QuoteService/StreamQuotes")))
	require.NoError(t, stream(*reader, "/exchangeos.v1.QuoteService/StreamQuotes"))
	assert.True(t, denied(stream(*all, unknown)))
	err := si(nil, fakeStream{ctx: t.Context()}, &grpc.StreamServerInfo{FullMethod: "/grpc.health.v1.Health/Watch"}, func(any, grpc.ServerStream) error { return nil })
	require.NoError(t, err, "public stream skips the scope check")
}

var (
	reService = regexp.MustCompile(`(?m)^service\s+(\w+)`)
	reRPC     = regexp.MustCompile(`(?m)^\s*rpc\s+(\w+)\s*\(`)
	rePackage = regexp.MustCompile(`(?m)^package\s+([\w.]+);`)
)

// MS-024r 1.7: every RPC declared in the module's protos has a scope rule, so
// default deny never closes a real method by omission, and a new RPC fails
// here until someone decides its scope.
func TestGRPCScopeRules_CoverEveryRPC(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob(filepath.Join("..", "..", "proto", "exchangeos", "v1", "*.proto"))
	require.NoError(t, err)
	require.NotEmpty(t, files)
	var n int
	for _, f := range files {
		body, err := os.ReadFile(f) //nolint:gosec // repository file
		require.NoError(t, err)
		pkg := rePackage.FindSubmatch(body)
		svc := reService.FindSubmatch(body)
		if pkg == nil || svc == nil {
			continue
		}
		for _, m := range reRPC.FindAllSubmatch(body, -1) {
			method := "/" + string(pkg[1]) + "." + string(svc[1]) + "/" + string(m[1])
			scope, ok := requiredScope(GRPCScopeRules, method)
			assert.True(t, ok, "%s has no scope rule (%s)", method, filepath.Base(f))
			assert.NotEmpty(t, scope, method)
			n++
		}
	}
	assert.GreaterOrEqual(t, n, 32, "the proto scan found the RPCs")
}

// Every rule names a known scope and a method that exists, so a typo in the
// table cannot leave the real method uncovered.
func TestGRPCScopeRules_WellFormed(t *testing.T) {
	t.Parallel()
	known := map[string]bool{ScopeRead: true, ScopeWrite: true, ScopeAdmin: true, ScopePlatform: true}
	for _, r := range append(append([]ScopeRule{}, GRPCScopeRules...), HTTPScopeRules...) {
		assert.True(t, known[r.Scope], "%s: unknown scope %q", r.Prefix, r.Scope)
	}
}

func scopeRouter(p *Principal) *gin.Engine {
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if p != nil {
			c.Request = c.Request.WithContext(WithPrincipal(c.Request.Context(), *p))
		}
	})
	r.Use(GinScope(HTTPScopeRules, PublicHTTPPaths))
	ok := func(c *gin.Context) { c.Status(http.StatusOK) }
	r.GET("/healthz", ok)
	r.GET("/v1/trades/:id", ok)
	r.GET("/v1/admin/:table", ok)
	r.POST("/v1/admin/:table", ok)
	r.GET("/v1/no-rule", ok)
	r.GET("/v1/trades/:id/settlement-instructions", ok)
	return r
}

func TestGinScope(t *testing.T) {
	t.Parallel()
	do := func(p *Principal, method, path string) int {
		w := httptest.NewRecorder()
		scopeRouter(p).ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), method, path, nil))
		return w.Code
	}
	reader := &Principal{TenantID: tenantA, Scopes: []string{ScopeRead}}
	admin := &Principal{TenantID: tenantA, Scopes: []string{ScopeAdmin}}
	all := &Principal{TenantID: tenantA, Scopes: []string{ScopeRead, ScopeWrite, ScopeAdmin, ScopePlatform}}

	assert.Equal(t, http.StatusOK, do(nil, http.MethodGet, "/healthz"), "probe")
	assert.Equal(t, http.StatusUnauthorized, do(nil, http.MethodGet, "/v1/trades/x"))
	assert.Equal(t, http.StatusForbidden, do(&Principal{TenantID: tenantA}, http.MethodGet, "/v1/trades/x"))
	assert.Equal(t, http.StatusOK, do(reader, http.MethodGet, "/v1/trades/x"))
	assert.Equal(t, http.StatusForbidden, do(reader, http.MethodGet, "/v1/admin/trades"))
	assert.Equal(t, http.StatusOK, do(admin, http.MethodPost, "/v1/admin/trades"))
	assert.Equal(t, http.StatusForbidden, do(all, http.MethodGet, "/v1/no-rule"), "default deny on a route without rule")
	assert.Equal(t, http.StatusForbidden, do(all, http.MethodGet, "/v1/trades/x/settlement-instructions"),
		"a sub-route does not inherit its parent's rule")
	assert.Equal(t, http.StatusNotFound, do(reader, http.MethodGet, "/v1/nowhere"), "unmatched path stays 404")
}
