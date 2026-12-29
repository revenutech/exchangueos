# RCTX.024.004.01 — Regras críticas (não negociáveis) (`claude-md`)

**Code:** `RCTX.024.004.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `CLAUDE.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:CLAUDE.md` em `b5f7e8e8e9d5`.

## O que o arquivo diz

```markdown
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
```
