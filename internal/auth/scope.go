package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Scopes of the module (MS-024r 1.2 and 1.7). The audience is the platform's
// shared `revenu-platform` (owner decision D4, Allenty 5537), so a token asked for
// another service passes the audience check: what keeps it out of the
// exchangeos is the azp allowlist and these service-prefixed scopes
// (IdentityOS review, 2026-12-01). The names are provisional until the
// IdentityOS scope catalogue (MS-092 1.3); the client scopes live in Keycloak.
const (
	// ScopeRead reads trades, quotes, positions, reference data and reports.
	ScopeRead = "exchangeos:read"
	// ScopeWrite books, amends, cancels, settles and records compliance facts.
	ScopeWrite = "exchangeos:write"
	// ScopeAdmin is the bank-level admin scope (the admin API, AdminService and limits).
	ScopeAdmin = "exchangeos:admin"
	// ScopePlatform is for calls whose effect is global to every bank.
	ScopePlatform = "exchangeos:platform-admin"
)

// ScopeRule demands Scope for one method (or route). Prefix matches by
// equality, except when it ends in "/": then it is an explicit wildcard for
// every name under it (the AdminService, the admin API). A new RPC named
// CreateTradeBatch therefore does NOT inherit CreateTrade's rule (IdentityOS T3
// review of f486edb): it stays refused until it gets its own.
type ScopeRule struct {
	Prefix string
	Scope  string
}

// GRPCScopeRules are the scope rules of the gRPC surface. The first matching
// rule wins, so the most specific comes first. A method with no rule is
// refused (default deny, MS-024r 1.7): a new RPC is closed until it gets one,
// and TestGRPCScopeRules_CoverEveryRPC fails until then.
var GRPCScopeRules = []ScopeRule{
	{Prefix: "/exchangeos.v1.AdminService/EmitSystemEvent", Scope: ScopePlatform},
	{Prefix: "/exchangeos.v1.AdminService/", Scope: ScopeAdmin},
	{Prefix: "/exchangeos.v1.RiskService/UpdateLimit", Scope: ScopeAdmin},

	{Prefix: "/exchangeos.v1.AmendmentService/ProposeAmendment", Scope: ScopeWrite},
	{Prefix: "/exchangeos.v1.AmendmentService/ApproveAmendment", Scope: ScopeWrite},
	{Prefix: "/exchangeos.v1.AmendmentService/ListAmendments", Scope: ScopeRead},

	{Prefix: "/exchangeos.v1.ComplianceService/ClassifyOperation", Scope: ScopeWrite},
	{Prefix: "/exchangeos.v1.ComplianceService/ComputeIOF", Scope: ScopeWrite},
	{Prefix: "/exchangeos.v1.ComplianceService/SubmitBACENReport", Scope: ScopeWrite},
	{Prefix: "/exchangeos.v1.ComplianceService/ScreenCounterparty", Scope: ScopeWrite}, // records the screening

	{Prefix: "/exchangeos.v1.PositionService/GetPosition", Scope: ScopeRead},
	{Prefix: "/exchangeos.v1.PositionService/ListPositions", Scope: ScopeRead},
	{Prefix: "/exchangeos.v1.PositionService/RecomputePositions", Scope: ScopeWrite},

	{Prefix: "/exchangeos.v1.QuoteService/GetQuote", Scope: ScopeRead},
	{Prefix: "/exchangeos.v1.QuoteService/StreamQuotes", Scope: ScopeRead},
	{Prefix: "/exchangeos.v1.QuoteService/AcceptQuote", Scope: ScopeWrite},

	{Prefix: "/exchangeos.v1.RefDataService/ListCurrencies", Scope: ScopeRead},
	{Prefix: "/exchangeos.v1.RefDataService/GetCalendar", Scope: ScopeRead},
	{Prefix: "/exchangeos.v1.RefDataService/ResolveBIC", Scope: ScopeRead},
	{Prefix: "/exchangeos.v1.RefDataService/GetSSI", Scope: ScopeRead},

	{Prefix: "/exchangeos.v1.RiskService/CheckLimit", Scope: ScopeRead},
	{Prefix: "/exchangeos.v1.RiskService/GetExposure", Scope: ScopeRead},

	{Prefix: "/exchangeos.v1.SettlementService/OpenCycle", Scope: ScopeWrite},
	{Prefix: "/exchangeos.v1.SettlementService/SubmitPayIn", Scope: ScopeWrite},
	{Prefix: "/exchangeos.v1.SettlementService/GetNetReport", Scope: ScopeRead},
	{Prefix: "/exchangeos.v1.SettlementService/CloseCycle", Scope: ScopeWrite},

	{Prefix: "/exchangeos.v1.TradeService/CreateTrade", Scope: ScopeWrite},
	{Prefix: "/exchangeos.v1.TradeService/GetTrade", Scope: ScopeRead},
	{Prefix: "/exchangeos.v1.TradeService/ListTrades", Scope: ScopeRead},
	{Prefix: "/exchangeos.v1.TradeService/CancelTrade", Scope: ScopeWrite},
	{Prefix: "/exchangeos.v1.TradeService/SettleTrade", Scope: ScopeWrite},
}

// HTTPScopeRules are the scope rules of the HTTP surface, matched against
// "<METHOD> <route template>" (gin FullPath). A route with no rule is refused.
var HTTPScopeRules = []ScopeRule{
	{Prefix: "GET /v1/refdata/currencies", Scope: ScopeRead},
	{Prefix: "GET /v1/trades/:id", Scope: ScopeRead},
	{Prefix: "GET /v1/admin/", Scope: ScopeAdmin},
	{Prefix: "POST /v1/admin/", Scope: ScopeAdmin},
	{Prefix: "PUT /v1/admin/", Scope: ScopeAdmin},
	{Prefix: "DELETE /v1/admin/", Scope: ScopeAdmin},
}

// requiredScope returns the scope name needs, and false when no rule covers it.
func requiredScope(rules []ScopeRule, name string) (string, bool) {
	for _, r := range rules {
		if r.matches(name) {
			return r.Scope, true
		}
	}
	return "", false
}

func (r ScopeRule) matches(name string) bool {
	if strings.HasSuffix(r.Prefix, "/") {
		return strings.HasPrefix(name, r.Prefix)
	}
	return name == r.Prefix
}

func checkScope(ctx context.Context, rules []ScopeRule, method string) error {
	p, ok := FromContext(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "unauthenticated")
	}
	need, ok := requiredScope(rules, method)
	if !ok || !p.HasScope(need) {
		return status.Error(codes.PermissionDenied, "forbidden")
	}
	return nil
}

// ScopeUnaryInterceptor runs after authentication: outside public, a call
// whose method has no rule, or whose token lacks the rule's scope, is refused
// with PermissionDenied.
func ScopeUnaryInterceptor(rules []ScopeRule, public map[string]bool) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		if !public[info.FullMethod] {
			if err := checkScope(ctx, rules, info.FullMethod); err != nil {
				return nil, err
			}
		}
		return h(ctx, req)
	}
}

// ScopeStreamInterceptor is ScopeUnaryInterceptor for streams.
func ScopeStreamInterceptor(rules []ScopeRule, public map[string]bool) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, h grpc.StreamHandler) error {
		if !public[info.FullMethod] {
			if err := checkScope(ss.Context(), rules, info.FullMethod); err != nil {
				return err
			}
		}
		return h(srv, ss)
	}
}

// GinScope runs after Gin (authentication): outside public, a matched route
// with no rule, or whose token lacks the rule's scope, gets 403. An unmatched
// path is left to the router's 404.
func GinScope(rules []ScopeRule, public map[string]bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		route := c.FullPath()
		if public[c.Request.URL.Path] || route == "" {
			c.Next()
			return
		}
		p, ok := FromContext(c.Request.Context())
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthenticated"})
			return
		}
		need, ok := requiredScope(rules, c.Request.Method+" "+route)
		if !ok || !p.HasScope(need) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}
