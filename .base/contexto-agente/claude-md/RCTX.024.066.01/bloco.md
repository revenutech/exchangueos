# RCTX.024.066.01 — Rule: pkg/pricing/*.go (`claude-md`)

**Code:** `RCTX.024.066.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/rules/pkg-pricing.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/rules/pkg-pricing.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/rules/pkg-pricing.md`

## O que o arquivo diz

```markdown
---
paths:
  - "pkg/pricing/**/*.go"
---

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
```
