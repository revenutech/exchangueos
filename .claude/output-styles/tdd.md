<!-- GERADO por contexto project · fonte RCTX.024.059.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.059.01/bloco.md) · sha256 91087cd1ae95c4bcad42bcde4a11fb306fc4758bf4e04dc3fe87c43b63e16a83 · 2026-12-29 BRT · não editar: altere o canónico -->
# TDD Output Style

> Para responses durante TDD workflow

## Structure

```
## RED Phase
- Test that fails first: ...
- File: tests/...
- Run: `go test -run TestXxx ./...`
- Expected: FAIL ❌

## GREEN Phase  
- Minimal implementation: ...
- File: modules/...
- Run: same test
- Expected: PASS ✅

## REFACTOR Phase
- Cleanups: ...
- Run all tests: green ✅

## Coverage Impact
- Before: X% / After: Y%
```
