# ADR-005: Os gates locais rodam pelo Lefthook, em camadas, e `--no-verify` é bloqueado pelo *wrapper*

**Code:** `RADR.024.005.01` · alias `ADR-005`
**Status:** PROPOSED — a decisão já está no código, com a camada do pre-push mudada depois do registro (medido em 2026-12-19 BRT); documento escrito em 2026-12-19, aguarda o aceite do dono
**Fundamento:** a fundamentar (sem termo de ontologia aplicável; decisão de ferramenta)
**Honra:** `FND-035.C01`

| | |
|---|---|
| **Data** | 2026-10-22 (registro no índice) |
| **Contexto** | `CLAUDE.md` § «Pre-Commit» · `lefthook.yml` · `scripts/git-hooks-wrapper.sh` |
| **Supersede** | Nada |
| **Relacionados** | exchangeos MS-024i 1.29 e 1.35 · `.ci-local-modo` · Allenty 2397 (só N1 unitária até o plano do módulo fechar) |

## Contexto

O módulo precisa barrar segredo, formatação errada e mensagem de commit fora do padrão antes de qualquer push, sem depender do GitHub Actions.

Medido em 2026-12-19:

- **`lefthook.yml:2-8`:** declara três camadas e o bloqueio do bypass.
- **pre-commit (`lefthook.yml:16-40`):** roda, em paralelo, `gofmt`, `gitleaks protect --staged` (`:25-27`), `buf lint` e `yamllint`.
- **pre-push (`lefthook.yml:47-57`):** roda só o `scripts/ci-local/run.sh`.
  - Decisão do dono de 2026-11-18, exchangeos MS-024i 1.29.
  - O `.ci-local-modo` diz `unitario`, então hoje roda só a N1 unitária (Allenty 2397).
  - A meta de «< 3 min» que o `CLAUDE.md` registra não se aplica mais a essa camada.
- **pre-merge:** aparece só como comentário (`lefthook.yml:5`, «runs via CI only»). Nenhum hook local o executa.
- **commit-msg (`lefthook.yml:60`):** impõe os Conventional Commits.
- **`scripts/git-hooks-wrapper.sh`:** recusa `--no-verify` e `-n`. Aceita bypass só com `EMERGENCY_BYPASS=true` e `GIT_BYPASS_REASON`, e grava em `.git/audit-bypass.log`.
  - Nenhum script do repositório instala o *wrapper* como `git`. Ele só vale para quem o chama.
  - Só documentos o citam (`.base/docs/security/audit-interview-prep.md:74`).

## Decisão

1. Os hooks do repositório vêm do Lefthook (`lefthook.yml`), em três camadas:
   - **pre-commit:** rápido;
   - **pre-push:** o CI local do commit exato;
   - **pre-merge:** no CI.
2. O pre-commit sempre roda `gitleaks`.
3. `--no-verify` não é caminho normal. O bypass de emergência exige motivo e deixa rastro.

## Consequências

**Positivas:**

- Segredo e formato errado param na máquina de quem escreve.
- O pre-push prova o commit exato que sobe.

**Negativas / trade-offs:**

- O bloqueio do `--no-verify` depende de o *wrapper* estar no caminho do `git`, o que não é imposto.
- O pre-push depende da fila do gate local, e o tempo dele varia com a carga da máquina.

## Alternativas

| Alternativa | Por que ficou de fora |
|---|---|
| `pre-commit` (framework Python) | o `instalar.sh` do baremetal o instala por cima do Lefthook; o dono escolheu manter o Lefthook (ver o `reference` de 2026-11-19 no exchangeos MS-024i) |
| Gates só no GitHub Actions | custo e espera; a plataforma passou os workflows dos módulos para o baremetal (O194) |
