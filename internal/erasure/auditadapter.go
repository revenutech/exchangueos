// auditadapter.go — pgxpool-backed AuditEmitter writing per-op rows into
// audit_events, plus one completion row per ticket.
//
// The audit rows are evidence per ISO 27001 control 8.15 (logging) and feed
// the LGPD audit bundle.
package erasure

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Erasure event constants — keep the wire format stable.
const (
	auditSource        = "erasure-worker"
	auditSchemaVersion = "v1"
	auditOpEventType   = "LGPD_ERASURE_OP"
	auditDoneEventType = "LGPD_ERASURE_COMPLETED"
)

// execer is the part of pgxpool.Pool the adapter uses.
type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// PgxAudit implements AuditEmitter against a pgxpool.Pool. Operator tenant
// owns the audit trail — see .base/docs/security/data-
// lifecycle/erasure-workflow.md Stage 3 for the rationale.
type PgxAudit struct {
	db             execer
	operatorTenant uuid.UUID
}

// NewPgxAudit constructs the adapter. operatorTenant is the tenant_id of the
// regulatory operator (typically the platform tenant) — required because the
// audit_events table carries a NOT NULL tenant_id FK.
func NewPgxAudit(pool *pgxpool.Pool, operatorTenant uuid.UUID) *PgxAudit {
	return &PgxAudit{db: pool, operatorTenant: operatorTenant}
}

// EmitOp writes one audit_events row per Operation. The full OpAudit struct
// is serialised into the JSONB payload so downstream auditors can replay
// state without needing to inspect related tables.
func (a *PgxAudit) EmitOp(ctx context.Context, evt OpAudit) error {
	payload, err := json.Marshal(evt)
	if err != nil {
		return fmt.Errorf("audit.op.marshal: %w", err)
	}
	_, err = a.db.Exec(ctx, `
		INSERT INTO audit_events (
			tenant_id, correlation_id, source, event_type, schema_version,
			payload, occurred_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		a.operatorTenant, evt.Ticket, auditSource, auditOpEventType, auditSchemaVersion,
		payload, evt.AppliedAt,
	)
	if err != nil {
		return fmt.Errorf("audit.op.insert: %w", err)
	}
	return nil
}

// EmitCompletion writes the final audit row (LGPD_ERASURE_COMPLETED), the proof
// that the whole ticket was executed. Nothing is published to Kafka: no module
// ever consumed the event (Allenty 18982).
func (a *PgxAudit) EmitCompletion(ctx context.Context, evt CompletionAudit) error {
	payload, err := json.Marshal(evt)
	if err != nil {
		return fmt.Errorf("audit.completion.marshal: %w", err)
	}
	if _, err := a.db.Exec(ctx, `
		INSERT INTO audit_events (
			tenant_id, correlation_id, source, event_type, schema_version,
			payload, occurred_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		a.operatorTenant, evt.Ticket, auditSource, auditDoneEventType, auditSchemaVersion,
		payload, evt.CompletedAt,
	); err != nil {
		return fmt.Errorf("audit.completion.insert: %w", err)
	}
	return nil
}
