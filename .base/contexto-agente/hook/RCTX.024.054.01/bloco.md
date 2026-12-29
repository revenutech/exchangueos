# RCTX.024.054.01 — .claude/hooks/session-stop.sh — Session ended (graceful) (`hook`)

**Code:** `RCTX.024.054.01` · subtipo `hook`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/hooks/session-stop.sh` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/hooks/session-stop.sh` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/hooks/session-stop.sh`

## O que o arquivo diz

```text
#!/usr/bin/env bash
# .claude/hooks/session-stop.sh — Session ended (graceful)
set -euo pipefail

# Append session summary para memory
TIMESTAMP=$(date -u +%FT%TZ)
echo "$TIMESTAMP | session-stop | $(pwd)" >> .claude/memory/sessions.log 2>/dev/null || true

# Cache prune se > 100MB
CACHE_SIZE=$(du -sm .claude/cache 2>/dev/null | awk '{print $1}' || echo 0)
if [[ "$CACHE_SIZE" -gt 100 ]]; then
    echo "🗑 Cache > 100MB, considering cleanup" >&2
fi
```
