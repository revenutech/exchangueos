# RCTX.024.046.01 — .claude/hooks/on-file-save.sh — Reage quando arquivo e salvo (`hook`)

**Code:** `RCTX.024.046.01` · subtipo `hook`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/hooks/on-file-save.sh` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/hooks/on-file-save.sh` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/hooks/on-file-save.sh`

## O que o arquivo diz

```text
#!/usr/bin/env bash
# .claude/hooks/on-file-save.sh — Reage quando arquivo e salvo
set -euo pipefail

# O harness entrega o evento em JSON no stdin (tool_input.file_path), nao em argumento.
INPUT=$(cat)
FILE=$(echo "$INPUT" | jq -r '.tool_input.file_path // ""' 2>/dev/null || echo "")

# Auto-format Go files
if [[ "$FILE" == *.go ]]; then
    gofumpt -l -w "$FILE" 2>/dev/null || true
    goimports -w "$FILE" 2>/dev/null || true
fi

# Auto-lint TTL ontology files
if [[ "$FILE" == *.ttl ]]; then
    echo "TTL saved: $FILE — see .claude/skills/ontology-validate.md to validate"
fi
```
