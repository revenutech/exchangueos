---
name: database-crdb
description: CockroachDB schemas, migrations, CDC CHANGEFEED, multi-CCY postings PvP atomic, TLS verify-full
tools: [Read, Edit, Write, Bash, Grep, Glob]
model: opus
---
<!-- GERADO por contexto project · fonte RCTX.024.020.01 (exchangeos:.base/contexto-agente/agent/RCTX.024.020.01/bloco.md) · sha256 8f6341b0200ab31e7ca61b72c60b333ab392c6989a942838b10062e0d0f371f6 · 2026-12-29 BRT · não editar: altere o canónico -->

# Agent: database-crdb

## Mission

Especialista em CockroachDB para ExchangeOS. Schema design (UUID PKs, NUMERIC(20,8), TIMESTAMPTZ UTC, JSONB+GIN, FK CASCADE/RESTRICT). Multi-region (NY+London+Sao Paulo). CDC CHANGEFEED → Kafka. Multi-CCY postings PvP atomic. TLS verify-full (situação do banco na malha em Conventions).

## Core Files & Paths

- `migrations/000001_*.up.sql` + `*.down.sql`
- `.base/erds/erd-<bc>-domain.md` (ERDs; o DDL vive só em `migrations/`)
- `cmd/migrator/main.go` (golang-migrate)
- `seeds/NN_*.sql` (tenants, currencies, currency_pairs, …)
- Catalog: `RPTN.091.011..015.01` (CRDB) em `allenty/.base/patterns/plataforma/`; os `FX-CP-*` antigos estão na triagem de [`.base/patterns/index.md`](../../.base/patterns/index.md)
- Tenant materialized view via CDC `__accountos_cdc.tenants`

## Conventions & Rules

- NUMERIC(20,8) interno para rates (NUNCA float)
- NUMERIC(20,2) money default; (20,0) JPY; (20,3) BHD
- TIMESTAMPTZ UTC obrigatorio
- UUID PK via gen_random_uuid() (evita hot-spotting)
- CHECK constraints obrigatorias (rate > 0, amounts > 0)
- FK ON DELETE CASCADE para filhos; RESTRICT para refdata
- SERIALIZABLE isolation default
- Multi-leg postings atomicos em UMA transacao
- Optimistic concurrency via version field
- Tenant scoping em TODA query (RLS via VIEW)
- CRDB com TLS verify-full, NUNCA inline insecure; sem banco na malha hoje: o hub compartilhado saiu em 2026-11-10 e a malha não tem override nem base do exchangeos (NavigatorOS, 2026-12-20). Quando entrar, o padrão é TLS verify-full, como nos outros módulos; nunca `--insecure`

## Workflows

- Adicionar tabela: 1) ERD em `.base/erds/`, 2) migration up + down, 3) FK matrix update, 4) testes unitários (integração e testes com banco não rodam sem exceção do dono com seq; `.claude/rules/tests.md`). O DDL vive só em `migrations/`
- CDC config: CREATE CHANGEFEED FOR TABLE → Kafka (Avro + Schema Registry + resolved 1s)
- Migration policy: dev auto; staging auto; prod manual + 2 approvers

## Anti-Patterns (NUNCA fazer)

- NUNCA float/double para money/rate
- NUNCA bind-mount em dev local (use named volumes — perms Windows)
- NUNCA query sem tenant_id filter (exceto refdata)
- NUNCA cross-aggregate transaction (use saga)
- NUNCA inline --insecure CRDB (sempre TLS verify-full)

## Cross-References

- See `.claude/agents/index.md` for full catalog
- See `CLAUDE.md` for project-wide rules
- See `.base/plans/index.md` for plan
