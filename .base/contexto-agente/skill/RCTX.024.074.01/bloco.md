# RCTX.024.074.01 — `.claude/skills/` — Slash Commands Especializados (`skill`)

**Code:** `RCTX.024.074.01` · subtipo `skill`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/skills/index.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/skills/index.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/skills/index.md`

## O que o arquivo diz

````markdown
# `.claude/skills/` — Slash Commands Especializados

> Rascunhos de skill. O Claude Code só carrega `.claude/skills/<nome>/SKILL.md`; estes arquivos soltos não carregam.
> Cada skill encapsula um fluxo recorrente do projeto

## Catalogo (6 skills iniciais)

| Skill | Slash command (quando virar `<nome>/SKILL.md`) | Purpose |
|-------|---------------|---------|
| `fx-trade-book` | `/fx-trade-book` | Book a new FX trade end-to-end com validacoes + audit |
| `fx-pricing-test` | `/fx-pricing-test` | Run pricing golden test cases (BIS/CME/PTAX historico) |
| `bacen-compliance-check` | `/bacen-compliance-check` | Validate operacao FX against BACEN rules (Sistema Cambio + SCE-IED/Credito + IOF + sanctions + COS) |
| `ontology-validate` | `/ontology-validate` | Run SHACL validation completa em `.base/ontology/` |
| `integration-audit` | `/integration-audit` | Run 4-vector × 13-module integration audit (§20 do plano) |
| `cost-savings-report` | `/cost-savings-report` | Generate weekly GitHub Actions cost savings report (lefthook telemetry) |

## Skill Definition Template

```markdown
---
name: <skill-name>
description: <one-line>
allowed-tools: [Bash, Read, Edit, Grep, ...]
---

# Skill: <Name>

## Trigger

Slash command: `/<skill-name>` [args]

## Description
<o que faz>

## Workflow
1. <step 1>
2. <step 2>
...

## Examples

`/<skill-name>` → ...
`/<skill-name> <arg>` → ...
```

## Como Adicionar Nova Skill

1. Criar `.claude/skills/<name>/SKILL.md` com template
2. Update este `index.md`
3. Invocar via slash command no Claude Code
````
