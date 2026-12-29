---
name: ontology-validate
description: Run SHACL + OWL 2 DL validation completa em .base/ontology/
allowed-tools: [Bash, Read, Glob]
---
<!-- GERADO por contexto project · fonte RCTX.024.076.01 (exchangeos:.base/contexto-agente/skill/RCTX.024.076.01/bloco.md) · sha256 5fc21669d6aa9fd441c2efca672d55bf8f5a6270a4fd4ba9cba7b94ca3d683b3 · 2026-12-29 BRT · não editar: altere o canónico -->

# Skill: /ontology-validate

## Trigger
`/ontology-validate` (hoje so existem `.base/ontology/exchangeos.owl` e os `<bc>.ttl`)

## Workflow (via `ontology-shacl` agent)
1. Run Apache Jena OWL 2 DL profile check
2. Run HermiT consistency reasoning
3. Run pyshacl: `.base/ontology/shapes/*.ttl` vs os `<bc>.ttl` (shapes e fixtures ainda nao escritos)
4. Validate FIBO coverage (target >= 80% relevant classes)
5. Validate ISO 20022 coverage (target 100% dos 32 schemas FX)
6. Report: triples count + validation result + drift
