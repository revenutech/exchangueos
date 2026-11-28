package adminapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

// gin.SetMode writes package globals; set it once, not from parallel tests.
func init() { gin.SetMode(gin.TestMode) }

// MS-024r 1.3 (RTSK.024.2303.01): error bodies never carry SQL text or the raw
// database error; the detail goes to the server log only.
func TestRespondErr_NeverLeaksSQLOrDriverError(t *testing.T) {
	t.Parallel()
	const driverMsg = `ERROR: duplicate key value violates unique constraint "trades_pkey" (SQLSTATE 23505) SELECT * FROM trades WHERE tenant_id = $1`

	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{"conflict wraps driver error", fmt.Errorf("%w: %w", errConflict, errors.New(driverMsg)), http.StatusConflict, "conflict"},
		{"plain driver error", errors.New(driverMsg), http.StatusInternalServerError, "internal error"},
		{"bad request keeps own message", fmt.Errorf("%w: no recognised columns in body", errBadRequest), http.StatusBadRequest, "bad request: no recognised columns in body"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			core, logs := observer.New(zap.DebugLevel)
			h := &Handler{log: zap.New(core)}
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/admin/trades", nil)

			h.respondErr(c, tc.err)

			require.Equal(t, tc.wantStatus, w.Code)
			var body map[string]any
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			assert.Equal(t, map[string]any{"error": tc.wantBody}, body, "only the error key, no sql")
			assert.False(t, strings.Contains(w.Body.String(), "SELECT"), "body leaks SQL")
			assert.False(t, strings.Contains(w.Body.String(), "SQLSTATE"), "body leaks driver error")
			require.Equal(t, 1, logs.Len(), "detail must be logged server-side")
		})
	}
}

func TestErrConflict_MessageIsGeneric(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "conflict", errConflict.Error())
	assert.Equal(t, "bad request", errBadRequest.Error())
}

// IdentityOS review of b3d4bb3, point 2: a unique_violation's Detail carries
// the row values (PII). The log keeps SQLSTATE and constraint, never Detail.
func TestRespondErr_LogOmitsDriverDetail(t *testing.T) {
	t.Parallel()
	pgErr := &pgconn.PgError{
		Code:           "23505",
		ConstraintName: "parties_email_key",
		TableName:      "parties",
		Message:        "duplicate key value violates unique constraint \"parties_email_key\"",
		Detail:         "Key (email)=(fulana@example.com) already exists.",
	}
	core, logs := observer.New(zap.DebugLevel)
	h := &Handler{log: zap.New(core)}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/admin/parties", nil)

	h.respondErr(c, fmt.Errorf("%w: %w", errConflict, pgErr))

	require.Equal(t, http.StatusConflict, w.Code)
	require.Equal(t, 1, logs.Len())
	entry := logs.All()[0]
	ctx := entry.ContextMap()
	assert.Equal(t, "23505", ctx["sqlstate"])
	assert.Equal(t, "parties_email_key", ctx["constraint"])
	dump := fmt.Sprintf("%s %v", entry.Message, ctx)
	assert.NotContains(t, dump, "fulana@example.com", "log leaks row values from Detail")
	assert.NotContains(t, w.Body.String(), "fulana@example.com")
}
