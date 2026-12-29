# RCTX.024.044.01 — Glossary — ExchangeOS Ubiquitous Language (`claude-md`)

**Code:** `RCTX.024.044.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/context/glossary.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/context/glossary.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/context/glossary.md`

## O que o arquivo diz

```markdown
# Glossary — ExchangeOS Ubiquitous Language

> Quick reference cacheable. Loaded via @context/glossary.md em CLAUDE.md.

## FX Domain

- **Spot** — FX trade settled em T+2 (default; T+1 USD/CAD e USD/MXN)
- **Forward** — FX trade settled em T+N futuro
- **Swap** — 2 trades simultaneos (near leg + far leg)
- **NDF (Non-Deliverable Forward)** — cash-settled em USD (BRL/CNY/INR/KRW)
- **Pip** — smallest unit (4 decimals for majors, 2 for JPY)
- **NOP (Net Open Position)** — exposicao realtime per CCY pair
- **MTM (Mark-to-Market)** — revaluation EOD via fixing source
- **CIP (Covered Interest Parity)** — no-arbitrage forward formula
- **PTAX** — BACEN daily fixing rate (4 windows survey 10/11/12/13h SP)

## Standards

- **ISO 20022 fxtr** — Foreign Exchange Trade messages (15 messages CLS + CFETS)
- **CLS** — Continuous Linked Settlement Bank (BIC: CLSBUS33, 18 CCYs eligible)
- **CFETS** — China Foreign Exchange Trade System (PTPP)
- **PvP** — Payment vs Payment (atomic settlement)
- **SWIFT MT** — Legacy financial messaging (MT300/MT304/MT202)

## BACEN

> Corrigido em 2026-12-19 contra o corpus `cambio-bcb` (`RKNW.368`), em `knowledge/plataforma/cambio-bcb/` na raiz da plataforma. Códigos dos documentos no `index.md` do tema.

- **Sistema Câmbio** — sistema do BCB onde a instituição registra cada evento da operação (contratação, alteração, liquidação, cancelamento, baixa), em horários e prazos do art. 78 da Res. BCB 277 (`RKNW.368.004.01`)
- **DEC** — termo **sem base no corpus**: nenhuma norma lida menciona «Declaração Eletrônica de Câmbio», e a Lei 14.286 não traz corte de USD 10K para declaração. O registro da operação é no Sistema Câmbio; o corte de US$ 10 mil da Res. 277 é o de espécie (art. 12) (`RKNW.368.003.01`, lacuna 8; `RKNW.368.004.01`)
- **SCE-IED** — Sistema de Capitais Estrangeiros — Investimento Estrangeiro Direto; o receptor informa, e o código SCE-IED do par receptor-investidor vai nas transferências ≥ US$ 100 mil (Res. BCB 278, arts. 21 e 34) (`RKNW.368.010.01`)
- **SCE-Crédito** — crédito externo; o devedor informa, e o código SCE-Crédito vai em todas as transferências (Res. BCB 278, art. 21) (`RKNW.368.010.01`)
- **CBE** — Capitais Brasileiros no Exterior: declaração do residente ao BCB (Res. BCB 279), anual de 15/2 a 5/4 e trimestral; **não existe «SCE-CBE»** (`RKNW.368.011.01`)
- **Siscoaf / COS** — Comunicação de Operação Suspeita ao Coaf, pelo Siscoaf, até o dia útil seguinte à decisão (Circ. 3.978, art. 48, § 2º) — PLD/FT (`RKNW.368.015.01`)
- **IOF-Câmbio** — alíquota por inciso do art. 15-B do Decreto 6.306 (incisos I a XXV, com XVII-A e XXI-A), na redação do Decreto 12.499/2025; a maioria das saídas a 3,5%; base em reais, fato gerador na liquidação. Não são «6 alíquotas» (`RKNW.368.016.01`; `RKNW.368.002.01`)
- **PTAX** — BACEN fixing rate
- **PSAV / SPSAV** — prestadora de serviços de ativos virtuais (Res. BCB 519, 520 e 521, vigência 2/2/2026). Limite de US$ 100 mil só para a SPSAV com contraparte não autorizada; US$ 500 mil para corretoras e afins (Res. 277, art. 29) (`RKNW.368.013.01`)
- **eFX** — serviço de pagamento ou transferência internacional (Res. BCB 277, Título V, na redação da Res. 561, vigência 1º/10/2026); limite de US$ 10 mil nas modalidades limitadas do art. 49, inclusive investimento, e não um limite «para IPs» (`RKNW.368.007.01`)
- **Classificação da finalidade** — 144 códigos dos Anexos III a VIII da Res. BCB 277, informados pelo cliente (art. 4º). A Circ. 3.690 («95 códigos») foi revogada (Res. 277, art. 86, XXIV) (`RKNW.368.005.01`; `RKNW.368.002.01`)
- **Lei 14.286/2021** — Novo Marco Cambial
- **Res. BCB 277/2022** — regulamento do mercado de câmbio, alterado por outras resoluções (337, 521, 539, 561, 574, 575 e outras); as Res. 278 e 279 tratam de capital estrangeiro e de CBE (`RKNW.368.002.01`)

## Infrastructure

- **CRDB** — CockroachDB, TLS verify-full; sem banco na malha hoje: o hub compartilhado saiu em 2026-11-10 e a malha não tem override nem base do exchangeos (NavigatorOS, 2026-12-20). Quando entrar, o padrão é TLS verify-full, como nos outros módulos; nunca `--insecure`
- **GKE Autopilot** — Google Kubernetes Engine managed
- **WIF** — Workload Identity Federation (zero JSON keys)
- **CMEK** — Customer-Managed Encryption Keys (Cloud KMS HSM)
- **mTLS** — Mutual TLS (cert-based authn)
- **OIDC** — OpenID Connect (Keycloak)
- **Vault SPI** — Keycloak Service Provider Interface para Vault secrets

## Standards-Absorbed

- **FIBO** — Financial Industry Business Ontology (canonical base)
- **ISO 27001:2022** — ISMS Requirements (93 Annex A controls)
- **SLSA L3** — Supply chain Level 3 (provenance + attestation + non-falsifiable)
- **OWL 2 DL** — Web Ontology Language Description Logic profile

## Internal

- **Allenty** — base de contexto da plataforma (registro de decisões, revenu-mcp); antigo `cognee-revenu`
- **RN_FX_NNN** — alias de regra de domínio; catálogo em `.base/rules/index.md` (11 aliases)
- **RFLW.024.NNN.NN** — Flow code (Revenu FLoW, domain 024 = ExchangeOS)
- **RPTN** — padrões da plataforma aplicados; ver `.base/patterns/index.md`
- **BC (Bounded Context)** — 14 BCs em ExchangeOS
```
