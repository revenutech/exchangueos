# RCTX.024.045.01 — .claude/hooks/notification.sh — Reage a notification events (`hook`)

**Code:** `RCTX.024.045.01` · subtipo `hook`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/hooks/notification.sh` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/hooks/notification.sh` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/hooks/notification.sh`

## O que o arquivo diz

```text
#!/usr/bin/env bash
# .claude/hooks/notification.sh — Reage a notification events
set -euo pipefail

INPUT=$(cat)
TYPE=$(echo "$INPUT" | jq -r '.notification.type // "info"' 2>/dev/null || echo info)
MESSAGE=$(echo "$INPUT" | jq -r '.notification.message // ""' 2>/dev/null || echo "")

# Log local
echo "$(date -u +%FT%TZ) | $TYPE | $MESSAGE" >> .claude/cache/notifications.log 2>/dev/null || true

# Critical notifications → desktop notification (macOS)
if [[ "$TYPE" == "error" || "$TYPE" == "critical" ]]; then
    if command -v osascript >/dev/null 2>&1; then
        osascript -e "display notification \"$MESSAGE\" with title \"ExchangeOS Claude\""
    fi
fi

exit 0
```
