---
description: Milestone operations (list, show, start, complete)
allowed-tools: [Bash, Read, Edit]
argument-hint: <list|show|start|complete> [MS-XXX]
---
<!-- GERADO por contexto project · fonte RCTX.024.037.01 (exchangeos:.base/contexto-agente/command/RCTX.024.037.01/bloco.md) · sha256 2dbc3d9055607351bdbec7a13468500a2efbcc98f55a49265cc192f64c63df46 · 2026-12-29 BRT · não editar: altere o canónico -->

# /milestone

Manage milestones em `.base/plans/milestones/`:

- `/milestone list` — list all (BACKLOG/ACTIVE/DELIVERED)
- `/milestone show MS-023a` — show details
- `/milestone start MS-023a` — move backlog → active
- `/milestone complete MS-023a` — move active → delivered + update CHANGELOG
