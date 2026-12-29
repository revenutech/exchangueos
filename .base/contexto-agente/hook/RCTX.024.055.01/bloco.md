# RCTX.024.055.01 — .claude/hooks/subagent-stop.sh — Subagent completed (`hook`)

**Code:** `RCTX.024.055.01` · subtipo `hook`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/hooks/subagent-stop.sh` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/hooks/subagent-stop.sh` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/hooks/subagent-stop.sh`

## O que o arquivo diz

```text
#!/usr/bin/env bash
# .claude/hooks/subagent-stop.sh — Subagent completed
set -euo pipefail

INPUT=$(cat)
AGENT=$(echo "$INPUT" | jq -r '.subagent.type // "unknown"' 2>/dev/null || echo unknown)

echo "$(date -u +%FT%TZ) | subagent-stop | $AGENT" >> .claude/memory/agent-runs.log 2>/dev/null || true

exit 0
```
