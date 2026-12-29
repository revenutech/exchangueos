# RCTX.024.053.01 — .claude/hooks/session-start.sh — Loads context at session start (`hook`)

**Code:** `RCTX.024.053.01` · subtipo `hook`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/hooks/session-start.sh` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/hooks/session-start.sh` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/hooks/session-start.sh`

## O que o arquivo diz

```text
#!/usr/bin/env bash
# .claude/hooks/session-start.sh — Loads context at session start
set -euo pipefail

echo "📋 ExchangeOS session start"
echo "  Module: ExchangeOS — Standalone FX Module"
echo "  Plan version: $(grep -F '**Current:**' .base/plans/version.md | head -1 | awk '{print $2}' | tr -d '\`')"
echo "  Active milestone: (check .base/plans/milestones/active/)"

# Check git status briefly
git status --short --branch | head -5

# Check pending pre-commit hooks
if [[ -f lefthook.yml && ! -f "$(git rev-parse --git-path hooks/pre-commit 2>/dev/null)" ]]; then
    echo "⚠ lefthook hooks nao instalados. Rodar: lefthook install"
fi
```
