# RCTX.024.065.01 — Rule: .base/ontology/*.ttl (`claude-md`)

**Code:** `RCTX.024.065.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/rules/ontology-ttl.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/rules/ontology-ttl.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/rules/ontology-ttl.md`

## O que o arquivo diz

```markdown
---
paths:
  - ".base/ontology/**/*.ttl"
---

# Rule: .base/ontology/*.ttl

## Conventions
- OWL 2 DL profile compliant
- Header com `owl:versionIRI`, `owl:versionInfo "01"`, `dct:hasVersion "1.2.0"` (semver) e bilingual labels (en/pt)
- Namespace `https://ontology.revenu.api.br/exchangeos/<modulo>#`
- Um TTL por BC em `.base/ontology/<bc>.ttl`, mais o `exchangeos.owl` do modulo
- Reuso LedgerOS via `owl:imports <https://ontology.revenu.api.br/ledgeros/finance>`

## Validation
- pyshacl validate em CI
- HermiT consistency check
- FIBO alignment via `skos:closeMatch`
- ISO 20022 alignment via `skos:related`

## Version Bump
- Add class/property backward-compat: minor
- Rename/remove: major
- Bump policy em `.base/ontology/README.md (CHANGELOG ainda não escrito)`
```
