# RCTX.024.071.01 — Skill: /cost-savings-report (`skill`)

**Code:** `RCTX.024.071.01` · subtipo `skill`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/skills/cost-savings-report.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/skills/cost-savings-report.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/skills/cost-savings-report.md`

## O que o arquivo diz

```markdown
---
name: cost-savings-report
description: Generate weekly GitHub Actions cost savings report (lefthook local pre-commit telemetry)
allowed-tools: [Bash, Read]
---

# Skill: /cost-savings-report

## Trigger
`/cost-savings-report [--week <YYYY-WW>]` (default: current week)

## Workflow
1. Parse lefthook telemetry JSON: `lefthook --json telemetry --since <week_start> --until <week_end>`
2. Count local hooks runs (Tier 1 + Tier 2 + Tier 3)
3. Estimate GitHub Actions minutos saved (each local run ~3 min CI saved)
4. Calculate cost saved (ubuntu-latest: $0.008/min)
5. Generate HTML report em `.base/plans/00-governance/audits/cost-savings-<week>.html`
6. Update Grafana dashboard `exchangeos-cost-savings`
7. Post Slack #exchangeos-platform com summary

## Example Output
- Local hooks executed: 1,250
- Estimated CI minutes saved: 3,750 min
- Estimated cost saved: $30.00 USD
- Bypass count: 2 (within tolerance)
```
