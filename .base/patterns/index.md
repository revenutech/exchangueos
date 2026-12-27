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

---

Gerado pela `RMLS.092.009.01` (MS-018) 6.3 da plataforma (`allenty`, O159 e O161) a partir da matriz medida da 6.2. Para acrescentar um padrão do módulo: copiar o `_template.md` do catálogo da plataforma, alocar o próximo número na tabela de cima e ligar o ADR que o adota (`RRUL.091.026.01`, RN_CTX_026).
