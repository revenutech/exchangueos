# MS-024u — Trade finance (MS BE)

**Code:** `RMLS.024.026.01` — M alocado pelo exchangeos, dono do domínio 024 (§ 3.3.5 da CONVENTIONS); 26 conferido livre em todos os ramos do exchangeos em 2026-11-29; 1ª tarefa `RTSK.024.2601.01`. Registro pela Database [272bc5].
**Status:** BACKLOG (onda C3)
**Repo:** exchangeos · **Workstreams:** 02-core-domain
**Depende de:** exchangeos MS-024q 1.2 · exchangeos MS-024t · loanos MS AZ · **Abre:** —
**Owner:** FX + Credit
**Origem:** MS BE («Trade finance», bloco 3, onda C3 / backlog) do Anexo X do RPLN.050. O dono decidiu o condutor na sessão Platform em 2026-11-29: «ExchangueOS sera a dona» (só o condutor). Nesta sessão, também em 2026-11-29, o dono escolheu «Contexto no exchangeos»: um bounded context novo dentro do exchangeos, junto do contrato de câmbio, sem pasta nova na raiz. É esta segunda decisão que substitui a ida ao `tradeos` da Allenty 5144. O seq vem da Database.

## Por quê

A BE pede ACC e ACE, carta de crédito, fiança e garantia bancária e cobrança documentária. Sindicalizados e leasing ficam no backlog. O exchangeos não tem nenhuma linha de trade finance hoje (medido em 2026-11-29). O ACC e o ACE são adiantamentos sobre o contrato de câmbio, e o contrato e o registro no BCB são do exchangeos (exchangeos MS-024q 1.2). Os outros produtos são de crédito e de garantia, com a parte de risco e de limite na loanos e na riskos.

## Fase 1 — Desenho

- **1.1** `RTSK.024.2601.01` ✏️ ADR do contexto `tradefinance`: fronteira com o contrato de câmbio (exchangeos), o crédito e as garantias (loanos, MS AZ), o limite e o risco (riskos), o lançamento no razão (ledgeros, MS M) e as listas (MS Y); mensagens escolhidas no catálogo pela regra dos identificadores (classe A se houver ISO 20022, senão B ou C); termos na ontologia. *Aceite:* ADR aceito pelo dono e citado pelas sessões irmãs; termos com IRI. *Entrega:* ADR + TTL. *Escopo:* `.base/adrs/`, `.base/ontology/`. *Espera:* dono — revisão do ADR; agentes `bacen-compliance` e `fx-domain` para o enquadramento. [registro](../registro/README.md)

## Fase 2 — Implementação

- **2.1** `RTSK.024.2602.01` ✏️ ACC e ACE ligados ao contrato de câmbio. *Aceite:* testes de domínio: adiantamento sem contrato registrado → recusa; liquidação do contrato baixa o adiantamento. *Entrega:* domínio + testes. *Escopo:* `modules/tradefinance/`. *Depende:* 1.1; `RTSK.024.2202.01` (registro no BCB). *Espera:* sessão LoanOS — linha-par de crédito. [registro](../registro/README.md)
- **2.2** `RTSK.024.2603.01` ✏️ Carta de crédito de importação e de exportação. *Aceite:* testes de domínio do ciclo (emissão, aviso, apresentação, pagamento); documento fora das condições → recusa. *Entrega:* domínio + testes. *Escopo:* `modules/tradefinance/`. *Depende:* 1.1. *Espera:* dono — início. [registro](../registro/README.md)
- **2.3** `RTSK.024.2604.01` ✏️ Fiança e garantia bancária. *Aceite:* testes: emissão acima do limite → recusa; execução lança no razão. *Entrega:* domínio + testes. *Escopo:* `modules/tradefinance/`. *Depende:* 1.1; loanos MS AZ (garantias); MS-M. *Espera:* sessão LoanOS — garantias (loanos MS AZ); sessão RiskOS — limite de emissão. [registro](../registro/README.md)
- **2.4** `RTSK.024.2605.01` ✏️ Cobrança documentária. *Aceite:* testes do ciclo (remessa, aceite, pagamento, devolução). *Entrega:* domínio + testes. *Escopo:* `modules/tradefinance/`. *Depende:* 1.1. *Espera:* dono — início. [registro](../registro/README.md)

## Fase 3 — Aceite

- **3.1** `RTSK.024.2606.01` ✏️ Rodar aceite da MS. *Aceite:* tarefas das Fases 1 e 2 cumpridas + N1 unitária verde (Allenty 2397/4839). *Entrega:* relatório em `registro/ms-024u/`. *Escopo:* módulo inteiro. *Espera:* gate — rodada do head de integração. [registro](../registro/README.md)

## Fase 4 — Fechamento

- **4.1** `RTSK.024.2607.01` ✏️ Mover MS para `delivered/` e atualizar `milestones/index.md`. *Aceite:* MS em `delivered/`, índice sem referência em backlog. *Entrega:* commit de fechamento. *Escopo:* `.base/plans/milestones/`. *Espera:* dono — aprovação final. [registro](../registro/README.md)

## Backlog

Sindicalizados e leasing (fora do escopo da BE nesta onda).

## Referências

- RPLN.050.001.01 Anexo X, MS BE (bloco 3, onda C3) · condutor: decisão do dono na sessão Platform (2026-11-29) · lugar: decisão do dono nesta sessão (2026-11-29), que substitui a Allenty 5144 quanto ao `tradeos`
- exchangeos MS-024q 1.2 (contrato e registro no BCB) · exchangeos MS-024t (remessa) · loanos MS AZ (garantias)
