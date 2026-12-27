# ExchangeOS Ontology Suite

OWL 2 DL ontologies for the 14 bounded contexts + bridges (FIBO, ISO 20022) + SHACL shapes for compliance.

## Layout

Canonical `.base` tree (`RPLN.050.001.01` Anexo U § 11; Allenty 6734, 7471):

```
.base/ontology/
├── README.md               # this file
├── exchangeos.owl          # the module ontology (OWL)
├── <bc>.ttl                # one TTL per bounded context: cls_settlement,
│                           # compliance, netreport, payin, position, quote,
│                           # refdata, risk, trade (trade.ttl is the
│                           # representative one, v1.2.0)
└── shapes/                 # SHACL shapes (Allenty 7471) — none written yet
```

Not written yet: the other bounded contexts, the FIBO and ISO 20022
bridges, a CHANGELOG, and every SHACL shape (including the
`bacen-cambio-shapes.ttl` that older documents cite). When written, shapes
go to `shapes/`.

## Versioning

Per Allenty convention, each TTL carries:

- `owl:versionIRI` — e.g. `https://ontology.revenu.api.br/exchangeos/trade/1.2.0`
- `owl:versionInfo` — same semver
- `dct:title` bilingual labels (en/pt)

A CHANGELOG (not written yet) is to track per-ontology bump rationale (minor: add class/property backward-compat; major: rename/remove).

## Validation

```bash
# pyshacl validation against shapes/
pyshacl -s shapes/trade-shapes.ttl trade.ttl   # once shapes/ exists

# HermiT consistency check
java -jar HermiT.jar trade.ttl
```

## FIBO Alignment

Target: ≥ 80% of FX-relevant classes referenced via `skos:closeMatch` or `owl:equivalentClass`. The per-domain alignment files (`bridges/fibo-*.ttl`) are not written yet.

## Status

- ✅ trade.ttl (this milestone) — representative; 13 classes + 4 object props + 5 datatype props
- ⏳ the other TTLs above exist as files; bridges and shapes are not written yet
