# RCTX.024.033.01 — /audit (`command`)

**Code:** `RCTX.024.033.01` · subtipo `command`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/commands/audit.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/commands/audit.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/commands/audit.md`

## O que o arquivo diz

```markdown
---
description: Run integration audit (4 vetores × 13 modulos)
allowed-tools: [Bash, Agent]
---

# /audit

Run full integration audit:
1. Matriz 4 vetores × 13 módulos (o roteiro está em `.claude/skills/integration-audit.md`, que não carrega como skill)
2. Kafka ACL consistency
3. CDC consumer registry validation
4. Generate HTML report em .base/plans/00-governance/audits/
```
