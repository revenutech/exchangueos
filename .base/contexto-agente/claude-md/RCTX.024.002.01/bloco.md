# RCTX.024.002.01 — Contexto importado (`claude-md`)

**Code:** `RCTX.024.002.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `CLAUDE.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:CLAUDE.md` em `b5f7e8e8e9d5`.

## O que o arquivo diz

```markdown
## Contexto importado

@.claude/context/glossary.md
@.claude/context/architecture-overview.md
@.claude/context/business-rules.md

Desempenho de sessão e metas de latência dos hooks (leia ao mexer em hooks): [`.claude/PERFORMANCE.md`](../../../../.claude/PERFORMANCE.md).

> **Catalogos canonicos (nao sao auto-carregados pelo Claude Code).** Consulte-os quando a tarefa pedir:
>
> - [`.base/adrs/index.md`](../../../../.base/adrs/index.md) — decisoes arquiteturais (ADR-NNN · `RADR.024|221..229.FFF.VV`).
> - [`.base/rules/index.md`](../../../../.base/rules/index.md) — regras de dominio (RN_FX_* / RN_<AREA>_NNN · `RRUL.024|221..229.FFF.VV`).
> - [`.base/flows/index.md`](../../../../.base/flows/index.md) — fluxos operacionais (RFLW.024|221..229.FFF.VV).
>
> Padrao em `baremetal/.base/plans/CONVENTIONS.md` § 3.3.5. O `.claude/rules/`
> continua sendo o lugar das regras da PLATAFORMA que todo repositorio copia
> (ex.: identificadores de mensagem). O `.base/rules/` e o deste modulo.
```
