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
