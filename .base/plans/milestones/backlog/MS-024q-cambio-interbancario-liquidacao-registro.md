# MS-024q — Câmbio no papel certo: liquidação, registro no BCB e NOP

**Code:** `RMLS.024.022.01` — M alocado pelo exchangeos, dono do domínio 024 (§ 3.3.5 da CONVENTIONS); 22 conferido livre em todos os ramos do exchangeos em 2026-11-28; 1ª tarefa `RTSK.024.2201.01`.
**Status:** BACKLOG
**Repo:** exchangeos · **Workstreams:** 02-core-domain, 09-compliance
**Depende de:** exchangeos MS-024f · exchangeos MS-024g · exchangeos MS-024o · ledgeros MS-078 7.5 · **Abre:** exchangeos MS-024t · exchangeos MS-024u
**Owner:** Settlement + Compliance + Risk
**Origem:** auditoria profunda da Core (2026-11-28, 177 lacunas em 31 MS, guarda-chuva RPLN.050). O exchangeos conduz a metade câmbio da **MS-W** e é par da **MS-M**, que a LedgerOS conduz. Decisão do dono nesta sessão em 2026-11-28 (Allenty seq 4628): MS nova para a PRD-23, a PRD-25 na exchangeos MS-024o 1.1 e a linha-par da MS-M aqui.
**Medido em** 2026-12-24 19:37 BRT, exchangeos@develop 06b37f280: 7 tarefa(s) numerada(s), 7 aberta(s)

## Por quê

Lacunas medidas pela Core e conferidas por esta sessão em 2026-11-28:

| lacuna | severidade | medido |
|---|---|---|
| **PRD-23** | crítica | Não há liquidação fora da CLS: `modules/settlement/` só tem `.gitkeep`. Não há registro do contrato no BCB: `pkg/bacen/submission/submitter.go:104` é só interface, sem implementação nem chamador, e o `cmd/eod/main.go:31` é um TODO que só espera o sinal. A NOP não é recalculada: há o agregado `modules/position/domain/position.go`, mas não há o recálculo nem a trava da `RN_FX_015` |
| **PRD-24** (par da MS-M) | crítica | O câmbio não toca accountos, paymentos nem ledgeros. O comércio publica num barramento em processo (`internal/container/container.go:99`), e payin e CLS usam publicador noop (`:317-326`). O ADR-007 (razão duplo) não é aplicado |
| **PRD-25** | média | O `xfxt.001` (`cambio.taxa_publicada`) está REGISTERED, sem emissor. **Não entra aqui:** é a exchangeos MS-024o 1.1 (`RTSK.024.2001.01`), que emite |

## Descrição

Esta MS **não duplica** o que já está planejado:
- os adaptadores de envio ao BACEN (cliente mTLS, XAdES, DEC e SCE-*) são da **exchangeos MS-024f**;
- a COS ao SISCOAF é da **exchangeos MS-024g**;
- a liquidação do varejo do app é da **exchangeos MS-024p 2.5**.

Aqui entram a liquidação interbancária fora da CLS, o registro do contrato de câmbio, o fim de dia, a NOP com trava e o lançamento contábil do interbancário.

Fica com o dono, o contador e o jurídico: quem gera o conteúdo do registro de câmbio (questão 1 do inventário da ledgeros MS-078 7.5, `registro/ms-078-rc18/2026-11-23-7-5-inventario-bcb-a32a.md`), além dos leiautes e dos prazos (questão 4).

## Fase 1 — Implementação

### Etapa 1.1 — Liquidação e registro

- **1.1** `RTSK.024.2201.01` ✏️ Liquidação fora da CLS (gross e STR), em `modules/settlement/`: agregado, serviço e repositório. *Aceite:* testes de domínio (TDD, `decimal.Decimal`) para liquidar, falhar e estornar; migração em par up/down com `tenant_id`. *Entrega:* código + migração + teste. *Escopo:* `modules/settlement/`, `migrations/`. *Depende:* `RTSK.024.2205.01` (lançamento). *Espera:* sessão dona — implementação. [registro](../registro/README.md)
- **1.2** `RTSK.024.2202.01` ✏️ Registro do contrato de câmbio no BCB: uma implementação do `Submitter` para o contrato e um chamador no fluxo do trade confirmado. *Aceite:* teste contra o mock do BACEN: o trade confirmado gera o registro, e a recusa vira estado no `BACENReport`. *Entrega:* implementação + chamador + teste. *Escopo:* `pkg/bacen/submission/`, `modules/compliance/`, `modules/trade/`. *Depende:* `RTSK.024.1302.01` e `RTSK.024.1304.01` (exchangeos MS-024f). *Espera:* dono — quem gera o conteúdo, o leiaute e o prazo, com contador e jurídico (ledgeros MS-078 7.5, questões 1 e 4). [registro](../registro/README.md)

### Etapa 1.2 — Fim de dia e NOP

- **1.3** `RTSK.024.2203.01` ✏️ Pipeline do `cmd/eod`: fixing PTAX, reavaliação MTM, snapshot de posição e envio dos relatórios do dia, no lugar do TODO de `cmd/eod/main.go:31`. *Aceite:* teste de ponta a ponta com relógio controlado: um dia gera MTM e snapshot, e o envio chama o `Submitter`. *Entrega:* `cmd/eod/` + teste. *Escopo:* `cmd/eod/`, `modules/position/`, `modules/refdata/`. *Depende:* 1.2, 1.4. *Espera:* sessão dona — implementação. [registro](../registro/README.md)
- **1.4** `RTSK.024.2204.01` ✏️ NOP recalculada a cada trade, com trava (`RN_FX_015`): acima do limite BCB, o trade novo que aumenta a exposição é recusado. *Aceite:* teste de domínio: a sequência de trades leva a NOP ao teto e o próximo trade é recusado com motivo; o de redução passa. *Entrega:* serviço + teste. *Escopo:* `modules/position/`, `modules/risk/`. *Espera:* sessão dona — implementação. [registro](../registro/README.md)

### Etapa 1.3 — Razão (par da MS-M)

- **1.5** `RTSK.024.2205.01` ✏️ Linha-par da **MS-M** (LedgerOS, PRD-24): o interbancário lança no ledgeros pelo contrato evento → COSIF do câmbio, com o IOF a recolher, aplicando o ADR-007 (razão duplo, com o ledgeros como autoridade contábil). O barramento em processo e os publicadores noop dão lugar ao outbox. A perna em reais vai ao paymentos pela `xpay.012` (tópico `revenu.xpay.012`, evento `fx.brl_leg.settlement_requested`), que o paymentos já assina e que hoje ninguém emite; a versão a emitir é a `xpay.012.001.02`, PLANNED no catálogo (Allenty 15711 a 15715). *Aceite:* teste com dublê do ledgeros: trade liquidado gera lançamento com o COSIF do contrato; o IOF vai para a conta a recolher; sem lançamento confirmado, a liquidação não fecha. *Entrega:* adaptador + outbox + teste. *Escopo:* `internal/container/`, `modules/settlement/`, `pkg/outbox/`. *Depende:* MS-M (RTSK a sair pela Allenty), `RTSK.080.805.01` (outbox). *Espera:* sessão LedgerOS — contrato evento → COSIF do câmbio. [registro](../registro/README.md)

## Fase 2 — Aceite

- **2.1** `RTSK.024.2206.01` ✏️ Rodar aceite da MS. *Aceite:* tarefas da Fase 1 cumpridas + N2 unitária verde; o fim de dia roda em staging. *Entrega:* relatório em `registro/ms-024q/`. *Escopo:* módulo inteiro. *Espera:* gate — rodada `lote` do head de integração. [registro](../registro/README.md)

## Fase 3 — Fechamento

- **3.1** `RTSK.024.2207.01` ✏️ Mover MS para `delivered/` e atualizar `milestones/index.md`. *Aceite:* MS em `delivered/`, índice sem referência em backlog. *Entrega:* commit de fechamento. *Escopo:* `.base/plans/milestones/`. *Espera:* dono — aprovação final. [registro](../registro/README.md)

## Referências

- Auditoria profunda da Core, 2026-11-28 (PRD-23, PRD-24, PRD-25; MS-W, MS-M; RPLN.050)
- ADR-007 (razão duplo) · ADR-009 (varejo) · `RN_FX_015` (NOP) · `RN_FX_037` (IOF)
- exchangeos MS-024f (adaptadores BACEN) · exchangeos MS-024g (COS) · exchangeos MS-024o (taxa) · exchangeos MS-024p (varejo) · ledgeros MS-078 7.5 (inventário BCB)
