# RCTX.024.072.01 — Skill: /fx-pricing-test (`skill`)

**Code:** `RCTX.024.072.01` · subtipo `skill`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/skills/fx-pricing-test.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/skills/fx-pricing-test.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/skills/fx-pricing-test.md`

## O que o arquivo diz

```markdown
---
name: fx-pricing-test
description: Run pricing golden test cases (BIS/CME/PTAX historical data)
allowed-tools: [Bash, Read, Grep]
---

# Skill: /fx-pricing-test

## Trigger
`/fx-pricing-test [--scope <forward|ndf|crossrate|mtm|all>]`

## Workflow
1. Invoke `pricing-quant` agent
2. Run `go test -v ./pkg/pricing/...` (ainda nao ha `TestGolden`)
3. Compare results against `tests/integration/golden/pricing/*.json` (diretorio ainda nao existe)
4. Validate property-based tests (gopter): inverse, round-trip, cross-rate consistency
5. Report: passing/failing per scope + edge cases

## Examples
`/fx-pricing-test` → run all 80+ golden tests
`/fx-pricing-test --scope ndf` → only NDF (BRL onshore PTAX D-1 + offshore D-2)
`/fx-pricing-test --scope crossrate` → only USD pivot triangulation
```
