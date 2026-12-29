# RCTX.024.064.01 — Rule: modules/*/domain/*.go (`claude-md`)

**Code:** `RCTX.024.064.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/rules/modules-domain.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/rules/modules-domain.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/rules/modules-domain.md`

## O que o arquivo diz

```markdown
---
paths:
  - "modules/**/domain/**/*.go"
---

# Rule: modules/*/domain/*.go

## TDD Obrigatorio
Toda mudanca em domain layer requer test que falha primeiro (Red), implementacao minima (Green), refactor (Refactor).

## Invariants
- Aggregate root e o unico ponto de entrada
- Reference outras aggregates por ID (NUNCA por ponteiro)
- 1 aggregate = 1 transacao DB
- Zero imports de infrastructure

## Required Patterns
- Construtor `NewXxx(...) (*Xxx, error)` com validation
- Method receivers em pointer para aggregate root
- `version` field para optimistic concurrency
- Domain events via `RecordEvent(e)` (flushed via outbox)

## Money & Rates
- `decimal.Decimal` obrigatorio (NUNCA float64)
- Specifications composable (And/Or/Not)

## Cite Source
- Adicionar/modificar RN_FX_NNN: cite no comment + add SHACL shape em `.base/ontology/shapes/bacen-cambio-shapes.ttl (ainda não escrito)`
```
