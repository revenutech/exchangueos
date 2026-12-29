---
name: bacen-compliance-check
description: Validate operacao FX contra as regras BACEN (Sistema Cambio + SCE-IED/Credito + IOF + sanctions + COS)
allowed-tools: [Bash, Read, Grep]
---
<!-- GERADO por contexto project · fonte RCTX.024.070.01 (exchangeos:.base/contexto-agente/skill/RCTX.024.070.01/bloco.md) · sha256 6bea144922707a027dc1b2b2df3bf515928b83951f05c20d287e30614c4c6d3c · 2026-12-29 BRT · não editar: altere o canónico -->

# Skill: /bacen-compliance-check

## Trigger
`/bacen-compliance-check <trade_id_or_request_yaml>`

## Workflow (referencia: agente `bacen-compliance`; corpus `cambio-bcb`, `RKNW.368`)
1. Validate finalidade informada pelo cliente (144 codigos dos Anexos III a VIII da Res. BCB 277; a Circ 3.690 foi revogada — `RKNW.368.005.01`)
2. Check registro do evento no Sistema Cambio (Res. 277, arts. 78 e 79 — `RKNW.368.004.01`; a «DEC» nao tem base no corpus)
3. Calculate IOF (art. 15-B do Decreto 6.306 na redacao do 12.499/2025, aliquota por inciso, base em reais — `RKNW.368.016.01`)
4. Sanctions screen (OFAC SDN + ONU + BCB lista + FATF jurisdicoes risco)
5. Check SCE-IED registration trigger (if IED inbound)
6. Check SCE-Credito registration (if credito externo)
7. CBE: declaracao do residente, nao da instituicao (`RKNW.368.011.01`)
8. Ativos virtuais: limites do art. 29 da Res. 277 (USD 100 mil SPSAV, USD 500 mil corretoras e afins, so com contraparte nao autorizada — `RKNW.368.013.01`)
9. eFX limit check (USD 10 mil nas modalidades limitadas do art. 49 — `RKNW.368.007.01`)
10. Generate compliance report (PASS/FAIL per rule + required actions)
