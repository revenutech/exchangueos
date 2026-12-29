# RCTX.024.063.01 — Rule: migrations/*.sql (`claude-md`)

**Code:** `RCTX.024.063.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/rules/migrations.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/rules/migrations.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/rules/migrations.md`

## O que o arquivo diz

```markdown
---
paths:
  - "migrations/*.sql"
---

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
```
