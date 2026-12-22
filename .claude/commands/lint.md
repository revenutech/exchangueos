---
description: Run all linters (Go + Docker + YAML + Markdown)
allowed-tools: [Bash]
---

# /lint

Roda todos linters em paralelo:
- golangci-lint, pela fila da máquina (DV 9544): `REVENU_GATE_SEM_BANCO=1 /private/tmp/revenu-gate-pesado.sh exchangeos golangci-lint run ./...`
- hadolint Dockerfile*
- actionlint .github/workflows/*.yml
- yamllint .
- markdownlint .
