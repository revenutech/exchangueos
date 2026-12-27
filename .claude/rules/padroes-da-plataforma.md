<!-- GERADO por contexto project · fonte RPTN (catálogo da plataforma), matriz MS-018 6.2, RRUL.091.026.01, RRUL.091.027.01 · sha256 b5d63245788a69fbcb96fb7e7c1fead80209eaff97465c68e70c87bcce20efa3 · 2026-12-21 BRT · não editar: altere o canónico -->
# Padrões da plataforma que valem neste repo (exchangeos)

Quando perguntarem «como fazemos X aqui» (ou antes de escrever código que toca um destes temas):

1. Responda pelo padrão, **pelo código** (`RPTN…`, e o alias `PTN-NNN`), com o **estado**: ACEITE ou PROPOSTO. Um padrão descreve; quem obriga é a regra (RN_CTX_027).
2. Cite **o exemplo pelo caminho e pelo sha**: o deste repo, se houver; senão, o canónico da tabela.
3. Leia o padrão inteiro antes de propor: `revenu://padrao/<código>` ou `revenu_artefato` (`secao="Solução"`, `secao="Exemplo real"`). Para o que não está nesta lista, `revenu_contexto` (com `modulo=exchangeos` para o que é só deste módulo).
4. O que o padrão marca «sem exemplo» não existe no código: não o cite como feito.
5. Precedência: fundação → ontologia → ADR → **padrão** → regra → fluxo. Um padrão local que contrarie um destes perde para ele.

Medido na matriz da MS-018 6.2 (`exchangeos` em `origin/develop` = `5f081e2`, 2026-12-20): **sim** = alcançável a partir de `cmd/` com chamador de produção; **parcial** = há código sem chamador alcançável; **exemplo no padrão** = fora da matriz (PTN-024 em diante, ou o repo fora dela), mas o padrão cita este repo.

## eda (2)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.004.01` | PTN-004 | Versionamento de eventos | ACEITE (envelope à parte); identificador, subject e `ce_type` juntos com emissão dupla PROPOSTO (MS-018 6.5); upcaster PROPOSTO, sem exemplo | sim | `internal/erasure/auditadapter.go:22` @ `5f081e2` (matriz) | ledgeros `src/internal/outbox/envelope.go:11` @ `2ed0352cd` |
| `RPTN.091.006.01` | PTN-006 | Outbox transacional | ACEITE (decisões da unificação em 2026-12-07, MS-018 6.5; publicador no PTN-032) | sim | `internal/erasure/auditadapter.go:95` @ `5f081e2` (matriz) | financeos-revenu `internal/worker/outbox_processor.go:17` @ `1b6aedf8` |

## kafka (1)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.019.01` | PTN-019 | Mensageria Kafka — tópico, chave, grupo, produtor e offset | PROPOSTO (O160; forma com ADRs ACCEPTED no ledgeros desde 2026-10-28, MS-018 6.5) | sim | `pkg/outbox/kafka/publisher.go:10` @ `5f081e2` (matriz) | revenu-common `iso20022/messageid.go:210` @ `4c3b29d` |

## cockroachdb (2)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.012.01` | PTN-012 | CockroachDB — chaves primárias e índices | ACEITE (PK com tenant); resto PROPOSTO | sim | `migrations/000015_dpop_replay.up.sql:21` @ `5f081e2` (matriz) | investos-revenu `migrations/000087_tokenization_tenant_flags.up.sql:16` @ `780b27fc` |
| `RPTN.091.015.01` | PTN-015 | CockroachDB — TTL de linha | ACEITE | sim | `migrations/000015_dpop_replay.up.sql:23` @ `5f081e2` (matriz) | accountos-revenu `migrations/000017_inbox_events.up.sql:19` @ `0875cfe0` |

## ddd (1)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.016.01` | PTN-016 | DDD tático | ACEITE (decisões C-15–C-20, C-26–C-28 da unificação em 2026-12-07, MS-018 6.8) | sim | `internal/eventbus/publisher_adapters.go:15` @ `5f081e2` (matriz) | onboardos-revenu `modules/shared/domain/aggregate.go:143` @ `e5c464702` |

## golang (2)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.020.01` | PTN-020 | Stack geral dos módulos Go e layout de módulo | PROPOSTO (O160) | sim | — | investos-revenu `modules` @ `e64095e` |
| `RPTN.091.023.01` | PTN-023 | Portas e adaptadores (hexagonal) | PROPOSTO (O160) | parcial | `modules/admin/infrastructure/memory/repos.go` (matriz) | accountos-revenu `modules/shared/domain/ports.go:11` @ `a48bb9c5` |

## testes (1)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.008.01` | PTN-008 | Testes em EDA | PROPOSTO | sim | `pkg/bacen/submission/submitter_test.go:69` @ `5f081e2` (matriz) | harmonyos-revenu `internal/testutil/testdb.go:23` @ `9f22e350` |

## Fora desta lista

- Padrões medidos sem sinal neste repo e os de fora da matriz que não citam este repo: PTN-003, PTN-005, PTN-007, PTN-009, PTN-010, PTN-011, PTN-013, PTN-014, PTN-017, PTN-018, PTN-021, PTN-022, PTN-024, PTN-025, PTN-026, PTN-027, PTN-028, PTN-029, PTN-030, PTN-031, PTN-032, PTN-033, PTN-034, PTN-035, PTN-036, PTN-037, PTN-038, PTN-039, PTN-040, PTN-041, PTN-042, PTN-043, PTN-044, PTN-045, PTN-046, PTN-047, PTN-048, PTN-049, PTN-050, PTN-051, PTN-052, PTN-053, PTN-054, PTN-055, PTN-056, PTN-057, PTN-058. Pergunte ao `revenu_contexto`.
- Esta regra é gerada da base. Não a edite aqui: uma correção vai ao canónico (`RFLW.091.016`).
