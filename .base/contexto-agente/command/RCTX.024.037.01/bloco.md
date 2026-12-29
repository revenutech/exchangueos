# RCTX.024.037.01 — /milestone (`command`)

**Code:** `RCTX.024.037.01` · subtipo `command`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/commands/milestone.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/commands/milestone.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/commands/milestone.md`

## O que o arquivo diz

```markdown
---
description: Milestone operations (list, show, start, complete)
allowed-tools: [Bash, Read, Edit]
argument-hint: <list|show|start|complete> [MS-XXX]
---

# /milestone

Manage milestones em `.base/plans/milestones/`:

- `/milestone list` — list all (BACKLOG/ACTIVE/DELIVERED)
- `/milestone show MS-023a` — show details
- `/milestone start MS-023a` — move backlog → active
- `/milestone complete MS-023a` — move active → delivered + update CHANGELOG
```
