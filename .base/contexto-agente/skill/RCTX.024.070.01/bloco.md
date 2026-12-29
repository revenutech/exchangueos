# RCTX.024.070.01 — Skill: /bacen-compliance-check (`skill`)

**Code:** `RCTX.024.070.01` · subtipo `skill`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/skills/bacen-compliance-check.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/skills/bacen-compliance-check.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/skills/bacen-compliance-check.md`

## O que o arquivo diz

```markdown
---
name: bacen-compliance-check
description: Validate operacao FX contra as regras BACEN (Sistema Cambio + SCE-IED/Credito + IOF + sanctions + COS)
allowed-tools: [Bash, Read, Grep]
---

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
```
