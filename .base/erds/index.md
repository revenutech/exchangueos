# ERDs do ExchangeOS

Todo ERD do exchangeos mora nesta pasta, e nenhum fica fora dela (decisões do arquiteto, Allenty 17699, 17700 e 17703). O DDL vive só em [`migrations/`](../../migrations/).

| ERD | O que mostra |
|---|---|
| [erd-trade-domain.md](erd-trade-domain.md) | tenants, contrapartes, trades, emendas, atores e auditoria |
| [erd-quote-domain.md](erd-quote-domain.md) | RFQ, cotações e streams |
| [erd-settlement-domain.md](erd-settlement-domain.md) | ciclos CLS, PayIn e NetReport |
| [erd-risk-position-domain.md](erd-risk-position-domain.md) | limites de risco e posições |
| [erd-compliance-admin-domain.md](erd-compliance-admin-domain.md) | classificação, IOF, relatórios ao BCB, triagem, eventos de sistema e EOD |

Estes ERDs são escritos à mão. Quem muda uma tabela em `migrations/` atualiza o ERD dela no mesmo commit. O ERD físico gerado das migrações e o teste que o confere ainda não existem: são o que falta da `RTSK.024.2418.01` (MS-024s 1.16).

## Tabelas

Medido em 2026-12-22: 38 tabelas nas migrações, 21 com ERD e 17 sem. O número é o da migração que cria a tabela.

| Tabela | Migração | ERD |
|---|---|---|
| `tenants` | 000001 | [erd-trade-domain.md](erd-trade-domain.md) |
| `actors` | 000001 | [erd-trade-domain.md](erd-trade-domain.md) |
| `audit_events` | 000001 | [erd-trade-domain.md](erd-trade-domain.md) |
| `schema_migrations` | 000001 | sem ERD |
| `counterparties` | 000002 | [erd-trade-domain.md](erd-trade-domain.md) |
| `fx_trades` | 000002 | [erd-trade-domain.md](erd-trade-domain.md) |
| `trade_amendments` | 000002 | [erd-trade-domain.md](erd-trade-domain.md) |
| `rfqs` | 000003 | [erd-quote-domain.md](erd-quote-domain.md) |
| `quotes` | 000003 | [erd-quote-domain.md](erd-quote-domain.md) |
| `quote_streams` | 000003 | [erd-quote-domain.md](erd-quote-domain.md) |
| `currency_pairs` | 000004 | sem ERD |
| `netting_cutoffs` | 000004 | sem ERD |
| `currencies` | 000005 | sem ERD |
| `calendars` | 000005 | sem ERD |
| `calendar_holidays` | 000005 | sem ERD |
| `bic_records` | 000005 | sem ERD |
| `ssis` | 000005 | sem ERD |
| `cls_cycles` | 000006 | [erd-settlement-domain.md](erd-settlement-domain.md) |
| `cls_cycle_trades` | 000006 | [erd-settlement-domain.md](erd-settlement-domain.md) |
| `payin_instructions` | 000006 | [erd-settlement-domain.md](erd-settlement-domain.md) |
| `net_reports` | 000006 | [erd-settlement-domain.md](erd-settlement-domain.md) |
| `risk_limits` | 000007 | [erd-risk-position-domain.md](erd-risk-position-domain.md) |
| `positions` | 000007 | [erd-risk-position-domain.md](erd-risk-position-domain.md) |
| `classifications` | 000008 | [erd-compliance-admin-domain.md](erd-compliance-admin-domain.md) |
| `iof_computations` | 000008 | [erd-compliance-admin-domain.md](erd-compliance-admin-domain.md) |
| `bacen_reports` | 000008 | [erd-compliance-admin-domain.md](erd-compliance-admin-domain.md) |
| `screening_results` | 000008 | [erd-compliance-admin-domain.md](erd-compliance-admin-domain.md) |
| `system_events` | 000008 | [erd-compliance-admin-domain.md](erd-compliance-admin-domain.md) |
| `eod_jobs` | 000008 | [erd-compliance-admin-domain.md](erd-compliance-admin-domain.md) |
| `outbox_events` | 000009 | sem ERD |
| `outbox_dispatched_archive` | 000009 | sem ERD |
| `archive_policy` | 000010 | sem ERD |
| `archive_manifest` | 000010 | sem ERD |
| `cos_cases` | 000011 | sem ERD |
| `cos_case_transitions` | 000011 | sem ERD |
| `cfets_captures` | 000012 | sem ERD |
| `cfets_confirmations` | 000012 | sem ERD |
| `dpop_replay` | 000015 | sem ERD |

## Referência: histórico, não descreve o banco

| Documento | O que é |
|---|---|
| [allenty-v3.11.7-erds-suite.md](referencia/allenty-v3.11.7-erds-suite.md) | modelo de ERD, exemplo do trade, ciclo de vida do trade e matrizes do plano monolítico v3.11.7 |
