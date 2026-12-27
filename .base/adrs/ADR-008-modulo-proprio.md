# ADR-008: O `exchangeos` é um módulo próprio, não embutido no `paymentos` nem no `ledgeros`

**Code:** `RADR.024.008.01` · alias `ADR-008`
**Status:** PROPOSED — a decisão já está no código (medido em 2026-12-19 BRT); documento escrito em 2026-12-19, aguarda o aceite do dono
**Fundamento:** `RONT.024.001.01` (ontologia própria do módulo, com namespace `https://ontology.revenu.api.br/exchangeos/`)
**Honra:** —

| | |
|---|---|
| **Data** | 2026-10-22 (registro no índice) |
| **Contexto** | item «ADR-011 *ExchangeOS Architecture* (standalone…)» do `00-governance/index.md` antigo, separado da parte de razão (ADR-007); `CLAUDE.md` («Standalone FX Module»); `baremetal/.base/plans/CONVENTIONS.md` § 3.3.5 |
| **Supersede** | Nada |
| **Relacionados** | `ADR-007` (`RADR.024.007.01`) · § 3.3.3 da CONVENTIONS (câmbio de mesa no `treasuryos`, câmbio de cliente aqui) |

## Contexto

O câmbio podia viver como função de pagamentos (`paymentos`), como extensão do razão (`ledgeros`) ou como módulo próprio. Ele tem ciclo próprio:

- cotação;
- *trade*;
- liquidação CLS e CFETS;
- regulação BACEN de câmbio;
- risco de posição em moeda.

Medido em 2026-12-19:

- **Repositório próprio:** `revenutech/exchangueos` (remoto `origin`), com `go.mod` próprio (`module github.com/revenutech/exchangeos`).
- **Artefatos de entrega próprios:** imagens próprias (`docker/api`, `docker/worker`, `docker/migrator`) e chart próprio (`deploy/helm/exchangeos/`).
- **Domínio próprio:** domínio `024` e faixa `220`–`249` no registro único (`baremetal/.base/plans/CONVENTIONS.md` § 3.3.5, decisão do dono de 2026-10-22).
- **Contextos e ontologia:** 14 bounded contexts em `modules/` e ontologia do módulo em `.base/ontology/` (`RONT.024.001.01` a `.010.01`).

## Decisão

1. O exchangeos é um módulo da plataforma com repositório, binários, banco, chart e catálogos próprios.
2. A fronteira de câmbio fica assim:
   - **câmbio de cliente:** do exchangeos;
   - **câmbio de mesa:** do `treasuryos` (`283`);
   - **contabilidade:** do `ledgeros` (`RADR.024.007.01`, ADR-007);
   - **trilho de pagamento:** do `paymentos`.
3. Os módulos se falam por contrato: gRPC, eventos do catálogo e CDC. Ninguém reescreve o que é do outro.

## Consequências

**Positivas:**

- O ciclo de vida e a regulação do câmbio evoluem sem acoplar o `paymentos` nem o `ledgeros`.
- Domínio de códigos próprio.

**Negativas / trade-offs:**

- Mais um serviço para operar.
- As integrações com o `ledgeros`, o `paymentos` e o `treasuryos` viram contratos a manter.

## Alternativas

| Alternativa | Por que ficou de fora |
|---|---|
| Câmbio embutido no `paymentos` | mistura trilho de pagamento com ciclo de *trade* e regulação de câmbio |
| Câmbio embutido no `ledgeros` | mistura a autoridade contábil com execução de mercado |
