# RCTX.024.076.01 — Skill: /ontology-validate (`skill`)

**Code:** `RCTX.024.076.01` · subtipo `skill`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/skills/ontology-validate.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/skills/ontology-validate.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/skills/ontology-validate.md`

## O que o arquivo diz

```markdown
---
name: ontology-validate
description: Run SHACL + OWL 2 DL validation completa em .base/ontology/
allowed-tools: [Bash, Read, Glob]
---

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
```
