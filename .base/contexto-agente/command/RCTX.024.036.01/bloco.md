# RCTX.024.036.01 — /lint (`command`)

**Code:** `RCTX.024.036.01` · subtipo `command`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/commands/lint.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/commands/lint.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/commands/lint.md`

## O que o arquivo diz

```markdown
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
```
