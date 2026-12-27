<!-- GERADO por contexto project · fonte RPTN (catálogo da plataforma), matriz MS-018 6.2, RRUL.091.026.01, RRUL.091.027.01 · sha256 298307466e0bc79f036283181480e819239eb8f6dffa54a8a5ad8559d5f36377 · 2026-12-27 BRT · não editar: altere o canónico -->
# Padrões da plataforma que valem neste repo (exchangeos)

Quando perguntarem «como fazemos X aqui» (ou antes de escrever código que toca um destes temas):

1. Responda pelo padrão, **pelo código** (`RPTN…`, e o alias `PTN-NNN`), com o **estado**: ACEITE ou PROPOSTO. Um padrão descreve; quem obriga é a regra (`RRUL.091.027.01`, RN_CTX_027).
2. Cite **o exemplo pelo caminho e pelo sha**: o deste repo, se houver; senão, o canónico da tabela.
3. Leia o padrão inteiro antes de propor: `revenu://padrao/<código>` ou `revenu_artefato` (`secao="Solução"`, `secao="Exemplo real"`). Para o que não está nesta lista, `revenu_contexto` (com `modulo=exchangeos` para o que é só deste módulo).
4. O que o padrão marca «sem exemplo» não existe no código: não o cite como feito.
5. Precedência: fundação → ontologia → ADR → **padrão** → regra → fluxo. Um padrão local que contrarie um destes perde para ele.

Medido na matriz da `RMLS.092.009.01` (MS-018) 6.2 (`exchangeos` em `origin/develop` = `9da4eef`, 2026-12-27): **sim** = alcançável a partir de `cmd/` com chamador de produção; **parcial** = há código sem chamador alcançável; **exemplo no padrão** = fora da matriz (`RPTN.091.024.01` em diante, ou o repo fora dela), mas o padrão cita este repo.

## eda (2)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.004.01` | PTN-004 | Versionamento de eventos | ACEITE (envelope à parte); identificador, subject e `ce_type` juntos com emissão dupla PROPOSTO (MS-018 6.5); upcaster PROPOSTO, sem exemplo | sim | `internal/erasure/auditadapter.go:22` @ `9da4eef` (matriz) | ledgeros `src/internal/outbox/envelope.go:11` @ `2ed0352cd` |
| `RPTN.091.006.01` | PTN-006 | Outbox transacional | ACEITE (decisões da unificação em 2026-12-07, MS-018 6.5; publicador no PTN-032) | sim | `internal/erasure/auditadapter.go:95` @ `9da4eef` (matriz) | financeos-revenu `internal/worker/outbox_processor.go:17` @ `1b6aedf8` |

## kafka (1)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.019.01` | PTN-019 | Mensageria Kafka — tópico, chave, grupo, produtor e offset | PROPOSTO (O160; forma com ADRs ACCEPTED no ledgeros desde 2026-10-28, MS-018 6.5) | sim | `cmd/sanctions-refresher/announce.go:23` @ `9da4eef` (matriz) | revenu-common `iso20022/messageid.go:210` @ `4c3b29d` |

## cockroachdb (2)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.012.01` | PTN-012 | CockroachDB — chaves primárias e índices | ACEITE (PK com tenant); resto PROPOSTO | sim | `migrations/000015_dpop_replay.up.sql:21` @ `9da4eef` (matriz) | investos-revenu `migrations/000087_tokenization_tenant_flags.up.sql:16` @ `780b27fc` |
| `RPTN.091.015.01` | PTN-015 | CockroachDB — TTL de linha | ACEITE | sim | `migrations/000015_dpop_replay.up.sql:23` @ `9da4eef` (matriz) | accountos-revenu `migrations/000017_inbox_events.up.sql:19` @ `0875cfe0` |

## ddd (1)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.016.01` | PTN-016 | DDD tático | ACEITE (decisões C-15–C-20, C-26–C-28 da unificação em 2026-12-07, MS-018 6.8) | sim | `internal/eventbus/publisher_adapters.go:15` @ `9da4eef` (matriz) | onboardos-revenu `modules/shared/domain/aggregate.go:143` @ `e5c464702` |

## golang (2)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.020.01` | PTN-020 | Stack geral dos módulos Go e layout de módulo | PROPOSTO (O160) | sim | — | investos-revenu `modules` @ `e64095e` |
| `RPTN.091.023.01` | PTN-023 | Portas e adaptadores (hexagonal) | PROPOSTO (O160) | parcial | `modules/admin/infrastructure/memory/repos.go` (matriz) | accountos-revenu `modules/shared/domain/ports.go:11` @ `a48bb9c5` |

## testes (1)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.008.01` | PTN-008 | Testes em EDA | PROPOSTO | sim | `pkg/bacen/submission/submitter_test.go:69` @ `9da4eef` (matriz) | harmonyos-revenu `internal/testutil/testdb.go:23` @ `9f22e350` |

## Fora desta lista

- Padrões medidos sem sinal neste repo e os de fora da matriz que não citam este repo: `RPTN.091.003.01`, `RPTN.091.005.01`, `RPTN.091.007.01`, `RPTN.091.009.01`, `RPTN.091.010.01`, `RPTN.091.011.01`, `RPTN.091.013.01`, `RPTN.091.014.01`, `RPTN.091.017.01`, `RPTN.091.018.01`, `RPTN.091.021.01`, `RPTN.091.022.01`, `RPTN.091.024.01`, `RPTN.091.025.01`, `RPTN.091.026.01`, `RPTN.091.027.01`, `RPTN.091.028.01`, `RPTN.091.029.01`, `RPTN.091.030.01`, `RPTN.091.031.01`, `RPTN.091.032.01`, `RPTN.091.033.01`, `RPTN.091.034.01`, `RPTN.091.035.01`, `RPTN.091.036.01`, `RPTN.091.037.01`, `RPTN.091.038.01`, `RPTN.091.039.01`, `RPTN.091.040.01`, `RPTN.091.041.01`, `RPTN.091.042.01`, `RPTN.091.043.01`, `RPTN.091.044.01`, `RPTN.091.045.01`, `RPTN.091.046.01`, `RPTN.091.047.01`, `RPTN.091.048.01`, `RPTN.091.049.01`, `RPTN.091.050.01`, `RPTN.091.051.01`, `RPTN.091.052.01`, `RPTN.091.053.01`, `RPTN.091.054.01`, `RPTN.091.055.01`, `RPTN.091.056.01`, `RPTN.091.057.01`, `RPTN.091.058.01`. Pergunte ao `revenu_contexto`.
- Esta regra é gerada da base. Não a edite aqui: uma correção vai ao canónico (`RFLW.091.016`).
