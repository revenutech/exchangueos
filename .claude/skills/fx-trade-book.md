---
name: fx-trade-book
description: Book a new FX trade end-to-end (pre-trade validations + book + post-trade)
allowed-tools: [Bash, Read, Edit, Grep, Glob]
---
<!-- GERADO por contexto project · fonte RCTX.024.073.01 (exchangeos:.base/contexto-agente/skill/RCTX.024.073.01/bloco.md) · sha256 cde7e1f4298ac1d1a32553d1b114381ff4dd7b35ad5d9086296d5e0c65dffbd1 · 2026-12-29 BRT · não editar: altere o canónico -->

# Skill: /fx-trade-book

## Trigger
`/fx-trade-book <ccy_pair> <amount> <counterparty> <type>`

## Workflow
1. **Pre-trade validation** (agentes como referencia; delegar so trilhas grandes e independentes, `CLAUDE.md`)
   - `bacen-compliance` → sanctions + finalidade (Anexos III a VIII da Res. BCB 277)
   - `iam-security` → tenant resolution + scope check (`exchangeos:trade:write`)
   - `pricing-quant` → get current CIP forward rate via PTAX
   - `database-crdb` → AccountOS multi-CCY balance check
2. **Book trade** (`fx-domain` agent)
   - Build FXTrade aggregate via `domain.NewFXTrade(...)`
   - Validate invariants (rate > 0, value_date >= trade_date, NDF requires fixing)
   - Save via repository + outbox event
3. **Post-trade**
   - `cls-settlement` ou `cfets-confirmation` (rota via Organisation Router)
   - `bacen-compliance` → registro no Sistema Cambio + IOF calc + codigo SCE-IED/SCE-Credito if applicable
   - `observability-otel` → emit trade.booked event + span
   - `kafka-flink` → publish no topico derivado do identificador da mensagem (`.claude/rules/identificadores-de-mensagem.md`)
4. **Validate audit** (`testing-qa`)
   - Audit log Merkle chain valid

## Example
`/fx-trade-book USDBRL 100000 itau spot`
