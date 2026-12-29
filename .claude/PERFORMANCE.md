<!-- GERADO por contexto project · fonte RCTX.024.013.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.013.01/bloco.md) · sha256 c45345d88df860ce639957ccd30cba434fef3e2fa80b8ba6bcc63b3e2bb0762d · 2026-12-29 BRT · não editar: altere o canónico -->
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
