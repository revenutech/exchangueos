---
Code: RFLW.024.030.01
Domain: 024 (ExchangeOS)
Module: compliance
Version: 1.0.0
Status: DRAFT
Title: BACEN Classification + IOF Computation on Trade Booked
Traceability:
  RN: [RN_FX_028, RN_FX_037, RN_FX_039]
  Ontology: [exos:Classification, exos:IOFComputation, exos:ScreeningResult]
  Refs: [Circ 3.690 (95 nature codes), Decreto 12.499/2025 (IOF rates)]
Predecessor: RFLW.024.001.01 (Book FX Spot)
Successor: RFLW.024.020.01 (CLS daily cycle)
---

# RFLW.024.030.01 — BACEN Classification + IOF on Trade Booked

**Code:** `RFLW.024.030.01`

## Description

When a Trade is booked, the compliance worker (subscriber to `trade.created.v1`):

1. Resolves BACEN nature code via `pkg/bacen.Classifier`
2. Computes IOF amount via `pkg/bacen.IOFCalculator`
3. Screens counterparty against OFAC/UN/EU/COAF lists
4. If risk HIGH, emits SISCOAF COS per RN_FX_039

## Pre-conditions

1. O trade foi registrado e `trade.created.v1` saiu pelo outbox (RFLW.024.001.01; evento em `modules/trade/domain/events.go`).
2. Existe um assinante de `trade.created.v1` no módulo de compliance. Ver Achados: hoje não existe.
3. As listas de sanções estão carregadas pelo `cmd/sanctions-refresher` (`pkg/sanctions`).

## Actors / Participants

- **Kafka outbox** — publica `trade.created.v1`.
- **compliance worker** — `cmd/worker` (ver Achados).
- **ComplianceService** — `modules/compliance/application/service.go`; RPCs `ClassifyOperation`, `ComputeIOF` e `ScreenCounterparty` em `modules/compliance/api/grpc_server.go`.
- **Classifier** — `pkg/bacen.Classifier` (`pkg/bacen/classifier.go:64`).
- **IOFCalculator** — `pkg/bacen.IOFCalculator` (`pkg/bacen/iof.go:35`).
- **SanctionsListProvider** — no código, `pkg/sanctions.SanctionsProvider` (`pkg/sanctions/provider.go:95`) e `ListProvider` (`pkg/sanctions/list_provider.go:87`).

## Sequence

```mermaid
sequenceDiagram
    autonumber
    participant KB as Kafka outbox
    participant W as compliance worker
    participant C as ComplianceService
    participant BC as pkg/bacen.Classifier
    participant IC as pkg/bacen.IOFCalculator
    participant SC as SanctionsListProvider

    KB-->>W: trade.created.v1 {trade_id, ...}
    W->>C: ClassifyOperation(tenant, trade_id, hint)
    C->>BC: Classify(hint)
    BC-->>C: NatureCode{10002, "Importação", REMESSA}
    C-->>W: Classification persisted

    W->>C: ComputeIOF(tenant, trade_id, "DEFAULT", notional, ccy)
    C->>IC: Compute("DEFAULT", notional)
    IC-->>C: rate=0.0038, amount=38.00
    C-->>W: IOFComputation persisted

    W->>C: ScreenCounterparty(tenant, buyerBIC, lei)
    C->>SC: Query OFAC/UN/EU/COAF
    SC-->>C: hits[]
    C-->>W: ScreeningResult{risk_level}

    alt RiskHigh
        W->>W: emit SISCOAF COS (RN_FX_039)
    else clear
        Note over W: no further action
    end
```

## Error Flow

```mermaid
flowchart LR
    A[Classify] --> B{nature found?}
    B -- no --> Default[code=99999 fallback]
    B -- yes --> C[Compute IOF]
    C --> D{op_type known?}
    D -- no --> ErrIOF[/log + skip; alert ops/]
    D -- yes --> Screen[Screen]
    Screen --> Decision{risk_level}
    Decision -- HIGH --> COS[SISCOAF COS submission]
    Decision -- else --> Done
```

## Business Rules Applied

- RN_FX_028 — 95 nature codes per Circ 3.690 (classifier ByCode + free-text fallback)
  > ⚠️ Contradito pelo corpus: a Circular 3.690 está revogada, e os códigos de finalidade vigentes são os dos Anexos III a VIII da Res. BCB 277, Res. BCB 277, art. 86, XXIV (`RKNW.368.005.01`, regra CBF-CLS-19).
  > ⚠️ Contradito pelo corpus: a classificação da finalidade é responsabilidade do cliente, e a instituição apresenta os códigos e dá suporte; ela não a deduz por palavra-chave, Res. BCB 277, art. 4º, caput e § 3º (`RKNW.368.005.01`, regras CBF-CLS-01 e CBF-CLS-06).
- RN_FX_037 — 6 IOF rates per Decreto 12.499/2025
  > ⚠️ Contradito pelo corpus: o art. 15-B tem os incisos I a XXV (com XVII-A e XXI-A), e o que não se enquadra cai no XXIV (saída, 3,5%) ou no XXV (entrada, 0,38%), Dec. 6.306, art. 15-B, na redação do Dec. 12.499/2025 (`RKNW.368.016.01`, regra CBF-IOF-06).
  > ⚠️ Contradito pelo corpus: o IOF é devido e cobrado na liquidação, sobre o montante em reais; o fluxo calcula na contratação, sobre o nocional em moeda estrangeira, Dec. 6.306, arts. 11, 14 e 17 (`RKNW.368.016.01`, regras CBF-IOF-01, CBF-IOF-04 e CBF-IOF-11).
- RN_FX_039 — COS for SISCOAF within 1 business day of HIGH-risk detection
  > ⚠️ Contradito pelo corpus: o prazo conta da decisão de comunicar, não da detecção. A decisão é fundamentada no dossiê depois da seleção (até 45 dias) e da análise (até 45 dias), e a comunicação vai até o dia útil seguinte, Circ. 3.978, arts. 39, p.u., 43 e 48 (`RKNW.368.015.01`, regras CBF-PLD-20, CBF-PLD-21 e CBF-PLD-23).

## Observability

- Metric `compliance.classification.created` counter (label: nature, code)
- Metric `compliance.iof.computed` histogram (label: op_type)
- Metric `compliance.screening.hits` counter (label: risk_level)
- Alert: ScreeningResult HIGH → PagerDuty critical

> **Nota de frescor 2026-09-17 (auditoria).** O número "95 nature codes (Circ 3.690)" diverge da fonte de verdade em código: `data/bacen/nature-codes-circ-3690-v20260101.csv` tem 46 linhas e `pkg/bacen/codes_full.go` declara `// Count: 46` (46 entradas em `AllNatureCodes`). O repo é internamente inconsistente (`doc.go`/`classifier.go` também dizem 95). Reconciliar: ou o catálogo está incompleto (46) e o CSV deve ser regenerado com os 95 da Circ 3.690, ou o número 95 está errado — pende do dono do domínio.

## Compliance Notes

- As notas de contradição estão em «Business Rules Applied». Mudar as regras pede o dono; esta seção só registra a constatação.
- Conservação dos registros e do dossiê: a definir no fluxo. O corpus pede 10 anos (Circ. 3.978, art. 67; Res. BCB 277, art. 8º; `RKNW.368.015.01`, regras CBF-PLD-32 e CBF-PLD-33).

## Achados

- O assinante de `trade.created.v1` não existe: `cmd/worker/main.go:1` declara «outbox dispatch loop + (future) Kafka consumers», e a string `trade.created` só aparece em `modules/trade/domain/events.go`. O encadeamento automático descrito na sequência é desejado, não atual.
- O `COSCase` existe (`modules/compliance/domain/cos_case.go:52`), mas o envio ao Siscoaf não está ligado a este fluxo (lacuna 9 de `RKNW.368.002.01`).

## Cross-References

- **Predecessor:** RFLW.024.001.01 (Book FX Spot).
- **Successor:** RFLW.024.020.01 (CLS daily cycle).
- **Padrões da plataforma:** nenhum citado antes; o consumidor idempotente segue `RPTN.091.007.01` (PTN-007) e `RPTN.091.030.01` (PTN-030 inbox).
- **ADRs:** nenhum ADR do módulo trata de classificação, IOF ou COS; a definir.
- **Ontologia:** `exos:Classification`, `exos:IOFComputation`, `exos:ScreeningResult` (do cabeçalho).
- **Conhecimento (`cambio-bcb`):** `RKNW.368.005.01` (classificação da finalidade), `RKNW.368.016.01` (IOF-Câmbio), `RKNW.368.015.01` (PLD/FT no câmbio).
