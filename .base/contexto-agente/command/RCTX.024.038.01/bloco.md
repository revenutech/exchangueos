# RCTX.024.038.01 — /parallel (`command`)

**Code:** `RCTX.024.038.01` · subtipo `command`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/commands/parallel.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/commands/parallel.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/commands/parallel.md`

## O que o arquivo diz

```markdown
---
description: Delegate large independent tracks to subagents (one per track)
allowed-tools: [Agent]
argument-hint: <task description>
---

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
```
