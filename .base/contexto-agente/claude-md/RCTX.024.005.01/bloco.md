# RCTX.024.005.01 — Architecture-as-Code Standards (`claude-md`)

**Code:** `RCTX.024.005.01` · subtipo `claude-md`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `CLAUDE.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:CLAUDE.md` em `b5f7e8e8e9d5`.

## O que o arquivo diz

```markdown
## Architecture-as-Code Standards

| Layer | Source of Truth |
|-------|----------------|
| Decisions (ADR) | `.base/adrs/ADR-NNN-<slug>.md` (`RADR.024\|221..229.FFF.VV`; template `_template.md`) |
| Domain rules | `.base/rules/<area>.md` (`RRUL`, alias `RN_<AREA>_NNN`; 11 declared); the code cites the alias in `modules/<bc>/domain/specifications/` |
| Ontology | `.base/ontology/exchangeos.owl` + `.base/ontology/<bc>.ttl` (`RONT.024.001..010.01`) |
| ERDs | `.base/erds/erd-<bc>-domain.md` (todo ERD mora em `.base/erds/`; índice em `index.md`) |
| Flows | `.base/flows/<subdomain>/RFLW.DDD.FFF.VV.md` (Mermaid; `**Code:**` under the title) |
| Patterns | `.base/patterns/index.md` (`RPTN`): platform patterns applied + triage of the old `FX-*` catalogue (removed 2026-12-19) |
| API contracts | `proto/exchangeos/v1/*.proto` |
| Migrations | `migrations/000NNN_*.up.sql` + `*.down.sql` |
| Plans | `.base/plans/` (milestones in `milestones/{backlog,active,delivered,cancelled}/`, shape of `baremetal/.base/plans/CONVENTIONS.md` § 6) |
```
