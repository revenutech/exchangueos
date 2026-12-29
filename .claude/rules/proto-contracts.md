---
paths:
  - "proto/**/*.proto"
---
<!-- GERADO por contexto project · fonte RCTX.024.067.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.067.01/bloco.md) · sha256 8aea847c18ff136f943eab7f91600d6e7764ebd8637240f1cee3ab384ccecbb6 · 2026-12-29 BRT · não editar: altere o canónico -->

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
