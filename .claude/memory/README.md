<!-- GERADO por contexto project · fonte RCTX.024.057.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.057.01/bloco.md) · sha256 98814b4c72f0cd4069a620e365ca3894ffc0cbee4444225ba074ba3b7cff841d · 2026-12-29 BRT · não editar: altere o canónico -->
# Memory — Persistent Cross-Session Context

> Sessions log + agent runs log + MCP knowledge graph

## Files

| File | Purpose | Gitignored |
|------|---------|------------|
| `sessions.log` | Session start/end timestamps | YES (personal) |
| `agent-runs.log` | Subagent invocation history | YES |
| `mcp-memory.json` | MCP memory server knowledge graph | YES |

## Usage

MCP memory server persiste knowledge entre sessoes.
Use via MCP tool calls (auto-loaded via `.mcp.json`).

## Privacy

NUNCA commitar — gitignored. Personal session data.
