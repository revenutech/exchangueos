---
paths:
  - "pkg/pricing/**/*.go"
---
<!-- GERADO por contexto project · fonte RCTX.024.066.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.066.01/bloco.md) · sha256 ee9c40149ef52b3c5b41b3755fb44cd424187b4e44fb68c38b56c67289476d0f · 2026-12-29 BRT · não editar: altere o canónico -->

# Rule: pkg/pricing/*.go

## Pricing Precision
- `shopspring/decimal` obrigatorio
- 8 decimais internos / 4-5 displayed
- Banker's rounding (half-even)
- NUNCA float64 ou math.* funcoes que retornam float

## Required Tests
- Golden tests com casos reais (BIS, CME, BACEN PTAX) em `tests/integration/golden/pricing/` (diretorio ainda nao existe)
- Property-based tests (gopter): inverse, round-trip, cross-rate consistency
- Benchmark: `ForwardSimple` < 5µs target

## Cite Source
Reference formula iotafinance.com para Forward FX no comment.
