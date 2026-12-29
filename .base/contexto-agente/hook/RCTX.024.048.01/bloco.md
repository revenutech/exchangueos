# RCTX.024.048.01 — .claude/hooks/post-bash.sh — Post Bash exec hook (`hook`)

**Code:** `RCTX.024.048.01` · subtipo `hook`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/hooks/post-bash.sh` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/hooks/post-bash.sh` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/hooks/post-bash.sh`

## O que o arquivo diz

```text
#!/usr/bin/env bash
# .claude/hooks/post-bash.sh — Post Bash exec hook
set -euo pipefail

INPUT=$(cat)
EXIT_CODE=$(echo "$INPUT" | jq -r '.tool_response.exit_code // 0' 2>/dev/null || echo 0)
CMD=$(echo "$INPUT" | jq -r '.tool_input.command // ""' 2>/dev/null || echo "")

# Log failures para review
if [[ "$EXIT_CODE" != "0" ]]; then
    echo "$(date -u +%FT%TZ) | EXIT=$EXIT_CODE | $CMD" \
        >> .claude/cache/bash-failures.log 2>/dev/null || true
fi

# Auto-suggest fixes for common failures
if [[ "$CMD" == *"go test"* && "$EXIT_CODE" != "0" ]]; then
    echo "💡 Tip: invoke testing-qa agent for test failure analysis" >&2
fi

if [[ "$CMD" == *"docker compose"* && "$EXIT_CODE" != "0" ]]; then
    echo "💡 Tip: check docker daemon + try 'task compose:down && task compose:up'" >&2
fi

exit 0
```
