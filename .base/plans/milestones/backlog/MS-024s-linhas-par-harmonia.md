# MS-024s — Linhas-par da Harmonia da plataforma

**Code:** `RMLS.024.024.01` — M alocado pelo exchangeos, dono do domínio 024 (§ 3.3.5 da CONVENTIONS); 24 conferido livre em todos os ramos do exchangeos em 2026-11-29; 1ª tarefa `RTSK.024.2401.01`. Registro na Database [272bc5].
**Status:** BACKLOG
**Repo:** exchangeos · **Workstreams:** 08-security, 03-ontology
**Depende de:** Anexo X do `ledgeros:RPLN.050.001.01` (tarefas-modelo) · **Abre:** —
**Owner:** Platform + Security
**Origem:** quadro de partida do Anexo X do RPLN.050 («Harmonia da plataforma», aberto pela LedgerOS, Allenty 5129), § 6 «exchangeos» e § 5 (tarefas-modelo). Decisão do dono nesta sessão em 2026-11-29 (Allenty seq 5144): «Abrir a MS de linhas-par», só plano, sem código nem push.

## Por quê

Cada MS do Anexo X tem uma tarefa-modelo que cada módulo cumpre com a sua linha. Medido nesta sessão em 2026-11-29, só com leitura, na develop `a435e8c`:

- `deploy/helm/exchangeos/templates/deployment-api.yaml:23,52` tem `runAsNonRoot`, mas não tem `seccompProfile` nem `hostUsers`;
- o HTTP não limita o tamanho do corpo; os únicos tetos são o do refresher de listas (`cmd/sanctions-refresher/main.go:67`) e o do lote do produtor Kafka;
- não existe limitador de taxa no módulo;
- o log usa `zap` sem redator comum; só a admin API filtra o erro do driver (`a47fcf4`);
- `pkg/outbox/kafka/publisher.go` cria o cliente sem TLS e sem SASL;
- a `archive_policy` (exchangeos MS-024b, `f31594b`, migração 000010) já tem `outbox_events` com retenção de 7 anos e a coluna `legal_hold`, mas nenhum teste prova a recusa da purga sob trava;
- nenhuma migração tem `GRANT` ou `CREATE ROLE`: o runtime e o migrator usam o mesmo papel;
- nenhum DTO de entrada nem coluna das migrações tem campo `*_by`.

A linha-par CT 2.4 (gRPC com interceptor e credencial) não entra aqui: é a exchangeos MS-024r 1.2 (`RTSK.024.2302.01`). As linhas-par Y e M também já existem (exchangeos MS-024d 1.20; exchangeos MS-024q 1.5 e exchangeos MS-024p 2.5).

## Fase 1 — Implementação

- **1.1** `RTSK.024.2401.01` ✏️ `seccompProfile: RuntimeDefault` no pod e no contêiner (Anexo X, CI 1.5). *Aceite:* o `helm template` de staging mostra o campo em 100 % dos Deployments e CronJobs do chart; teste do chart. *Entrega:* chart + teste. *Escopo:* `deploy/helm/exchangeos/templates/deployment-api.yaml`, `erasure-worker-cronjob.yaml`. *Espera:* dono — início (só prova unitária; nada vai ao cluster). [registro](../registro/README.md)
- **1.2** `RTSK.024.2402.01` ✏️ `hostUsers: false` no chart (Anexo X, CI 1.3, tarefa-modelo). *Aceite:* o `helm template` de staging mostra o campo em 100 % dos Deployments. *Entrega:* chart + teste. *Escopo:* `deploy/helm/exchangeos/templates/`. *Depende:* Anexo X CI 1.2. *Espera:* Baremetal — modelo CI 1.2. [registro](../registro/README.md)
- **1.3** `RTSK.024.2403.01` ✏️ Teto do corpo no HTTP, com 413 acima do teto (Anexo X, BY 4.2). *Aceite:* teste: corpo acima do teto → 413, sem chegar ao handler. *Entrega:* middleware + teste. *Escopo:* `cmd/api/`, `internal/`. *Depende:* Anexo X BY 4.1 (o teto-modelo). *Espera:* sessão RevenuCommon — teto-modelo BY 4.1 (condução da BY). [registro](../registro/README.md)
- **1.4** `RTSK.024.2404.01` ✏️ Limitador do kit comum ligado (Anexo X, CU 2.2; o exchangeos é um dos seis sem limitador). *Aceite:* o kit com o limitador ligado e um teste de recusa. *Entrega:* PR. *Escopo:* `cmd/api/`, `go.mod`. *Depende:* Anexo X CU 1.3, CT 4.1; importar a revenu-common (⚖️ 3). *Espera:* sessão RevenuCommon — kit. [registro](../registro/README.md)
- **1.5** `RTSK.024.2405.01` ✏️ Nenhum campo `*_by` lido do corpo (Anexo X, CV 2.4). Medido: 0 hoje. *Aceite:* teste-guarda que reprova se um DTO de entrada ou a admin API aceitar `*_by` do corpo. *Entrega:* teste. *Escopo:* `internal/`, `modules/`. *Depende:* Anexo X CV 0.3. *Espera:* dono — início. [registro](../registro/README.md)
- **1.6** `RTSK.024.2406.01` ✏️ O `zap` do módulo passa pelo handler redator comum (Anexo X, CV 4.2). *Aceite:* o teste de isca do módulo verde (dado pessoal plantado não aparece no log). *Entrega:* PR. *Escopo:* `cmd/`, `internal/`. *Depende:* Anexo X CV 1.4, CT 4.1. *Espera:* sessão RevenuCommon — redator. [registro](../registro/README.md)
- **1.7** `RTSK.024.2407.01` ✏️ TLS e SASL no cliente Kafka (Anexo X, CX 3.1). *Aceite:* teste: fora de dev, o cliente recusa subir sem TLS e sem SASL. *Entrega:* PR. *Escopo:* `pkg/outbox/kafka/`, `internal/config/`. *Depende:* Anexo X MS AG. *Espera:* sessão RevenuCommon — modelo da AG (revenu-common MS-012). [registro](../registro/README.md)
- **1.8** `RTSK.024.2408.01` ✏️ Purga do outbox com `legal_hold` (Anexo X, CZ 3.1). Parte já existe na exchangeos MS-024b (`archive_policy`). *Aceite:* teste: linha publicada e vencida é purgada; sob trava, a purga é recusada. *Entrega:* teste e o ajuste que ele pedir. *Escopo:* `internal/archive/`. *Depende:* Anexo X CZ 0.5. *Espera:* dono — início. [registro](../registro/README.md)
- **1.9** `RTSK.024.2409.01` ✏️ Papel `exchangeos_runtime` sem DDL; o migrator fica separado (Anexo X, DK CYB-PAT-08). *Aceite:* o `migrationlint` encontra o `GRANT` do runtime e nenhum `GRANT` de DDL a ele. *Entrega:* migração + teste. *Escopo:* `migrations/`, `cmd/migrator/`. *Depende:* Baremetal — dois DSNs por módulo (PAT MS 2, Fase 4). *Espera:* Baremetal — dois DSNs por módulo. [registro](../registro/README.md)
- **1.10** `RTSK.024.2412.01` ✏️ País e nacionalidade só da lista oficial ISO 3166-1 alfa-2 (linha-par da LedgerOS, PA1–PA7, Anexo A § 3.3 do `RPLN.050.001.01`; Allenty 5857/5859/5860/5862; decisão do dono nesta sessão em 2026-12-05, Allenty 5885). Medido na develop `b96134d`: nenhum BR implícito e nenhuma UF; `tenants.country`, `counterparties.country`, `bic_records.country`, `Party.country`, `RouteParty`, a admin API e as listas EU e COAF aceitam qualquer par A–Z. O BIC aceita os 249 mais o XK (Kosovo, ISO 9362) numa conferência separada; o resto, só os 249. *Aceite:* testes de recusa (XX, ZZ, QM, sigla de UF) em cada entrada; CHECK nas três colunas; lista provisória num ponto só até o `revenu-common/iso3166` (ledgeros MS-111 7.10, `RTSK.060.5844.01`). *Entrega:* código + migração + teste. *Escopo:* `modules/refdata/`, `pkg/iso20022/registry/`, `internal/adminapi/`, `pkg/sanctions/`, `migrations/`. *Depende:* exchangeos MS-024r 1.10. Saneamento (PA6) vai ao dono. *Espera:* sessão dona — implementação. [registro](../registro/README.md)
- **1.11** `RTSK.024.2413.01` ✏️ RDIC para as 9 colunas de dinheiro (allenty MS-023 4.1, H07 `dinheiro_sem_rdic`, real; Allenty 6941): `fx_trades.bought_amount` e `sold_amount`, `iof_computations.iof_amount` e `notional`, `positions.long_amount`, `net_amount` e `short_amount`, `quotes.notional`, `payin_instructions.amount`. O `currencies.minor_units` foi classificado falso (é a quantidade de casas, não valor). *Aceite:* cada coluna ligada ao seu RDIC no dicionário da plataforma; `.base/dictionary/index.md` lista os RDIC do módulo; a auditoria de harmonia sem H07 do exchangeos. *Entrega:* dicionário + ligação. *Escopo:* `.base/dictionary/`, `.base/ontology/`. *Espera:* sessão LedgerOS — itens do dicionário que faltarem. [registro](../registro/README.md)
- **1.12** `RTSK.024.2414.01` ✏️ Classe de dado pessoal e base legal do `actors.display_name` (allenty MS-023 4.1, H08 `pessoal_sem_classe`, real; Allenty 6941). Os nomes de contraparte, moeda e tenant foram classificados falsos (instituição, moeda e banco). *Aceite:* a coluna com classe e base legal declaradas onde a auditoria lê; a auditoria sem H08 do exchangeos. *Entrega:* declaração + teste-guarda, se couber. *Escopo:* `.base/dictionary/`, `migrations/`. *Espera:* sessão dona — implementação. [registro](../registro/README.md)
- **1.13** `RTSK.024.2415.01` ✏️ `tenant_id` no `cls_cycle_trades`, com FKs compostas (tenant, ciclo) e (tenant, trade) (allenty MS-023 4.1, H20 `tabela_sem_tenant`, real; Allenty 6941). Hoje a tabela liga ciclo e trade sem tenant, e nada impede ligar ciclo e trade de tenants diferentes. As outras 10 tabelas do H20 são globais por desenho (falso). *Aceite:* migração par up/down; teste de recusa de vínculo entre tenants; a auditoria sem H20 do exchangeos. *Entrega:* migração + teste. *Escopo:* `migrations/`, `modules/cls_settlement/infrastructure/`. *Espera:* sessão dona — implementação. [registro](../registro/README.md)
- **1.14** `RTSK.024.2416.01` ✏️ Zerar os erros do `contexto_lint` completo na `.base` (cognee-revenu `tools/contexto-lint`). Medido em 2026-12-07: 89 na develop `b96134d` e 106 no ramo canônico; os 17 a mais são das pastas novas (`.base/docs`, `.base/dictionary`, `.base/adrs/legacy`), sem `index.md` nem `**Code:**` (colunas `indice`, `codigo`, `alias`, `alias-indice`). Decisão do dono nesta sessão em 2026-12-08 (Allenty 7680): a linha cobre os 106. *Aceite:* `contexto_lint.py --modulo exchangeos .base` com 0 erros. *Entrega:* índices e cabeçalhos. *Escopo:* `.base/`. *Espera:* sessão dona — implementação. [registro](../registro/README.md)
- **1.15** `RTSK.024.2417.01` ✏️ Values de staging e Service do exchangeos para a borda mobile (gatewayos MS-011 1.22: `/mobile/v1/exchangeos/<resto>` → `/v1/<resto>`, DPoP intacto). `EXCHANGEOS_DPOP_HTU_BASE=https://staging.revenu.api.br/mobile/v1/exchangeos` e `EXCHANGEOS_DPOP_STRIP_PREFIX=/v1`; issuer conforme a exchangeos MS-024r 1.8. Decisão do dono nesta sessão em 2026-12-08 (Allenty 7681). *Aceite:* `helm template` de staging com o Service e as variáveis; teste do chart. *Entrega:* chart + teste; nada vai ao cluster sem outro select do dono. *Escopo:* `deploy/helm/exchangeos/`. *Depende:* Baremetal — rede e egress do namespace; sessão KeycloakOS — escopo `exchangeos:read` no realm `revenu-mobile`. *Espera:* Baremetal — rede e egress do namespace; sessão KeycloakOS — escopo `exchangeos:read`. [registro](../registro/README.md)
- **1.16** `RTSK.024.2418.01` ✏️ ERDs só em `.base/erds/` (Allenty 17699, 17700, 17703). Parte feita em 2026-12-22: 5 ERDs e 3 diagramas do plano monolítico movidos, `index.md` com as 38 tabelas (17 sem ERD) e paths corrigidos. Falta gerar o físico das migrações, sem banco, no modelo `erdgen` do cardos-revenu (Anexo H, H-N44 a H-N46). *Aceite:* nenhum ERD nem bloco `erDiagram` fora de `.base/erds/`; um `erDiagram` por agregado < 50.000 caracteres; `index.md` com todas as tabelas; teste unitário reprova físico editado ou fora de dia. *Entrega:* commit e merge local. *Escopo:* `.base/erds/`, `cmd/erdgen/`. *Espera:* sessão Allenty — retomada (Allenty 17671). [registro](../registro/README.md)

## Fase 2 — Aceite

- **2.1** `RTSK.024.2410.01` ✏️ Rodar aceite da MS. *Aceite:* tarefas da Fase 1 cumpridas + N1 unitária verde (Allenty 2397/4839: sem banco nem mutation-gate). *Entrega:* relatório em `registro/ms-024s/`. *Escopo:* módulo inteiro. *Espera:* gate — rodada do head de integração. [registro](../registro/README.md)

## Fase 3 — Fechamento

- **3.1** `RTSK.024.2411.01` ✏️ Mover MS para `delivered/` e atualizar `milestones/index.md`. *Aceite:* MS em `delivered/`, índice sem referência em backlog. *Entrega:* commit de fechamento. *Escopo:* `.base/plans/milestones/`. *Espera:* dono — aprovação final. [registro](../registro/README.md)

## Ainda a medir

DK CYB-PAT-07 (política por tabela com tenant), DA 4.3 (exportações) e DD 3.1 (exportar e apagar o dado do banco) são tarefas-modelo do § 5. Entram como linha aqui depois de medidas. DH 3.2 (hook do gate) já roda no push do exchangeos.

## Referências

- RPLN.050.001.01 Anexo X, quadro de partida (§ 5, § 6) e detalhe dos blocos 4 e 5 · Allenty 5129 (partida) · Allenty 5144 (esta MS)
- exchangeos MS-024r 1.2 (= CT 2.4) · exchangeos MS-024d 1.20 (= Y) · exchangeos MS-024q 1.5 e exchangeos MS-024p 2.5 (= M) · exchangeos MS-024b (archive_policy)
