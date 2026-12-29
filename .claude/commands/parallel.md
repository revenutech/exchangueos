---
description: Delegate large independent tracks to subagents (one per track)
allowed-tools: [Agent]
argument-hint: <task description>
---
<!-- GERADO por contexto project · fonte RCTX.024.038.01 (exchangeos:.base/contexto-agente/command/RCTX.024.038.01/bloco.md) · sha256 4fc8487a0753ae6a71f6eca9df8bb9be724d24a737b24cc2d45a5917bf542798 · 2026-12-29 BRT · não editar: altere o canónico -->

# /parallel

Delegue so trilhas grandes e de fato independentes, um subagente por trilha,
todos numa unica mensagem. Criterio em `CLAUDE.md` e `.claude/PERFORMANCE.md`:

- o que cabe em poucas chamadas, faca direto;
- partes que dependem umas das outras (aggregate → migration → evento → testes)
  nao sao trilhas independentes: faca em sequencia;
- nao use subagente para revisar ou verificar o proprio trabalho.

Example: `/parallel "Auditar a integracao com accountos e com ledgeros"`

→ Uma trilha por modulo, se as duas forem grandes e independentes.
Collects results → integrates → presents coherent diff.
