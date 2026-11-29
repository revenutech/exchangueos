package adminapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/revenutech/exchangeos/internal/auth"
)

const (
	tenantCol = "tenant_id"
	tenantA   = "11111111-1111-4111-8111-111111111111"
	tenantB   = "22222222-2222-4222-8222-222222222222"
)

func adminCtx(t *testing.T, p *auth.Principal) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/admin/trades", nil)
	req.Header.Set("X-Tenant-Id", tenantB)
	if p != nil {
		req = req.WithContext(auth.WithPrincipal(req.Context(), *p))
	}
	c.Request = req
	return c, w
}

// MS-024r 1.2: no principal → 401; principal without the admin scope → 403.
func TestRequireAdmin(t *testing.T) {
	t.Parallel()
	c, w := adminCtx(t, nil)
	RequireAdmin(c)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.True(t, c.IsAborted())

	c, w = adminCtx(t, &auth.Principal{TenantID: tenantA})
	RequireAdmin(c)
	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.True(t, c.IsAborted())

	c, _ = adminCtx(t, &auth.Principal{TenantID: tenantA, Scopes: []string{AdminScope}})
	RequireAdmin(c)
	assert.False(t, c.IsAborted())
}

// MS-024r 1.2: the tenant comes from the token; X-Tenant-Id is ignored, and
// without a principal there is no fallback tenant.
func TestTenantOf_IgnoresHeader(t *testing.T) {
	t.Parallel()
	c, _ := adminCtx(t, &auth.Principal{TenantID: tenantA})
	assert.Equal(t, tenantA, tenantOf(c))

	c, _ = adminCtx(t, nil)
	assert.Empty(t, tenantOf(c), "no dev-tenant fallback")
}

// MS-024r 1.2: a body can neither insert into nor move a row to another tenant.
func TestTenantColumn_NeverFromBody(t *testing.T) {
	t.Parallel()
	s := Schema{Table: "trades", PK: "trade_id", TenantColumn: tenantCol}
	body := map[string]any{tenantCol: tenantB, "status": "NEW"}
	scopeInsertBody(body, s, tenantA)
	assert.Equal(t, tenantA, body[tenantCol])

	cols := map[string]bool{"trade_id": true, tenantCol: true, "status": true}
	assert.False(t, updatable(tenantCol, cols, s))
	assert.False(t, updatable("trade_id", cols, s))
	assert.True(t, updatable("status", cols, s))
	assert.False(t, updatable("unknown", cols, s))
	require.True(t, updatable(tenantCol, cols, Schema{PK: "id"}), "untenanted tables keep their columns")
}
