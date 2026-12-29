<!-- GERADO por contexto project · fonte RCTX.024.001.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.001.01/bloco.md), RCTX.091.001.01 (allenty:.base/contexto-agente/claude-md/RCTX.091.001.01/regra.md), RCTX.091.071.01 (allenty:.base/contexto-agente/claude-md/RCTX.091.071.01/bloco.md), RCTX.024.002.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.002.01/bloco.md), RCTX.024.003.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.003.01/bloco.md), RCTX.024.004.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.004.01/bloco.md), RCTX.024.005.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.005.01/bloco.md), RCTX.024.006.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.006.01/bloco.md), RCTX.024.007.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.007.01/bloco.md), RCTX.024.008.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.008.01/bloco.md), RCTX.024.009.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.009.01/bloco.md), RCTX.024.010.01 (exchangeos:.base/contexto-agente/claude-md/RCTX.024.010.01/bloco.md) · sha256 1b5b5f3a96e2d934267787aa99790ec2c307143b952fc5f7a3246b7714c64082 · 2026-12-29 BRT · não editar: altere o canónico -->
# exchangeos

Este arquivo e o `CLAUDE.md` são GERADOS da base pelo `contexto project` (MS-011 2.2, RN_CTX_012): não os edite aqui; a correção vai ao canónico (`allenty RFLW 091.016.01`).

<!-- revenu: a base antes do arquivo (MS-011 2.3e) -->
## A base antes do arquivo

**Antes de codar, consulte a base de contexto Allenty pelo revenu-mcp** (`revenu_contexto`, `revenu_modulo` ou a skill `/revenu:contexto`): a ontologia, os ADRs, os padrões, as regras e os fluxos que governam o que vai mudar.
<!-- RCTX.091.001.01: regra de consultar a base antes de codar (allenty, .base/contexto-agente) -->

Este repo está indexado na base: consulte-a também antes de abrir arquivo ou de buscar (Grep, Glob, `rg`, `grep`) código ou termo da plataforma.

1. Comece pelo `revenu_modulo` com `visao=mapa`: o mapa do repo.
2. Um código canónico (`RTSK…`, `RADR…`, `RRUL…`, `RFLW…`): `revenu_artefato`.
3. Uma pergunta livre: `revenu_contexto`. Um símbolo, arquivo ou diff: `revenu_impacto`.

Abra o arquivo só para o que a base não responder. Sem o `revenu-mcp` no ar, siga com a busca de sempre.
<!-- /revenu: a base antes do arquivo -->

# ExchangeOS — CLAUDE.md (Livro de Regras do Projeto)

> **Modulo:** ExchangeOS — Standalone FX Module (Revenu Platform)
> **Ports:** `:8084 HTTP / :9084 gRPC`
> **Stack:** Go (versão em `go.mod`, hoje 1.26.11) + CockroachDB + Kafka + Flink + GCP + ISO 20022 + IdentityOS/KeycloakOS

## A plataforma: o que vale para todo módulo

> «A Revenu é um **core bancário full internacional, multi-moeda, multi-ledger**, com módulos
> completos que funcionam **nativamente** com o seu `ledgeros` → `accountos` → e demais módulos,
> que têm de estar integrados **harmónica e nativamente como um só corpo**.»
> — decisão do dono, 2026-10-13. A ADR que *decide* isto é **uma só** e vive no `ledgeros`:
> **`ADR-068`** — `.base/plans/00-governance/decision-records/ADR-068-revenu-e-um-core-bancario-internacional.md`.

Nesta plataforma **`tenant` lê-se `banco`**: o utilizador administra todo o contexto de um banco.

- **Só prova unitária na fase de desenvolvimento**, até o arquiteto dizer o contrário (decisões do arquiteto, Allenty 16126 e 16149). Pode: teste, e2e e fuzz em processo, sem banco, broker nem rede; SQLite em memória; mutante à mão; render ou check estático em contêiner sem banco. Pode também a medição avulsa, que não é teste: health, `/metrics`, um token, um GET pela borda (Allenty 10999). Não pode: banco real (Postgres, CockroachDB, contêiner), broker, cluster, staging, N2, `act`, mutation-gate e carga. Exceção, só por decisão do arquiteto; a que for anterior a 2026-12-21 só vale se ele a confirmar de novo (Allenty 16126); a linha cujo aceite pede um teste proibido fica ☑️.

## Contexto importado

@.claude/context/glossary.md
@.claude/context/architecture-overview.md
@.claude/context/business-rules.md

Desempenho de sessão e metas de latência dos hooks (leia ao mexer em hooks): [`.claude/PERFORMANCE.md`](.claude/PERFORMANCE.md).

> **Catalogos canonicos (nao sao auto-carregados pelo Claude Code).** Consulte-os quando a tarefa pedir:
>
> - [`.base/adrs/index.md`](.base/adrs/index.md) — decisoes arquiteturais (ADR-NNN · `RADR.024|221..229.FFF.VV`).
> - [`.base/rules/index.md`](.base/rules/index.md) — regras de dominio (RN_FX_* / RN_<AREA>_NNN · `RRUL.024|221..229.FFF.VV`).
> - [`.base/flows/index.md`](.base/flows/index.md) — fluxos operacionais (RFLW.024|221..229.FFF.VV).
>
> Padrao em `baremetal/.base/plans/CONVENTIONS.md` § 3.3.5. O `.claude/rules/`
> continua sendo o lugar das regras da PLATAFORMA que todo repositorio copia
> (ex.: identificadores de mensagem). O `.base/rules/` e o deste modulo.

## Visao do Projeto

ExchangeOS implementa o **Foreign Exchange (FX) Trading & Settlement** completo da Revenu Platform:
- ISO 20022 FX Business Domain (`fxtr` CLS + CFETS — 15 messages)
- BACEN Cambio 100% (Lei 14.286/2021 + Resolucoes BCB 277-561)
- Pricing CIP nativo (iotafinance formula)
- Integration nativa com 13 modulos da plataforma
- ISO 27001:2022 certification target

## Regras críticas (não negociáveis)

### Money & Precisao
- **NUNCA `float64` para money/rate.** Sempre `decimal.Decimal` (shopspring/decimal)
- NUMERIC(20,8) interno para rates, NUMERIC(20,4) display, NUMERIC(20,2) money (excecoes JPY=0, BHD=3)
- Banker's rounding (half-even) para evitar bias

### ISO 20022
- **`fxti` e `fxmt` NAO existem** na ISO 20022 oficial — apenas `fxtr` (15 messages)
- Quote/Amendment vivem como gRPC interno; traduzem para fxtr.014/015/016 (CLS) ou fxtr.031/035/036 (CFETS) na fronteira

### Database
- **CockroachDB com TLS verify-full, nunca `--insecure`.** O hub compartilhado (`cockroachdb/modules/exchangeos/`) foi removido em 2026-11-10, e a malha não tem override nem base do exchangeos (NavigatorOS, 2026-12-20). Pôr o exchangeos na malha pede decisão do dono e seq na Allenty
- NUNCA inline `--insecure` (como accountos/paymentos legacy)
- Tenant SoT em AccountOS (FK conceitual + CDC materialized view)

### Security
- mTLS para TODAS as conexoes inter-service
- TLS 1.3 minimum
- OAuth2 client_credentials (RFC 6749 4.4) com client_secret em Vault (NUNCA em codigo)
- 93 ISO 27001 Annex A controls cobertos

### Pre-Commit
- **`--no-verify` BLOQUEADO, sem exceção** (`scripts/git-hooks-wrapper.sh` e o harness). Gate quebrado se corrige no gate
- 3 tiers SLO: pre-commit < 30s / pre-push < 3min / pre-merge < 15min
- Coverage gate: domain >= 80%, application >= 70%

### Cross-Platform
- Task (taskfile.dev) source-of-truth; Makefile auto-gerado
- Roda identico em macOS, Linux, Windows, WSL2, Alpine

## Architecture-as-Code Standards

| Layer | Source of Truth |
|-------|----------------|
| Decisions (ADR) | `.base/adrs/ADR-NNN-<slug>.md` (`RADR.024\|221..229.FFF.VV`; template `_template.md`) |
| Domain rules | `.base/rules/<area>.md` (`RRUL`, alias `RN_<AREA>_NNN`; 11 declared); the code cites the alias in `modules/<bc>/domain/specifications/` |
| Ontology | `.base/ontology/exchangeos.owl` + `.base/ontology/<bc>.ttl` (`RONT.024.001..010.01`) |
| ERDs | `.base/erds/erd-<bc>-domain.md` (todo ERD mora em `.base/erds/`; índice em `index.md`) |
| Flows | `.base/flows/<subdomain>/RFLW.DDD.FFF.VV.md` (Mermaid; `**Code:**` under the title) |
| Patterns | `.base/patterns/index.md` (`RPTN`): platform patterns applied + triage of the old `FX-*` catalogue (removed 2026-12-19) |
| API contracts | `proto/exchangeos/v1/*.proto` |
| Migrations | `migrations/000NNN_*.up.sql` + `*.down.sql` |
| Plans | `.base/plans/` (milestones in `milestones/{backlog,active,delivered,cancelled}/`, shape of `baremetal/.base/plans/CONVENTIONS.md` § 6) |

## Entry Points

- **Plan master:** `.base/plans/index.md`
- **Roadmap:** `.base/plans/roadmap/master-plan.md`
- **Milestones:** `.base/plans/milestones/backlog/`
- **Monolithic snapshot:** `.base/plans/_archive/allenty-v3.11.7-monolithic-plan.md`

## Workflow Padronizado

1. **TDD obrigatorio** em `modules/<bc>/domain/` e `pkg/pricing/` (Red-Green-Refactor)
2. **Conventional Commits** (`feat(scope):`, `fix(scope):`, `docs(scope):`, etc)
3. **Entrega sem PR:** um ramo por MS ou tarefa, merge local `--no-ff` na `develop` e SHA à sessão Allenty. Push só com ordem do dono e seq na Allenty (RPLN.050.001.01). A branch protection do remoto (2 aprovadores, commits assinados, checks verdes) vale para quando houver PR.
4. **Local gates** rodam antes de qualquer commit e push (lefthook); só testes unitários (`go test -short`), e go test e lint só pela fila da máquina (Allenty 9544; `.claude/rules/tests.md`)
5. **Workflows:** nos repos de módulo ficam ativos só o CD-Staging e o Dependabot; os demais vivem no baremetal (O194)

## Agentes e comandos

Subagentes multiplicam custo e tempo: cada um refaz o contexto e você relê o relatório. Delegue só trilhas grandes e de fato independentes (ex.: módulos sem relação, varredura ampla de arquivos); faça direto o que cabe em poucas chamadas, e não use subagente para revisar o próprio trabalho.

Os 15 agentes estão em [`.claude/agents/`](./.claude/agents/) (catálogo em `index.md`) e os comandos em [`.claude/commands/`](./.claude/commands/).

- Dúvida de modelagem de domínio: leia `.claude/agents/fx-domain.md` e `.base/rules/index.md`
- Dúvida regulatória: leia `.claude/agents/bacen-compliance.md` e o corpus `cambio-bcb` (`RKNW.368`)

## Regras por pasta

As regras de `.claude/rules/` com `paths:` só carregam ao abrir arquivo que casa, dentro da pasta da sessão. Em worktree fora dela, leia a regra da área antes de editar.

## Comunicacao

- Idioma padrao: **portugues** para contexto Brasil (BACEN, FX market locais), **ingles** para code/comments/commits
- Pre-commit em ingles (Conventional Commits convention)
