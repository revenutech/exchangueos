---
feature: <feature-name>
status: DRAFT | REVIEW | APPROVED | IMPLEMENTED
priority: P0 | P1 | P2
sprint: <X>
owner: <team>
related_milestone: MS-XXX
related_rn_fx: [RN_FX_NNN, ...]
---
<!-- GERADO por contexto project · fonte RCTX.024.077.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.077.01/bloco.md) · sha256 0190702f14387aa6214c47a2ba43e058bb211b87e05545e1a51d5ae9fecfb5bf · 2026-12-29 BRT · não editar: altere o canónico -->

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

- Patterns: `RPTN.091.NNN.01` da plataforma (catalogo e triagem dos `FX-*` antigos em [`.base/patterns/index.md`](../../.base/patterns/index.md))
- Ontology: .base/ontology/<bc>.ttl
- Flows: RFLW.024.NNN.NN
- ERDs: .base/erds/erd-<bc>-domain.md
