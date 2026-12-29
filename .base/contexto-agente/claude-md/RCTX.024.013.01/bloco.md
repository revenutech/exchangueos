# RCTX.024.013.01 — Performance: Claude Code no ExchangeOS (`claude-md`)

**Code:** `RCTX.024.013.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/PERFORMANCE.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/PERFORMANCE.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/PERFORMANCE.md`

## O que o arquivo diz

```markdown
# Performance: Claude Code no ExchangeOS

> Referência para quem mantém o `.claude/`. Não é importado pelo `CLAUDE.md`: leia quando for mexer em hooks, cache ou agentes. Modelo e effort: `README.md`, seção «Modelo e effort».

## 1. Subagentes

Critério no `CLAUDE.md`, seção Agents: só trilhas grandes e independentes, um agente por trilha, todos numa única mensagem; o que cabe em poucas chamadas, faça direto. Cada agente refaz o contexto, então o brief diz o objetivo, os arquivos e o que já foi descartado.

## 2. Contexto carregado em toda sessão

O que entra no `CLAUDE.md`, nos `@imports` e em `.claude/rules/` é pago em toda sessão. O que serve a uma tarefa só vai para `.base/`, `.claude/knowledge/` ou um comando, e o `CLAUDE.md` aponta o caminho.

## 3. Hooks

| Hook | SLO | Como cumprir |
|------|-----|---------------|
| `SessionStart` | < 500ms | Sem checagem pesada |
| `UserPromptSubmit` | < 100ms | Só casamento de padrão |
| `PreToolUse` | < 200ms | Só padrões de bloqueio, sem I/O lento |
| `PostToolUse` | < 300ms | Log sem bloquear |
| `Stop`/`SessionEnd` | < 1s | Limpeza não crítica |

## 4. Caches

| Cache | Path | TTL |
|-------|------|-----|
| Bash audit | `.claude/cache/bash-audit.log` | 30d (`cleanupPeriodDays`) |
| Build e testes Go | `go env GOCACHE` | gerido pelo Go |
| Session log | `.claude/memory/sessions.log` | sem limite |
```
