<!-- GERADO por contexto project · fonte RCTX.024.060.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.060.01/bloco.md) · sha256 0d9154ba9e99cf00e764fba4a1061d9e48b3f44b954316f1f67dcb5726199d07 · 2026-12-29 BRT · não editar: altere o canónico -->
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
