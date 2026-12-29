# RCTX.024.067.01 — Rule: proto/**/*.proto (`claude-md`)

**Code:** `RCTX.024.067.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/rules/proto-contracts.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/rules/proto-contracts.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/rules/proto-contracts.md`

## O que o arquivo diz

```markdown
---
paths:
  - "proto/**/*.proto"
---

# Rule: proto/**/*.proto

## Conventions
- Proto3 syntax obrigatorio
- Package versioning: `exchangeos.v1` (NUNCA breaking changes em v1)
- buf lint + buf breaking enforce em CI
- protoc-gen-validate para validation
- 1 file proto per service

## Naming
- RPCs: verb + noun (`BookTrade`, `GetTrade`, `ListTrades`)
- Messages: `<RPC>Request` + `<RPC>Response`
- Enums: PascalCase + suffix `_UNSPECIFIED = 0` obrigatorio

## Cite Source
Proto evolution: `buf breaking` against `origin/develop`; patterns in `.base/patterns/index.md` (the old `220-fx-grpc-patterns.md` was never written)
```
