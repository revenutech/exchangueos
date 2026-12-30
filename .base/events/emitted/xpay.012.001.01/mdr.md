# MDR — xpay.012.001.01

<!-- GERADO por `msgrepo mdr xpay.012.001.01`. Não edite à mão: a fonte é
     messages/xpay.012.001.01/definition.yaml. -->

**pedido de liquidação da perna em reais do câmbio**

O exchangeos pede ao paymentos a liquidação da perna em reais de um câmbio pelo STR. O razão do ledgeros monta e liquida a pacs.009 (/v1/settlements/rtgs/initiate); o paymentos só transporta. Decisões do dono DV 15064 a 15067; reserva DV 15078 e 15080. A chave Kafka é a chave_perna, a idempotência do pedido (ce_source, id do agregado, passo e perna); os headers são msg_def_idr e tenant_id, no mesmo envelope da xpay.003. O valor é texto decimal, positivo, até 2 casas, nunca número, e a moeda é só BRL. Sem uetr, o paymentos deriva um de (tenant, chave_perna). O desfecho volta na xpay.013.001.01. Classe B com relatedTo pacs.009.001.12 (FinancialInstitutionCreditTransfer); o conteúdo é nosso, o pedido interno entre módulos com a chave da perna e o tenant (BJ-071). O emissor vai no BAH e o identificador no header msg_def_idr.

## Identificação

| | |
|---|---|
| Identificador | `xpay.012.001.01` |
| Business area | `xpay` — Pagamento — orquestração multi-rail, PIX, TED, boleto, ACH, STR |
| Classe | B — própria com parente ISO |
| URN | `urn:revenu:msg:xsd:xpay.012.001.01` |
| Tópico Kafka | `revenu.xpay.012` |
| Subject | `revenu.xpay.012-tech.revenu.xpay.PedidoDeLiquidacaoDaPernaEmReaisDoCambio_012_001_01` |
| Status | REGISTERED |
| Business Justification | BJ-071 |

## Parentesco

- **relatedTo** `pacs.009.001.12` — a mensagem ISO 20022 análoga. Classe B preserva
  a semântica sem forçar a mensagem para dentro de um namespace que não é nosso.

## Emissão e consumo

O emissor **não** faz parte do identificador: vive no BAH `head.001`, campo `Fr`
(RN_MSG_003). É isso que permite esta definição servir a mais de um emissor.

| Papel | Módulos |
|---|---|
| Emite | `exchangeos` |
| Consome | `paymentos` |

## Payload

Todo campo referencia um Business Component do Data Dictionary
(RN_MSG_005). Tipo primitivo solto não é permitido.

| Campo | Business Component | Obrigatório | Classificação | Criticidade |
|---|---|---|---|---|
| `tenant_id` | `TenantContext.organizationId` | sim | OPERATIONAL | TIER_1 (SLO >= 99,9%) |
| `chave_perna` | `PernaEmReaisDoCambio.chavePerna` | sim | OPERATIONAL | TIER_2 (SLO >= 99,5%) |
| `trade_id` | `PernaEmReaisDoCambio.tradeId` | não | OPERATIONAL | TIER_2 (SLO >= 99,5%) |
| `ispb_contraparte` | `PernaEmReaisDoCambio.ispbContraparte` | sim | PUBLIC | TIER_2 (SLO >= 99,5%) |
| `valor` | `PernaEmReaisDoCambio.valor` | sim | FINANCIAL | TIER_2 (SLO >= 99,5%) |
| `moeda` | `PernaEmReaisDoCambio.moeda` | sim | PUBLIC | TIER_2 (SLO >= 99,5%) |
| `uetr` | `PernaEmReaisDoCambio.uetr` | não | OPERATIONAL | TIER_2 (SLO >= 99,5%) |

## Evolução

| Mudança | Resultado |
|---|---|
| Campo opcional novo | nada — mesma versão |
| Campo removido, tipo alterado, opcional vira obrigatório | `version` +1 → `xpay.012.001.02` |
| Perfil mais estreito para mercado ou tenant | `variant` +1 → `xpay.012.002.01` |
| Semântica diferente | mensagem nova, não versão nem variante |

O modo de compatibilidade do Schema Registry é o gate mecânico; `version` é a
decisão semântica. O registry é piso, não teto — ver `RA.md` §6.
