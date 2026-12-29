# RCTX.024.051.01 — .claude/hooks/pre-write.sh — Pre-flight antes de file write (`hook`)

**Code:** `RCTX.024.051.01` · subtipo `hook`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/hooks/pre-write.sh` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/hooks/pre-write.sh` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/hooks/pre-write.sh`

## O que o arquivo diz

```text
#!/usr/bin/env bash
# .claude/hooks/pre-write.sh — Pre-flight antes de file write
set -euo pipefail

INPUT=$(cat)
FILE=$(echo "$INPUT" | jq -r '.tool_input.file_path // ""' 2>/dev/null || echo "")

# Block writes em arquivos sensitive
if [[ "$FILE" == *.env || "$FILE" == *.key || "$FILE" == *.pem ]]; then
    echo "❌ BLOCKED: NUNCA write em $FILE (secrets/credentials)" >&2
    exit 2
fi

# Block writes em .git/
if [[ "$FILE" == *.git/* && "$FILE" != *.git/info/* ]]; then
    echo "❌ BLOCKED: NUNCA write direto em .git/" >&2
    exit 2
fi

# Warn on writes em _archive/
if [[ "$FILE" == *_archive/* ]]; then
    echo "⚠ Write em _archive/ (read-only snapshot) — confirme se intentional" >&2
fi

exit 0
```
