# RCTX.024.040.01 — /status (`command`)

**Code:** `RCTX.024.040.01` · subtipo `command`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/commands/status.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/commands/status.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/commands/status.md`

## O que o arquivo diz

```markdown
---
description: Show ExchangeOS project status (git + active milestone + cache health)
allowed-tools: [Bash, Read]
---

# /status

Quick health check do ExchangeOS project:

1. Git status + current branch
2. Active milestone (read .base/plans/milestones/active/)
3. Last 5 commits
4. Lefthook status (installed?)
5. Local stack status (docker compose ps)
6. Cache health (.claude/cache/ size)
```
