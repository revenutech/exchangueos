# pkg/iso20022 — ExchangeOS ISO 20022 Toolkit

Covers 16 schemas across **fxtr / admi / camt / head** namespaces, including CLS Bank (`CLSBUS33`) and CFETS (PTPP) submitter variants.

## Layout

```
iso20022/
├── doc.go              # Package-level overview + the 16-schema list
├── README.md           # This file
├── registry/           # Version Registry + Organisation Router (+ unit tests)
│   ├── registry.go     # Descriptor, Registry, lookup helpers
│   ├── router.go       # OrganisationRouter (CLSBUS33 / CFETS / ISO fallback)
│   ├── sources.go      # Default() — registers the 16 schemas pinned by version
│   ├── errors.go       # Sentinel errors
│   └── registry_test.go
├── marshaller/         # Envelope (head.001 BAH) + canonical XML marshal/unmarshal
└── validator/          # Lightweight XSD checks + RN_FX_* BusinessRule runner
```

## Schema Catalog (16 total)

| Namespace | Count | Examples |
|-----------|-------|----------|
| `fxtr` (CLS) | 6 | 008, 013, 014, 015, 016, 017 |
| `fxtr` (CFETS) | 2 | 031, 034 |
| `admi` (CLS) | 5 + 1 | 002, 004, 009, 010, 011, 024 |
| `camt` (CLS) | 1 | 088 |
| `head` (ISO) | 1 | 001 (no archived XSD yet) |

Fifteen identifiers were removed because their structs carried another meaning than the ISO 20022 one (Allenty 18054): `camt.061`–`063`, `reda.060`, `061`, `066`, `067`, `fxtr.030`, `032`, `033`, `035`–`038` and `admi.017`. Adding one back starts from its official XSD. `head.002` was removed too: it was registered as a «BAH acknowledgement», with no struct, no caller and no XSD.

Versions, root elements, names and order follow the official XSDs archived in ledgeros (`.base/knowledge/iso-20022`). A version changes only together with its struct.

`fxti` and `fxmt` namespaces **do not exist** in ISO 20022. Quote and Amendment are internal Revenu gRPC services that translate to `fxtr.014/015/016` (CLS) or `fxtr.031/035/036` (CFETS) on the boundary; `035` and `036` have no struct yet.

## Usage

```go
reg := registry.Default()                 // 16 schemas registered
router := registry.NewOrganisationRouter(
    []string{"DEUTDEFF","CHASUS33"},      // CLS member BICs
    "CFETS",                              // CFETS BIC prefix
)

org, err := router.RouteParty("DEUTDEFF", "DE") // → OrgCLS
desc, _ := reg.LookupByURN("urn:iso:std:iso:20022:tech:xsd:fxtr.014.001.05")
```

## XSDs

Pinned URLs in `registry/sources.go`. Download via `scripts/download-xsd.sh` (MS-023a follow-up). XSDs are NEVER embedded in the binary; CI verifies pinned versions are reachable.

## Validation Layers

1. **`validator.XSDValidator`** — pure-Go well-formedness + URN-in-registry check.
2. **Optional `xmllibxml` build tag** — libxml2-backed full XSD validation (out-of-scope core).
3. **`validator.BusinessRuleValidator`** — RN_FX_001..050 runtime checks; rules are cited in `modules/<bc>/domain/specifications/` and SHACL shapes (`.base/aasc/ontology/compliance/bacen-cambio-shapes.ttl`).

## Conventions

- `decimal.Decimal` for any money/rate (NEVER `float`).
- All struct types embed their own canonical XML namespace tag.
- A version bump changes the descriptor `Version`, the struct and its conformity test together.
