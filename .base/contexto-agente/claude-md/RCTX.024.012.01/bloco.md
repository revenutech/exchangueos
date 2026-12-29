# RCTX.024.012.01 — Notifications — ExchangeOS Claude Code (`claude-md`)

**Code:** `RCTX.024.012.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/NOTIFICATIONS.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/NOTIFICATIONS.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/NOTIFICATIONS.md`

## O que o arquivo diz

````markdown
# Notifications — ExchangeOS Claude Code

## Routing

| Event | Destination | Severity threshold |
|-------|-------------|-------------------|
| Bash failure (CI gate) | Slack #exchangeos-platform | warn+ |
| Pre-commit bypass | Slack + audit log | always |
| MCP error | Local log + desktop | error+ |
| Subagent timeout | Local log | warn+ |
| Session end summary | (silent) | info |

## Configuration

Set Slack webhook in `CLAUDE.local.md` or env:
```bash
export SLACK_WEBHOOK_URL='https://hooks.slack.com/...'
```

## Notification Hook

`.claude/hooks/notification.sh` handles routing:
- Critical → desktop notification (osascript on macOS)
- All → local log `.claude/cache/notifications.log`
````
