---
paths:
  - "modules/**/domain/**/*.go"
---
<!-- GERADO por contexto project · fonte RCTX.024.064.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.064.01/bloco.md) · sha256 acd8e85c995661438420aa7670e8e32e0a59a63cd6bd9b4f7f99ab36b0b9ec19 · 2026-12-29 BRT · não editar: altere o canónico -->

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
