# ADR-010: Quatorze bounded contexts com agregados DDD

**Code:** `RADR.024.010.01` · alias `ADR-010`
**Status:** PROPOSED — migrado de `legacy/0002` (MADR, «Accepted» pela equipe em 2026-05-24, sem decisão do dono registrada); aguarda o aceite do dono
**Fundamento:** `RONT.024.001.01` (`exchangeos.owl`) · `RONT.024.002.01` (cls_settlement) · `RONT.024.003.01` (compliance) · `RONT.024.004.01` (netreport) · `RONT.024.005.01` (payin) · `RONT.024.006.01` (position) · `RONT.024.007.01` (quote) · `RONT.024.008.01` (refdata) · `RONT.024.009.01` (risk) · `RONT.024.010.01` (trade)
**Honra:** —

| | |
|---|---|
| **Data** | 2026-05-24 (legacy); migrado em 2026-12-19 |
| **Contexto** | `legacy/0002-ddd-bounded-contexts.md` (MADR) |
| **Supersede** | Nada |
| **Relacionados** | ADR-011 · ADR-012 · `modules/` · `.claude/rules/modules-domain.md` · padrão FX-DDD-002 |

## Contexto

Negociação e liquidação de câmbio cobrem muitas preocupações: pricing, cotação/RFQ, registro do trade, liquidação CLS, captura CFETS, compliance (BACEN), limites de risco, manutenção de posição e eventos administrativos. Um modelo de domínio monolítico único misturaria essas preocupações.

## Decisão

Dividir em **14 bounded contexts** em `modules/<bc>/`:

trade · quote · amendment · cls_settlement · payin · netreport · cfets_capture · cfets_confirmation · settlement · refdata · admin · risk · position · compliance

Todo BC tem a mesma estrutura interna:

```
modules/<bc>/
├── domain/         — aggregates + value objects + sentinel errors + events
├── application/    — Service + Repository interfaces (pure Go, no infra deps)
├── infrastructure/
│   ├── memory/     — in-memory repo (tests + bootstrap)
│   └── postgres/   — pgx-backed repo (production)
└── api/            — gRPC adapter (//go:build grpcgen)
```

Agregados se referenciam só por ID (FX-DDD-002). Reações entre BCs passam pelo barramento de eventos (em processo hoje; outbox para Kafka em escala, ver ADR-011).

## Consequências

**Positivas:**

- **Dono claro:** cada BC tem um único time responsável pela sua camada de domínio.
- **Preparado para deploy independente:** dá para separar em microsserviços depois sem reescrever o domínio.
- **Testabilidade:** os repositórios são interfaces; implementações em memória para testes unitários rápidos e implementações postgres para integração.
- **Descoberta:** quem pergunta «onde vive o estado do trade?» responde sozinho em 5 segundos.

**Negativas / trade-offs:**

- **Boilerplate:** cada BC repete o mesmo andaime (sentinel errors, helpers `ReconstituteX`, `NoopPublisher`).
- **Operações entre BCs exigem eventos explícitos:** chamada direta é proibida por convenção; há curva de aprendizado.

**Mitigações:**

- **Boilerplate:** aceito como custo da clareza de longo prazo; parcialmente tratado por templates de código em `modules/<canônico>/` (o trade é o template de referência).
- **Disciplina entre BCs:** imposta pelo `.claude/rules/modules-domain.md` e pela revisão de código.

## Alternativas

| Alternativa | Por que foi rejeitada |
|---|---|
| Pacote de domínio único | rápido no início, mas calcificaria em torno do modelo mental do primeiro desenvolvedor |
| Microsserviços desde o dia 1 | prematuro; estaríamos depurando o encanamento gRPC em vez de construir o motor de câmbio |
