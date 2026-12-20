# ADR-015: Canary com Argo Rollouts e `AnalysisTemplate` do Prometheus

**Code:** `RADR.024.015.01` · alias `ADR-015`
**Status:** PROPOSED — migrado de `legacy/0008` (MADR, «Accepted» pela equipe em 2026-05-24, sem decisão do dono registrada); aguarda o aceite do dono
**Fundamento:** ADR-014
**Honra:** —

| | |
|---|---|
| **Data** | 2026-05-24 (legacy); migrado em 2026-12-19 |
| **Contexto** | `legacy/0008-argo-rollouts-canary.md` (MADR) |
| **Supersede** | Nada |
| **Relacionados** | ADR-014 · `deploy/k8s/argo-rollouts/api-rollout.yaml` · `.base/docs/operations/canary-runbook.md` · `Taskfile.yml` (`canary:promote`, `canary:abort`) |

## Contexto

> **Nota da migração (medido em 2026-12-19).** `deploy/k8s/argo-rollouts/api-rollout.yaml` e
> `.base/docs/operations/canary-runbook.md` existem. O deploy da plataforma é o do baremetal (Argo CD do
> baremetal, `FND-037`); esta estratégia só vale lá depois de aceita.

Deploys de uma API de nível financeiro precisam de (1) deslocamento progressivo de tráfego e (2) rollback automático em regressão. Um `Deployment` comum com `RollingUpdate` faz o (1), mas não o (2): quando os pods ficam saudáveis e o tráfego já mudou, a regressão já está visível para o cliente. Rollback manual desperdiça minutos preciosos.

## Decisão

**Estratégia `canary` do Argo Rollouts, com gates por `AnalysisTemplate` do Prometheus e rollback automático em `failureLimit: 3`.**

Especificação em `deploy/k8s/argo-rollouts/api-rollout.yaml`:

```yaml
strategy:
  canary:
    analysis:
      templates: [{templateName: exchangeos-api-health}]
      startingStep: 2
    steps:
      - setWeight: 10
      - pause: { duration: 5m }
      - setWeight: 30
      - pause: { duration: 10m }
      - setWeight: 60
      - pause: { duration: 10m }
      - setWeight: 100
```

O `AnalysisTemplate` confere a cada pausa:

- `http_5xx_rate < 0.01` (consulta Prometheus sobre `http_requests_total`);
- `http_p99_latency < 500ms` (`histogram_quantile`).

`failureLimit: 3` dispara o abort automático e a volta ao ReplicaSet estável.

## Consequências

**Positivas:**

- **Rollback automático** em segundos após a regressão detectada.
- **Tráfego progressivo** limita o raio de impacto: os primeiros 10% dos usuários absorvem o risco.
- **Gates objetivos:** métricas do Prometheus, não julgamento humano, decidem a promoção.
- **Override manual disponível:** `task canary:promote` / `task canary:abort` a critério do incident commander.

**Negativas / trade-offs:**

- **Duração total do deploy de cerca de 30 min**, contra cerca de 2 min com `RollingUpdate`; aceitável para a nossa cadência (no máximo 1 a 2 deploys por dia).
- **Exige métricas estáveis no Prometheus desde o dia 1:** problema do ovo e da galinha se a ingestão de métricas estiver quebrada.
- **Ajustar os gates é iterativo:** os limiares de 1% e 500 ms são pontos de partida.

**Mitigações:**

- Em regiões sem tráfego (primeiro deploy de produção), o `AnalysisTemplate` começa no passo 2 (`startingStep: 2`): o gate só entra depois do passo de 30%, quando há sinal suficiente.
- O runbook de operação (`.base/docs/operations/canary-runbook.md`) documenta os gates manuais.

## Alternativas

| Alternativa | Por que foi rejeitada |
|---|---|
| Blue/Green | duplicar tudo na promoção é caro na nossa contagem de pods e não reduz o risco de forma progressiva |
| Flagger | conjunto de recursos equivalente; o Argo Rollouts ganhou pela integração mais estreita com o Argo CD |
| `RollingUpdate` comum com rollback manual | não atende ao (2); já descartado no Contexto |
