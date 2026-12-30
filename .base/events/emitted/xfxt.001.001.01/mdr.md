# MDR — xfxt.001.001.01

<!-- GERADO por `msgrepo mdr xfxt.001.001.01`. Não edite à mão: a fonte é
     messages/xfxt.001.001.01/definition.yaml. -->

**taxa de câmbio publicada**

O exchangeos publicou UMA cotação de câmbio de um par de moedas (tipo PTAX, BALANCETE, POSICAO ou CLIENTE; compra e venda com 8 casas; janela PTAX só na PTAX; fonte; versão que sobe a cada correção do mesmo rate_id). Uma cotação por mensagem, não lista. Substitui como fonte a xtry.009.001.01 e a xtry.010.001.01, que saem a WITHDRAWN quando a treasuryos tirar os MustID (RMLS.050.003.01 (MS-079) 1.9). Classe C: a ISO 20022 não tem mensagem de publicação de taxa de câmbio (BJ-031). Nota do emissor: a fonte MANUAL é só contingência, com quem publicou e o motivo no audit do exchangeos, fora do payload.

## Identificação

| | |
|---|---|
| Identificador | `xfxt.001.001.01` |
| Business area | `xfxt` — FX interno — cotação, deal, posição além do fxtr |
| Classe | C — própria sem parente |
| URN | `urn:revenu:msg:xsd:xfxt.001.001.01` |
| Tópico Kafka | `revenu.xfxt.001` |
| Subject | `revenu.xfxt.001-tech.revenu.xfxt.TaxaDeCambioPublicada_001_001_01` |
| Status | REGISTERED |
| Business Justification | BJ-031 |

## Emissão e consumo

O emissor **não** faz parte do identificador: vive no BAH `head.001`, campo `Fr`
(RN_MSG_003). É isso que permite esta definição servir a mais de um emissor.

| Papel | Módulos |
|---|---|
| Emite | `exchangeos` |
| Consome | — |

## Payload

Todo campo referencia um Business Component do Data Dictionary
(RN_MSG_005). Tipo primitivo solto não é permitido.

| Campo | Business Component | Obrigatório | Classificação | Criticidade |
|---|---|---|---|---|
| `rate_id` | `ExchangeRateQuote.rateId` | sim | OPERATIONAL | TIER_2 (SLO >= 99,5%) |
| `tipo_taxa` | `ExchangeRateQuote.rateType` | sim | PUBLIC | TIER_2 (SLO >= 99,5%) |
| `par` | `CurrencyPair` | sim | — | — |
| `taxa_compra` | `ExchangeRateQuote.buyRate` | sim | FINANCIAL | TIER_2 (SLO >= 99,5%) |
| `taxa_venda` | `ExchangeRateQuote.sellRate` | sim | FINANCIAL | TIER_2 (SLO >= 99,5%) |
| `janela_ptax` | `ExchangeRateQuote.ptaxWindow` | não | PUBLIC | TIER_2 (SLO >= 99,5%) |
| `t_emissao` | `ExchangeRateQuote.issuedAt` | sim | OPERATIONAL | TIER_2 (SLO >= 99,5%) |
| `fonte` | `ExchangeRateQuote.source` | sim | PUBLIC | TIER_2 (SLO >= 99,5%) |
| `versao` | `ExchangeRateQuote.version` | sim | OPERATIONAL | TIER_2 (SLO >= 99,5%) |

## Evolução

| Mudança | Resultado |
|---|---|
| Campo opcional novo | nada — mesma versão |
| Campo removido, tipo alterado, opcional vira obrigatório | `version` +1 → `xfxt.001.001.02` |
| Perfil mais estreito para mercado ou tenant | `variant` +1 → `xfxt.001.002.01` |
| Semântica diferente | mensagem nova, não versão nem variante |

O modo de compatibilidade do Schema Registry é o gate mecânico; `version` é a
decisão semântica. O registry é piso, não teto — ver `RA.md` §6.
