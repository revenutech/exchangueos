<!-- GERADO por contexto project · fonte RCTX.024.074.01 (exchangeos:.base/contexto-agente/skill/RCTX.024.074.01/bloco.md) · sha256 e741e2cf84e1ad2e89050081a6ba98ef44c4c08837b49bf304c4dfb54035a5c1 · 2026-12-29 BRT · não editar: altere o canónico -->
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
