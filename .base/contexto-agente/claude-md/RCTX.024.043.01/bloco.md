# RCTX.024.043.01 — Business Rules Quick Reference — RN_FX_001..050 (`claude-md`)

**Code:** `RCTX.024.043.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/context/business-rules.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/context/business-rules.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/context/business-rules.md`

## O que o arquivo diz

```markdown
# Business Rules Quick Reference — RN_FX_001..050

> Referência rápida. O catálogo do módulo (`.base/rules/index.md`) tem **11 aliases**; os demais desta lista são intenção, fora do catálogo. O SHACL em `.base/ontology/shapes/bacen-cambio-shapes.ttl` ainda não foi escrito.
>
> **Corpus regulatório:** `cambio-bcb` (`RKNW.368`), em `knowledge/plataforma/cambio-bcb/` na raiz da plataforma. As linhas marcadas «contradita pelo corpus, decisão do dono pendente» seguem como estão até o dono decidir; a tabela das contradições está na síntese `RKNW.368.002.01` («O que muda nas regras do exchangeos»).

## Trade & Pricing (RN_FX_001..026)

| Code | Rule |
|------|------|
| RN_FX_001 | Currency pair valid (refdata + ACTIVE) |
| RN_FX_002 | Spot T+2 (default; USD/CAD T+1; USD/MXN T+1) |
| RN_FX_005 | NDF requires fixing source (PTAX/WMR/ECB) + fixing date |
| RN_FX_010 | PvP via CLS para 18 CCYs elegiveis |
| RN_FX_013 | Amendment > USD 100k requires 4-eyes |
| RN_FX_015 | NOP monitored realtime; halt se exceder limite BCB |
| RN_FX_017 | SSI obrigatoria pre-first-settlement |
| RN_FX_021 | Forward via CIP no-arbitrage (iotafinance) |
| RN_FX_026 | NUNCA float64 (decimal.Decimal obrigatorio) |

## BACEN (RN_FX_027..050)

| Code | Rule |
|------|------|
| RN_FX_027 | Operacao apenas por instituicao autorizada BCB (fora do catálogo) |
| RN_FX_028 | Codigo natureza valido (95 codigos Circ 3.690). **Contradita pelo corpus, decisão do dono pendente:** a Circ. 3.690 foi revogada (Res. BCB 277, art. 86, XXIV); vigem os 144 códigos dos Anexos III a VIII da 277, informados pelo cliente (`RKNW.368.005.01`) |
| RN_FX_029 | eFX limit USD 10k investimento (Res 561, 01/10/2026) (fora do catálogo; está na norma, `RKNW.368.007.01`) |
| RN_FX_030 | VASP limit USD 100k (02/02/2026). **Contradita pelo corpus, decisão do dono pendente:** US$ 100 mil só para a SPSAV com contraparte não autorizada; US$ 500 mil para corretoras e afins (Res. 277, art. 29) (`RKNW.368.013.01`) |
| RN_FX_031 | Proibido VASP transfer para self-custody non-resident. **Contradita pelo corpus, decisão do dono pendente:** sem base no corpus; o art. 76-A, III e § 5º, da Res. 277 permite a carteira autocustodiada com titular identificado (`RKNW.368.013.01`) |
| RN_FX_034 | IED inbound: register SCE-IED em 30 dias. **Contradita pelo corpus, decisão do dono pendente:** o receptor identifica o par no SCE-IED antes da primeira transferência ≥ US$ 100 mil; os 30 dias valem para movimentação sem câmbio (Res. 278, arts. 34 e 36) (`RKNW.368.010.01`) |
| RN_FX_037 | IOF auto-calculado (6 aliquotas Decreto 12.499/2025). **Contradita pelo corpus, decisão do dono pendente:** o art. 15-B do Decreto 6.306 tem os incisos I a XXV (com XVII-A e XXI-A); base em reais (`RKNW.368.016.01`) |
| RN_FX_039 | COS para SISCOAF ate 1 dia util apos decisao (confere com a Circ. 3.978, art. 48, § 2º, `RKNW.368.015.01`) |
| RN_FX_046 | Penalidade ate R$ 250k por descumprimento. **Sem base no corpus, decisão do dono pendente:** a Lei 14.286, art. 20, remete à Lei 13.506, que está fora do corpus |

Ver o catálogo em `.base/rules/index.md`. «Contradita pelo corpus» aqui não muda a regra: mudar regra pede o dono.
```
