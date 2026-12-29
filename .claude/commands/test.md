---
description: Run tests (smart impact-based)
allowed-tools: [Bash]
argument-hint: [unit|<pacote>]
---
<!-- GERADO por contexto project · fonte RCTX.024.041.01 (exchangeos:.base/contexto-agente/command/RCTX.024.041.01/bloco.md) · sha256 40696cb4863b6ae4a960af38b7e04fbd84e2cf15c67eac0bfafa0b182dfed21c · 2026-12-29 BRT · não editar: altere o canónico -->

# /test

Run tests com smart impact analysis (apenas afetados se git diff disponivel):

- Sem args: roda os testes unitários dos pacotes impactados
- `unit`: `REVENU_GATE_SEM_BANCO=1 /private/tmp/revenu-gate-pesado.sh exchangeos go test -race -short ./...`
- `<pacote>`: o mesmo comando, só no pacote dado

Sempre pela fila da máquina (Allenty 9544). Integração, CRUD com banco e e2e (`tests/integration/`, `tests/e2e/`, `task test:e2e`) não rodam sem exceção do dono (Allenty 2397, 4839 e 9564).
