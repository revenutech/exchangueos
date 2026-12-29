package erasure

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type execCall struct {
	sql  string
	args []any
}

type recordingExecer struct{ calls []execCall }

func (r *recordingExecer) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	r.calls = append(r.calls, execCall{sql, args})
	return pgconn.CommandTag{}, nil
}

// The completion keeps its audit proof and publishes nothing (Allenty 18982).
func TestEmitCompletion_WritesOnlyTheAuditRow(t *testing.T) {
	db := &recordingExecer{}
	a := &PgxAudit{db: db, operatorTenant: uuid.New()}
	evt := CompletionAudit{Ticket: "LGPD-2026-0001", OpsExecuted: 4, RowsTotal: 9, CompletedAt: time.Now()}

	require.NoError(t, a.EmitCompletion(context.Background(), evt))

	require.Len(t, db.calls, 1)
	assert.Contains(t, db.calls[0].sql, "INSERT INTO audit_events")
	assert.False(t, strings.Contains(db.calls[0].sql, "outbox_events"))
	assert.Equal(t, evt.Ticket, db.calls[0].args[1])
	assert.Equal(t, "LGPD_ERASURE_COMPLETED", db.calls[0].args[3])
	var got CompletionAudit
	require.NoError(t, json.Unmarshal(db.calls[0].args[5].([]byte), &got))
	assert.Equal(t, evt.OpsExecuted, got.OpsExecuted)
	assert.Equal(t, evt.RowsTotal, got.RowsTotal)
}
