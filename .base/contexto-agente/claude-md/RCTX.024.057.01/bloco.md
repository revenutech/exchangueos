# RCTX.024.057.01 — Memory — Persistent Cross-Session Context (`claude-md`)

**Code:** `RCTX.024.057.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/memory/README.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/memory/README.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/memory/README.md`

## O que o arquivo diz

```markdown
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
```
