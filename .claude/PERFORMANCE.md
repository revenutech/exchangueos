# Performance Best Practices — ExchangeOS Claude Code

> Otimizacao para fluxos rapidos + context window eficiente + parallelismo.

## 1. Subagentes

Subagentes multiplicam custo e tempo. Delegue raramente, e só quando o ganho supera esse custo:

- Sim: tarefas grandes, independentes e paralelizáveis (ex.: investigação ampla em vários módulos).
- Não: o que cabe em poucas chamadas; revisão ou verificação do próprio trabalho.
- Prefira um subagente a vários; brief preciso na primeira vez; não refaça o trabalho dele.
- Vários subagentes independentes: numa única mensagem, para rodarem juntos.

## 2. Context Window Optimization

### Cache .base/plans/ index in context
- Master `index.md` lido 1x (5min cache)
- Per-workstream `index.md` lazy-load via glob match

### Selective reads
- NUNCA `Read` arquivo grande monolitico (10K+ linhas) sem `offset`/`limit`
- Use `Grep` com `output_mode: files_with_matches` para descoberta
- Use `Glob` antes de `Read` (find specific files first)

### Avoid re-reads
- Se acabou de editar arquivo, NAO Read de novo (edit cache valida)

## 3. Hook Performance

| Hook | SLO | Optimizations |
|------|-----|---------------|
| `SessionStart` | < 500ms | Defer heavy checks; show loading hint |
| `UserPromptSubmit` | < 100ms | Lightweight pattern match only |
| `PreToolUse` | < 200ms | Block-only patterns; no I/O slow |
| `PostToolUse` | < 300ms | Log async + non-blocking |
| `Stop`/`SessionEnd` | < 1s | Cleanup pode demorar mas non-critical |

## 4. Caching Strategy

| Cache | Path | TTL |
|-------|------|-----|
| Bash audit | `.claude/cache/bash-audit.log` | 30d (cleanupPeriodDays) |
| Test results | `~/.cache/go-test-results` | 24h |
| Build artifacts | `~/.cache/go-build` | 24h |
| Trivy DB | `~/.cache/trivy` | 1d daily refresh |
| Session log | `.claude/memory/sessions.log` | infinite |
| Statusline | (computed every render) | n/a — keep fast |

## 5. Tools Allowlist Optimization

Settings.json `allow` list reduz prompts por permissao (faster UX).
Tools usados frequentemente DEVEM estar em `allow` ou `ask` (vs `deny` ou unlisted).

## 6. Smart Defaults

- `permissions.defaultMode: "auto"` — modo automatico (ver `settings.json`)
- `cleanupPeriodDays: 30` — cache pruning automatico
- `enableAllProjectMcpServers: true` — todos MCP servers de .mcp.json auto-loaded

## 7. Subagent Tool Restrictions

Cada agent em `.claude/agents/<name>.md` define `tools: [Read, Edit, Write, Bash, Grep, Glob]` — restringe ao minimo necessario.

**Anti-pattern:** subagent com TODAS as tools (overhead + risk).

## 8. Memory Hierarchy (CLAUDE.md modular)

Use `@path/to/file` imports em CLAUDE.md para split de memory:

```markdown
# CLAUDE.md

@.claude/context/glossary.md
@.claude/context/architecture-overview.md
@.claude/context/business-rules.md
@.claude/PERFORMANCE.md
```

**Gain:** Modular memory loadable per session need.

## 9. Specs/Contract-First Workflow

`specs/<feature>.md` = contract que mantem agents honest.
Especifica EXACTLY what to build → reduces back-and-forth → faster delivery.
