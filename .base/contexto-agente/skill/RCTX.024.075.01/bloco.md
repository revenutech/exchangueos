# RCTX.024.075.01 — Skill: /integration-audit (`skill`)

**Code:** `RCTX.024.075.01` · subtipo `skill`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/skills/integration-audit.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/skills/integration-audit.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/skills/integration-audit.md`

## O que o arquivo diz

```markdown
---
name: integration-audit
description: Run 4-vector × 13-module integration audit (Kafka × DB × gRPC × Sync × 13 modulos)
allowed-tools: [Bash, Read, Grep]
---

# Skill: /integration-audit

## Trigger
`/integration-audit`

## Workflow
1. Verify a integracao de cada um dos 13 modulos (nao existe `pkg/integration/`; procurar os clientes em `internal/` e `pkg/`)
2. Validate Kafka ACLs Terraform vs Topics catalog
3. Validate CDC consumer registry consistency
4. Validate gRPC service discovery + LB config
5. Validate schema evolution policy compliance (proto v1/v2 + Avro BACKWARD)
6. Validate saga compensation matrix
7. Validate integration test coverage
8. Generate HTML report em `.base/plans/00-governance/audits/integration-audit-<date>.html`
9. Post summary no Slack #exchangeos-platform
```
