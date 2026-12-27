# Espelho do plano de unificação (ponteiro EXTERNO)
<!-- base-lint: espelho -->

**Code:** `ledgeros:RPLN.050.001.01` (fonte única; este arquivo não o redefine)
**Status:** EXTERNO
**Fonte:** `ledgeros@ab6c8055a582` (origin/develop)
**Módulo:** `exchangeos`
**Gerado por:** `allenty:tools/unif-espelho/gera_espelho.py` (Allenty 16415). Não edite à mão; gere de novo.

## Sessão dona

| Módulo | Sessão | Onda ledgeros:MS-081 | Onda de plataforma (ledgeros:MS-094 F7) |
|---|---|---|---|
| exchangeos | ExchangueOS | 3 | 3 |

## Linha do módulo na matriz de unificação

| Coluna | Estado | Nota da medição |
|---|---|---|
| ledgeros:MS-077 | ⬜ | 6 catálogos FX-* (200–210) sem triagem |
| ledgeros:MS-078 | ⬜ | 0/1 glossário com «fonte: RDIC» |
| ledgeros:MS-079 | 🟡 | modules ok; gate no CI; drift rc 1 (1 arquivo novo + EMISSOR? xfxt.001); sync 9; events E3 xfxt.001; 3.7 ausente |
| ledgeros:MS-081 | ⬜ | E0 e E1 não se aplicam (franz-go); E2 sem CE nem Avro; E2.5 fora do PTN-024 |
| ledgeros:MS-082 | 🟡 | govulncheck e trivy no CI; OAUTHBEARER 0; FROM sem digest (0/8); sem semgrep nem 5.2 |
| ledgeros:MS-084 | 🟡 | 3.4: `revenu.yaml` e canvas (`cambio`); 3.7: glossário por contexto com RDIC; 3.3: 0 .go em `shared/domain`; 1.2 não medido |
| ledgeros:MS-085 | ⬜ | não migrado; sem dv prova |
| ledgeros:MS-087 | ⬜ | X09 sem confirmação |
| ledgeros:MS-102 | 🟡 | plans-lint rc=1, 127 achados (G4 30, G6 97) |
| PIN | ⬜ | CI sem pin-guard |
| RONT na ontologia | ⬜ |  |
| RFLW no plano | 🟡 | 8 RFLW, todos DRAFT; 8/8 no plano; dono e chamadores a ler |
| gRPC | ⬜ | a medir; `proto/exchangeos` sem `buf.yaml` na raiz (ls); provas a medir |

Ref medida: `origin/develop` @ `7c5dc3eec26f` (ledgeros:MS-084 e ledgeros:MS-102, v3.823.378); origin/develop @ 8a604d0c5

## RMLS locais que citam o plano

- `RMLS.024.024.01`: `.base/plans/milestones/backlog/MS-024s-linhas-par-harmonia.md`
- `RMLS.024.025.01`: `.base/plans/milestones/backlog/MS-024t-remessa-e-nao-residente.md`
- `RMLS.024.026.01`: `.base/plans/milestones/backlog/MS-024u-trade-finance.md`
- `sem RMLS no cabeçalho`: `.base/plans/milestones/registro/ms-078-rc18/2026-11-23-7-5-inventario-bcb-a32a.md`

Estados: ✅ medido e conforme; ☑️ provado sem N2; 🔄 só em ramo local; 🟡 parcial; ⬜ ausente; ⛔ não se aplica.
