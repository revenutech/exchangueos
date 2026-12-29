# RCTX.024.015.01 — Telemetry — ExchangeOS Claude Code (`claude-md`)

**Code:** `RCTX.024.015.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/TELEMETRY.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/TELEMETRY.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/TELEMETRY.md`

## O que o arquivo diz

```markdown
# Telemetry — ExchangeOS Claude Code

## What we track (locally only)

| Metric | Storage | Purpose |
|--------|---------|---------|
| Sessions per day | `.claude/memory/sessions.log` | Usage patterns |
| Subagent invocations | `.claude/memory/agent-runs.log` | Effectiveness |
| Bash command audit | `.claude/cache/bash-audit.log` | Security audit |
| Bash failures | `.claude/cache/bash-failures.log` | Reliability |
| Hook bypass | `.git/audit-bypass.log` | Compliance |
| MCP calls | `.claude/cache/mcp-audit.log` | MCP usage |
| Notifications | `.claude/cache/notifications.log` | Alert history |

## What we DON'T track

- Personal info (CPF, CNPJ, account numbers — sanitized by hook)
- Secrets (blocked by deny list in settings.json)
- Prompts content (privacy)

## Reports

- `/cost-savings-report` — weekly cost reporting via lefthook telemetry
- `.claude/memory/sessions.log` — session frequency analysis

## Retention

`cleanupPeriodDays: 30` em settings.json — cache auto-pruned.
Memory logs sao persistent (knowledge graph) sem auto-cleanup.
```
