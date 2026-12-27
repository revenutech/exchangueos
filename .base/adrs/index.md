# Architecture Decision Records — exchangeos

Decisões de arquitetura do exchangeos. Cada ADR é **imutável depois de
aceita**: mudança de rumo é ADR nova, que supersede a anterior, e as duas
atualizam o status. **Um alias `ADR-NNN` nunca se reutiliza.** Convenções
em [`CONVENTIONS.md`](CONVENTIONS.md). Template: [`_template.md`](_template.md) (forma na [`CONVENTIONS.md`](CONVENTIONS.md) § 1.1).

O código canônico `RADR.DDD.FFF.VV` usa o domínio do registro único da
plataforma (`baremetal/.base/plans/CONVENTIONS.md` § 3.3.5, faixa
**`220`–`249`**). O número (`ADR-NNN`) e o `FFF` são alocados **aqui**, no
mesmo commit do documento. Não existem números reservados.

## Registros

> **Nenhuma ADR deste catálogo está `ACCEPTED`.** Em 2026-12-19 o catálogo ficou
> único: os 8 ADRs MADR de `legacy/` (marcados «Accepted» pela equipe em
> 2026-05-24, sem decisão do dono registrada) migraram para o template revenu, e
> as decisões que estavam só no código ganharam documento. Todos aguardam o
> aceite do dono; o status de cada um diz o que foi medido.

| ID | Code | Título | Status | Data |
|----|------|--------|--------|------|
| ADR-001 | `RADR.024.001.01` | [Hub CockroachDB compartilhado, TLS verify-full desde o dia 1](ADR-001-hub-crdb-compartilhado-com-tls.md) | PROPOSED — migrado de `legacy/0001` (MADR, «Accepted» pela equipe em 2026-05-24, sem decisão do dono registrada); aguarda o aceite do dono | 2026-05-24 |
| ADR-002 | `RADR.024.002.01` | [Só o ISO 20022 `fxtr` na borda; `fxti` e `fxmt` não existem; cotação e *amendment* ficam em gRPC interno](ADR-002-fxtr-unico-na-borda.md) | PROPOSED — a decisão já está no código (medido em 2026-12-19 BRT); documento escrito em 2026-12-19, aguarda o aceite do dono | 2026-10-22 |
| ADR-003 | `RADR.024.003.01` | [`decimal.Decimal` (shopspring) para *money* e *rate*; `float64` proibido](ADR-003-decimal-para-dinheiro-e-taxa.md) | PROPOSED — migrado de `legacy/0005` (MADR, «Accepted» pela equipe em 2026-05-24, sem decisão do dono registrada); aguarda o aceite do dono | 2026-05-24 |
| ADR-004 | `RADR.024.004.01` | [O exchangeos serve HTTP na porta 8084 e gRPC na 9084](ADR-004-portas-8084-9084.md) | PROPOSED — a decisão já está no código (medido em 2026-12-19 BRT); documento escrito em 2026-12-19, aguarda o aceite do dono. O motivo «realocado por colisão com o `riskos`», registrado no índice, não foi confirmado na medição | 2026-10-22 |
| ADR-005 | `RADR.024.005.01` | [Os gates locais rodam pelo Lefthook, em camadas, e `--no-verify` é bloqueado pelo *wrapper*](ADR-005-lefthook-em-camadas.md) | PROPOSED — a decisão já está no código, com a camada do pre-push mudada depois do registro (medido em 2026-12-19 BRT); documento escrito em 2026-12-19, aguarda o aceite do dono | 2026-10-22 |
| ADR-006 | `RADR.024.006.01` | [Identificadores de mensagem e eventos canônicos vêm do `revenu-common`, não de cópias locais](ADR-006-revenu-common-no-lugar-das-copias.md) | PROPOSED — a decisão está só em parte no código (medido em 2026-12-19 BRT); documento escrito em 2026-12-19, aguarda o aceite do dono | 2026-10-22 |
| ADR-007 | `RADR.024.007.01` | [Razão duplo — o `ledgeros` é a autoridade contábil; Temenos é alvo de produção e *stub* fora dela](ADR-007-dual-ledger-ledgeros-autoridade.md) | PROPOSED — a decisão NÃO está no código (medido em 2026-12-19 BRT): não há `LedgerGateway`, adaptador Temenos nem `LEDGER_MODE`; documento escrito em 2026-12-19, aguarda o aceite do dono | 2026-10-22 |
| ADR-008 | `RADR.024.008.01` | [O `exchangeos` é um módulo próprio, não embutido no `paymentos` nem no `ledgeros`](ADR-008-modulo-proprio.md) | PROPOSED — a decisão já está no código (medido em 2026-12-19 BRT); documento escrito em 2026-12-19, aguarda o aceite do dono | 2026-10-22 |
| ADR-009 | `RADR.024.009.01` | [ExchangeOS passa a ter dois produtos coexistentes — interbancário (atual) e câmbio de varejo (novo, originado pelo app)](ADR-009-cambio-de-varejo-como-produto-proprio.md) | DRAFT — conteúdo decidido pelo dono em 2026-10-23 (contraparte, enquadramento, pares, limites, eventos, rotas); aguarda revisão final do documento antes de ir a `PROPOSED` | 2026-10-23 |
| ADR-010 | `RADR.024.010.01` | [Quatorze bounded contexts com agregados DDD](ADR-010-quatorze-bounded-contexts-ddd.md) | PROPOSED — migrado de `legacy/0002` (MADR, «Accepted» pela equipe em 2026-05-24, sem decisão do dono registrada); aguarda o aceite do dono | 2026-05-24 |
| ADR-011 | `RADR.024.011.01` | [Outbox transacional para publicação assíncrona de eventos](ADR-011-outbox-transacional.md) | PROPOSED — migrado de `legacy/0003` (MADR, «Accepted» pela equipe em 2026-05-24, sem decisão do dono registrada); aguarda o aceite do dono | 2026-05-24 |
| ADR-012 | `RADR.024.012.01` | [Integrações opcionais atrás de build tag (`grpcgen`, `kafka`)](ADR-012-integracoes-opcionais-por-build-tag.md) | PROPOSED — migrado de `legacy/0004` (MADR, «Accepted» pela equipe em 2026-05-24, sem decisão do dono registrada); aguarda o aceite do dono | 2026-05-24 |
| ADR-013 | `RADR.024.013.01` | [Workload Identity Federation no lugar de chaves JSON de service account](ADR-013-workload-identity-federation-sem-chave-json.md) | DRAFT — migrado de `legacy/0006`; o alvo GCP foi trocado pelo baremetal (OpenBao, CockroachDB Cloud: baremetal ADR-020 `RADR.083.001.01`), aguarda o dono decidir entre DEPRECATED e reescrita | 2026-05-24 |
| ADR-014 | `RADR.024.014.01` | [GitOps com Argo CD no lugar de `kubectl` imperativo](ADR-014-gitops-com-argo-cd.md) | PROPOSED — migrado de `legacy/0007` (MADR, «Accepted» pela equipe em 2026-05-24, sem decisão do dono registrada); aguarda o aceite do dono | 2026-05-24 |
| ADR-015 | `RADR.024.015.01` | [Canary com Argo Rollouts e `AnalysisTemplate` do Prometheus](ADR-015-canary-com-argo-rollouts.md) | PROPOSED — migrado de `legacy/0008` (MADR, «Accepted» pela equipe em 2026-05-24, sem decisão do dono registrada); aguarda o aceite do dono | 2026-05-24 |

**Próximo:** `ADR-016` · `RADR.024.016.01` (ADRs transversais ficam em `024`;
decisões de subdomínio nascem no FFF da matéria — 221 *trade*, 222 *quote*,
223 CLS, 224 CFETS, 225 *settlement*, 226 *refdata*, 227 risco,
228 *compliance*, 229 EOD — começando no `001` da sua faixa).

## Decisões em doc que **não** viraram ADR

A seção «Decision Records (ADRs)» de
[`.base/plans/00-governance/index.md`](../plans/00-governance/index.md) tinha 8
itens. O critério (`CONVENTIONS.md` § 3) pede **as quatro** condições:
alternativa real, porta que custa reabrir, decisão que atravessa contextos
e porquê que o código não mostra. Nem todo item passa.

| Item do `00-governance/index.md` | Destino | Por quê |
|---|---|---|
| ADR-001 *Microservice Architecture* | **sem ADR** | não é decisão deste módulo; é da plataforma. Fica no índice da plataforma, se existir |
| ADR-009 *AccountOS Architecture* | **sem ADR** | é do `accountos`, não do `exchangeos` — doc do módulo errado |
| ADR-010 *OnboardOS Architecture* | **sem ADR** | é do `onboardos-revenu`, não do `exchangeos` — doc do módulo errado |
| ADR-011 *ExchangeOS Architecture* (standalone, multi-CCY dual-ledger, CLS, SWIFT FIN vs MX) | virou **ADR-007** e **ADR-008**, divididas | o item original misturava duas decisões independentes (*dual-ledger* e *standalone vs embedded*); separar segue `RULE-008` |
| ADR-012 *PvP Strategy* (CLS first vs *gross* com Herstatt) | **candidata** a nova ADR em `223` | passa nas quatro; esperando o dono decidir se CLS *first* é mesmo política ou dedução do contrato |
| ADR-013 *ISO 20022 FX Coverage* | virou **ADR-002** | mesma matéria, nome mais honesto (o original falava em «fxti/fxmt obsolete», mas nunca existiram) |
| ADR-014 *Dual-Ledger Strategy* | virou **ADR-007** | — |
| ADR-015 *Shared CRDB Hub* | virou **ADR-001** | — |

A tabela em `00-governance/index.md` deixa de listar ADRs: passa a apontar
para este catálogo. A renumeração interna (`ADR-001` daqui ≠ `ADR-001` da
tabela antiga) é consequência de **o alias nunca ter sido alocado em
índice** — a tabela antiga era planejamento, não registro.
