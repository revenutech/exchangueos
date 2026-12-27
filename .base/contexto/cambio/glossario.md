# Glossário do contexto `Cambio` (exchangeos)

> **Fonte: RDIC.** O significado do termo que tem código vem do dicionário da plataforma,
> `ledgeros/.base/aasc/iso20022/dictionary/dictionary.yaml` (versão `1.120.0`, `develop` `d735db5ac`,
> lido em 2026-12-24). Este glossário dá o nome de negócio e aponta o código; se divergir do RDIC, o
> RDIC está certo. **«sem RDIC»** quer dizer que o termo não tem código hoje: nenhum foi inventado
> aqui, e quem aloca é o dono do dicionário (ledgeros).
>
> **Ontologia:** classe em `.base/ontology/`. «—» quer dizer que a ontologia do módulo não tem a classe.
> **Norma:** `ledgeros:ADR-087` (`RADR.050.087.01`) D4 e Anexo C C-05 do `ledgeros:RPLN.050.001.01`. O canvas do contexto é
> o `canvas.yaml` ao lado.

## Escopo

**É deste contexto:** o câmbio de cliente e o interbancário, da cotação à liquidação; a posição de câmbio; a taxa
e a PTAX; a natureza da operação e o IOF; a triagem das partes contra listas restritivas.

**Câmbio: o que é daqui e o que é do TreasuryOS.** Os dois módulos têm código de câmbio; a divisão é esta:

| Assunto | De quem é | Fonte |
|---|---|---|
| Câmbio de cliente e interbancário | **Câmbio** (`modules/trade`, `modules/quote`) | ADR-008 (PROPOSED), ADR-009 (DRAFT) |
| Contrato da operação e posição de câmbio única | **Câmbio** (`modules/position`) | T-D2; o registro da mesa ainda não existe |
| Publicar taxa e PTAX | **Câmbio** | T-D14; MS-024o, ainda sem código |
| Liquidação CLS e CFETS, IOF e classificação cambial | **Câmbio** | ADR-008 |
| Executar o hedge | **Câmbio** | T-D16; ainda sem código |
| Decidir o câmbio de mesa e o hedge | TreasuryOS (`modules/fx`) | T-D16; RRUL.283.001.01 a 004.01 |
| Saldo dos nostros | TreasuryOS | D12 do plano 02 do treasuryos |

As decisões T-D e D são do dono (2026-10-26) e estão em `treasuryos:.base/plans/02-integracao-nativa-na-plataforma.md`.

**Também não é deste contexto:** contabilidade (LedgerOS); trilho em reais (PaymentOS); conta e titular
(AccountOS); posição cambial da carteira de investimento (InvestOS).

## Negociação

| Termo | O que quer dizer aqui | RDIC | Ontologia | No código |
|---|---|---|---|---|
| Operação de câmbio | Contrato de compra e venda de moeda, de cliente ou interbancário. | sem RDIC | `exos:FXTrade` | `modules/trade/domain/fxtrade.go:44` |
| Tipo da operação | Pronto (`SPOT`), a termo (`FORWARD`), `NDF` ou `SWAP`. | sem RDIC | `exchangeos:TradeType` | `modules/trade/domain/fxtrade.go:13` |
| Estado da operação | De `PENDING` a `SETTLED`, `CANCELLED` ou `REJECTED`. | sem RDIC | `exos:TradeStatus` | `modules/trade/domain/fxtrade.go:23` |
| Local de liquidação | `CLS`, `BILATERAL` ou `CFETS`. | sem RDIC | `exos:SettlementVenue` | `modules/trade/domain/fxtrade.go:35` |
| Cotação | Preço de compra e venda de um par, com validade. | `RDIC.024.103.01` (ExchangeRateQuote) | `exos:Quote` | `modules/quote/domain/quote.go:41` |
| Pedido de cotação (RFQ) | O pedido do cliente que gera a cotação. | sem RDIC | `exos:RFQ` | `modules/quote/domain/rfq.go:22` |
| Par de moedas | Moeda base e moeda cotada, distintas. | `RDIC.024.100.01` (CurrencyPair) | — | `modules/trade/domain/fxtrade.go:53` |
| Taxa de câmbio | Unidades da moeda cotada por unidade da base, com 8 casas. | `RDIC.024.001.01` (TaxaDeCambio) | — | `modules/trade/domain/fxtrade.go:57` |
| PTAX | Taxa do BCB, pelas janelas do dia e pelo fechamento. | `RDIC.024.002.01` (JanelaPtax) | — | `pkg/pricing/ptax.go:1` |

## Liquidação e posição

| Termo | O que quer dizer aqui | RDIC | Ontologia | No código |
|---|---|---|---|---|
| Ciclo CLS | Um dia de liquidação pagamento contra pagamento. | sem RDIC | `exos:CLSCycle` | `modules/cls_settlement/domain/cycle.go:34` |
| Instrução de pay-in | A obrigação de uma moeda num ciclo CLS. | sem RDIC | `exos:PayInInstruction` | `modules/payin/domain/payin.go:32` |
| Relatório líquido | A posição líquida do ciclo. | sem RDIC | `exos:NetReport` | `modules/netreport/domain/netreport.go:14` |
| Captura CFETS | O envio da operação à CFETS. | sem RDIC | `exchangeos:CaptureStatus` | `modules/cfets_capture/domain/capture.go:22` |
| Confirmação CFETS | O casamento da operação na CFETS. | sem RDIC | `exchangeos:ConfirmationStatus` | `modules/cfets_confirmation/domain/confirmation.go:20` |
| Posição de câmbio | Comprado, vendido e líquido por banco e moeda. | sem RDIC | `exos:Position` | `modules/position/domain/position.go:14` |
| Limite | Teto e uso por tipo e escopo. | sem RDIC | `exos:Limit` | `modules/risk/domain/limit.go:29` |

## Conformidade e referência

| Termo | O que quer dizer aqui | RDIC | Ontologia | No código |
|---|---|---|---|---|
| Natureza da operação | Código do BCB que classifica a finalidade. | sem RDIC | `exos:Nature` | `modules/compliance/domain/classification.go:1` |
| IOF de câmbio | O imposto calculado pela natureza e pelo tipo. | sem RDIC | `exos:IOFComputation` | `modules/compliance/domain/iof.go:1` |
| Triagem | O resultado de comparar uma parte com as listas restritivas. | sem RDIC | `exos:ScreeningResult` | `modules/compliance/domain/screening.go:22` |
| Snapshot das listas restritivas | Versão publicada das listas de sanção. | `RDIC.024.112.01` (SnapshotDeListasRestritivas) | — | `pkg/sanctions/announce.go:38` |
| Lista no snapshot | Uma das listas, com versão e contagem. | `RDIC.024.116.01` (ListaRestritivaNoSnapshot) | — | `pkg/sanctions/announce.go:179` |
| SSI | Instrução de liquidação padrão da contraparte. | sem RDIC | `exos:SSI` | `modules/refdata/domain/ssi.go:13` |
| Contraparte | A outra parte do contrato, identificada por BIC. | `RDIC.005.002.01` (BIC) | `exos:Counterparty` | `modules/trade/domain/fxtrade.go:52` |
| Tenant (banco cliente) | O banco em cujo escopo o dado vive. | `RDIC.050.001.01` (TenantId) | — | `modules/trade/domain/fxtrade.go:46` |

## Palavras que mudam de sentido na fronteira

- **Posição:** aqui é a de câmbio, por moeda. No TreasuryOS é a de liquidez; no InvestOS, a da carteira.
- **Negócio (*deal*) e operação (*trade*):** o `FXDeal` é do TreasuryOS (mesa); o `FXTrade` é daqui.
- **`RN_FX_NNN`:** o prefixo é só deste módulo (Allenty 15348). As regras de câmbio do treasuryos são `RN_TFX_NNN` e as do
  investos, `RN_IFX_NNN`. Fora daqui, cite o código (`RRUL.221.*`, `RRUL.223.*` e `RRUL.228.*` aqui).
