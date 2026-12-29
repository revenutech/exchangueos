# RCTX.024.032.01 — /agent (`command`)

**Code:** `RCTX.024.032.01` · subtipo `command`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/commands/agent.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/commands/agent.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/commands/agent.md`

## O que o arquivo diz

```markdown
---
description: Invoke a specialized subagent (15 disponiveis)
allowed-tools: [Agent]
argument-hint: <agent-name> <prompt>
---

# /agent

Invoca subagent especializado:

`/agent fx-domain "Refactor FXTrade aggregate to support multi-leg swap"`
`/agent bacen-compliance "Validate trade 12345 against all BACEN rules"`
`/agent pricing-quant "Add new NDF formula for INR"`

Agents disponiveis: fx-domain, iso20022, bacen-compliance, pricing-quant, cls-settlement, cfets-confirmation, ontology-shacl, database-crdb, kafka-flink, iam-security, observability-otel, testing-qa, devsecops-cicd, infra-k8s-terraform, cross-platform.
```
