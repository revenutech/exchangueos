---
name: integration-audit
description: Run 4-vector × 13-module integration audit (Kafka × DB × gRPC × Sync × 13 modulos)
allowed-tools: [Bash, Read, Grep]
---
<!-- GERADO por contexto project · fonte RCTX.024.075.01 (exchangeos:.base/contexto-agente/skill/RCTX.024.075.01/bloco.md) · sha256 c002c0e9674b59386d6b11609a51f91dadd2bf77fe0b32b175e3142200cea709 · 2026-12-29 BRT · não editar: altere o canónico -->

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
