---
Code: RFLW.024.040.01
Domain: 024 (ExchangeOS)
Module: cfets_capture
Version: 1.0.0
Status: DRAFT
Title: CFETS Trade Capture (fxtr.031 → ack → counterparty notice)
Traceability:
  RN: [RN_FX_001]
  ISO20022: [fxtr.031.001.01]
Predecessor: RFLW.024.001.01 (Book FX Trade)
Successor: RFLW.024.041.01 (CFETS Confirmation; not implemented yet)
---

# RFLW.024.040.01 — CFETS Trade Capture

**Code:** `RFLW.024.040.01`

## Description

For trades involving CNY (USDCNY), ExchangeOS captures the trade with CFETS
(China Foreign Exchange Trade System) via PTPP:

1. Submit `fxtr.031.001.01` (Trade Capture Report)
2. Wait for the ack (SUCC|REJT + CFETSDealID on success)
3. CFETS informs the counterparty (informational notification)

Version `.001.01` is the one archived in ledgeros (`.base/knowledge/iso-20022`).
No source here says which version CFETS requires.

The ISO messages of steps 2 and 3 are to be defined. This flow used to cite
`fxtr.032` and `fxtr.033`, but in ISO 20022 they are the capture report request
and the capture report acknowledgement. The structs that used those numbers were
removed (Allenty 18054).

## Pre-conditions

1. O trade foi registrado (RFLW.024.001.01) e o par inclui CNY (validação do RN_FX_001 a montante).
2. A captura nasce em `DRAFT` por `Create` e só segue para `Submit` a partir daí.
3. Conexão PTPP com o CFETS (credenciais, canal, horários): a definir; o fluxo não descreve.

## Actors / Participants

- **TradeService** — `modules/trade/application/service.go`.
- **CFETSCaptureService** — `modules/cfets_capture/application/service.go` (`Create` `:38`, `Submit` `:52`, `Reject` `:62`, `Ack`, `NotifyCounterparty`).
- **CFETS PTPP** — sistema externo; a `fxtr.031` em `pkg/iso20022/fxtr` e o canal em `pkg/cfets`.
- **Kafka outbox** — eventos `cfets_capture.*` de `modules/cfets_capture/domain/events.go`.

## Sequence

```mermaid
sequenceDiagram
    autonumber
    participant TS as TradeService
    participant CC as CFETSCaptureService
    participant CFETS as CFETS PTPP
    participant KB as Kafka outbox

    TS->>CC: Create(tenant, trade_id, submitter_ref)
    CC-->>TS: Capture{status:DRAFT, version:1}

    CC->>CC: Submit(at:now)
    Note over CC,KB: cfets_capture.submitted.v1
    CC->>CFETS: fxtr.031.001.01 (Trade Capture Report)

    CFETS-->>CC: ack {status:SUCC, cfetsDealID}
    CC->>CC: Ack(at, cfetsDealID)
    Note over CC,KB: cfets_capture.acked.v1

    CFETS-->>CC: counterparty notified
    CC->>CC: NotifyCounterparty(at)
    Note over CC,KB: cfets_capture.notified.v1
```

## Error Flow

```mermaid
flowchart TB
    Submit[Submit] --> Wait[Wait for the ack]
    Wait --> Status{Ack status}
    Status -- SUCC --> Ack[transition to ACK]
    Status -- REJT --> Reject[transition to REJECTED + record reason]
    Status -- timeout --> Timeout[/log + alert; manual retry/]
```

## Business Rules Applied

- Currency pair must include CNY (USDCNY etc.) — RN_FX_001 validation upstream

## Observability

- Metric `cfets_capture.submitted.v1` counter
- Metric `cfets_capture.acked.v1` / `cfets_capture.rejected.v1` (label: reason)
- Histogram for ack latency (submit → ack)

## Compliance Notes

A definir: o fluxo não registra obrigação regulatória. O corpus `cambio-bcb` não cobre o CFETS; se uma perna for BRL, vale o registro no Sistema Câmbio de RFLW.024.030.01.

## Cross-References

- **Predecessor:** RFLW.024.001.01 (Book FX Trade).
- **Successor:** RFLW.024.041.01 (CFETS Confirmation) — código citado no cabeçalho, mas o fluxo não existe nem está no `index.md`; referência quebrada até ser escrito.
- **Padrões da plataforma:** nenhum citado antes; o outbox segue `RPTN.091.006.01` (PTN-006), com o ADR-011.
- **ADRs:** ADR-002 (fxtr único na borda), ADR-011 (outbox transacional).
- **Ontologia:** a definir; o cabeçalho não cita classe.
- **Conhecimento (`cambio-bcb`):** nenhum documento do tema cobre o CFETS.
