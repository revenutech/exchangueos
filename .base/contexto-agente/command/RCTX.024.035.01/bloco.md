# RCTX.024.035.01 — /dash (`command`)

**Code:** `RCTX.024.035.01` · subtipo `command`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/commands/dash.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/commands/dash.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/commands/dash.md`

## O que o arquivo diz

````markdown
---
description: Update delivery dashboard (auto-gen from milestones state + git stats)
allowed-tools: [Bash, Read]
---

# /dash

Atualiza o **delivery dashboard** baseado em estado atual:

```bash
.claude/scripts/generate-delivery-dashboard.sh
```

Outputs:
- Atualiza `.base/plans/roadmap/delivery-dashboard.md` (snapshot block)
- Cria snapshot HTML em `.base/plans/00-governance/audits/dashboard-snapshot-<date>.html`
- (Se SLACK_WEBHOOK_URL set) posta Slack notification

O workflow `.github/workflows/dashboard-update.yml` existe, mas não fica ativo nos repos de módulo (O194, ver `CLAUDE.md`).

## Output Example
```
═══════════════════════════════════════════════════════════════
  ExchangeOS Delivery Dashboard Update — 2026-05-24
═══════════════════════════════════════════════════════════════
  Overall:    ███░░░░░░░░░░░░░░░░░  15% (4/26)
  BACKLOG:    22
  ACTIVE:     0
  DELIVERED:  4
  Sprint:     3
  Commits 30d: 87  |  7d: 24
  Bypass:     0
  Plan:       v4.1.0
═══════════════════════════════════════════════════════════════
```
````
