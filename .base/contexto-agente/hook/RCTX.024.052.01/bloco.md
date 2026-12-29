# RCTX.024.052.01 — .claude/hooks/session-end.sh — Session totally ended (`hook`)

**Code:** `RCTX.024.052.01` · subtipo `hook`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/hooks/session-end.sh` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/hooks/session-end.sh` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/hooks/session-end.sh`

## O que o arquivo diz

```text
#!/usr/bin/env bash
# .claude/hooks/session-end.sh — Session totally ended
set -euo pipefail

# Compute session metrics + save
SESSION_LOG=".claude/memory/sessions.log"
if [[ -f "$SESSION_LOG" ]]; then
    SESSIONS_TODAY=$(grep "$(date -u +%F)" "$SESSION_LOG" 2>/dev/null | wc -l || echo 0)
    echo "📊 Sessions today: $SESSIONS_TODAY" >&2
fi

# Mark session end
echo "$(date -u +%FT%TZ) | session-end" >> .claude/memory/sessions.log 2>/dev/null || true
```
