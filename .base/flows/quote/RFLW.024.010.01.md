---
Code: RFLW.024.010.01
Domain: 024 (ExchangeOS)
Module: quote
Version: 1.0.0
Status: DRAFT
Title: RFQ Streaming Lifecycle (Requested → Quoted → Accepted)
Traceability:
  RN: [RN_FX_001]
  Ontology: [exos:RFQ, exos:Quote, exos:Accepted]
Predecessor: —
Successor: RFLW.024.001.01 (Book FX Spot via CLS)
---

# RFLW.024.010.01 — RFQ Streaming Lifecycle

**Code:** `RFLW.024.010.01`

## Description

Trader requests a quote via RFQ; pricing engine streams multiple quotes; trader
picks one + accepts. Acceptance emits `rfq.accepted.v1` which downstream Trade
flow (RFLW.024.001.01) reacts to.

## Pre-conditions

1. O par de moedas passa na validação de `domain.NewRFQ` (RN_FX_001), em `modules/quote/domain/rfq.go:44`.
2. A RFQ só aceita a cotação se estiver em `QUOTED` e se o `quote_id` pertencer a ela (fluxo de erro abaixo).
3. Demais pré-condições (autenticação, tenant, limites): a definir; o fluxo não as descreve e não foram medidas.

## Actors / Participants

- **Trader** — cliente da API.
- **exchangeos-api** — `modules/quote/api/grpc_server.go`.
- **QuoteService** — `modules/quote/application/service.go` (`CreateRFQ`, `AttachQuoteToRFQ`, `AcceptRFQ`).
- **PricingEngine** — `GetMidRate` em `modules/refdata/infrastructure/pricing/engine.go`.
- **Kafka outbox** — eventos `rfq.*.v1` de `modules/quote/domain/events.go`.

## Sequence

```mermaid
sequenceDiagram
    autonumber
    participant T as Trader
    participant API as exchangeos-api
    participant Q as QuoteService
    participant P as PricingEngine
    participant KB as Kafka outbox

    T->>API: POST /v1/rfq (EUR/USD, 1M notional)
    API->>Q: CreateRFQ(...)
    Q-->>API: RFQ{status:REQUESTED, version:1}
    Note over Q,KB: emits rfq.requested.v1

    loop streamed quotes
        API->>P: GetMidRate(EUR,USD)
        P-->>API: mid+halfSpread
        API->>Q: GetQuote(...)
        Q-->>API: Quote{id, bid, ask, ttl:10s}
        API->>Q: AttachQuoteToRFQ(rfqID, quoteID)
        Q-->>API: RFQ{status:QUOTED, version:N+1}
        Note over Q,KB: rfq.quoted.v1
        API-->>T: WS stream quote
    end

    T->>API: POST /v1/rfq/:id/accept {quote_id}
    API->>Q: AcceptRFQ(rfqID, quoteID, actor)
    Q-->>API: RFQ{status:ACCEPTED}
    Note over Q,KB: rfq.accepted.v1 → triggers RFLW.024.001.01
```

## Error Flow

```mermaid
flowchart LR
    A[POST accept] --> B{quote_id in RFQ?}
    B -- no --> E1[/400 quote_id not in RFQ/]
    B -- yes --> C{RFQ status QUOTED?}
    C -- no --> E2[/409 invalid transition/]
    C -- yes --> OK[emit accepted + trigger Trade]
```

## Business Rules Applied

- RN_FX_001 — currency pair validated by domain.NewRFQ

## Observability

- OTel span `rfq.lifecycle` covering CreateRFQ → all AttachQuote → Accept
- Metric `rfq.accepted.v1` counter

## Compliance Notes

A definir: o fluxo não trata de obrigação regulatória. Falta decidir se a cotação a cliente precisa informar o VET antes da operação (Res. BCB 277, art. 18, regra CBF-IOF-14 em `RKNW.368.016.01`); hoje a RFQ só conhece contraparte, não cliente.

## Cross-References

- **Predecessor:** —
- **Successor:** RFLW.024.001.01 (Book FX Spot via CLS).
- **Padrões da plataforma** (destino da triagem em `../../patterns/index.md`): `RPTN.091.006.01` (PTN-006 outbox) e `RPTN.091.032.01` (PTN-032 publicador), com o ADR-011 — antes `FX-EDA-*`. A menção a `FX-API-*` (paginação por cursor) saiu: a triagem não lhe dá destino.
- **ADRs:** ADR-002 (cotação fica em gRPC interno), ADR-011 (outbox transacional).
- **Ontologia:** `exos:RFQ`, `exos:Quote`, `exos:Accepted` (do cabeçalho).
- **Conhecimento (`cambio-bcb`):** `RKNW.368.003.01` (contratação e liquidação).
