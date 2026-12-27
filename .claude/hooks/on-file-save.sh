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
