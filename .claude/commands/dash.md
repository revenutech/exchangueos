---
description: Update delivery dashboard (auto-gen from milestones state + git stats)
allowed-tools: [Bash, Read]
---
<!-- GERADO por contexto project · fonte RCTX.024.035.01 (exchangeos:.base/contexto-agente/command/RCTX.024.035.01/bloco.md) · sha256 6492947ced2ab4999a3802c4e1f3d9099b21c4b53ebdb43bbd7e226ccf89b28c · 2026-12-29 BRT · não editar: altere o canónico -->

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
