# ADR-003: `decimal.Decimal` (shopspring) para *money* e *rate*; `float64` proibido

**Code:** `RADR.024.003.01` · alias `ADR-003`
**Status:** PROPOSED — migrado de `legacy/0005` (MADR, «Accepted» pela equipe em 2026-05-24, sem decisão do dono registrada); aguarda o aceite do dono
**Fundamento:** `RONT.024.010.01` (`exos:FXTrade`) · `RONT.024.008.01` (`exos:SpotRate`)
**Honra:** `FND-003.C01`, `FND-020.C05`

| | |
|---|---|
| **Data** | 2026-05-24 (legacy); migrado em 2026-12-19 |
| **Contexto** | `legacy/0005-decimal-only-money.md` (MADR) |
| **Supersede** | Nada |
| **Relacionados** | RN_FX_026 · `.golangci.yml` (`forbidigo`) · `modules/trade/domain/fxtrade.go` · `.github/workflows/benchmarks.yml` · `pkg/pricing/` |

## Contexto

O câmbio faz aritmética com dinheiro e taxas, com precisão de nível regulatório (relatórios ao BACEN, cálculo de IOF e valores líquidos do CLS). Ponto flutuante IEEE-754 perde precisão em silêncio (`0.1 + 0.2 ≠ 0.3`). Mesmo o `float64` não tem precisão para valores acima de 2^53 centavos.

## Decisão

**`decimal.Decimal`, de `github.com/shopspring/decimal`, é o único tipo aceito para valores de dinheiro ou de taxa em todo o código.**

A regra é imposta em três camadas:

1. **Lint:** regra `forbidigo` no `.golangci.yml`:
   ```yaml
   forbidigo:
     forbid:
       - pattern: '^float64\s+'
         msg: "NEVER float64 for money/rate — use shopspring/decimal.Decimal"
   ```
2. **Armazenamento:** todo `migrations/*.sql` usa `DECIMAL(36,18)` nas colunas de dinheiro e de taxa.
3. **Revisão:** a RN_FX_026 citada explicitamente na validação de `modules/trade/domain/fxtrade.go`.

O arredondamento de exibição (4 casas nos pares principais, 2 no JPY) acontece na borda, por `decimal.RoundBank(n)`: arredondamento bancário (half-even), para evitar viés.

## Consequências

**Positivas:**

- **Zero perda de precisão** na aritmética de dinheiro.
- **Trilha de auditoria de nível regulatório:** todo cálculo de BACEN e de IOF é reprodutível com exatidão.
- **Serialização decimal** no proto por campos `Amount` em string, que preservam a precisão no fio.
- **O lint `forbidigo` pega violações** na hora do PR, não em produção.

**Negativas / trade-offs:**

- **Cerca de 3× mais lento** que a aritmética com `float64`; medido em menos de 5 µs por forward CIP (aceitável para o nosso volume).
- **Mais verboso:** `decimal.NewFromInt(1_000_000)` em vez de `1000000.0`.
- **O setup dos testes** usa helpers `decimal.RequireFromString`; pequeno custo de ergonomia.

**Mitigações:**

- O motor de pricing tem benchmark acompanhado por `.github/workflows/benchmarks.yml`.
- A ergonomia dos testes melhora com um helper `dec(s string)` local ao pacote, nos arquivos de teste.

## Alternativas

| Alternativa | Por que foi rejeitada |
|---|---|
| Centavos em `int64` | funciona para USD, mas quebra no JPY (0 casas) e no BHD (3 casas); também perde precisão na aritmética de taxas |
| `big.Float` | precisão arbitrária, mas sem arredondamento bancário nativo; a comunidade usa o shopspring |
| Tipo `Money` próprio | reinventar a roda; o shopspring é testado em produção e mantido |
