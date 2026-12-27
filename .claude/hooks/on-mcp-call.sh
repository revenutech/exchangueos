#!/usr/bin/env bash
# .claude/hooks/on-mcp-call.sh — Reage quando uma ferramenta MCP e invocada
# Triggered antes/apos chamadas MCP (logging + validation)
# O harness entrega o evento em JSON no stdin (tool_name), nao em argumento.
set -euo pipefail

INPUT=$(cat)
MCP_TOOL=$(echo "$INPUT" | jq -r '.tool_name // "unknown"' 2>/dev/null || echo unknown)
TIMESTAMP="$(date -u +%FT%TZ)"

# Audit log local (caminho do TELEMETRY.md)
mkdir -p .claude/cache 2>/dev/null || true
echo "{\"timestamp\":\"$TIMESTAMP\",\"tool\":\"$MCP_TOOL\",\"event\":\"mcp_call\"}" >> .claude/cache/mcp-audit.log 2>/dev/null || true

# Se tool e sensitive (ex: filesystem write), valida
case "$MCP_TOOL" in
    *write*|*delete*|*exec*)
        echo "⚠ MCP tool sensitive: $MCP_TOOL — audit logged"
        ;;
esac
