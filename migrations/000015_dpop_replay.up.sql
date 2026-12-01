-- ExchangeOS — 000015: dpop_replay (MS-024r 1.8, RTSK.024.2310.01)
--
-- Consumed DPoP proofs (RFC 9449 §11.1), shared by every replica, so one proof cannot be replayed against another
-- pod. internal/auth/dpop.CRDBStore inserts (tenant_id, key_hash) once with ON CONFLICT DO NOTHING: a second insert
-- of the same proof affects no row and the call is refused. key_hash is the SHA-256 of the key thumbprint and the
-- jti; neither is stored. tenant_id is the token's. No FK to tenants: the tenant's source of truth is the AccountOS,
-- and the replay row must be written before any business row exists.
--
-- Rows expire by CockroachDB row-level TTL on expires_at (proof max age plus leeway, about a minute). A row past
-- expires_at and not yet deleted still refuses its proof, which is stale anyway.
--
-- Idempotent: IF NOT EXISTS.

BEGIN;

CREATE TABLE IF NOT EXISTS dpop_replay (
    tenant_id  UUID        NOT NULL,
    key_hash   BYTES       NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT current_timestamp(),
    CONSTRAINT pk_dpop_replay PRIMARY KEY (tenant_id, key_hash),
    CONSTRAINT ck_dpop_replay_key_hash CHECK (length(key_hash) = 32)
) WITH (ttl_expiration_expression = 'expires_at', ttl_job_cron = '*/5 * * * *');

COMMIT;
