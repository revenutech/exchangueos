---
description: Run all linters (Go + Docker + YAML + Markdown)
allowed-tools: [Bash]
---

# /lint

O golangci-lint vai pela fila da máquina (Allenty 9544); os outros podem rodar em paralelo:
- `REVENU_GATE_SEM_BANCO=1 /private/tmp/revenu-gate-pesado.sh exchangeos golangci-lint run ./...`
- hadolint Dockerfile*
- actionlint .github/workflows/*.yml
- yamllint .
- markdownlint .
