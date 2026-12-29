# RCTX.024.050.01 — .claude/hooks/pre-push.sh — Type-check + tests antes do push (`hook`)

**Code:** `RCTX.024.050.01` · subtipo `hook`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/hooks/pre-push.sh` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/hooks/pre-push.sh` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/hooks/pre-push.sh`

## O que o arquivo diz

```text
#!/usr/bin/env bash
# .claude/hooks/pre-push.sh — Type-check + tests antes do push
# Triggered automaticamente em git push
set -euo pipefail

echo "🔍 Pre-push hook (.claude/hooks/pre-push.sh)..."

# Roda Tier 2 via lefthook (60s budget)
if command -v lefthook >/dev/null 2>&1; then
    lefthook run pre-push
else
    echo "⚠ lefthook nao instalado — fallback minimo"
    go build ./... && go test -race -short ./...
fi

echo "✅ Pre-push checks passed"
```
