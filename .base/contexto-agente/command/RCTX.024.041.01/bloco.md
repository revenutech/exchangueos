# RCTX.024.041.01 — /test (`command`)

**Code:** `RCTX.024.041.01` · subtipo `command`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/commands/test.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/commands/test.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/commands/test.md`

## O que o arquivo diz

```markdown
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
```
