# Conhecimento — índice

O conhecimento da plataforma mora no repositório `knowledge/` (`allenty:RADR.091.016.01`). Este índice não guarda cópia de nada: ele diz quais temas governam o exchangeos e onde eles estão. Cada tema tem código `RKNW.DDD`, um `index.md` com os códigos de todos os documentos e um link em `.claude/knowledge/<tema>` (gerado por `knowledge/bin/liga-claude`).

## Tema próprio do câmbio

| Código | Tema | O que traz | Caminho |
|---|---|---|---|
| `RKNW.368` | `cambio-bcb` | Regulamentação cambial do BCB: as 64 normas vigentes (texto oficial e JSON da API), 15 páginas, os 16 fluxos de câmbio com 432 regras `CBF-*` citando norma e artigo, e a síntese com as lacunas do exchangeos medidas em `233f75eb9` | `knowledge/plataforma/cambio-bcb/` ([índice](../../../knowledge/plataforma/cambio-bcb/index.md)) |

Use antes de mexer em `pkg/bacen/`, `modules/compliance/`, `modules/trade/`, `modules/position/` ou nas regras `RN_FX_*`. Comece pela síntese `RKNW.368.002.01` e cite a regra `CBF-*` e a norma, não a memória.

## Outros temas ligados

Os links de `.claude/knowledge/` apontam para os temas de plataforma que o exchangeos consulta: `iso20022-nativas`, `kafka-e2e`, `cockroachdb-e2e`, `flink-e2e`, `eda`, `auth-e2e`, `golang-e2e`, `ddd-referencias`, `tesouraria-fontes`, `conta-pagamento-e2e`, entre outros. A lista viva é o próprio diretório `.claude/knowledge/`.
