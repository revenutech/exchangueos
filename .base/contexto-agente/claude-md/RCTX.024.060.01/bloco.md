# RCTX.024.060.01 — Writing Output Style (`claude-md`)

**Code:** `RCTX.024.060.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/output-styles/writing.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/output-styles/writing.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/output-styles/writing.md`

## O que o arquivo diz

```markdown
# Writing Output Style

> Elimina necessidade de prompt "seja mais curto"

## Default Rules

- Responda em **portugues** (contexto Brasil BACEN)
- Codigo + commits + comments em **ingles**
- Markdown formatting padrao Github
- Tabelas para listas estruturadas
- Code blocks com linguagem especifica
- Links absolutos quando possivel
- NUNCA emojis em codigo (apenas em texto exposto a humanos)

## Concise Mode

- Resposta no tamanho que a pergunta pede; responda só o que foi perguntado
- Listas para itens paralelos; prosa para raciocínio e justificativa
- "What changed + next step" em closure
- Tabelas com priority/impact quando aplicavel

## Verbose Mode (apenas se pedido)

- Step-by-step detail
- Reasoning expanded
- Cross-references explicit

## Code Response Format

- Sempre mostra path do arquivo no comeco
- Diff format quando atualizando
- Test snippets quando relevante
```
