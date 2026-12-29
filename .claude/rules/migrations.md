---
paths:
  - "migrations/*.sql"
---
<!-- GERADO por contexto project · fonte RCTX.024.063.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.063.01/bloco.md) · sha256 2371209dd5cab90333331a543a5e39a43fae4f66e7ae8e5a42a89445c318f942 · 2026-12-29 BRT · não editar: altere o canónico -->

# Rule: migrations/*.sql

## Convention
- Format: `000NNN_descriptive_name.{up,down}.sql`
- Sempre par up + down (rollback)
- Idempotente: `CREATE TABLE IF NOT EXISTS ...`
- Transactional: wrap em `BEGIN; ... COMMIT;`

## CockroachDB Specifics
- UUID PK via `gen_random_uuid()` (avoid hot-spotting)
- NUMERIC(20,8) para rates, NUMERIC(20,2) para money default
- TIMESTAMPTZ UTC obrigatorio
- ENUMs via `CREATE TYPE`
- FK ON DELETE: CASCADE (filhos) ou RESTRICT (refdata)

## Tenant Scoping
- Toda tabela exceto refdata: `tenant_id UUID NOT NULL`

## Sync with ERDs
- O DDL vive so em `migrations/` (nao existe copia em SQL na `.base/`)
- Update Mermaid ERD em `.base/erds/erd-<bc>-domain.md` e a tabela em `.base/erds/index.md`; nenhum ERD fora de `.base/erds/` (Allenty 17703)
