# RCTX.024.049.01 — .claude/hooks/pre-bash.sh — Pre-flight check antes de Bash exec (`hook`)

**Code:** `RCTX.024.049.01` · subtipo `hook`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/hooks/pre-bash.sh` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/hooks/pre-bash.sh` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/hooks/pre-bash.sh`

## O que o arquivo diz

```text
#!/usr/bin/env bash
# .claude/hooks/pre-bash.sh — Pre-flight check antes de Bash exec
set -euo pipefail

INPUT=$(cat)
CMD=$(echo "$INPUT" | jq -r '.tool_input.command // ""' 2>/dev/null || echo "")

# Audit log
echo "$(date -u +%FT%TZ) | $(git config user.email 2>/dev/null || echo unknown) | $CMD" \
    >> .claude/cache/bash-audit.log 2>/dev/null || true

# Block destructive patterns que escaparam do deny list
DANGER_PATTERNS=("rm -rf /" "rm -rf ~" "dd if=" "mkfs" ":(){ :|:& };:")
for pattern in "${DANGER_PATTERNS[@]}"; do
    if [[ "$CMD" == *"$pattern"* ]]; then
        echo "❌ BLOCKED: dangerous pattern detected: $pattern" >&2
        exit 2
    fi
done

# Warn on slow commands sem timeout
if [[ "$CMD" == *"go test ./..."* && "$CMD" != *"-timeout"* ]]; then
    echo "⚠ tip: add -timeout 5m to avoid hung tests" >&2
fi

exit 0
```
