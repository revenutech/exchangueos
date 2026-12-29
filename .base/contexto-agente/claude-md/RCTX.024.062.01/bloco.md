# RCTX.024.062.01 — Rule: .base/flows/**/*.md (`claude-md`)

**Code:** `RCTX.024.062.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/rules/flows-mermaid.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/rules/flows-mermaid.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/rules/flows-mermaid.md`

## O que o arquivo diz

```markdown
---
paths:
  - ".base/flows/**/*.md"
---

# Rule: .base/flows/**/*.md

## Naming
- `RFLW.024.NNN.NN` — Revenu FLoW, domain 024 = ExchangeOS

## Structure
- YAML metadata header (Code, Domain, Module, Version, Status, Traceability)
- Description
- Pre-conditions
- Actors / Participants
- Mermaid sequence diagram (`mermaid` code block)
- Mermaid flowchart de erros
- Business Rules Applied (RN_FX_NNN)
- Observability
- Compliance Notes

## Cross-References
- Predecessor + successor flows
- Related patterns (`RPTN`, catalogo em `.base/patterns/index.md`)
- Related ontology classes (TTL)
```
