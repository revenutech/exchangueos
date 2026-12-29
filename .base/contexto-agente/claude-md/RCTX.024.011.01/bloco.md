# RCTX.024.011.01 — Personal/local files (`claude-md`)

**Code:** `RCTX.024.011.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/.gitignore` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/.gitignore` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/.gitignore`

## O que o arquivo diz

```text
# Personal/local files
settings.local.json
CLAUDE.local.md

# Cache (performance)
cache/
*.cache

# Memory (knowledge graph)
memory/mcp-memory.json
memory/session-*.json

# Telemetry
telemetry/
*.telemetry

# Bypass audit log (sensitive)
mcp-audit.log
bypass-audit.log

# Generated artifacts
*.tmp
*.log
.DS_Store
```
