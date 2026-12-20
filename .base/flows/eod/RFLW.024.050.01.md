---
Code: RFLW.024.050.01
Domain: 024 (ExchangeOS)
Module: eod
Version: 1.0.0
Status: DRAFT
Title: End-of-Day Batch (PTAX → MTM → Position Snapshot → BACEN Report)
Traceability:
  RN: [RN_FX_028, RN_FX_037]
  Ontology: [admin:EODJob, refdata:SpotRate, position:Position, compliance:BACENReport]
Predecessor: RFLW.024.020.01 (CLS daily cycle close)
Successor: —
---

# RFLW.024.050.01 — End-of-Day Batch

**Code:** `RFLW.024.050.01`

## Description

Daily batch orchestrated by `cmd/eod` (CronJob 23:00 UTC weekdays). Runs 4
canonical steps with idempotent step-mark tracking on the EODJob aggregate.
If any step fails the job moves to FAILED with the step as failure_reason.

## Pre-conditions

1. Um único `EODJob` por `(tenant, business_date)`: `UNIQUE (tenant_id, business_date)` em `migrations/000008_create_compliance_admin.up.sql:107`.
2. Classificações e cálculos de IOF do dia já gravados (RFLW.024.030.01), conforme a regra do RN_FX_028 abaixo.
3. Ciclo CLS do dia fechado (RFLW.024.020.01), pelo cabeçalho.
4. Agenda e fuso do CronJob (o fluxo diz 23:00 UTC): a definir onde isso é configurado; `cmd/eod` não o define (ver Achados).

## Actors / Participants

- **eod CronJob** — `cmd/eod` (ver Achados).
- **AdminService** — `modules/admin/application/service.go` (`StartEOD`, `CompleteEOD`, `FailEOD`); `TriggerEOD` em `modules/admin/api/grpc_server.go`; `MarkStep` em `modules/admin/domain/eod.go`.
- **PTAX Fetcher (OLINDA)** — `FetchPTAX` em `modules/refdata/infrastructure/olinda/ptax_fetcher.go`.
- **PricingEngine (MTM)** — `PositionMTM` em `pkg/pricing/mtm.go`.
- **PositionService** — `modules/position`.
- **ComplianceService** — `SubmitBACENReport` em `modules/compliance/api/grpc_server.go`.
- **Kafka outbox** — ver Achados sobre `admin.eod_started` e `admin.eod_completed`.

## Sequence

```mermaid
sequenceDiagram
    autonumber
    participant CRON as eod CronJob
    participant AS as AdminService
    participant PE as PTAX Fetcher (OLINDA)
    participant PR as PricingEngine (MTM)
    participant PS as PositionService
    participant CS as ComplianceService
    participant KB as Kafka outbox

    CRON->>AS: TriggerEOD(tenant, business_date)
    AS-->>CRON: EODJob{status:PENDING}
    CRON->>AS: StartEOD(job_id)
    Note over AS,KB: emits admin.eod_started

    CRON->>PE: FetchPTAX(business_date)
    PE-->>CRON: PTAX{4 windows, WeightedFixing}
    CRON->>AS: MarkStep("PTAX")

    CRON->>PR: PositionMTM per position
    PR-->>CRON: P&L per (tenant, currency)
    CRON->>AS: MarkStep("MTM")

    CRON->>PS: List positions + snapshot to position_snapshots
    CRON->>AS: MarkStep("POSITION_SNAPSHOT")

    CRON->>CS: SubmitBACENReport(SISBACEN, business_date, payload)
    CS-->>CRON: BACENReport{status:PENDING}
    CRON->>AS: MarkStep("BACEN_REPORT")

    CRON->>AS: CompleteEOD(job_id)
    Note over AS,KB: emits admin.eod_completed
```

## Error Flow

```mermaid
flowchart TB
    A[Step fails] --> B[FailEOD reason=step]
    B --> C[admi.004 EOD_FAILED event]
    C --> D[PagerDuty critical]
    D --> Retry{Next run<br/>(idempotent)}
    Retry -- yes --> Resume[MarkStep skips done steps]
    Retry -- no --> Manual[Manual intervention]
```

## Business Rules Applied

- Idempotent: re-running an EODJob with already-completed steps via `MarkStep` is a no-op
- One EOD per (tenant, business_date) — UNIQUE constraint on eod_jobs
- RN_FX_028 — BACEN classifications must be in place before SISBACEN submission
- RN_FX_037 — IOF computations frozen at EOD timestamp
  > ⚠️ Contradito pelo corpus: a alíquota aplicada é a vigente na data da liquidação, e o IOF é cobrado nessa data, Dec. 6.306, arts. 11, 15-B, § 3º, e 17 (`RKNW.368.016.01`, regras CBF-IOF-11 e CBF-IOF-15).

## Observability

- Metric `admin.eod_job.duration` histogram per step
- Metric `admin.eod_job.status` counter (label: status)
- Grafana panel: "Last 30 EOD runs by tenant"
- Alert: any FAILED EOD → critical

## Compliance Notes

- O passo `BACEN_REPORT` envia um `BACENReport` do tipo `SISBACEN` no fim do dia (23:00 UTC, 20:00 em Brasília).
  > ⚠️ Contradito pelo corpus: as informações da operação vão ao BCB pelo Sistema Câmbio, das 7h às 19h para eventos do mercado primário, e o que passar do horário entra com a data do movimento seguinte, Res. BCB 277, arts. 78, I e § 1º, e 79 (`RKNW.368.004.01`, regras CBF-REG-02, CBF-REG-04 e CBF-REG-09).
- Conciliação do Sistema Câmbio com a posição de câmbio (Res. BCB 277, art. 79, § 2º; `RKNW.368.004.01`, regra CBF-REG-10): a definir; o fluxo não a descreve.

## Achados

- `cmd/eod/main.go:31` é um `TODO MS-023e/f2`: o pipeline (PTAX, MTM, snapshot de posição e relatório ao BACEN) não existe. As peças existem isoladas (métodos citados em Actors), mas nada as encadeia.
- A tabela `position_snapshots` não existe nas migrações: a `000007_create_risk_position.up.sql` cria só `risk_limits` e `positions`; o nome aparece apenas no `migrations/README.md:30`.
- Os eventos `admin.eod_started` e `admin.eod_completed` não aparecem no código (`modules/admin/domain/` não tem `events.go`).

## Cross-References

- **Predecessor:** RFLW.024.020.01 (CLS daily cycle close).
- **Successor:** —
- **Relacionado:** RFLW.024.030.01 (classificação e IOF que o EOD consome).
- **Padrões da plataforma:** nenhum citado antes; a idempotência por passo segue `RPTN.091.018.01` (PTN-018 lock otimista) no `EODJob`.
- **ADRs:** ADR-003 (decimal, para o MTM).
- **Ontologia:** `admin:EODJob`, `refdata:SpotRate`, `position:Position`, `compliance:BACENReport` (do cabeçalho).
- **Conhecimento (`cambio-bcb`):** `RKNW.368.004.01` (registro e informações ao BCB), `RKNW.368.016.01` (IOF-Câmbio), `RKNW.368.018.01` (posição de câmbio).
