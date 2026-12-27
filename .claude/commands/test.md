---
description: Run tests (smart impact-based)
allowed-tools: [Bash]
argument-hint: [unit|<pacote>]
---

# /test

Run tests com smart impact analysis (apenas afetados se git diff disponivel):

- Sem args: roda os testes unitários dos pacotes impactados
- `unit`: `REVENU_GATE_SEM_BANCO=1 /private/tmp/revenu-gate-pesado.sh exchangeos go test -race -short ./...`
- `<pacote>`: o mesmo comando, só no pacote dado

Sempre pela fila da máquina (Allenty 9544). Integração, CRUD com banco e e2e (`tests/integration/`, `tests/e2e/`, `task test:e2e`) não rodam sem exceção do dono (Allenty 2397, 4839 e 9564).
