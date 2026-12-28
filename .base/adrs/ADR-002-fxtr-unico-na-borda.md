# ADR-002: Só o ISO 20022 `fxtr` na borda; `fxti` e `fxmt` não existem; cotação e *amendment* ficam em gRPC interno

**Code:** `RADR.024.002.01` · alias `ADR-002`
**Status:** PROPOSED — a decisão já está no código (medido em 2026-12-19 BRT); documento escrito em 2026-12-19, aguarda o aceite do dono
**Fundamento:** `RONT.024.010.01` (`exos:FXTrade`, `exos:Spot`, `exos:Forward`, `exos:Swap`, `exos:NDF`) · `RONT.024.007.01` (`exos:Quote`, `exos:RFQ`) · `RONT.024.002.01` (`exos:SettlementVenue`)
**Honra:** —

| | |
|---|---|
| **Data** | 2026-10-22 (registro no índice) |
| **Contexto** | `CLAUDE.md` § «ISO 20022»; item «ADR-013 *ISO 20022 FX Coverage*» do `00-governance/index.md` antigo, convertido aqui (ver `index.md` § «Decisões em doc que não viraram ADR») |
| **Supersede** | Nada |
| **Relacionados** | `.claude/rules/identificadores-de-mensagem.md` · `RFLW.024.001.01`, `RFLW.024.040.01` · `ADR-009` (`RADR.024.009.01`) |

## Contexto

A ISO 20022 publica um único domínio de negócio para operações de câmbio: o `fxtr`. Os planos antigos falavam em `fxti` e `fxmt` «obsoletos», mas esses domínios nunca existiram.

Medido em 2026-12-19, com a lista de arquivos revista em 2026-12-27:

- `pkg/iso20022/doc.go:16-19` declara: «ISO 20022 publishes ONLY `fxtr` for FX trade messages. There is NO `fxti` and NO `fxmt` namespace».
- `pkg/iso20022/fxtr/` tem um arquivo por variante.
  - **CLS:** `fxtr_008_001_07.go`, `fxtr_013_001_03.go`, `fxtr_014_001_05.go`, `fxtr_015_001_05.go`, `fxtr_016_001_05.go` e `fxtr_017_001_05.go`.
  - **CFETS:** `fxtr_cfets_031_034.go`, com a `fxtr.031` e a `fxtr.034`.
  - A `fxtr.030`, a `.032`, a `.033` e as `.035` a `.038` saíram: os structs levavam outro significado, contra a decisão 3 (Allenty 18054).
  - Raiz, namespace, nomes e ordem dos elementos seguem o XSD oficial arquivado em `ledgeros:.base/knowledge/iso-20022`. A `fxtr.031` e a `.034` ficam em `.001.01`, a versão do acervo.
- Nenhum `.go` do repositório usa `fxti` ou `fxmt`. A única ocorrência é o comentário que proíbe.
- O roteamento entre CLS (`CLSBUS33`) e CFETS fica em `pkg/iso20022/registry/router.go`.

## Decisão

1. Na fronteira com contrapartes, CLS e CFETS, o exchangeos fala só `fxtr`, nas versões que existem em `pkg/iso20022/fxtr/`.
2. A cotação (RFQ) e o *amendment* não têm mensagem ISO própria. Ficam como serviço gRPC interno (`proto/exchangeos/v1/`).
   - No CLS, a tradução na borda vai para `fxtr.014`, `.015` e `.016`.
   - No CFETS, vai para `fxtr.031`, `.035` e `.036` (`pkg/iso20022/doc.go:18-19`). Pela ISO, a `.035` altera e a `.036` cancela o pedido de confirmação; as duas ainda não têm struct.
3. Nenhum identificador ISO é usado com outro significado. A regra da plataforma sobre identificadores de mensagem vale aqui inteira.

## Consequências

**Positivas:**

- Uma contraparte que resolve o namespace recebe a mensagem que espera.
- O contrato interno (gRPC) evolui sem depender da ISO.

**Negativas / trade-offs:**

- A tradução na borda é código nosso, a manter a cada versão nova do `fxtr`.
- Os planos e documentos que ainda citam `fxti` ou `fxmt` precisam ser corrigidos, porque descrevem algo que não existe.

## Alternativas

| Alternativa | Por que ficou de fora |
|---|---|
| Modelar cotação e *amendment* com os domínios «`fxti`/`fxmt`» | não existem na ISO 20022; seria inventar namespace |
| Mensagem própria da Revenu para a cotação, em área de mensagens nova | não registrada na época; o gRPC interno basta enquanto nenhuma outra instituição consome a cotação |
