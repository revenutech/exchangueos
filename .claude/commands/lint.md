---
description: Run all linters (Go + Docker + YAML + Markdown)
allowed-tools: [Bash]
---
<!-- GERADO por contexto project · fonte RCTX.024.036.01 (exchangeos:.base/contexto-agente/command/RCTX.024.036.01/bloco.md) · sha256 01833369a1be1efae030e71552f0cabb0f08ec0addbcf2c1c5652ad1e5a55719 · 2026-12-29 BRT · não editar: altere o canónico -->

# /lint

O golangci-lint vai pela fila da máquina (Allenty 9544); os outros podem rodar em paralelo:
- `REVENU_GATE_SEM_BANCO=1 /private/tmp/revenu-gate-pesado.sh exchangeos golangci-lint run ./...`
- hadolint Dockerfile*
- actionlint .github/workflows/*.yml
- yamllint .
- markdownlint .
