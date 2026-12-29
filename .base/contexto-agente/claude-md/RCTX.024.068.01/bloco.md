# RCTX.024.068.01 — Rule: tests/**/*_test.go (`claude-md`)

**Code:** `RCTX.024.068.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/rules/tests.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/rules/tests.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/rules/tests.md`

## O que o arquivo diz

```markdown
---
paths:
  - "**/*_test.go"
---

# Rule: tests/**/*_test.go

## TDD Conventions
- Test name cita RN_FX_NNN quando aplicavel (`TestRN_FX_010_PvP_CLS_Eligible`)
- Table-driven tests preferido
- `testify/require` para fatal preconditions; `assert` para non-fatal
- `t.Parallel()` para concurrent safe tests
- `t.TempDir()` em vez de manual dirs
- `t.Cleanup()` em vez de defer

## O que se roda (Allenty 2397, 4839 e 9564; Allenty 9544)
- Só testes unitários contam como prova: `go test -short`, sem banco, contêiner, Kafka ou rede.
- Mutante manual unitário vale: reverter a correção, ver o teste unitário falhar e restaurar.
- Proibidos sem exceção do dono com seq: testes de integração e e2e, testes com banco (CRDB ou Postgres efêmero), mutation-gate, N2 completo e CI longo (act).
- Todo `go test` e `golangci-lint` roda pela fila da máquina: `REVENU_GATE_SEM_BANCO=1 /private/tmp/revenu-gate-pesado.sh exchangeos <comando…>`. O `run.sh` do CI local já entra na fila.

## Testes de integração e e2e existentes
- Os arquivos com `//go:build integration` (`tests/integration/`) e `//go:build e2e` (`tests/e2e/`) ficam no repositório, mas não rodam sem exceção do dono.
- Se um dia rodarem, valem as convenções antigas: testcontainers com TLS verify-full, schema por teste e `require.Eventually` (nunca `time.Sleep`).

## Coverage Gate
- Domain: piso 80% (bloqueia), meta 90%
- Application: piso 70%
- O N2 compara a cobertura do head com a da base (catraca). Piso não atingido vira dívida da MS de testes.
```
