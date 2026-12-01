package dpop

import (
	"context"
	"crypto/sha256"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

// MemoryStore is a ReplayStore for one process (dev, tests, the memory
// backend). It does not protect a service with more than one replica.
type MemoryStore struct {
	mu   sync.Mutex
	seen map[string]time.Time
	now  func() time.Time
}

// NewMemoryStore returns an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{seen: map[string]time.Time{}, now: time.Now}
}

// Consume implements ReplayStore. Expired keys are swept on every call.
func (m *MemoryStore) Consume(_ context.Context, key string, ttl time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	for k, exp := range m.seen {
		if !now.Before(exp) {
			delete(m.seen, k)
		}
	}
	if _, ok := m.seen[key]; ok {
		return false, nil
	}
	m.seen[key] = now.Add(ttl)
	return true, nil
}

// execer is the slice of pgxpool.Pool the CRDB store needs.
type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// consumeSQL inserts the proof's key once: a second insert of the same key
// conflicts and affects no row. Only the SHA-256 of the key is stored (no
// thumbprint, no jti). An expired row still blocks until the TTL job removes
// it, which only extends the refusal of a proof that is stale anyway.
const consumeSQL = `INSERT INTO dpop_replay (tenant_id, key_hash, expires_at) VALUES ($1, $2, $3) ON CONFLICT (tenant_id, key_hash) DO NOTHING`

// CRDBStore is the ReplayStore shared by every replica: the dpop_replay table
// (migration 000015), with CockroachDB row-level TTL on expires_at.
type CRDBStore struct {
	db  execer
	now func() time.Time
}

// NewCRDBStore builds the store over a pool.
func NewCRDBStore(db execer) *CRDBStore {
	return &CRDBStore{db: db, now: time.Now}
}

// tenantKey carries the tenant of the call to the CRDB store.
type tenantKey struct{}

// WithTenant puts the tenant (the token's) in ctx for the replay store.
func WithTenant(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, tenantKey{}, tenantID)
}

// Consume implements ReplayStore. Without a tenant in ctx it refuses.
func (s *CRDBStore) Consume(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	tid, _ := ctx.Value(tenantKey{}).(string)
	if tid == "" {
		return false, errNoTenant
	}
	h := sha256.Sum256([]byte(key))
	tag, err := s.db.Exec(ctx, consumeSQL, tid, h[:], s.now().Add(ttl).UTC())
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

type replayErr string

func (e replayErr) Error() string { return string(e) }

const errNoTenant = replayErr("dpop: replay store needs the tenant of the call")
