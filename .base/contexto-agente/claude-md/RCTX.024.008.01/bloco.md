# RCTX.024.008.01 — Agentes e comandos (`claude-md`)

**Code:** `RCTX.024.008.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `CLAUDE.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:CLAUDE.md` em `b5f7e8e8e9d5`.

## O que o arquivo diz

```markdown
## Agentes e comandos

Subagentes multiplicam custo e tempo: cada um refaz o contexto e você relê o relatório. Delegue só trilhas grandes e de fato independentes (ex.: módulos sem relação, varredura ampla de arquivos); faça direto o que cabe em poucas chamadas, e não use subagente para revisar o próprio trabalho.

Os 15 agentes estão em [`.claude/agents/`](../../../.././.claude/agents/) (catálogo em `index.md`) e os comandos em [`.claude/commands/`](../../../.././.claude/commands/).

- Dúvida de modelagem de domínio: leia `.claude/agents/fx-domain.md` e `.base/rules/index.md`
- Dúvida regulatória: leia `.claude/agents/bacen-compliance.md` e o corpus `cambio-bcb` (`RKNW.368`)
```
