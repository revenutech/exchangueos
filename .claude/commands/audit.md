---
description: Run integration audit (4 vetores × 13 modulos)
allowed-tools: [Bash, Agent]
---
<!-- GERADO por contexto project · fonte RCTX.024.033.01 (exchangeos:.base/contexto-agente/command/RCTX.024.033.01/bloco.md) · sha256 7af06f17c47715308f6c288e08759e7eda921444c433c60453a517f7603545a3 · 2026-12-29 BRT · não editar: altere o canónico -->

# /audit

Run full integration audit:
1. Matriz 4 vetores × 13 módulos (o roteiro está em `.claude/skills/integration-audit.md`, que não carrega como skill)
2. Kafka ACL consistency
3. CDC consumer registry validation
4. Generate HTML report em .base/plans/00-governance/audits/
