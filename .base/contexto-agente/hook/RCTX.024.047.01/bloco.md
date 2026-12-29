# RCTX.024.047.01 — .claude/hooks/on-mcp-call.sh — Reage quando uma ferramenta MCP e invocada (`hook`)

**Code:** `RCTX.024.047.01` · subtipo `hook`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/hooks/on-mcp-call.sh` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/hooks/on-mcp-call.sh` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/hooks/on-mcp-call.sh`

## O que o arquivo diz

```text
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
```
