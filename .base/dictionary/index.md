# Dicionário de dados — exchangeos

<!-- GERADO por `msgrepo sync exchangeos`. NÃO EDITE.
     Projeção, não fonte: o dicionário da plataforma é ledgeros/.base/aasc/iso20022/dictionary/
     (RADR.050.081.01 (ADR-081) D1, D7). Um campo novo entra lá, nunca aqui. -->

Itens RDIC (`RDIC.DDD.FFF.VV`) que as mensagens deste módulo usam, com o elo para a fonte.

| RDIC | Nome | Domínio de valor | Classificação | Mensagens |
|---|---|---|---|---|
| `RDIC.021.114.01` | PernaEmReaisDoCambio.chavePerna | — | OPERATIONAL | `xpay.012.001.01`, `xpay.013.001.01` |
| `RDIC.021.115.01` | PernaEmReaisDoCambio.tradeId | — | OPERATIONAL | `xpay.012.001.01`, `xpay.013.001.01` |
| `RDIC.021.116.01` | PernaEmReaisDoCambio.ispbContraparte | CodigoISPB | PUBLIC | `xpay.012.001.01` |
| `RDIC.021.117.01` | PernaEmReaisDoCambio.valor | — | FINANCIAL | `xpay.012.001.01`, `xpay.013.001.01` |
| `RDIC.021.118.01` | PernaEmReaisDoCambio.moeda | CodigoMoeda | PUBLIC | `xpay.012.001.01`, `xpay.013.001.01` |
| `RDIC.021.119.01` | PernaEmReaisDoCambio.uetr | — | OPERATIONAL | `xpay.012.001.01`, `xpay.013.001.01` |
| `RDIC.021.121.01` | DesfechoDaPernaEmReaisDoCambio.desfecho | — | OPERATIONAL | `xpay.013.001.01` |
| `RDIC.021.122.01` | DesfechoDaPernaEmReaisDoCambio.motivo | — | OPERATIONAL | `xpay.013.001.01` |
| `RDIC.021.123.01` | DesfechoDaPernaEmReaisDoCambio.postingId | — | OPERATIONAL | `xpay.013.001.01` |
| `RDIC.021.124.01` | DesfechoDaPernaEmReaisDoCambio.estornoPostingId | — | OPERATIONAL | `xpay.013.001.01` |
| `RDIC.021.125.01` | DesfechoDaPernaEmReaisDoCambio.resolvidaEm | InstanteTexto | OPERATIONAL | `xpay.013.001.01` |
| `RDIC.024.100.01` | CurrencyPair | — | PUBLIC | `xfxt.001.001.01` |
| `RDIC.024.101.01` | CurrencyPair.base | CodigoMoeda | PUBLIC | `xfxt.001.001.01` |
| `RDIC.024.102.01` | CurrencyPair.quote | CodigoMoeda | PUBLIC | `xfxt.001.001.01` |
| `RDIC.024.104.01` | ExchangeRateQuote.rateId | Identificador | OPERATIONAL | `xfxt.001.001.01` |
| `RDIC.024.105.01` | ExchangeRateQuote.rateType | — | PUBLIC | `xfxt.001.001.01` |
| `RDIC.024.106.01` | ExchangeRateQuote.buyRate | TaxaDeCambio | FINANCIAL | `xfxt.001.001.01` |
| `RDIC.024.107.01` | ExchangeRateQuote.sellRate | TaxaDeCambio | FINANCIAL | `xfxt.001.001.01` |
| `RDIC.024.108.01` | ExchangeRateQuote.ptaxWindow | JanelaPtax | PUBLIC | `xfxt.001.001.01` |
| `RDIC.024.109.01` | ExchangeRateQuote.issuedAt | InstanteTexto | OPERATIONAL | `xfxt.001.001.01` |
| `RDIC.024.110.01` | ExchangeRateQuote.source | — | PUBLIC | `xfxt.001.001.01` |
| `RDIC.024.111.01` | ExchangeRateQuote.version | — | OPERATIONAL | `xfxt.001.001.01` |
| `RDIC.024.113.01` | SnapshotDeListasRestritivas.versaoDoSnapshot | — | OPERATIONAL | `xkyc.027.001.01` |
| `RDIC.024.114.01` | SnapshotDeListasRestritivas.hashDoSnapshot | — | OPERATIONAL | `xkyc.027.001.01` |
| `RDIC.024.115.01` | SnapshotDeListasRestritivas.instanteDaGeracao | — | OPERATIONAL | `xkyc.027.001.01` |
| `RDIC.024.116.01` | ListaRestritivaNoSnapshot | — | PUBLIC | `xkyc.027.001.01` |
| `RDIC.024.117.01` | ListaRestritivaNoSnapshot.lista | — | PUBLIC | `xkyc.027.001.01` |
| `RDIC.024.118.01` | ListaRestritivaNoSnapshot.versao | — | PUBLIC | `xkyc.027.001.01` |
| `RDIC.024.119.01` | ListaRestritivaNoSnapshot.entradas | — | PUBLIC | `xkyc.027.001.01` |
| `RDIC.050.101.01` | TenantContext.organizationId | TenantId | OPERATIONAL | `xpay.012.001.01`, `xpay.013.001.01` |
