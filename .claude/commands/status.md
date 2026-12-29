---
description: Show ExchangeOS project status (git + active milestone + cache health)
allowed-tools: [Bash, Read]
---
<!-- GERADO por contexto project · fonte RCTX.024.040.01 (exchangeos:.base/contexto-agente/command/RCTX.024.040.01/bloco.md) · sha256 0d78730c6c295a74e3fb05e3944e5829811d918ef13c127e951c2959dc4b9fd7 · 2026-12-29 BRT · não editar: altere o canónico -->

# /status

Quick health check do ExchangeOS project:

1. Git status + current branch
2. Active milestone (read .base/plans/milestones/active/)
3. Last 5 commits
4. Lefthook status (installed?)
5. Local stack status (docker compose ps)
6. Cache health (.claude/cache/ size)
