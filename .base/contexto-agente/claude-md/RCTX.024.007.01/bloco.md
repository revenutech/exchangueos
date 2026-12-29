# RCTX.024.007.01 — Workflow Padronizado (`claude-md`)

**Code:** `RCTX.024.007.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `CLAUDE.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:CLAUDE.md` em `b5f7e8e8e9d5`.

## O que o arquivo diz

```markdown
## Workflow Padronizado

1. **TDD obrigatorio** em `modules/<bc>/domain/` e `pkg/pricing/` (Red-Green-Refactor)
2. **Conventional Commits** (`feat(scope):`, `fix(scope):`, `docs(scope):`, etc)
3. **Entrega sem PR:** um ramo por MS ou tarefa, merge local `--no-ff` na `develop` e SHA à sessão Allenty. Push só com ordem do dono e seq na Allenty (RPLN.050.001.01). A branch protection do remoto (2 aprovadores, commits assinados, checks verdes) vale para quando houver PR.
4. **Local gates** rodam antes de qualquer commit e push (lefthook); só testes unitários (`go test -short`), e go test e lint só pela fila da máquina (Allenty 9544; `.claude/rules/tests.md`)
5. **Workflows:** nos repos de módulo ficam ativos só o CD-Staging e o Dependabot; os demais vivem no baremetal (O194)
```
