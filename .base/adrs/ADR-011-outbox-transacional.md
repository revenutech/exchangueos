# ADR-011: Outbox transacional para publicação assíncrona de eventos

**Code:** `RADR.024.011.01` · alias `ADR-011`
**Status:** PROPOSED — migrado de `legacy/0003` (MADR, «Accepted» pela equipe em 2026-05-24, sem decisão do dono registrada); aguarda o aceite do dono
**Fundamento:** `RONT.024.010.01` (`exos:FXTrade`) · ADR-010
**Honra:** —

| | |
|---|---|
| **Data** | 2026-05-24 (legacy); migrado em 2026-12-19 |
| **Contexto** | `legacy/0003-transactional-outbox.md` (MADR) |
| **Supersede** | Nada |
| **Relacionados** | ADR-010 · ADR-012 · `migrations/000009_create_outbox.up.sql` · `pkg/outbox/` · `cmd/worker` |

## Contexto

Quando um agregado é salvo (por exemplo, `FXTrade.Confirm`), queremos que os consumidores a jusante (LedgerOS, AuthorityOS) reajam. Duas opções que parecem simples têm modos de falha conhecidos:

- **Publicar inline no `repo.Save`:** se o banco comita e a publicação no Kafka falha, o evento se perde. Se a publicação no Kafka passa e o banco faz rollback, os consumidores veem um evento fantasma.
- **2PC distribuído entre banco e Kafka:** nenhum dos dois lados suporta; exigiria um coordenador XA.

## Decisão

**Padrão de outbox transacional.**

1. `Repository.Save` grava o estado do agregado E as linhas de outbox na **mesma transação do banco**.
2. Um worker separado (`cmd/worker`) consulta `outbox_events WHERE dispatched_at IS NULL`, publica no Kafka e marca como despachado.
3. Entrega **at-least-once**: os consumidores PRECISAM ser idempotentes (usam o UUID `outbox_id` como chave de deduplicação).

Schema em `migrations/000009_create_outbox.up.sql`, Go em `pkg/outbox/`, implementação postgres e publicador Kafka sobre kgo (build tag `kafka`, ver ADR-012).

## Consequências

**Positivas:**

- **Sem 2PC:** uma única transação de banco é atômica.
- **Sobrevive a quedas do broker:** os eventos esperam em `outbox_events` até o broker voltar.
- **Reprocessável:** a tabela `outbox_dispatched_archive` guarda 30 dias para auditoria e replay.
- **Desacoplado:** o código do módulo usa a interface `outbox.Store`; a escolha do broker fica para `pkg/outbox/<adapter>`.

**Negativas / trade-offs:**

- **At-least-once exige consumidor idempotente:** disciplina não trivial; mitigada pelo padrão de deduplicação por `outbox_id`.
- **O polling acrescenta latência:** em geral 100 ms a 1 s entre o commit e o despacho (contra 0 ms inline). Aceitável para os nossos SLOs.
- **Custo de armazenamento:** a tabela de outbox cresce; mitigado pelo arquivo de 30 dias e pelo truncate noturno do arquivo.

## Alternativas

| Alternativa | Por que foi rejeitada |
|---|---|
| Publicação inline | risco de evento perdido, fatal para eventos financeiros |
| Change Data Capture (CDC) nas tabelas | viável, mas acopla os consumidores ao schema interno; o outbox explícito dá estabilidade de contrato |
| Event sourcing | disruptivo demais para este código e para a experiência do time; o outbox entrega a maior parte dos benefícios |
