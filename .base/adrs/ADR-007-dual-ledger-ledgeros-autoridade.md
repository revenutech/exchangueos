# ADR-007: Razão duplo — o `ledgeros` é a autoridade contábil; Temenos é alvo de produção e *stub* fora dela

**Code:** `RADR.024.007.01` · alias `ADR-007`
**Status:** PROPOSED — a decisão NÃO está no código (medido em 2026-12-19 BRT): não há `LedgerGateway`, adaptador Temenos nem `LEDGER_MODE`; documento escrito em 2026-12-19, aguarda o aceite do dono
**Fundamento:** `RONT.024.006.01` (`exos:Position`) · `RONT.024.010.01` (`exos:FXTrade`) · `ADR-008` (`RADR.024.008.01`)
**Honra:** —

| | |
|---|---|
| **Data** | 2026-10-22 (registro no índice) |
| **Contexto** | itens «ADR-011 *ExchangeOS Architecture*» e «ADR-014 *Dual-Ledger Strategy*» do `00-governance/index.md` antigo (ver `index.md` § «Decisões em doc que não viraram ADR»); `_archive/allenty-v3.11.7-monolithic-plan.md:369` e `:582` |
| **Supersede** | Nada |
| **Relacionados** | `ADR-009` (`RADR.024.009.01`, que já trata o `ledgeros` como autoridade contábil) · exchangeos MS-024q (linha-par da MS-M com a LedgerOS) |

## Contexto

O câmbio gera lançamentos em mais de uma moeda e em mais de uma perna. A contabilidade da plataforma é do `ledgeros`. O plano monolítico previa um `LedgerGateway` com três adaptadores:

- **interno:** LedgerOS por gRPC;
- **produção:** Temenos T24 por REST;
- **testes:** *stub*.

Esse desenho está no `_archive/allenty-v3.11.7-monolithic-plan.md`, linhas 369, 582 e 1856.

Medido em 2026-12-19:

- Nenhum `.go` do repositório contém `LedgerGateway`, `Temenos` ou `LEDGER_MODE`.
- `modules/position/infrastructure/` tem só `memory/` e `postgres/`.
- A exchangeos MS-023e, entregue, lista os adaptadores `GRPCPostingAdapter`, `TemenosFXAdapter` e `StubAdapter` (`milestones/delivered/MS-023e-risk-position-ledger.md:50`), mas eles não existem no código.
- Temenos só aparece no índice, no plano arquivado e no `CHANGELOG.md:1459` dos planos. Não há contrato, credencial nem decisão do dono sobre Temenos.
- A ADR-009 trata o `ledgeros` como autoridade contábil do câmbio de varejo.

## Decisão

1. O `ledgeros` é a autoridade contábil do exchangeos. O exchangeos guarda posição e estado do *trade*, e o lançamento contábil é do `ledgeros`.
2. O acesso ao razão passa por uma porta do domínio (`LedgerGateway`), com adaptador do `ledgeros` e *stub* para teste.
3. O Temenos como alvo de produção fica registrado como intenção, **sem evidência**. Só entra com decisão do dono e contrato. Até lá, não há adaptador Temenos.

## Consequências

**Positivas:**

- Uma única autoridade contábil, sem razão paralelo no módulo.

**Negativas / trade-offs:**

- A porta e os adaptadores ainda precisam ser escritos. Hoje nenhum lançamento sai do exchangeos.
- A exchangeos MS-023e consta como entregue com adaptadores que não existem. Isso fica para registro, porque `delivered/` não se reescreve.

## Alternativas

| Alternativa | Por que ficou de fora |
|---|---|
| Razão próprio dentro do exchangeos | duplicaria a autoridade contábil do `ledgeros` |
| Temenos como único razão | sem contrato nem decisão registrada; não registrada na época como alternativa medida |
