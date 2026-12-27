---
Code: RFLW.024.060.01
Domain: 024 (ExchangeOS)
Module: risk
Version: 1.0.0
Status: DRAFT
Title: Pre-Trade Risk Limit Check + Reserve
Traceability:
  RN: [RN_FX_015]
  Ontology: [risk:Limit, risk:isBreached]
Predecessor: RFLW.024.001.01 (Book FX Trade)
Successor: —
---

# RFLW.024.060.01 — Pre-Trade Risk Limit Check

**Code:** `RFLW.024.060.01`

## Description

Before a Trade is booked, the application service consults RiskService.CheckLimit
for the counterparty BIC. If allowed, RiskService.Reserve commits the exposure.
If breached, the trade is rejected with `ErrBreached` and a structured response.

## Pre-conditions

1. Existe um limite `COUNTERPARTY` configurado para o BIC; sem ele, `404 NOT_FOUND` (fluxo de erro abaixo).
2. A reserva só ocorre se `utilised + exposure <= cap`.
3. Origem da exposição proposta (moeda e conversão para a moeda do limite): a definir; o fluxo não diz.

## Actors / Participants

- **TradeService** — `modules/trade/application/service.go`.
- **RiskService** — `CheckLimit` em `modules/risk/api/grpc_server.go`; `Reserve` e `Release` em `modules/risk/application/service.go`.
- **LimitRepo** — repositório de `risk_limits` (`migrations/000007_create_risk_position.up.sql:9`).
- **Kafka outbox** — ver Achados sobre `risk.breach`.

## Sequence

```mermaid
sequenceDiagram
    autonumber
    participant TS as TradeService
    participant RS as RiskService
    participant LR as LimitRepo
    participant KB as Kafka outbox

    TS->>RS: CheckLimit(tenant, COUNTERPARTY, BIC, proposed_exposure)
    RS->>LR: Find(tenant, COUNTERPARTY, BIC)
    LR-->>RS: Limit{cap, utilised, version}
    RS->>RS: would utilised+exposure > cap?
    alt within cap
        RS-->>TS: CheckResult{allowed:true}
        TS->>RS: Reserve(tenant, COUNTERPARTY, BIC, exposure)
        RS->>LR: Save(Limit with utilised+=exposure, version+=1)
        RS-->>TS: Limit{utilised: new, version: new}
        TS->>TS: NewFXTrade(...)
        Note over TS,KB: emits trade.created.v1
    else breach
        RS-->>TS: CheckResult{allowed:false, breached_limits:[id], explanation}
        TS-->>TS: reject; ErrBreached propagates to caller
        Note over RS,KB: emits risk.breach event (alert)
    end
```

## Error Flow

```mermaid
flowchart TB
    A[CheckLimit] --> B{Limit exists?}
    B -- no --> ErrNF[/404 NOT_FOUND — limit not configured/]
    B -- yes --> C{utilised+exposure <= cap?}
    C -- yes --> Reserve[Commit Reserve]
    C -- no --> Reject[/429 RESOURCE_EXHAUSTED — ErrBreached + breached_limits/]
    Reserve --> Trade[Book Trade]
    Reject --> Alert[risk.breach event → Grafana + PagerDuty warning]
```

## Business Rules Applied

- RN_FX_015 — NOP monitored realtime; halt if exceeds BCB cap
  > ⚠️ Contradito pelo corpus: bancos e a Caixa não têm limite de posição de câmbio, comprada ou vendida; as demais instituições não têm limite comprado, e a posição vendida fica limitada a zero, Res. BCB 277, art. 45, § 3º (`RKNW.368.018.01`, regra CBF-INT-19).
- Reserve is atomic: NO partial reservation — caller must split or reject
- Release on Trade Cancel restores capacity

## Observability

- Metric `risk.check.duration` histogram
- Metric `risk.breach.v1` counter (label: limit_type, scope) — alert if rate > 0
- Trace span carries limit_id when breach hits

## Compliance Notes

- A nota sobre o RN_FX_015 está em «Business Rules Applied». O limite deste fluxo é de contraparte, decisão interna de risco, não regra do BCB.
- Perfil regulatório do tenant (tipo de instituição, para saber se a posição vendida é limitada a zero): a definir; a tabela `tenants` não o guarda (lacuna 10 de `RKNW.368.002.01`).

## Achados

- O evento `risk.breach` não existe no código: `modules/risk/domain/` não tem `events.go`, e a string não aparece em `modules/risk`. O fluxo descreve o evento como se fosse emitido.
- O fluxo cita o RN_FX_015 (NOP), mas a sequência só verifica limite de contraparte; a checagem de NOP não aparece aqui.

## Cross-References

- **Predecessor:** RFLW.024.001.01 (Book FX Trade).
- **Successor:** —
- **Padrões da plataforma:** nenhum citado antes; o `Save` com `version` segue `RPTN.091.018.01` (PTN-018 lock otimista).
- **ADRs:** ADR-003 (decimal para exposição e limite).
- **Ontologia:** `risk:Limit`, `risk:isBreached` (do cabeçalho).
- **Conhecimento (`cambio-bcb`):** `RKNW.368.018.01` (interbancário, arbitragem e posição de câmbio).
