---
Code: RFLW.024.020.01
Domain: 024 (ExchangeOS)
Module: cls_settlement
Version: 1.0.0
Status: DRAFT
Title: CLS Daily Cycle Lifecycle (07:00 Open → 12:00 Close)
Traceability:
  RN: [RN_FX_010]
  Ontology: [exos:CLSCycle, exos:Open, exos:Closed]
Predecessor: RFLW.024.001.01 (Book FX Spot)
Successor: RFLW.024.030.01 (BACEN compliance)
---

# RFLW.024.020.01 — CLS Daily Cycle Lifecycle

**Code:** `RFLW.024.020.01`

## Description

Scheduled cycle orchestration anchored to Europe/Zurich CET timezone:

| CET    | Event |
|--------|-------|
| 07:00  | Cycle OPEN — trades attach |
| 08:00  | PIN1 deadline (Asia-Pacific PayIns) |
| 09:00  | PIN2 deadline (Europe PayIns) |
| 10:00  | PIN3 deadline (Americas PayIns) — enter SETTLING |
| 12:00  | Cycle CLOSED — NetReport emitted |

## Pre-conditions

1. A tabela `cls_cycles` exige `pin1 < pin2 < pin3 < scheduled_close` (`migrations/000006_create_settlement.up.sql:26`).
2. O trade só se anexa a ciclo em `OPEN` (sequência abaixo).
3. Calendário CLS e feriados por moeda: a definir; o fluxo não diz de onde vêm.

## Actors / Participants

- **cls-cycle (cron)** — `cmd/cls-cycle` (ver Achados: o laço de agenda não existe).
- **SettlementService** — `modules/cls_settlement/application/service.go` e `api/grpc_server.go` (`OpenCycle`, `AttachTrade`, `EnterPayInWindow`, `EnterSettling`, `FailCycle`, `CloseCycle`).
- **TradeService** — `modules/trade/application/service.go`.
- **PayInService** — `modules/payin/application/service.go` (`Submit`); a RPC `SubmitPayIn` está em `modules/cls_settlement/api/grpc_server.go`.
- **NetReportService** — `modules/netreport`.
- **Kafka outbox** — eventos `cls_cycle.*` de `modules/cls_settlement/domain/events.go`.

## Sequence

```mermaid
sequenceDiagram
    autonumber
    participant CRON as cls-cycle (cron)
    participant SS as SettlementService
    participant TS as TradeService
    participant PS as PayInService
    participant NS as NetReportService
    participant KB as Kafka outbox

    CRON->>SS: OpenCycle(tenant, 2026-05-22)
    SS-->>CRON: Cycle{status:OPEN}
    Note over SS,KB: cls_cycle.opened.v1

    loop attach trades during OPEN window
        TS->>SS: AttachTrade(cycleID, tradeID)
    end

    CRON->>SS: EnterPayInWindow(at:08:00 CET)
    Note over SS,KB: cls_cycle.payin_opened.v1

    par PIN1/2/3 in parallel by CCY
        PS->>SS: SubmitPayIn (PIN1, JPY/AUD/...)
        PS->>SS: SubmitPayIn (PIN2, EUR/GBP/CHF/...)
        PS->>SS: SubmitPayIn (PIN3, USD/CAD/MXN)
    end

    CRON->>SS: EnterSettling(at:10:00 CET)
    Note over SS,KB: cls_cycle.settling.v1

    CRON->>NS: Generate NetReport per (cycle, currency)
    NS-->>CRON: 18 NetReports

    CRON->>SS: CloseCycle(at:12:00 CET)
    Note over SS,KB: cls_cycle.closed.v1
```

## Error Flow

```mermaid
flowchart TB
    A[PIN deadline reached] --> B{All PayIns confirmed?}
    B -- yes --> Settle[enter SETTLING]
    B -- no --> Fail[FailCycle reason="PIN deadline missed"]
    Fail --> Notify[admi.004 system event]
```

## Business Rules Applied

- RN_FX_010 — PvP for 18 CLS-eligible currencies
- Deadline ordering enforced by `cls_cycles` CHECK pin1 < pin2 < pin3 < scheduled_close

## Observability

- Metric `cls_cycle.opened.v1` / `cls_cycle.closed.v1` counters
- Per-PIN-band PayIn latency histogram
- Grafana dashboard panel: deadline burn-down

## Compliance Notes

- CLS daily cycle is monitored by BACEN for CCY exposure (DEC reporting if BRL on either leg).
  > ⚠️ Contradito pelo corpus: o corpus não traz declaração chamada DEC; as informações da operação e suas alterações vão ao BCB pelo Sistema Câmbio, Res. BCB 277, art. 79, caput (`RKNW.368.004.01`, regra CBF-REG-09).

## Achados

- `cmd/cls-cycle/main.go:31` é um `TODO MS-023d`: o laço de cron que abre, avança e fecha o ciclo no horário CET não existe. As transições existem como métodos do `SettlementService`, mas nada as dispara na agenda descrita.

## Cross-References

- **Predecessor:** RFLW.024.001.01 (Book FX Spot).
- **Successor:** RFLW.024.030.01 (BACEN compliance); a liquidação de cada trade segue em RFLW.024.002.01, e o fechamento alimenta RFLW.024.050.01 (EOD).
- **Padrões da plataforma:** nenhum citado antes; o outbox segue `RPTN.091.006.01` (PTN-006), com o ADR-011.
- **ADRs:** ADR-011 (outbox transacional).
- **Ontologia:** `exos:CLSCycle`, `exos:Open`, `exos:Closed` (do cabeçalho).
- **Conhecimento (`cambio-bcb`):** `RKNW.368.018.01` (interbancário e posição de câmbio), `RKNW.368.004.01` (registro e informações ao BCB).
