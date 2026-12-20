# ADR-001: Hub CockroachDB compartilhado, TLS verify-full desde o dia 1

**Code:** `RADR.024.001.01` · alias `ADR-001`
**Status:** PROPOSED — migrado de `legacy/0001` (MADR, «Accepted» pela equipe em 2026-05-24, sem decisão do dono registrada); aguarda o aceite do dono
**Fundamento:** a fundamentar (sem termo de ontologia aplicável; decisão de infraestrutura)
**Honra:** `FND-038.C07`

| | |
|---|---|
| **Data** | 2026-05-24 (legacy); migrado em 2026-12-19 |
| **Contexto** | `legacy/0001-shared-crdb-hub-tls.md` (MADR); decisores do original: Platform team, DBA team |
| **Supersede** | Nada |
| **Relacionados** | ADR-010 · `cmd/migrator` · `.base/docs/operations/crdb-hub-tls-pr.md` · `.base/docs/security/dr-runbook.md` · baremetal ADR-020 `RADR.083.001.01` (bancos na CockroachDB Cloud) |

## Contexto

Todo módulo da Revenu Platform precisa de um banco transacional. Dois padrões são comuns:

- **A. Cluster CRDB por módulo:** cada módulo tem o próprio cluster, com isolamento completo.
- **B. Hub CRDB compartilhado:** um único cluster multi-tenant registra cada módulo em `cockroachdb/modules/<name>/`, e cada módulo recebe o próprio banco e o próprio usuário e certificado TLS.

A plataforma tem 13 ou mais módulos. Cada cluster custa no mínimo cerca de 3 nós, mais o custo de operação.

## Decisão

**Opção B: hub CRDB compartilhado com mTLS por módulo.**

Cada módulo se registra em `cockroachdb/modules/<name>/` (entre repositórios) com:

- um banco dedicado (`CREATE DATABASE exchangeos`);
- usuários TLS (`exchangeos_app` e `exchangeos_auditor`) autenticados por certificado de cliente (CN = nome do usuário);
- certificados de cliente emitidos pela CA compartilhada do hub e rotacionados a cada trimestre.

**NUNCA `--insecure` em nenhum DSN de produção.** O docker-compose local pode usar `--insecure` apenas no cluster de desenvolvimento de nó único.

## Consequências

**Positivas:**

- **Custo de operação:** 3 nós para 13 ou mais módulos, contra 39 ou mais.
- **Observabilidade centralizada:** uma única superfície de Prometheus e Grafana.
- **Multi-tenancy na granularidade do módulo:** já imposta pelo isolamento por banco do CRDB.
- **Leituras entre módulos possíveis:** o papel somente leitura de auditor pode fazer JOIN entre módulos para relatórios de compliance.

**Negativas / trade-offs:**

- **Raio de impacto:** um problema no cluster CRDB derruba os 13 ou mais módulos de uma vez.
- **Coordenação de mudança de schema:** mudanças grandes de schema em vários módulos exigem sequenciamento cuidadoso.
- **Atrito de PR entre repositórios:** todo módulo novo precisa entrar com um PR no repositório `cockroachdb` antes do deploy de produção (ver `.base/docs/operations/crdb-hub-tls-pr.md`).

**Mitigações:**

- **Raio de impacto:** replicação multi-região e meta de RPO de 5 min (ver `.base/docs/security/dr-runbook.md`).
- **Mudanças de schema:** enfileiradas pelo time de DBA e por executores de migração por módulo (no ExchangeOS, `cmd/migrator`).
- **Atrito de PR:** o documento de especificação torna o PR entre repositórios rotineiro.

## Alternativas

| Alternativa | Por que foi rejeitada |
|---|---|
| Banco gerenciado de nuvem (AlloyDB / Spanner) | lock-in de fornecedor; custo maior que o CRDB compartilhado; divergência de dialeto SQL |
| CRDB Cloud gerenciado por módulo | mesmo problema de custo da Opção A |
| PostgreSQL + Citus | perde a geodistribuição e o changefeed ZeroETL do CRDB |
