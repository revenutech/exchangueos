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
