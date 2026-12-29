# RCTX.024.014.01 — `.claude/` — ExchangeOS Claude Code Configuration (`claude-md`)

**Code:** `RCTX.024.014.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/README.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/README.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/README.md`

## O que o arquivo diz

````markdown
# `.claude/` — ExchangeOS Claude Code Configuration

> **Onde o Claude Code procura primeiro** ao trabalhar neste projeto.
> Reference: [Claude Code docs](https://code.claude.com/docs/en/overview).

## Estrutura Completa (Best Practices 2026)

```
.claude/
├── README.md                    # Este arquivo
├── PERFORMANCE.md               # Delegation criterion + context optimization
├── NOTIFICATIONS.md             # Notification routing config
├── TELEMETRY.md                 # Usage tracking docs
├── .gitignore                   # Exclude cache, telemetry, local
│
├── settings.json                # Permissions + model + env + hooks (SHARED)
├── settings.local.json          # Personal permissions (GITIGNORED)
│
├── agents/                      # 15 SUBAGENTS especializados
├── skills/                      # 6 rascunhos de skill (arquivos soltos: nao carregam)
├── commands/                    # 10 commands SHORT (status, test, build, lint, etc)
├── hooks/                       # 12 HOOKS lifecycle completo
├── rules/                       # 11 RULES (8 com `paths:`; 3 carregam sempre)
├── output-styles/               # 3 OUTPUT STYLES (writing, code-review, tdd)
│
├── scripts/                     # Helper scripts (generate-delivery-dashboard.sh)
├── context/                     # KNOWLEDGE CACHE (glossary, architecture, business rules)
├── memory/                      # CROSS-SESSION CONTEXT (sessions log, agent runs, MCP knowledge graph)
├── cache/                       # PERFORMANCE CACHE (gitignored, auto-pruned 30d)
├── plugins/                     # PROJECT-SCOPED PLUGINS (roadmap)
└── specs/                       # SDD FEATURE CONTRACTS (template + active specs)
```

## Hooks Lifecycle Completo (12 hooks)

| Event | Hook | Purpose |
|-------|------|---------|
| `SessionStart` | `session-start.sh` | Load context + show project status |
| `UserPromptSubmit` | `user-prompt-submit.sh` | **Auto-inject context hints** (trade/CLS/BACEN/ontology) |
| `PreToolUse(Bash)` | `pre-bash.sh` | Audit + block destructive patterns + tips |
| `PreToolUse(Write\|Edit)` | `pre-write.sh` | Block writes em secrets/.env/.git/ |
| `PreToolUse(mcp__*)` | `on-mcp-call.sh` | MCP audit + validation |
| `PostToolUse(Write\|Edit)` | `on-file-save.sh` | Auto-format Go + lint TTL |
| `PostToolUse(Bash)` | `post-bash.sh` | Log failures + auto-suggest fixes |
| `Stop` | `session-stop.sh` | Session summary + cache prune check |
| `SubagentStop` | `subagent-stop.sh` | Log agent runs |
| `Notification` | `notification.sh` | Route to desktop (macOS) + log |
| `SessionEnd` | `session-end.sh` | Final cleanup + metrics |
| (manual) | `pre-push.sh` | Type-check + tests antes do push |

## Subagents: criterio de delegacao

Subagentes multiplicam custo e tempo. Delegue so trilhas grandes e de fato
independentes, um subagente por trilha; faca direto o que cabe em poucas
chamadas; nao use subagente para revisar o proprio trabalho (`CLAUDE.md`,
`PERFORMANCE.md`, `/parallel`).

15 subagents:
- Domain: `fx-domain`, `pricing-quant`
- Standards: `iso20022`, `cls-settlement`, `cfets-confirmation`
- Compliance: `bacen-compliance`, `iam-security`
- Data: `database-crdb`, `kafka-flink`, `ontology-shacl`
- Operations: `observability-otel`, `testing-qa`, `devsecops-cicd`, `infra-k8s-terraform`, `cross-platform`

## Slash Commands (10)

### Skills (rascunhos)
Os 6 arquivos de `skills/` sao arquivos soltos; o Claude Code so carrega
`skills/<nome>/SKILL.md`, entao nenhum vira slash command. Ver `skills/index.md`.

### Commands (operacoes basicas)
- `/status` — Project health check
- `/test` [unit|integration|crud|e2e|all]
- `/build` — All binaries
- `/lint` — All linters
- `/security-scan` — SAST + SCA + secrets + container + IaC
- `/agent <name> <prompt>` — Invoke especifico
- `/parallel <task>` — Delegar trilhas grandes e independentes
- `/milestone <list|show|start|complete>`
- `/audit` — Integration audit completo
- `/dash` — Delivery dashboard

## Rules (11)

Oito regras têm `paths:` e só carregam quando se abre um arquivo que casa, dentro
da pasta da sessão. Em worktree fora dela (as tarefas daqui rodam no `/tmp`), leia
a regra à mão antes de editar. As três sem `paths:` carregam em toda sessão. A coluna abaixo diz a que arquivos cada regra se refere.

| Glob | Rule | Refere-se a |
|------|------|----------------|
| `modules/**/domain/**/*.go` | `modules-domain.md` | Edit domain layer |
| `pkg/pricing/**/*.go` | `pkg-pricing.md` | Edit pricing |
| `proto/**/*.proto` | `proto-contracts.md` | Edit proto |
| `migrations/*.sql` | `migrations.md` | Edit migration |
| `.base/ontology/**/*.ttl` | `ontology-ttl.md` | Edit TTL |
| `.base/flows/**/*.md` | `flows-mermaid.md` | Edit flow |
| `**/*_test.go` | `tests.md` | Edit test |
| arquivos de mensagem (lista no frontmatter) | `identificadores-de-mensagem.md` | Regra da plataforma (gerada; não editar aqui) |
| (sempre) | `identificadores-de-mensagem-resumo.md` | Resumo da regra acima (gerado) |
| (sempre) | `fundacoes-antes-de-propor.md` | Fundações a conferir antes de propor ADR ou desenho (gerado) |
| (sempre) | `padroes-da-plataforma.md` | Padrões da plataforma que valem aqui (gerado) |

## Output Styles

- `writing.md` — Default (concise, structured, portugues + ingles)
- `code-review.md` — Estrutura code review padronizada
- `tdd.md` — TDD-focused (Red/Green/Refactor structure)

## Context Cache (load via @import em CLAUDE.md)

Em CLAUDE.md raiz:
```markdown
@.claude/context/glossary.md
@.claude/context/architecture-overview.md
@.claude/context/business-rules.md
```

Loaded once per session, cached.

## Settings.json Highlights

| Field | Value |
|-------|-------|
| `model` | `claude-opus-5-6` (ver «Modelo e effort») |
| `cleanupPeriodDays` | `30` — auto-prune cache |
| `includeCoAuthoredBy` | `true` |
| `enableAllProjectMcpServers` | `true` — auto-load `.mcp.json` |
| `env` | Project-wide env vars (EXCHANGEOS_MODULE, LEFTHOOK_QUIET, etc) |
| `permissions.defaultMode` | `auto` |
| `permissions.additionalDirectories` | 7 sibling repos (cockroachdb, ledgeros, etc) |
| `permissions.allow` | 80+ Bash patterns + WebFetch + WebSearch |
| `permissions.deny` | 20+ destructive patterns (rm -rf, --no-verify, secrets) |
| `permissions.ask` | 9 patterns requering confirmation (terraform destroy, etc) |
| `hooks` | 8 hook events configurados (SessionStart, SessionEnd, UserPromptSubmit, PreToolUse, PostToolUse, Stop, SubagentStop, Notification) |

## Modelo e effort

Conferido em 2026-12-22 na [configuração de modelo do Claude Code](https://code.claude.com/docs/en/model-config)
e no [guia de prompt do Opus 5.6](https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-opus-5-6).

- **Sessão:** `claude-opus-5-6`, fixado em `settings.json`; pede Claude Code 2.1.354 ou mais novo. O valor fixado vence o `/model` salvo a cada sessão nova, então troque-o aqui quando mudar de modelo.
- **Subagentes:** os 15 usam o alias `opus`, que hoje resolve para o Opus 5.6. Agente sem `model:` segue `CLAUDE_CODE_SUBAGENT_MODEL`, quando definida, e depois o modelo da sessão.
- **Effort:** sem `effortLevel` no projeto; vale o padrão do modelo, `medium`. O mesmo nível não significa o mesmo tanto de raciocínio que no Opus 5.5. Para uma tarefa difícil, suba com `/effort high` na sessão; `effort:` no frontmatter de um agente só com ganho medido.
- **Prompts:** as linhas de prompt do guia são para quem chama a API; o Claude Code não precisa delas, e elas não entram no `CLAUDE.md`.
- **Fast mode:** com ele ligado, o alias `opus` pode resolver para o Opus 5.5.

## MCP Servers (.mcp.json)

6 MCP servers configurados:
- `filesystem` — Scoped filesystem access
- `github` — GitHub API (PRs, issues, workflows)
- `postgres-crdb` — CockroachDB queries (read-only)
- `sequential-thinking` — Step-by-step structured reasoning
- `fetch` — URL fetching
- `memory` — Knowledge graph persistente

## Cross-References

- **Project rules:** [`../CLAUDE.md`](../../../../.claude/../CLAUDE.md)
- **Monorepo INDEX:** [`../.base/docs/INDEX.md`](../../../../.claude/../.base/docs/INDEX.md)
- **Plan master:** [`../.base/plans/index.md`](../../../../.claude/../.base/plans/index.md)
- **Roadmap:** [`../.base/plans/roadmap/master-plan.md`](../../../../.claude/../.base/plans/roadmap/master-plan.md)
````
