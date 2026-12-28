# MS-024j — E2E Scenario Completion (7 restantes)

**Code:** `RMLS.024.016.01` M alocado pela Baremetal em 2026-11-07 (§ 3.3.5 da CONVENTIONS, em `main` desde a 1.9.0): M=16; registro do DDD 024 em curso.
**Status:** BACKLOG
**Repo:** exchangeos · **Workstreams:** 10-quality
**Depende de:** exchangeos MS-024d · exchangeos MS-024f · **Abre:** exchangeos MS-024m
**Owner:** QA + All BC owners
**Fonte original (shape 1.1.0, preservada em 2026-11-07):** [registro/ms-024j/plano-original-shape-1.1.0.md](../registro/ms-024j/plano-original-shape-1.1.0.md)
**Medido em** 2026-12-24 19:37 BRT, exchangeos@develop 06b37f280: 12 tarefa(s) numerada(s), 12 aberta(s)

## Por quê

`tests/e2e/README.md` cataloga 10 cenários canônicos. Três implementados (01 EUR/USD spot, 05a/b risk-breach 404+400, 08 BACEN /version sanity). Sete restam — e cobrem os fluxos mais visíveis a regulador e cliente.

## Descrição

Implementar os 7 cenários E2E remanescentes contra o stack `make local-up` completo (CRDB + Kafka + Vault + OTel collector + api + worker). Usar o harness existente (`tests/e2e/harness.go`) com `require.Eventually` (nunca `time.Sleep`). Cada cenário corresponde a uma jornada de negócio real que serve de demo a stakeholder.

## Fase 1 — Implementação

### Etapa 1.1 — Cenários Spot/NDF/CFETS

- **1.1** `RTSK.024.1601.01` ⬜ Cenário 02 — USD/BRL NDF end-to-end. *Aceite:* cenário escrito (RFQ → quote → accept → trade booked → fixing-date fetch → settlement amount → settled; `require.Eventually` com deadline); `mudanca` (N1) unitária verde (ADR-039); a rodada e2e fica no fechamento do plano. *Entrega:* `tests/e2e/scenario_02_ndf_test.go` + writeup. *Escopo:* `tests/e2e/`. *Espera:* dono — liberar código (plano da etapa 9). [registro](../registro/README.md)
- **1.2** `RTSK.024.1602.01` ⬜ Cenário 03 — CFETS capture. *Aceite:* cenário escrito (capture → fxtr.031 → ack → aviso à contraparte → CFETS deal ID; a mensagem ISO do ack e a do aviso estão a definir, Allenty 18054); `mudanca` (N1) unitária verde (ADR-039); a rodada e2e fica no fechamento do plano. *Entrega:* `tests/e2e/scenario_03_cfets_capture_test.go` + writeup. *Escopo:* `tests/e2e/`. *Espera:* dono — liberar código (plano da etapa 9). [registro](../registro/README.md)
- **1.3** `RTSK.024.1603.01` ⬜ Cenário 04 — CFETS confirmation. *Aceite:* cenário escrito (2 lados submetem a fxtr.034 → pairing → CONFIRMED; a mensagem ISO da confirmação está a definir, Allenty 18054); `mudanca` (N1) unitária verde (ADR-039); a rodada e2e fica no fechamento do plano. *Entrega:* `tests/e2e/scenario_04_cfets_confirmation_test.go` + writeup. *Escopo:* `tests/e2e/`. *Espera:* dono — liberar código (plano da etapa 9). [registro](../registro/README.md)

### Etapa 1.2 — Posição + CLS

- **1.4** `RTSK.024.1604.01` ⬜ Cenário 06 — update de posição. *Aceite:* cenário escrito (3 trades mesmo par → posição = soma legs → MTM com fixing fresco); `mudanca` (N1) unitária verde (ADR-039); a rodada e2e fica no fechamento do plano. *Entrega:* `tests/e2e/scenario_06_position_test.go` + writeup. *Escopo:* `tests/e2e/`. *Espera:* dono — liberar código (plano da etapa 9). [registro](../registro/README.md)
- **1.5** `RTSK.024.1605.01` ⬜ Cenário 07 — ciclo CLS diário. *Aceite:* cenário escrito (open cycle → attach trades → PayIn window → SETTLING → CLOSED com NetReport); `mudanca` (N1) unitária verde (ADR-039); a rodada e2e fica no fechamento do plano. *Entrega:* `tests/e2e/scenario_07_cls_cycle_test.go` + writeup. *Escopo:* `tests/e2e/`. *Espera:* dono — liberar código (plano da etapa 9). [registro](../registro/README.md)

### Etapa 1.3 — Sanctions + EOD

- **1.6** `RTSK.024.1606.01` ✏️ Cenário 09 — sanctions screening. *Aceite:* cenário escrito (match OFAC fixture → ScreeningResult HIGH → caso COS aberto); `mudanca` (N1) unitária verde (ADR-039); a rodada e2e fica no fechamento do plano. *Entrega:* `tests/e2e/scenario_09_sanctions_test.go` + writeup. *Escopo:* `tests/e2e/`. *Depende:* `RTSK.024.1212.01`. *Espera:* sessão dona — implementação (após exchangeos MS-024d). [registro](../registro/README.md)
- **1.7** `RTSK.024.1607.01` ✏️ Cenário 10 — batch EOD. *Aceite:* cenário escrito (EOD → PTAX → MTM → snapshot → BACEN report → outbox na ordem); `mudanca` (N1) unitária verde (ADR-039); a rodada e2e fica no fechamento do plano. *Entrega:* `tests/e2e/scenario_10_eod_test.go` + writeup. *Escopo:* `tests/e2e/`. *Depende:* `RTSK.024.1310.01`. *Espera:* sessão dona — implementação (após exchangeos MS-024f). [registro](../registro/README.md)

### Etapa 1.4 — CI + cobertura

- **1.8** `RTSK.024.1608.01` ✏️ Workflow `e2e.yml` sobe o compose e roda os 10 cenários. *Aceite:* `mudanca` (N1) verde (ADR-039); 10 cenários no fechamento do plano. *Entrega:* `.github/workflows/e2e.yml`. *Escopo:* `.github/workflows/`. *Depende:* `RTSK.024.1601.01`, `RTSK.024.1602.01`, `RTSK.024.1603.01`, `RTSK.024.1604.01`, `RTSK.024.1605.01`, `RTSK.024.1606.01`, `RTSK.024.1607.01`. *Espera:* Baremetal — runner CI com recurso. [registro](../registro/README.md)
- **1.9** `RTSK.024.1609.01` ✏️ Cobertura ≥ 60% da superfície de API exercida por E2E. *Aceite:* configuração no workflow; `mudanca` (N1) unitária verde (ADR-039); o relatório ≥ 60% sai da rodada e2e do fechamento do plano. *Entrega:* configuração no workflow. *Escopo:* `.github/workflows/`. *Depende:* `RTSK.024.1608.01`. *Espera:* gate — ratchet de coverage. [registro](../registro/README.md)
- **1.10** `RTSK.024.1610.01` ✏️ Fixtures E2E completas. *Aceite:* fixtures para 7 cenários novos existem em `tests/e2e/fixtures/`. *Entrega:* arquivos fixture. *Escopo:* `tests/e2e/fixtures/`. *Depende:* `RTSK.024.1601.01`, `RTSK.024.1602.01`, `RTSK.024.1603.01`, `RTSK.024.1604.01`, `RTSK.024.1605.01`, `RTSK.024.1606.01`, `RTSK.024.1607.01`. *Espera:* sessão dona — implementação. [registro](../registro/README.md)

## Fase 2 — Aceite

- **2.1** `RTSK.024.1611.01` ✏️ Rodar aceite da MS. *Aceite:* tarefas da Fase 1 cumpridas + `lote` (N2) unitária verde (ADR-039); as 3 execuções seguidas do workflow sem flake ficam no fechamento do plano. *Entrega:* relatório em `registro/ms-024j/`. *Escopo:* módulo inteiro. *Espera:* gate — rodada `lote` + e2e. [registro](../registro/README.md)

## Fase 3 — Fechamento

- **3.1** `RTSK.024.1612.01` ✏️ Mover MS para `delivered/` e atualizar `milestones/index.md`. *Aceite:* MS em `delivered/`, índice sem referência em backlog. *Entrega:* commit de fechamento. *Escopo:* `.base/plans/milestones/`. *Espera:* dono — aprovação final. [registro](../registro/README.md)

## Referências

- `tests/e2e/README.md` — catálogo + harness
- `tests/e2e/harness.go` — Eventually + GET helpers
- exchangeos MS-023g (entregou harness + 3 de 10)
- exchangeos MS-024d (sanctions para cenário 09)
- exchangeos MS-024f (BACEN submission para cenário 10)
