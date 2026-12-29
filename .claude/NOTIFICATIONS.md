<!-- GERADO por contexto project · fonte RCTX.024.012.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.012.01/bloco.md) · sha256 204d4f3f7d1a26dcdffb31e14ac27ce29bfdfac13a312eb64c2c56207b2e5e42 · 2026-12-29 BRT · não editar: altere o canónico -->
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
