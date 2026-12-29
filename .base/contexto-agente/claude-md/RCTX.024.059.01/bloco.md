# RCTX.024.059.01 — TDD Output Style (`claude-md`)

**Code:** `RCTX.024.059.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/output-styles/tdd.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/output-styles/tdd.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/output-styles/tdd.md`

## O que o arquivo diz

````markdown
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
````
