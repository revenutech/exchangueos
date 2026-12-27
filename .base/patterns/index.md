# Catálogo de padrões — exchangeos

Padrões (`RPTN`) deste repositório. Os transversais vivem no catálogo da plataforma, `allenty:.base/patterns/plataforma/index.md` (domínio 091, `RADR.091.018.01`), e citam-se aqui pelo código, sem elo: o allenty não está no checkout da CI deste repositório. Os padrões próprios do módulo, quando existirem, entram na primeira tabela com o código do domínio do módulo (registro de domínios no `baremetal/.base/plans/CONVENTIONS.md` § 3).

**Precedência (`RADR.091.019.01`, ADR-019 do allenty):** fundação → ontologia → ADR → **padrão** → regra → fluxo. Um padrão descreve; quem obriga é a regra (`RRUL.091.027.01`, RN_CTX_027). A correção de um defeito em direção a um padrão está no catálogo `RFIX` (ledgeros, domínio 053), fora da precedência (allenty:O162).

## Padrões próprios do módulo

| Alias | Code | Título | Tema | Estado | ADR que adota | Exemplo |
|-------|------|--------|------|--------|---------------|---------|

Nenhum ainda.

## Padrões da plataforma que este repositório aplica

Medido em `origin/develop` = `5f081e2`, 2026-12-20 BRT (`RMLS.092.009.01` (MS-018) 6.2). Alcance: não verificado por alcance: go list falhou: modules/cls_settlement/api/grpc_server.go:21:2: cannot find module providing package github.com/revenutech/exchangeos/proto/gen/exchangeos/v1: module lookup disabled by GOPROXY=off. **sim** = o pacote do sinal é alcançável a partir de `cmd/` e o símbolo tem chamador de produção alcançável; **parcial** = há código, mas sem chamador alcançável (órfão, só teste ou fora de `cmd/`). O sinal é procurado por símbolo e por padrão de texto: a evidência mostra onde está, e o dono do módulo confere se é a aplicação do padrão. O `RPTN.091.008.01` (PTN-008) é um padrão de teste: o alcance a partir de `cmd/` não se aplica, e conta-se pelas ocorrências em `*_test.go`.

| Padrão | Título | Estado na plataforma | Aplica | Evidência | Chamadores alcançáveis | Correção (`RFIX`) |
|---|---|---|---|---|---|---|
| `RPTN.091.004.01` (PTN-004) (`.base/patterns/plataforma/PTN-004-versionamento-de-eventos.md`) | Versionamento de eventos | ACEITE | **sim** | `internal/erasure/auditadapter.go:22`: `auditSchemaVersion  = "v1"` | 8 ocorrências | FIX-009 |
| `RPTN.091.006.01` (PTN-006) (`.base/patterns/plataforma/PTN-006-outbox-transacional.md`) | Outbox transacional | ACEITE | **sim** | `internal/erasure/auditadapter.go:95`: `INSERT INTO outbox_events (` | 18 ocorrências | FIX-002, FIX-003 |
| `RPTN.091.008.01` (PTN-008) (`.base/patterns/plataforma/PTN-008-testes-em-eda.md`) | Testes em EDA (banco real e contrato de eventos) | PROPOSTO | **sim** | `pkg/bacen/submission/submitter_test.go:69`: `func TestSubmitterContract(t *testing.T) {` | 4 ocorrências | FIX-018 |
| `RPTN.091.012.01` (PTN-012) (`.base/patterns/plataforma/PTN-012-crdb-chaves-e-indices.md`) | CockroachDB — chaves primárias, índices e modelação | ACEITE | **sim** | `migrations/000015_dpop_replay.up.sql:21`: `CONSTRAINT pk_dpop_replay PRIMARY KEY (tenant_id, key_hash),` | 1 ocorrência | FIX-031 |
| `RPTN.091.015.01` (PTN-015) (`.base/patterns/plataforma/PTN-015-crdb-ttl-de-linha.md`) | CockroachDB — TTL de linha | ACEITE | **sim** | `migrations/000015_dpop_replay.up.sql:23`: `) WITH (ttl_expiration_expression = 'expires_at', ttl_job_cron = '*/5 * * * *');` | 1 ocorrência | — |
| `RPTN.091.016.01` (PTN-016) (`.base/patterns/plataforma/PTN-016-ddd-tatico.md`) | DDD tático (agregado, objeto de valor, evento de domínio, repositório) | ACEITE | **sim** | `internal/eventbus/publisher_adapters.go:15`: `func (p QuotePublisher) Publish(ctx context.Context, events []qdomain.DomainE…` | 63 ocorrências | FIX-013, FIX-018, FIX-023, FIX-026 |
| `RPTN.091.019.01` (PTN-019) (`.base/patterns/plataforma/PTN-019-mensageria-kafka.md`) | Mensageria Kafka — tópico, chave, grupo, produtor e offset | PROPOSTO | **sim** | `pkg/outbox/kafka/publisher.go:10`: `"github.com/twmb/franz-go/pkg/kgo"` | 2 ocorrências | FIX-001, FIX-009 |
| `RPTN.091.020.01` (PTN-020) (`.base/patterns/plataforma/PTN-020-stack-geral.md`) | Stack geral dos módulos Go e layout de módulo | PROPOSTO | **sim** | `go.mod`: go 1.26.11 | — | FIX-015, FIX-016, FIX-017, FIX-024 |
| `RPTN.091.023.01` (PTN-023) (`.base/patterns/plataforma/PTN-023-portas-e-adaptadores.md`) | Portas e adaptadores (arquitetura hexagonal) | PROPOSTO | **parcial** | `modules/admin/infrastructure/memory/repos.go` | — | FIX-015 |

**Sem sinal neste repositório:** `RPTN.091.003.01` (PTN-003), `RPTN.091.005.01` (PTN-005), `RPTN.091.007.01` (PTN-007), `RPTN.091.009.01` (PTN-009), `RPTN.091.010.01` (PTN-010), `RPTN.091.011.01` (PTN-011), `RPTN.091.013.01` (PTN-013), `RPTN.091.014.01` (PTN-014), `RPTN.091.017.01` (PTN-017), `RPTN.091.018.01` (PTN-018), `RPTN.091.021.01` (PTN-021), `RPTN.091.022.01` (PTN-022).

## ADRs do módulo que tocam os temas

Encontrados pelo título e pelo conteúdo, **sem conferência**: candidatos a «ADR que adota», a confirmar pelo dono do módulo.

- `.base/adrs/CHANGELOG.md` (sem estado) — `RPTN.091.020.01` (PTN-020)
- `.base/adrs/CONVENTIONS.md` (X) — `RPTN.091.020.01` (PTN-020)
- `.base/adrs/legacy/0001-shared-crdb-hub-tls.md` (sem estado) — `RPTN.091.009.01` (PTN-009)
- `.base/adrs/legacy/0002-ddd-bounded-contexts.md` (sem estado) — `RPTN.091.016.01` (PTN-016), `RPTN.091.021.01` (PTN-021)
- `.base/adrs/legacy/0003-transactional-outbox.md` (sem estado) — `RPTN.091.006.01` (PTN-006), `RPTN.091.011.01` (PTN-011)
- `.base/adrs/legacy/0004-build-tag-gated-bindings.md` (sem estado) — `RPTN.091.019.01` (PTN-019), `RPTN.091.020.01` (PTN-020)
- `.base/adrs/legacy/0008-argo-rollouts-canary.md` (sem estado) — `RPTN.091.020.01` (PTN-020)
- `.base/adrs/legacy/README.md` (sem estado) — `RPTN.091.020.01` (PTN-020)

## Triagem do catálogo antigo (`plans/01-architecture/patterns/`)

Medida em 2026-12-19 contra `allenty` `6a5739cc`, no molde da triagem do authorityos
(MS-016 2.16). O catálogo `FX-*` era anterior ao `RADR.091.018.01`: 6 arquivos, 27
padrões escritos (o `README` declarava 865, e os outros 838 eram linhas «extend on
demand» sem texto), sem código `RPTN`, sem ADR que adota e sem exemplo medido. Cada
padrão escrito tem destino num padrão da plataforma ou num ADR deste módulo, por isso
nenhum vira `RPTN.024` e não há código para a sessão Allenty numerar. Os 8 arquivos
(`200`, `201`, `202`, `205`, `206`, `210`, `README` e `TEMPLATE`) saíram em 2026-12-19,
por pedido do dono nesta sessão; o histórico fica no git.

| alias antigo | padrão | destino | o que muda na saída |
|---|---|---|---|
| `FX-GP-001` | Construtor de agregado devolve `(*T, error)` | `RPTN.091.016.01` (PTN-016 DDD tático) | nada |
| `FX-GP-002` | Precisão decimal | ADR-003 (`RADR.024.003.01`): é decisão, não padrão | nada |
| `FX-GP-003` | Receptor ponteiro na mutação do agregado | `RPTN.091.016.01` | nada |
| `FX-GP-004` | Erros sentinela com `errors.Is` | `RPTN.091.016.01` (erros de domínio) | nada |
| `FX-GP-005` | Integrações opcionais por build tag | ADR-012 (`RADR.024.012.01`): é decisão | nada |
| `FX-DDD-001` | Raiz do agregado como entrada única | `RPTN.091.016.01`, `RPTN.091.043.01` (PTN-043 fronteira de agregado) | nada |
| `FX-DDD-002` | Outros agregados só por ID | `RPTN.091.043.01` | nada |
| `FX-DDD-003` | Concorrência otimista por `version` | `RPTN.091.018.01` (PTN-018 lock otimista) | nada |
| `FX-DDD-004` | Evento de domínio por `RecordEvent` e flush no outbox | `RPTN.091.016.01`, `RPTN.091.006.01` | nada |
| `FX-EDA-001` | Outbox transacional | `RPTN.091.006.01` (PTN-006), `RPTN.091.032.01` (PTN-032 publicador); ADR-011 | nada |
| `FX-EDA-002` | Entrega at-least-once e consumidor idempotente | `RPTN.091.007.01` (PTN-007), `RPTN.091.030.01` (PTN-030 inbox) | nada |
| `FX-EDA-003` | Barramento em processo entre contextos | sem padrão: é o *stop-gap* de `internal/eventbus` (ADR-009 § Contexto); o destino é `RPTN.091.032.01` | deixa de ser padrão e passa a desvio declarado |
| `FX-EDA-004` | Nome de evento `<context>.<action>.v<N>` | `RPTN.091.033.01` (PTN-033 desenho de evento), `RPTN.091.004.01` (PTN-004 versionamento) | o nome vem do catálogo de mensagens (`.claude/rules/identificadores-de-mensagem.md`) |
| `FX-CP-001` | `DECIMAL(36,18)` para dinheiro e taxa | ADR-003; `RPTN.091.025.01` (PTN-025 dicionário de dados) | a escala diverge da do `CLAUDE.md` (`NUMERIC(20,8)` taxa, `(20,2)` dinheiro): o ADR-003 decide |
| `FX-CP-002` | PK `gen_random_uuid()` contra *hot-spot* | `RPTN.091.012.01` (PTN-012 chaves e índices) | nada |
| `FX-CP-004` | Índice parcial para o subconjunto quente | `RPTN.091.012.01` | nada |
| `FX-CP-008` | `pgxpool` com vida limitada | `RPTN.091.024.01` (PTN-024 layout de serviço Go), `RPTN.091.011.01` (PTN-011) | nada |
| `FX-CP-009` | Upsert `ON CONFLICT DO UPDATE` | `RPTN.091.018.01` no `Save` com versão; `RPTN.091.030.01` no inbox | o upsert sem conferir `version` é o antipadrão do PTN-018 |
| `FX-KP-001` | Produtor idempotente, `acks=all`, zstd | `RPTN.091.019.01` (PTN-019 mensageria Kafka), `RPTN.091.032.01` | nada |
| `FX-KP-002` | Tópico `exchangeos.<bc>.events` | `RPTN.091.019.01` | deixa de valer: o tópico deriva da base do identificador da mensagem (`revenu.<area>.NNN`) |
| `FX-KP-003` | `partition_key = aggregate_id` | `RPTN.091.019.01`, `RPTN.091.006.01` | nada |
| `FX-KP-004` | ACL por identidade de serviço | `RPTN.091.009.01` (PTN-009 segurança em EDA), `RPTN.091.019.01` | nada |
| `FX-DS-001` | Lefthook em três camadas | ADR-005 (`RADR.024.005.01`): é decisão | nada |
| `FX-DS-002` | Varredura de segurança no pre-push | ADR-005 (camada pre-push) | nada |
| `FX-DS-003` | `forbidigo` como gate de política | ADR-005 (camada pre-commit); ADR-003 (o `float64` proibido) | nada |
| `FX-DS-007` | Canary com Argo Rollouts | ADR-015 (`RADR.024.015.01`) | nada |
| `FX-DS-008` | Workload Identity Federation | ADR-013 (`RADR.024.013.01`, DRAFT: o alvo GCP saiu) | nada |

Padrão sem destino: 0. Os aliases `FX-*` que ainda aparecem em comentário de código
(`FX-GP-040`, `FX-DOC-001`, `FX-COMMIT-001..025`, `FX-COMMIT-002`, `FX-API-001`,
`FX-API-008`, `FX-XOS-001`) nunca tiveram texto no catálogo: são marcas soltas, a
trocar pelo código do padrão ou do ADR quando o arquivo for tocado.

---

Gerado pela `RMLS.092.009.01` (MS-018) 6.3 da plataforma (`allenty`, O159 e O161) a partir da matriz medida da 6.2. Para acrescentar um padrão do módulo: copiar o `_template.md` do catálogo da plataforma, alocar o próximo número na tabela de cima e ligar o ADR que o adota (`RRUL.091.026.01`, RN_CTX_026).
