---
Code: RFLW.024.002.01
Domain: 024 (ExchangeOS)
Module: trade
Version: 1.0.0
Status: DRAFT
Title: Settle FX Trade via CLS PvP
Traceability:
  RN: [RN_FX_010, RN_FX_026]
  ISO20022: [camt.088.001.03]
  Ontology: [exost:FXTrade, exost:Settled, exosc:CLSCycle]
Predecessor: RFLW.024.001.01 (Book FX Spot)
Successor: RFLW.024.030.01 (BACEN compliance)
---

# RFLW.024.002.01 — Settle FX Trade via CLS PvP

**Code:** `RFLW.024.002.01`

## Description

After the CLS cycle closes for the trade's value_date, CLS reports settlement
via a settlement notice + camt.088. ExchangeOS reflects the SETTLING → SETTLED transition
on the FXTrade aggregate and emits trade.settled.v1.

## Pre-conditions

1. O trade foi registrado por RFLW.024.001.01 e está anexado a um ciclo CLS (RFLW.024.020.01).
2. Para `MarkSettled`, o trade tem de estar em `SETTLING` e trazer `settlement_ref` (fluxo de erro abaixo).
3. Demais pré-condições (recepção e validação do aviso de liquidação no adaptador CLS): a definir; o fluxo não diz onde a mensagem entra.
4. A mensagem ISO do aviso está a definir. A `fxtr.030` citada antes não serve: na ISO ela é `ForeignExchangeTradeBulkStatusNotification`, a situação de vários negócios em lote. O struct que usava esse número saiu do código (Allenty 18054).

## Actors / Participants

- **CLS Bank** — emite o aviso de liquidação (mensagem ISO a definir; não há struct no código).
- **exchangeos-api** — porta de entrada; o ponto exato de recepção do aviso está a definir.
- **TradeService** — `modules/trade/application/service.go:123` (`MarkSettling`) e `:128` (`MarkSettled`).
- **SettlementService** — `GetNetReport` em `modules/cls_settlement/api/grpc_server.go`.
- **Kafka outbox** — `trade.settling.v1` e `trade.settled.v1` de `modules/trade/domain/events.go`.

## Sequence

```mermaid
sequenceDiagram
    autonumber
    participant CLS as CLS Bank
    participant API as exchangeos-api
    participant TS as TradeService
    participant SS as SettlementService
    participant KB as Kafka outbox

    CLS->>API: settlement notice (ISO message to be defined)
    API->>SS: GetNetReport(cycle_id)
    SS-->>API: camt.088 lines
    API->>TS: MarkSettling(trade_id)
    TS-->>API: Trade{status:SETTLING, version+1}
    Note over TS,KB: emits trade.settling.v1

    API->>TS: MarkSettled(trade_id, settlement_ref=reference from the notice)
    TS-->>API: Trade{status:SETTLED, version+1}
    Note over TS,KB: emits trade.settled.v1 → downstream BACEN report
```

## Error Flow

```mermaid
flowchart TB
    A[settlement notice received] --> B{Trade in SETTLING?}
    B -- no --> Err[/409 invalid transition + alert ops/]
    B -- yes --> C{settlement_ref present?}
    C -- no --> Err2[/400 missing ref/]
    C -- yes --> OK[transition + emit + downstream BACEN report]
```

## Business Rules Applied

- RN_FX_010 — CLS PvP for 18 eligible CCYs
- RN_FX_026 — decimal precision preserved through settlement amounts
- Cancellation forbidden after SETTLING (domain enforces)

## Observability

- Metric `trade.settled.v1` counter (label: settlement_venue)
- Span links: settle span linked to original book span via trade_id
- Settlement latency histogram (trade_date → settled_at)

## Compliance Notes

A definir: o fluxo só diz que `trade.settled.v1` segue para um «downstream BACEN report», sem dizer qual. O corpus pede que as informações de liquidação vão ao BCB pelo Sistema Câmbio, com os valores integrais mesmo quando o dinheiro se move pelo líquido (Res. BCB 277, arts. 25 e 79; `RKNW.368.004.01`, regras CBF-REG-09 e CBF-REG-28). Falta decidir como isso se aplica quando uma perna é BRL.

## Cross-References

- **Predecessor:** RFLW.024.001.01 (Book FX Spot).
- **Successor:** RFLW.024.030.01 (BACEN compliance).
- **Relacionado:** RFLW.024.020.01 (ciclo diário CLS).
- **Padrões da plataforma:** nenhum citado antes; o outbox segue `RPTN.091.006.01` (PTN-006), com o ADR-011.
- **ADRs:** ADR-003 (decimal, base do RN_FX_026), ADR-011 (outbox transacional).
- **Ontologia:** `exost:FXTrade`, `exost:Settled`, `exosc:CLSCycle` (do cabeçalho).
- **Conhecimento (`cambio-bcb`):** `RKNW.368.003.01` (contratação e liquidação), `RKNW.368.018.01` (interbancário e posição de câmbio).
