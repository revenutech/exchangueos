# RCTX.024.024.01 — `.claude/agents/` — 15 Agentes Especializados (`agent`)

**Code:** `RCTX.024.024.01` · subtipo `agent`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/agents/index.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/agents/index.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/agents/index.md`

## O que o arquivo diz

````markdown
# `.claude/agents/` — 15 Agentes Especializados

> **Criterio (CLAUDE.md, PERFORMANCE.md):** subagentes multiplicam custo e tempo. Delegue so trilhas grandes e de fato independentes; faca direto o que cabe em poucas chamadas, e nao use subagente para revisar o proprio trabalho.

## Quando Delegar para Agentes

| Sintoma | Acao |
|---------|------|
| Task simples e localizada, ou que cabe em poucas chamadas | Trabalhe direto (sem delegacao) |
| Task profundamente especializada e grande (ex: SHACL validation, fxtr.014 marshaling) | Delegue ao agent especifico |
| Task com trilhas grandes e independentes (ex: modulos sem relacao) | Um agente por trilha, numa unica mensagem |
| Revisao ou verificacao do proprio trabalho | Nao delegue |

## Catalogo (15 Agentes)

### Domain Agents

| Agent | Foco | Quando invocar |
|-------|------|----------------|
| **`fx-domain`** | DDD modeling — aggregates, VOs, services, specs | Mudança grande e independente em `modules/<bc>/domain/` |
| **`pricing-quant`** | Pricing math — CIP, NDF, PTAX, MTM, cross-rate | Mudancas em `pkg/pricing/` ou modelagem quant |

### ISO 20022 & Standards Agents

| Agent | Foco | Quando invocar |
|-------|------|----------------|
| **`iso20022`** | XSD parsing, message marshaling, BAH | Trabalhar com `pkg/iso20022/`, novos schemas |
| **`cls-settlement`** | CLS PvP, PayIn cycle camt.061/062/063, NetReport camt.088, fxtr CLS variants | CLS-related work |
| **`cfets-confirmation`** | CFETS PTPP, fxtr 031/032/033/034/035/036/037/038 | CFETS-related work |

### Compliance Agents

| Agent | Foco | Quando invocar |
|-------|------|----------------|
| **`bacen-compliance`** | Sistema Cambio, SCE-IED, SCE-Credito, CBE, IOF, classificacao da finalidade (Res. BCB 277), Siscoaf, ativos virtuais, eFX | BACEN regulatory work |
| **`iam-security`** | IdentityOS integration, KeycloakOS realm + clients, ISO 27001 controls, OAuth2 client_credentials | IAM/security work |

### Data Layer Agents

| Agent | Foco | Quando invocar |
|-------|------|----------------|
| **`database-crdb`** | CockroachDB schemas, migrations, CDC CHANGEFEED, multi-CCY postings PvP, TLS verify-full | DB schema/migration work |
| **`kafka-flink`** | Kafka topics, ACLs, Schema Registry, Flink stateful jobs, CEP fraud | Streaming/messaging work |
| **`ontology-shacl`** | TTL (semver 1.2.0), OWL 2 DL, SHACL, FIBO alignment, semantic conventions | Ontology work em `.base/ontology/` |

### Operations Agents

| Agent | Foco | Quando invocar |
|-------|------|----------------|
| **`observability-otel`** | OTel instrumentation, Tempo/Mimir/Loki, Grafana dashboards, SLI/SLO | Observability/telemetry |
| **`testing-qa`** | TDD Red-Green-Refactor, CRUD tests, E2E, security gates | Test design + implementation |
| **`devsecops-cicd`** | GitHub Actions workflows, SLSA L3, Cosign, SBOM, supply chain, Lefthook | CI/CD work |
| **`infra-k8s-terraform`** | GKE Autopilot, Helm charts, Terraform GCP, Vault, KMS, VPC SC, Binary Auth | Infrastructure work |
| **`cross-platform`** | Task (taskfile.dev), Makefile auto-gen, PowerShell mirror, bash POSIX, docker cross-platform | Cross-platform tooling |

## Exemplo de decomposicao

```
User: "Implementar PayIn ACK end-to-end"

As partes dependem umas das outras (o aggregate define a migration, o evento
e os testes): trabalhe direto, em sequencia, consultando os agentes so como
referencia. Delegar caberia se houvesse uma trilha grande e independente,
por exemplo a varredura dos 13 modulos da auditoria de integracao.
```

## Agent Definition Template

Cada agente em `.claude/agents/<name>.md` segue:

```markdown
---
name: <agent-name>
description: <one-line description>
tools: [Read, Edit, Write, Bash, Grep, ...]
model: opus  # alias: resolve para o Opus atual
---

# Agent: <Name>

## Mission
<2-3 paragraphs sobre area de expertise>

## Core Files & Paths
- <paths que o agent monitora/edita>

## Conventions & Rules
- <regras especificas>

## Workflows
- <fluxos comuns que executa>

## Anti-Patterns (NUNCA fazer)
- <coisas a evitar>

## Cross-References
- <related agents, docs, patterns>
```

## Como Criar Novo Agent

1. `.claude/agents/<new-name>.md` com template acima
2. Update este `index.md`
3. Update `CLAUDE.md` raiz (se relevante para todo o projeto)
4. Pode ser invocado pela ferramenta de subagente, seguindo o criterio acima
````
