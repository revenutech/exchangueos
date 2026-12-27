# ERDs do plano monolítico v3.11.7 (histórico)

> **Histórico: não descreve o banco.** É o desenho de 2026 das seções 13.2 a 13.6 do [plano monolítico](../../plans/_archive/allenty-v3.11.7-monolithic-plan.md), copiado sem mudança de texto. Várias tabelas citadas aqui não existem nas migrações. O que vale hoje está no [índice dos ERDs](../index.md).

### 13.2 Convencoes obrigatorias para CADA ERD por BC

Cada arquivo `erd-<bc>-domain.md` segue este template:

```markdown
# ERD — <BC Name> Domain

| Field | Value |
|-------|-------|
| **BC** | <Bounded Context Name> |
| **Module** | `modules/<bc>/` |
| **Aggregate Root** | <Aggregate> (e.g., FXTrade, CLSSubmission) |
| **Version** | 1.0.0 |
| **Status** | DRAFT / REVIEW / APPROVED |
| **DDL File** | `sql/NN-<bc>-ddl.sql` |
| **Migrations** | `migrations/000NNN-create-<bc>-tables.up.sql` |
| **Ontology link** | `.base/aasc/ontology/core/<bc>.ttl` |
| **Flows link** | `.base/flows/<bc-domain>/` |
| **Created** | 2026-XX-XX |
| **Updated** | 2026-XX-XX |

## Mermaid ERD

```mermaid
erDiagram
    AggregateRoot ||--o{ ChildEntity : "contém"
    AggregateRoot }o--|| ValueObject : "usa"
    ...
```

## ASCII ERD (tecnico)

```
+-------------+        +-------------+
| Aggregate   |        | ChildEntity |
+-------------+        +-------------+
| id (PK)     |  1:N   | id (PK)     |
| tenant_id   |←-------| parent_id   |
| status      |        | ...         |
+-------------+        +-------------+
```

## Tabela de campos — `<table_name>`

| Column | Type | Nullable | PK/FK | Index | Description |
|--------|------|----------|-------|-------|-------------|
| `id` | UUID | NO | PK | btree | Identificador unico |
| `tenant_id` | UUID | NO | FK → tenants.id | btree | Multi-tenant scoping |
| `version` | BIGINT | NO | — | — | Optimistic concurrency |
| `created_at` | TIMESTAMPTZ | NO | — | btree DESC | UTC always |
| `updated_at` | TIMESTAMPTZ | NO | — | — | UTC always |
| ... | ... | ... | ... | ... | ... |

## Relacionamentos

| Relacionamento | Cardinality | ON DELETE | Nota |
|----------------|-------------|-----------|------|
| `child_table.parent_id → parent_table.id` | N:1 | CASCADE | Filhos deletados juntos |
| ... | ... | ... | ... |

## Enums

| Enum | Valores |
|------|---------|
| `trade_status` | `NEW`, `MATCHED`, `CONFIRMED`, `SETTLEMENT_PENDING`, `SETTLED`, `CANCELLED`, `REJECTED`, `DISPUTED` |

## Indices secundarios

```sql
CREATE INDEX idx_<table>_<col> ON <table>(<cols>) [WHERE <condition>];
```

## Constraints

```sql
ALTER TABLE <table> ADD CONSTRAINT chk_<name> CHECK (<expr>);
```

## Tenant scoping

- Tabela e **tenant-scoped** (tenant_id NOT NULL) / **global** (refdata)

## Retencao

- Politica: <Active forever / 5y compliance / 10y audit / X days>

## Cross-references

- BC dependent: <lista>
- BC dependents (consomem este BC): <lista>
- Related ontology: <classes TTL>
- Related flows: <RFLW.024.NNN.NN>
- Related business rules: <RN_FX_NNN>
```

### 13.3 Exemplo concreto — `erd-trade-domain.md` (excerpt)

```markdown
# ERD — Trade Domain

| Field | Value |
|-------|-------|
| **BC** | Trade |
| **Module** | `modules/trade/` |
| **Aggregate Root** | `FXTrade` |
| **DDL File** | `sql/02-trade-ddl.sql` |
| **Migrations** | `migrations/000003-create-trade-tables.up.sql` |
| **Ontology link** | `.base/aasc/ontology/core/trade.ttl` |
| **Flows link** | `.base/flows/exchangeos/fx-trade-*.md` |

## Mermaid ERD

```mermaid
erDiagram
    FXTrade ||--o{ TradeLeg : "tem 1+ legs"
    FXTrade ||--o| ConfirmationStatus : "tem confirmacao"
    FXTrade }o--|| CurrencyPair : "referencia"
    FXTrade }o--|| Counterparty : "executa com"
    FXTrade ||--o{ FixingRate : "tem fixings"
    FXTrade ||--o{ TradeEvent : "emite eventos"
    FXTrade }o--o| FXAmendment : "pode ser amendado"
    FXTrade }o--o| CLSSubmission : "pode ser CLS"
    FXTrade }o--o| CFETSTradeCapture : "pode ser CFETS"
    FXTrade }o--o| FXSettlement : "settle non-CLS"
    Tenant ||--o{ FXTrade : "owns"
```

## Tabela `fx_trades`

| Column | Type | Nullable | PK/FK | Index | Description |
|--------|------|----------|-------|-------|-------------|
| `id` | UUID | NO | PK | btree | Trade ID |
| `tenant_id` | UUID | NO | FK→tenants.id | btree | Multi-tenant |
| `version` | BIGINT | NO | — | — | Optimistic concurrency |
| `trade_date` | DATE | NO | — | btree | Trade execution date |
| `value_date` | DATE | NO | — | btree | Settlement value date |
| `trade_type` | trade_type_enum | NO | — | — | SPOT / FORWARD / SWAP / NDF |
| `currency_pair_id` | UUID | NO | FK→currency_pairs.id | btree | RefData |
| `counterparty_id` | UUID | NO | FK→counterparties.id | btree | RefData |
| `base_amount` | NUMERIC(20,2) | NO | — | — | Amount base CCY |
| `quote_amount` | NUMERIC(20,2) | NO | — | — | Amount quote CCY |
| `rate` | NUMERIC(20,8) | NO | — | — | Exchange rate (8 decimais) |
| `forward_points` | NUMERIC(20,6) | YES | — | — | NULL para Spot |
| `fixing_date` | DATE | YES | — | btree | NULL para Spot, FILLED para NDF/Forward |
| `fixing_source` | fixing_source_enum | YES | — | — | PTAX / WMR / ECB / BFIX |
| `status` | trade_status_enum | NO | — | btree | Estado do trade |
| `external_route` | external_route_enum | NO | — | — | CLS / CFETS / SWIFT_MX / MT300 / BACEN_TX70 |
| `client_order_id` | TEXT | YES | — | btree (unique tenant+coid) | Idempotency from client |
| `correlation_id` | UUID | YES | — | btree | Para novation (cancel+new) |
| `created_at` | TIMESTAMPTZ | NO | — | btree DESC | UTC |
| `updated_at` | TIMESTAMPTZ | NO | — | — | UTC |
| `settled_at` | TIMESTAMPTZ | YES | — | — | Timestamp final settlement |
| `metadata` | JSONB | YES | — | GIN | Extra data (raw ISO 20022 ref, etc) |

## Tabela `fx_trade_legs` (1:N de fx_trades)

| Column | Type | Nullable | PK/FK | Description |
|--------|------|----------|-------|-------------|
| `id` | UUID | NO | PK | Leg ID |
| `trade_id` | UUID | NO | FK→fx_trades.id ON DELETE CASCADE | Parent trade |
| `leg_number` | INT | NO | UNIQUE(trade_id, leg_number) | 1 para Spot/Forward, 1+2 para Swap, 1+settle para NDF |
| `buy_currency` | CHAR(3) | NO | — | ISO 4217 |
| `sell_currency` | CHAR(3) | NO | — | ISO 4217 |
| `buy_amount` | NUMERIC(20,2) | NO | — | — |
| `sell_amount` | NUMERIC(20,2) | NO | — | — |
| `value_date` | DATE | NO | — | Settlement leg specific |
| `settlement_bic` | CHAR(11) | YES | — | Nostro BIC (8 ou 11) |

## Enums

```sql
CREATE TYPE trade_type_enum AS ENUM ('SPOT','FORWARD','SWAP','NDF');
CREATE TYPE trade_status_enum AS ENUM ('NEW','MATCHED','CONFIRMED','SETTLEMENT_PENDING','SETTLED','CANCELLED','REJECTED','DISPUTED','AMENDED','NOVATED');
CREATE TYPE external_route_enum AS ENUM ('CLS','CFETS','SWIFT_MX','MT300','BACEN_TX70','INTERNAL');
CREATE TYPE fixing_source_enum AS ENUM ('PTAX','WMR','ECB','BFIX','BLOOMBERG');
```

## Indices secundarios

```sql
CREATE INDEX idx_fx_trades_tenant_status ON fx_trades(tenant_id, status, trade_date DESC);
CREATE INDEX idx_fx_trades_value_date ON fx_trades(value_date) WHERE status IN ('CONFIRMED','SETTLEMENT_PENDING');
CREATE UNIQUE INDEX idx_fx_trades_client_order ON fx_trades(tenant_id, client_order_id) WHERE client_order_id IS NOT NULL;
CREATE INDEX idx_fx_trades_correlation ON fx_trades(correlation_id) WHERE correlation_id IS NOT NULL;
```

## Constraints CHECK

```sql
ALTER TABLE fx_trades ADD CONSTRAINT chk_rate_positive CHECK (rate > 0);
ALTER TABLE fx_trades ADD CONSTRAINT chk_amounts_positive CHECK (base_amount > 0 AND quote_amount > 0);
ALTER TABLE fx_trades ADD CONSTRAINT chk_ndf_requires_fixing CHECK (trade_type != 'NDF' OR (fixing_date IS NOT NULL AND fixing_source IS NOT NULL));
ALTER TABLE fx_trades ADD CONSTRAINT chk_dates_ordered CHECK (value_date >= trade_date);
```

## Tenant scoping

Tabela tenant-scoped — `tenant_id` obrigatorio, todas as queries filtradas por tenant.

## Retencao

- Active forever em CockroachDB (compliance + audit).
- Backup mensal em S3 com retention 10 anos.
- Cold storage apos 2 anos sem update.

## Cross-references

- BC dependent: refdata (CurrencyPair, Counterparty), tenant
- BC dependents: cls_settlement, cfets_capture, cfets_confirmation, settlement, amendment, position, compliance-bacen
- Related ontology: `core/trade.ttl` (FXTrade, TradeLeg)
- Related flows: RFLW.024.001.01 (book), RFLW.024.001.02 (match), RFLW.024.001.03 (confirm)
- Related business rules: RN_FX_001..006, RN_FX_012, RN_FX_016
```

### 13.4 Cross-BC ERDs — exemplo `erd-fx-trade-lifecycle.md`

```mermaid
erDiagram
    %% Quote → Trade → CLS path
    FXQuoteRequest ||--o| FXTrade : "converte-se em"
    FXTrade ||--o{ FXAmendment : "pode ter"
    FXTrade ||--o| CLSSubmission : "se CLS-eligible"
    CLSSubmission ||--o{ CLSStatusUpdate : "recebe updates"
    CLSSubmission }o--|| NettingCutOff : "respeita ciclo"
    CLSStatusUpdate }o--|| PayInSchedule : "vincula a ciclo"
    PayInSchedule ||--o{ PayInCall : "gera calls"
    PayInCall ||--|| PayInEvent : "responde com"
    PayInEvent ||--|| PayInACK : "envia camt.063"
    NetReport ||--o{ NetPositionPerCCY : "agrega"
    NetReport }o--|| PayInSchedule : "fecha ciclo de"

    %% CFETS path
    FXTrade ||--o| CFETSTradeCapture : "se CFETS"
    CFETSTradeCapture ||--|| CFETSConfirmationRequest : "request confirma"
    CFETSConfirmationRequest ||--o{ CFETSStatusAdvice : "recebe advice"

    %% Non-CLS path
    FXTrade ||--o| FXSettlement : "se non-CLS"
    FXSettlement ||--o{ SettlementLeg : "tem pernas"
    SettlementLeg }o--|| NostroBank : "executa em"

    %% Position + Ledger
    FXTrade ||--o{ Position : "atualiza"
    Position ||--o{ MTMSnapshot : "EOD MTM"
    Position ||--o{ RealisedPnL : "settle gera"

    %% Compliance
    FXTrade ||--|| DECDeclaration : "registra DEC"
    FXTrade ||--o| IOFEntry : "calcula IOF"
    FXTrade }o--o| IEDRecord : "se IED"
    FXTrade }o--o| CreditoRecord : "se credito ext"
    FXTrade }o--o| COSReport : "se PLD/FT hit"
```

### 13.5 Tabelas Common (`common/erd-outbox-pattern.md`, etc)

| Tabela | Proposito | Comum a |
|--------|-----------|---------|
| `outbox` | Transactional outbox para Kafka (at-least-once) | TODOS os BCs (escrevem); 1 consumer poller |
| `idempotency_keys` | Dedup de operacoes (HTTP/gRPC) | API surface (cmd handlers) |
| `event_delivery_status` | Track delivery status por event id (Kafka offset) | Outbox consumer |
| `audit_log` | Append-only com Merkle hash chain (tamper-evident) | Compliance + sensitive ops |
| `tenants` | Multi-tenant root | Toda tabela tenant-scoped FK aqui |
| `organizations` | Organizacao dentro de tenant (multi-org) | Sub-scoping opcional |
| `dlq_events` | Dead-letter queue para events que falharam N retries | Kafka consumers |

### 13.6 Matrices (`matrices/`)

**`fk-matrix.md`:** Para cada FK do plano:

| Source Table | Source Column | Target Table | Target Column | ON DELETE | Razao |
|--------------|---------------|--------------|---------------|-----------|-------|
| `fx_trade_legs` | `trade_id` | `fx_trades` | `id` | CASCADE | Filho nao existe sem pai |
| `fx_trades` | `currency_pair_id` | `currency_pairs` | `id` | RESTRICT | RefData nao pode sumir |
| `fx_trades` | `counterparty_id` | `counterparties` | `id` | RESTRICT | Idem |
| `fx_trades` | `tenant_id` | `tenants` | `id` | RESTRICT | Tenant nao pode sumir |
| `cls_submissions` | `trade_id` | `fx_trades` | `id` | RESTRICT | Trade fica mas CLS pode terminar |
| `payin_events` | `call_id` | `payin_calls` | `id` | CASCADE | Filho do call |
| `compliance.dec_declarations` | `trade_id` | `fx_trades` | `id` | RESTRICT | Compliance nao pode perder pegada |
| ... | ... | ... | ... | ... | ... |

**`cardinality-matrix.md`:** Para cada par de entidades:

| Entity A | Entity B | Cardinality | Direction | Nota |
|----------|----------|-------------|-----------|------|
| FXTrade | TradeLeg | 1:N (1-2) | A owns B | Spot tem 1, Swap tem 2 |
| FXTrade | CLSSubmission | 1:0..1 | A may have B | Apenas se CLS-eligible |
| PayInSchedule | PayInCall | 1:N (1-18) | A owns B | Ate 18 calls por ciclo (1 per CCY) |
| ... | ... | ... | ... | ... |

**`ownership-matrix.md`:** **Regra arquitetural:** 1 BC = N tabelas; **jamais 2 BCs escrevem na mesma tabela**.

| Tabela | BC Owner | Pode ler |
|--------|----------|----------|
| `fx_trades` | trade | TODOS via repo (read-only) |
| `cls_submissions` | cls_settlement | trade + position + compliance |
| `payin_events` | payin | netreport |
| `currency_pairs` | refdata | TODOS |
| `dec_declarations` | compliance-bacen | auditor |
| ... | ... | ... |

**`tenant-scoping-matrix.md`:** Toda tabela com `tenant_id` exceto refdata global:

| Tabela | Tenant-scoped | Razao |
|--------|---------------|-------|
| `fx_trades` | SIM | Per-tenant business |
| `cls_submissions` | SIM | Idem |
| `currency_pairs` | NAO (global) | Refdata compartilhado |
| `calendars` | NAO (global) | Holidays sao globais por CCY |
| `counterparties` | NAO (global) | Lista compartilhada |
| `ssi` | NAO (global) | SSI per counterparty/CCY, compartilhado |
| `dec_declarations` | SIM | Compliance per-tenant |
| ... | ... | ... |

**`retention-matrix.md`:** Politicas de retencao por tabela:

| Tabela | Politica | Justificativa |
|--------|----------|---------------|
| `fx_trades`, `fx_trade_legs` | Active forever + cold storage apos 2y | Compliance + audit |
| `cls_submissions`, `cls_status_updates` | Active forever | CLS regulatory |
| `payin_*` | 5 anos | Trail de PayIn |
| `dec_declarations` | 10 anos | Lei 14.286 |
| `ied_records`, `credito_records`, `cbe_declarations` | 10 anos | Res 278/279 |
| `cos_reports` | 5 anos | Circ 3.978 |
| `audit_log` | 10 anos | Compliance |
| `outbox` | 7 dias apos delivered | Operacional |
| `idempotency_keys` | 24 horas | TTL |
| `nop_snapshots`, `var_snapshots` | 2 anos | Risk management |
| ... | ... | ... |
