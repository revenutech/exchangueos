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
