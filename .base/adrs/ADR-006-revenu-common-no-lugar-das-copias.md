# ADR-006: Identificadores de mensagem e eventos canônicos vêm do `revenu-common`, não de cópias locais

**Code:** `RADR.024.006.01` · alias `ADR-006`
**Status:** PROPOSED — a decisão está só em parte no código (medido em 2026-12-19 BRT); documento escrito em 2026-12-19, aguarda o aceite do dono
**Fundamento:** `RONT.024.001.01` (ontologia do módulo, raiz dos termos dos eventos de domínio)
**Honra:** —

| | |
|---|---|
| **Data** | 2026-10-22 (registro no índice) |
| **Contexto** | `.claude/rules/identificadores-de-mensagem.md` (incidente ledgeros `RMLS.060.055.01` (MS-057) § 13: 52 constantes de evento copiadas entre módulos sem referência ao catálogo) · `go.mod` |
| **Supersede** | Nada |
| **Relacionados** | ADR-060 e ADR-061 do `ledgeros` (`ledgeros/.base/plans/00-governance/decision-records/`) · `ADR-002` (`RADR.024.002.01`) · catálogo `ledgeros/.base/aasc/iso20022/` |

## Contexto

Um fato de negócio tem uma definição no catálogo da plataforma (`RN_MSG_004`). Quando cada módulo copia as constantes, os gates de cada módulo ficam verdes e o consumidor não recebe nada: é o incidente ledgeros `RMLS.060.055.01` (MS-057) § 13, descrito na regra de identificadores.

Medido em 2026-12-19:

- `go.mod:12` usa `github.com/revenutech/revenu-common v0.76.0`.
- Pacotes do `revenu-common` importados: `authn`, `dict`, `envelope/legado` e `iso20022`.
- Só `pkg/sanctions` resolve identificador pelo catálogo. Ele usa `iso20022.Default.MustID("xkyc.027.001.01")` (`pkg/sanctions/announce.go:38`), e o `cmd/sanctions-refresher` carimba o `msg_def_idr` pelo `envelope/legado` (`announce.go:65`).
- Os eventos de domínio dos módulos são literais locais. Exemplos:
  - `modules/cfets_capture/domain/events.go:22`: `"cfets_capture.drafted.v1"`;
  - também `events.go` em `trade`, `quote`, `cls_settlement`, `payin` e `cfets_confirmation`.
- Nenhum desses eventos passa pelo `MustID` nem por definição no catálogo.

## Decisão

1. O identificador de mensagem e o envelope vêm do `revenu-common` (`iso20022`, `envelope`). O `MustID` derruba o processo no init se o identificador não estiver no catálogo.
2. Evento que sai do módulo é declarado no catálogo da plataforma, com `--events`, e não como constante local copiada de outro módulo.
3. As constantes locais que hoje existem migram para o catálogo quando o evento passar a ser publicado fora do módulo. Até lá, ficam como dívida declarada.

## Consequências

**Positivas:**

- Um fato, uma definição.
- O processo que emitiria mensagem fora do catálogo não sobe.

**Negativas / trade-offs:**

- O módulo passa a depender da versão do `revenu-common`, e cada subida dele é uma mudança de `go.mod`, com prova ampliada.
- Até a migração, os eventos de domínio locais ficam fora do cruzamento do `msgrepo events`.

## Alternativas

| Alternativa | Por que ficou de fora |
|---|---|
| Manter cópias locais das constantes | é o defeito do ledgeros `RMLS.060.055.01` (MS-057) § 13: duas cópias divergem sem nada acusar |
| Gerar as constantes por módulo a partir do catálogo (`go generate`) | não registrada na época |
