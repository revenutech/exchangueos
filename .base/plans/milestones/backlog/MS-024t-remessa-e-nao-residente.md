# MS-024t — Remessa e conta de não residente (MS BH)

**Code:** `RMLS.024.025.01` — M alocado pelo exchangeos, dono do domínio 024 (§ 3.3.5 da CONVENTIONS); 25 conferido livre em todos os ramos do exchangeos em 2026-11-29; 1ª tarefa `RTSK.024.2501.01`. Registro na Database [272bc5].
**Status:** BACKLOG
**Repo:** exchangeos · **Workstreams:** 02-core-domain, 09-compliance
**Depende de:** exchangeos MS-024p · exchangeos MS-024q · treasuryos MS-034 · **Abre:** —
**Owner:** FX + Compliance
**Origem:** MS BH («eFX e remessa», bloco 3, onda C0) do Anexo X do RPLN.050, que o exchangeos conduz com a paymentos, a treasuryos e a accountos. Decisão do dono nesta sessão em 2026-11-29 (Allenty seq 5144): «Aceitar as duas» (W e BH), com MS nova para a parte da BH que ainda não tem linha.

## Por quê

A BH pede câmbio de varejo e regulado: eFX e VET (Res. BCB 561, em vigor desde 01/10/2026), remessa PF e PJ (cotação, contrato simplificado, IOF, beneficiário), conta vostro e conta de não residente.

- **Já tem linha:** a cotação de varejo, o IOF e o VET estão na exchangeos MS-024p (`RTSK.024.2101.01`); o teto do eFX sem fracionar é a linha espelhada `RTSK.008.514.01`.
- **Não tem linha:** a remessa PF e PJ, a conta vostro e a conta em reais de não residente. Nenhum plano do exchangeos cita remessa, vostro ou não residente (medido em 2026-11-29).

## Fase 1 — Desenho

- **1.1** `RTSK.024.2501.01` ✏️ ADR da remessa: quem faz o quê entre o exchangeos (cotação, contrato, IOF, VET), a paymentos (trilho), a treasuryos (hedge, treasuryos MS-034), a accountos (conta) e a onboardos (listas, MS Y); termos na ontologia. *Aceite:* ADR aceito pelo dono e citado pelas sessões irmãs; termos com IRI. *Entrega:* ADR + TTL. *Escopo:* `.base/adrs/`, `.base/ontology/`. *Espera:* dono — revisão do ADR; agente `bacen-compliance` para o enquadramento regulatório. [registro](../registro/README.md)

## Fase 2 — Implementação

- **2.1** `RTSK.024.2502.01` ✏️ Remessa PF e PJ no servidor: cotação, contrato simplificado, IOF e beneficiário. *Aceite:* testes unitários do contrato e do IOF com casos de referência; beneficiário em lista restritiva → recusa (falha fechada). *Entrega:* domínio + API + testes. *Escopo:* `modules/`, `api/`. *Depende:* 1.1; MS Y (`RTSK.024.1222.01`); MS-M (lançamento no razão). *Espera:* sessão PaymentOS — trilho. [registro](../registro/README.md)
- **2.2** `RTSK.024.2503.01` ✏️ Teto do eFX aplicado na remessa (RN_FX_029, Res. BCB 561). *Aceite:* teste: remessa acima do teto ou fracionada para escapar dele → recusa. *Entrega:* especificação + teste. *Escopo:* `modules/compliance/`. *Depende:* `RTSK.008.514.01`. *Espera:* dono — início. [registro](../registro/README.md)
- **2.3** `RTSK.024.2504.01` ✏️ Conta vostro e conta em reais de não residente: o exchangeos classifica e liquida; a abertura e o saldo ficam na accountos. *Aceite:* teste: operação de não residente sem conta própria → recusa; liquidação na conta certa. *Entrega:* cliente + teste. *Escopo:* `modules/settlement/`. *Depende:* 1.1. *Espera:* sessão AccountOS — linha-par. [registro](../registro/README.md)

## Fase 3 — Aceite

- **3.1** `RTSK.024.2505.01` ✏️ Rodar aceite da MS. *Aceite:* tarefas das Fases 1 e 2 cumpridas + N1 unitária verde (Allenty 2397/4839). *Entrega:* relatório em `registro/ms-024t/`. *Escopo:* módulo inteiro. *Espera:* gate — rodada do head de integração. [registro](../registro/README.md)

## Fase 4 — Fechamento

- **4.1** `RTSK.024.2506.01` ✏️ Mover MS para `delivered/` e atualizar `milestones/index.md`. *Aceite:* MS em `delivered/`, índice sem referência em backlog. *Entrega:* commit de fechamento. *Escopo:* `.base/plans/milestones/`. *Espera:* dono — aprovação final. [registro](../registro/README.md)

## Referências

- RPLN.050.001.01 Anexo X, MS BH (bloco 3, onda C0) · Allenty 5129 (partida) · Allenty 5144 (esta MS)
- exchangeos MS-024p (varejo do app) · exchangeos MS-024q (contrato e registro no BCB, MS W) · exchangeos MS-024d 1.20 (MS Y) · treasuryos MS-034
- Trade finance (MS BE) é conduzido pelo exchangeos (decisão do dono na sessão Platform em 2026-11-29, «ExchangueOS sera a dona») e vive dentro dele, como contexto `tradefinance` (decisão do dono nesta sessão em 2026-11-29, que substitui a ida ao `tradeos` da Allenty 5144). O ACC e o ACE ficam junto do contrato de câmbio. A BE é a exchangeos MS-024u (`RMLS.024.026.01`).
