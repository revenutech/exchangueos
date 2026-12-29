# RCTX.024.077.01 — Spec: <Feature Name> (`claude-md`)

**Code:** `RCTX.024.077.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/specs/_template.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/specs/_template.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/specs/_template.md`

## O que o arquivo diz

````markdown
---
feature: <feature-name>
status: DRAFT | REVIEW | APPROVED | IMPLEMENTED
priority: P0 | P1 | P2
sprint: <X>
owner: <team>
related_milestone: MS-XXX
related_rn_fx: [RN_FX_NNN, ...]
---

# Spec: <Feature Name>

## Why
<Business justification>

## What
<Functional description>

## Acceptance Criteria

- [ ] Criterion 1
- [ ] Criterion 2

## API Contract

```proto
// proto/exchangeos/v1/<service>.proto
service XxxService {
  rpc XxxYyy(XxxRequest) returns (XxxResponse);
}
```

## Data Contract

```sql
-- migrations/000NNN_xxx.up.sql
CREATE TABLE IF NOT EXISTS xxx (...);
```

## Test Cases (TDD)

```go
func TestXxx_HappyPath(t *testing.T) { ... }
func TestXxx_ValidationErrors(t *testing.T) { ... }
```

## Cross-References

- Patterns: `RPTN.091.NNN.01` da plataforma (catalogo e triagem dos `FX-*` antigos em [`.base/patterns/index.md`](../../../../.claude/specs/../../.base/patterns/index.md))
- Ontology: .base/ontology/<bc>.ttl
- Flows: RFLW.024.NNN.NN
- ERDs: .base/erds/erd-<bc>-domain.md
````
