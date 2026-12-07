# Local CRUD + Query Guide

> How to inspect + mutate every ExchangeOS table running locally. Two surfaces:
> the REST admin API (`/v1/admin/*`) for app-level operations, and direct CRDB
> SQL for ad-hoc / complex analytics.

## Pre-requisite

Stack up + admin API enabled:

```bash
docker compose -f docker/compose/docker-compose.yml up -d
# EXCHANGEOS_ENABLE_ADMIN_API=true and EXCHANGEOS_AUTH_DEV_BYPASS=true are
# already set in the compose file (dev only; see "Authentication" below).
```

Verify:

```bash
curl -s -H 'Authorization: Bearer dev' http://localhost:8084/v1/admin/_schemas | head -c 200
# → {"count":30,"schemas":[{...}]}
```

## Endpoint catalogue

| Verb | Path | Purpose |
|---|---|---|
| `GET` | `/v1/admin/_schemas` | Catalogue — 30 tables + their PKs + filters + mutability |
| `GET` | `/v1/admin/{table}` | LIST rows. Query params: `limit` (default 100, max 500), `offset`, plus per-table filters |
| `GET` | `/v1/admin/{table}/{id}` | GET row by primary key (+ optional tenant scope) |
| `POST` | `/v1/admin/{table}` | INSERT. JSON body uses schema column names. Unknown keys silently dropped (SQL-injection safe) |
| `PUT` | `/v1/admin/{table}/{id}` | UPDATE matching row. Body is partial; PK + unrecognised columns ignored |
| `DELETE` | `/v1/admin/{table}/{id}` | DELETE row (refdata + runtime). `audit-events` + `outbox-archive` are read-only → 405 |

### Authentication (MS-024r 1.2)

Every HTTP route except `/healthz`, `/readyz` and `/version`, and every gRPC
method except the health service, needs `Authorization: Bearer <token>`.
Tokens are verified against `EXCHANGEOS_TRUSTED_ISSUERS`, a JSON list in the
revenu-common `authn.TrustedIssuer` form (`issuer`, `jwks_url`, `audiences`,
`azp_allowlist`, both required; `types: ["JWT"]` recommended for Keycloak;
optional `algs`): signature, `iss`, `aud`, `azp`,
`exp` and `nbf` are checked, and the tenant is the token's `tenant_id` claim
(a UUID; a header such as `X-Tenant-Id` is ignored). A malformed list, or a
list that accepts Keycloak's `account` client or has an issuer without
`azp_allowlist`, stops the process. Staging trusts three issuers, all with
the platform audience `revenu-platform` (owner decision D4, 2026-08-13; the
`azp_allowlist` of each issuer restricts which clients call the exchangeos):
the Keycloak realm `ledgeros` (services), the Keycloak realm `revenu-mobile`
(the iOS and Android app, for `POST /trades`) and the IdentityOS M2M STS
(RFC 8693 exchange, tenant fixed by its `m2m_tenant_clients` registry). The
STS issuer is shared with the mobile token exchange, so its `azp_allowlist`
names the calling service accounts only. The STS serves its JWKS on the
in-cluster port 8443 with a certificate of the internal CA:
`EXCHANGEOS_JWKS_CA_FILE` points to that PEM bundle, added to the system roots
(TLS 1.3 minimum); an unreadable file or one without a certificate stops the
process. Without the
list every call is refused (401 / `Unauthenticated`). The staging values live
in the baremetal chart values. In dev/test only, `EXCHANGEOS_AUTH_DEV_BYPASS=true`
accepts any bearer as the dev tenant with the `exchangeos:read`,
`exchangeos:write` and `exchangeos:admin` scopes; asked for outside dev/test,
the process refuses to start.

Every route and every gRPC method also demands a scope (MS-024r 1.7, default
deny): `exchangeos:read` for gets, lists, quotes and reference data,
`exchangeos:write` for anything that books, amends, cancels, settles or
records a compliance fact, `exchangeos:admin` for the admin API, the
`AdminService` and `UpdateLimit`, and `exchangeos:platform-admin` for
`EmitSystemEvent`. A method or route without a rule is refused (403 /
`PermissionDenied`) whatever the token carries; the probes and the health
service stay open. The names are provisional until the IdentityOS scope
catalogue.

**DPoP-bound tokens (MS-024r 1.8).** A token with `cnf.jkt` (RFC 9449) is
never accepted as a plain bearer. Over HTTP it needs exactly one `DPoP`
header with a proof signed by that key, for this method and for the PUBLIC
URI the client called at the edge, with `ath` of the token; each proof is
accepted once (shared `dpop_replay` table, migration 000015). The `Authorization` scheme may be `Bearer` (what the edge
forwards) or `DPoP` (RFC 9449), the latter only for a bound token. The htu
is compared with the escaped path as sent. Over gRPC a bound token is
refused. A `cnf` of another kind (mTLS) is refused too.

| Env | Meaning |
|-----|---------|
| `EXCHANGEOS_DPOP_HTU_BASE` | public base of the module at the edge (https), e.g. `https://staging.revenu.api.br/mobile/v1/exchangeos`; unset = every bound token gets 401 |
| `EXCHANGEOS_DPOP_STRIP_PREFIX` | module path prefix replaced by the base, e.g. `/v1` |
| `EXCHANGEOS_DPOP_REQUIRED_ISSUERS` | comma-separated `issuer` values (each a trusted issuer) whose tokens must carry `cnf.jkt`, e.g. the revenu-mobile realm |

The edge prefix is to be confirmed by the GatewayOS when the edge route is
opened; until then leave the base unset.

On gRPC, every `tenant_id` in the request (the `TenantContext` and nested copies such as `PayInInstruction.tenant_id`) is bound to the token: another tenant is refused with `PermissionDenied`, an empty one is filled, and `actor_id` becomes the token subject. Calls by id answer `NotFound` for another tenant's record, the same as for an absent one.

gRPC reflection is off by default; `EXCHANGEOS_GRPC_REFLECTION=true` turns it
on in dev/test only (refused elsewhere).

### Tenant scoping

Tenant-scoped tables auto-filter by the tenant of the verified token; with the
dev bypass that is the dev tenant (`00000000-0000-5000-8000-000000000001`).
`X-Tenant-Id` is ignored, and so is any `tenant_id` in a POST or PUT body: a
row is always written to the caller's tenant and can never be moved to
another one.

### Allowlisted filters

Each table exposes a small set of filter columns. Anything else is silently
ignored. Inspect with:

```bash
curl -s -H 'Authorization: Bearer dev' http://localhost:8084/v1/admin/_schemas | jq '.schemas[] | {url, filters}'
```

## Examples

### LIST first 3 active currencies

```bash
curl -s -H 'Authorization: Bearer dev' 'http://localhost:8084/v1/admin/currencies?active=true&limit=3' | jq
```

```json
{
  "count": 3,
  "items": [
    {"code":"AUD","cls_eligible":true,"minor_units":2,...},
    {"code":"BHD","cls_eligible":false,"minor_units":3,...},
    ...
  ]
}
```

### LIST settled trades

```bash
curl -s -H 'Authorization: Bearer dev' 'http://localhost:8084/v1/admin/fx-trades?status=SETTLED' | jq
```

### GET specific trade

```bash
curl -s -H 'Authorization: Bearer dev' http://localhost:8084/v1/admin/fx-trades/33333333-0000-5000-8000-000000000001 | jq
```

### POST a new currency

```bash
curl -s -X POST -H 'Authorization: Bearer dev' -H 'Content-Type: application/json' \
  -d '{"code":"XTS","name":"Test","minor_units":2,"cls_eligible":false,"cfets_eligible":false,"active":true}' \
  http://localhost:8084/v1/admin/currencies
# → {"status":"created","table":"currencies"}
```

### PUT to flip status

```bash
curl -s -X PUT -H 'Authorization: Bearer dev' -H 'Content-Type: application/json' \
  -d '{"active":false}' \
  http://localhost:8084/v1/admin/currencies/XTS
# → {"status":"updated","table":"currencies","id":"XTS"}
```

### DELETE refdata

```bash
curl -s -X DELETE -H 'Authorization: Bearer dev' http://localhost:8084/v1/admin/currencies/XTS
# → {"status":"deleted","table":"currencies","id":"XTS"}
```

### Read-only tables

```bash
curl -s -X POST -H 'Authorization: Bearer dev' http://localhost:8084/v1/admin/audit-events
# → HTTP 405 — audit_events is read-only (regulatory)
```

## Direct CRDB access

For ad-hoc SQL (joins, aggregates, complex filters) the REST surface won't fit.
Use the `cockroach sql` CLI inside the running container:

```bash
docker exec -it exchangeos-crdb cockroach sql --insecure --host=crdb --database=exchangeos
```

Sample queries:

```sql
-- Trade volume by pair (last 30 days)
SELECT bought_currency || sold_currency AS pair, count(*) AS cnt, sum(bought_amount) AS notional
FROM fx_trades
WHERE trade_date > now() - INTERVAL '30 days'
GROUP BY pair ORDER BY cnt DESC;

-- CLS cycle health (last 5 cycles)
SELECT cycle_date, status,
       (SELECT count(*) FROM cls_cycle_trades cct WHERE cct.cycle_id = c.cycle_id) AS trade_count,
       closed_at - opened_at AS duration
FROM cls_cycles c
ORDER BY cycle_date DESC LIMIT 5;

-- Outbox health
SELECT 
  (SELECT count(*) FROM outbox_events WHERE dispatched_at IS NULL) AS pending,
  (SELECT count(*) FROM outbox_events WHERE dispatched_at IS NOT NULL) AS in_table_dispatched,
  (SELECT count(*) FROM outbox_dispatched_archive) AS in_archive,
  (SELECT count(*) FROM outbox_events WHERE attempt_count > 0 AND dispatched_at IS NULL) AS failed;

-- Risk: which limits are > 50% utilised?
SELECT limit_type, scope, cap, utilised, ROUND(utilised / cap * 100, 2) AS pct
FROM risk_limits
WHERE utilised >= cap * 0.5
ORDER BY pct DESC;

-- Compliance: count BACEN reports by status
SELECT report_type, status, count(*)
FROM bacen_reports
GROUP BY report_type, status
ORDER BY report_type, status;
```

## Smoke

`scripts/smoke-crud.sh` LISTs every exposed table and asserts `count >= MIN_ROWS`
(default 5):

```bash
bash scripts/smoke-crud.sh
# → ✅ All 30 tables satisfy minimum 5 rows.
```

CI / canary gate variant:

```bash
EXCHANGEOS_BASE_URL=https://api-staging.exchangeos.revenu.tech \
MIN_ROWS=100 bash scripts/smoke-crud.sh
```

## Integration tests

```bash
go test -tags integration ./tests/integration/admin_crud_test.go -v
```

Covers the full POST → GET → PUT → GET → DELETE lifecycle + read-only
enforcement + 404 mapping + filter correctness + pagination integrity.

## Production safety

In production environments:

- The compose file sets `EXCHANGEOS_ENABLE_ADMIN_API=true` for **local dev only**
- The API **refuses to start** when `EXCHANGEOS_ENABLE_ADMIN_API=true` and `EXCHANGEOS_ENV` is not exactly `dev` or `test` (`internal/devsurface`, MS-024r 1.1 and 1.2; `development` is refused because the baremetal develop environment uses that name). Any flag value other than `true`, `false` or empty also stops the start.
- Error bodies are generic (`internal error`, `conflict`, or the package's own bad-request message); SQL text and driver errors go only to the server log (MS-024r 1.3).
- Production Helm values MUST set `--set api.adminApiEnabled=false`
- Even if enabled, the production Helm template ADDs `oauth2-proxy` in front of `/v1/admin/*` requiring the `exchangeos:admin` scope
- The `exchangeos_app` runtime DB role has SELECT/INSERT/UPDATE/DELETE but the admin operator should bind a **separate** DB role (`exchangeos_admin_ro` for inspection, `exchangeos_admin_rw` for mutations) gated by RBAC

See `.base/docs/security/iso27001-controls-mapping.md` § 5.15 (access control) for the
full production hardening requirements before enabling.

## Cross-references

- [`scripts/smoke-crud.sh`](../../../scripts/smoke-crud.sh) — count assertion smoke
- [`tests/integration/admin_crud_test.go`](../../../tests/integration/admin_crud_test.go) — round-trip
- [`internal/adminapi/registry.go`](../../../internal/adminapi/registry.go) — 30-table source of truth
- [`internal/adminapi/handler.go`](../../../internal/adminapi/handler.go) — CRUD impl
- [`seeds/`](../../../seeds/) — 14 SQL seed files
- [`migrations/`](../../../migrations/) — 9 CRDB migrations
