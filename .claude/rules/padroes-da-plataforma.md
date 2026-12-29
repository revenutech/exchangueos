<!-- GERADO por contexto project · fonte RPTN (catálogo da plataforma), matriz MS-018 6.2, RRUL.091.026.01, RRUL.091.027.01 · sha256 4ac48bd3d5fc633132b20dd8ece6bd587b20d8ec46294e097dd95d82e4d4c507 · 2026-12-29 BRT · não editar: altere o canónico -->
# Padrões da plataforma que valem neste repo (exchangeos)

Quando perguntarem «como fazemos X aqui» (ou antes de escrever código que toca um destes temas):

1. Responda pelo padrão, **pelo código** (`RPTN…`, e o alias `PTN-NNN`), com o **estado**: ACEITE ou PROPOSTO. Um padrão descreve; quem obriga é a regra (`RRUL.091.027.01`, RN_CTX_027).
2. Cite **o exemplo pelo caminho e pelo sha**: o deste repo, se houver; senão, o canónico da tabela.
3. Leia o padrão inteiro antes de propor: `revenu://padrao/<código>` ou `revenu_artefato` (`secao="Solução"`, `secao="Exemplo real"`). Para o que não está nesta lista, `revenu_contexto` (com `modulo=exchangeos` para o que é só deste módulo).
4. O que o padrão marca «sem exemplo» não existe no código: não o cite como feito.
5. Precedência: fundação → ontologia → ADR → **padrão** → regra → fluxo. Um padrão local que contrarie um destes perde para ele.

Medido na matriz da `RMLS.092.009.01` (MS-018) 6.2 (`exchangeos` em `origin/develop` = `b5f7e8e`, 2026-12-29): **sim** = alcançável a partir de `cmd/` com chamador de produção; **parcial** = há código sem chamador alcançável; **exemplo no padrão** = sem medida na matriz (o padrão ou o repo fora dela), mas o padrão cita este repo.

## eda (3)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.004.01` | PTN-004 | Versionamento de eventos | ACEITE (envelope à parte); identificador, subject e `ce_type` juntos com emissão dupla PROPOSTO (MS-018 6.5); upcaster PROPOSTO, sem exemplo | sim | `internal/erasure/auditadapter.go:22` @ `b5f7e8e` (matriz) | ledgeros `src/internal/outbox/envelope.go:11` @ `2ed0352cd` |
| `RPTN.091.006.01` | PTN-006 | Outbox transacional | ACEITE (decisões da unificação em 2026-12-07, MS-018 6.5; publicador no PTN-032) | sim | `internal/erasure/auditadapter.go:95` @ `b5f7e8e` (matriz) | financeos-revenu `internal/worker/outbox_processor.go:17` @ `1b6aedf8` |
| `RPTN.091.037.01` | PTN-037 | Contrato do consumidor na CI do produtor | PROPOSTO, com exemplo parcial (ledgeros, medido em 2026-12-21; MS-018 6.7) | sim | `.base/events/emitted/xpay.012.001.01/definition.yaml:55` @ `b5f7e8e` (matriz) | socketos-revenu `src/internal/consumer/event_mapper_test.go:319` @ `bde0245f` |

## kafka (1)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.019.01` | PTN-019 | Mensageria Kafka — tópico, chave, grupo, produtor e offset | PROPOSTO (O160; forma com ADRs ACCEPTED no ledgeros desde 2026-10-28, MS-018 6.5) | sim | `cmd/sanctions-refresher/announce.go:103` @ `b5f7e8e` (matriz) | revenu-common `iso20022/messageid.go:210` @ `4c3b29d` |

## cockroachdb (3)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.012.01` | PTN-012 | CockroachDB — chaves primárias e índices | ACEITE (PK com tenant); resto PROPOSTO | sim | `migrations/000015_dpop_replay.up.sql:21` @ `b5f7e8e` (matriz) | investos-revenu `migrations/000087_tokenization_tenant_flags.up.sql:16` @ `780b27fc` |
| `RPTN.091.015.01` | PTN-015 | CockroachDB — TTL de linha | ACEITE | sim | `migrations/000015_dpop_replay.up.sql:23` @ `b5f7e8e` (matriz) | accountos-revenu `migrations/000017_inbox_events.up.sql:19` @ `0875cfe0` |
| `RPTN.091.074.01` | PTN-074 | Invariante de domínio repetida como CHECK no banco | PROPOSTO (MS-022, Allenty 18857) | sim | `migrations/000002_create_fx_trades.up.sql:41` @ `b5f7e8e` (matriz) | riskos-revenu `migrations/000026_oplimits_policies.up.sql:35` @ `1e465ac1d` |

## ddd (3)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.016.01` | PTN-016 | DDD tático | ACEITE (decisões C-15–C-20, C-26–C-28 da unificação em 2026-12-07, MS-018 6.8) | sim | `internal/eventbus/publisher_adapters.go:15` @ `b5f7e8e` (matriz) | onboardos-revenu `modules/shared/domain/aggregate.go:143` @ `e5c464702` |
| `RPTN.091.042.01` | PTN-042 | Bounded Context Canvas v5 e `revenu.yaml` por módulo | PROPOSTO (MS-018 6.8); GC1/GC2 sem exemplo | sim | — | accountos-revenu `revenu.yaml:30` @ `cc2afef2c` |
| `RPTN.091.070.01` | PTN-070 | Decisão com autor e quatro olhos no agregado | PROPOSTO (MS-022, Allenty 18857) | parcial | — | onboardos-revenu `modules/shared/domain/onboarding_decision.go:190` @ `502b71760` |

## golang (5)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.020.01` | PTN-020 | Stack geral dos módulos Go e layout de módulo | ACEITE (Allenty 18304) | sim | — | investos-revenu `modules` @ `e64095e` |
| `RPTN.091.023.01` | PTN-023 | Portas e adaptadores (hexagonal) | PROPOSTO (O160) | parcial | `modules/admin/infrastructure/memory/repos.go` (matriz) | accountos-revenu `modules/shared/domain/ports.go:11` @ `a48bb9c5` |
| `RPTN.091.024.01` | PTN-024 | Layout de serviço Go, router HTTP e acesso a dados | PROPOSTO (forma decidida em O163–O166; emendado em 2026-12-13, Allenty 12572: aresta declarada para o `domain` de outro contexto) | parcial | — | investos-revenu `modules/riskanalytics/` @ `e64095e` |
| `RPTN.091.060.01` | PTN-060 | Saúde do processo — vida sem dependência, prontidão com as obrigatórias | PROPOSTO (MS-022, Allenty 18857) | sim | `internal/auth/auth.go:114` @ `b5f7e8e` (matriz) | liveos `internal/platform/health/health.go:89` @ `883c80781` |
| `RPTN.091.073.01` | PTN-073 | Instantâneo imutável com troca atômica | PROPOSTO (MS-022, Allenty 18857) | sim | `internal/grpcerr/grpcerr.go:24` @ `b5f7e8e` (matriz) | revenu-common `grpctls/reload.go:146` @ `97f3b533b` |

## dados (1)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.025.01` | PTN-025 | Dicionário de dados único, com identidade RDIC | PROPOSTO (RDIC e mapa de identidade no código desde a MS-018 6.6; ODCS, RoPA e Open Finance sem gerador) | sim | `.base/contexto/cambio/canvas.yaml:87` @ `b5f7e8e` (matriz) | ledgeros `.base/aasc/iso20022/dictionary/dictionary.yaml:34` @ `78473fcca` |

## testes (2)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.008.01` | PTN-008 | Testes em EDA | PROPOSTO | sim | `pkg/bacen/submission/submitter_test.go:69` @ `b5f7e8e` (matriz) | harmonyos-revenu `internal/testutil/testdb.go:23` @ `9f22e350` |
| `RPTN.091.026.01` | PTN-026 | Ratchet — o piso que só sobe, lido da passada única | ACEITE (O257, 2026-11-15; decisões Allenty seq 1297 e 1303; fonte canônica baremetal `RMLS.086.009.01` (MS-024) 1.20, ex-MS-023 1.77) | sim | `.golangci.yml:89` @ `b5f7e8e` (matriz) | accountos-revenu `cmd/rastreio/main.go:57,121` @ `18696bfe0` |

## grpc (1)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.061.01` | PTN-061 | Cadeia de interceptores gRPC montada num só lugar | PROPOSTO (MS-022, Allenty 18857) | parcial | — | accountos-revenu `internal/grpcserver/interceptors/cadeia.go:32` @ `91a96b33e` |

## rede (1)

| Código | Alias | Padrão | Estado | Aqui | Exemplo neste repo | Exemplo canónico |
|---|---|---|---|---|---|---|
| `RPTN.091.048.01` | PTN-048 | Porta por nome: contrato do contêiner e `targetPort` nomeado | PROPOSTO (MS-018 6.11, Allenty 15195; Anexo O); zona e CNP gerada fora do padrão | sim | `deploy/helm/exchangeos/templates/service-api.yaml:14` @ `b5f7e8e` (matriz) | ledgeros `tools/msgrepo/internal/repo/modules_portas.go:57` @ `68f2e2e30` |

## Fora desta lista

- Padrões medidos sem sinal neste repo e os de fora da matriz que não citam este repo: `RPTN.091.003.01`, `RPTN.091.005.01`, `RPTN.091.007.01`, `RPTN.091.009.01`, `RPTN.091.010.01`, `RPTN.091.011.01`, `RPTN.091.013.01`, `RPTN.091.014.01`, `RPTN.091.017.01`, `RPTN.091.018.01`, `RPTN.091.021.01`, `RPTN.091.022.01`, `RPTN.091.027.01`, `RPTN.091.028.01`, `RPTN.091.029.01`, `RPTN.091.030.01`, `RPTN.091.031.01`, `RPTN.091.032.01`, `RPTN.091.033.01`, `RPTN.091.034.01`, `RPTN.091.035.01`, `RPTN.091.036.01`, `RPTN.091.038.01`, `RPTN.091.039.01`, `RPTN.091.040.01`, `RPTN.091.041.01`, `RPTN.091.043.01`, `RPTN.091.044.01`, `RPTN.091.045.01`, `RPTN.091.046.01`, `RPTN.091.047.01`, `RPTN.091.049.01`, `RPTN.091.050.01`, `RPTN.091.051.01`, `RPTN.091.052.01`, `RPTN.091.053.01`, `RPTN.091.054.01`, `RPTN.091.055.01`, `RPTN.091.056.01`, `RPTN.091.057.01`, `RPTN.091.058.01`, `RPTN.091.059.01`, `RPTN.091.062.01`, `RPTN.091.063.01`, `RPTN.091.064.01`, `RPTN.091.065.01`, `RPTN.091.066.01`, `RPTN.091.067.01`, `RPTN.091.068.01`, `RPTN.091.069.01`, `RPTN.091.071.01`, `RPTN.091.072.01`. Pergunte ao `revenu_contexto`.
- Esta regra é gerada da base. Não a edite aqui: uma correção vai ao canónico (`RFLW.091.016`).
