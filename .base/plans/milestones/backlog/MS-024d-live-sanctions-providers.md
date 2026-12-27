# MS-024d — Live Sanctions Providers (OFAC / UN / EU / COAF)

**Code:** `RMLS.024.012.01` M alocado pela Baremetal em 2026-11-07 (§ 3.3.5 da CONVENTIONS, em `main` desde a 1.9.0): M=12; registro do DDD 024 em curso.
**Status:** BACKLOG
**Repo:** exchangeos · **Workstreams:** 09-compliance, 05-integrations
**Depende de:** — · **Abre:** exchangeos MS-024g · exchangeos MS-024j · exchangeos MS-024m
**Owner:** Compliance + Platform
**Fonte original (shape 1.1.0, preservada em 2026-11-07):** [registro/ms-024d/plano-original-shape-1.1.0.md](../registro/ms-024d/plano-original-shape-1.1.0.md)
**Medido em** 2026-12-24 19:37 BRT, exchangeos@develop 06b37f280: 22 tarefa(s) numerada(s), 9 aberta(s)

## Por quê

A triagem atual usa stub in-process que devolve zero matches. As 4 listas autoritativas (OFAC SDN, UN 1267 Consolidated, EU restrictive measures, COAF) devem ser baixadas, parseadas, normalizadas e consultáveis com fuzzy matching. Sem isto, triagem é teatro.

## Descrição

Implementar 4 providers por trás de uma interface comum `SanctionsProvider` + cache quente + cron de refresh. Cada provider parseia seu formato nativo (OFAC XML, UN XML, EU CSV, COAF XLSX), normaliza em `SanctionsEntry` canônico e expõe `Match(name, doc, country)` com threshold configurável (Jaro-Winkler 0.85 default).

## Fase 1 — Implementação

### Etapa 1.1 — Interface + cache

- **1.1** `RTSK.024.1201.01` ✅ Interface `SanctionsProvider` com `Refresh(ctx)` + `Match(query MatchQuery)`. *Aceite:* interface compila, godoc completa. *Entrega:* `pkg/sanctions/provider.go`. *Escopo:* `pkg/sanctions/`. [registro](../registro/ms-024d/2026-11-10-sanctions-provider-61f0.md)
- **1.2** `RTSK.024.1202.01` ✅ Cache in-memory com inverted index + scorer Jaro-Winkler. *Aceite:* 100k entradas indexadas em < 2s, Match p99 < 10ms. *Entrega:* `pkg/sanctions/cache.go`, `pkg/sanctions/jarowinkler.go` (ou import `github.com/xrash/smetrics`). *Escopo:* `pkg/sanctions/`. *Depende:* `RTSK.024.1201.01`. [registro](../registro/ms-024d/2026-11-21-cache-provada-f79c.md)

### Etapa 1.2 — Providers (4 fontes)

- **1.3** `RTSK.024.1203.01` ✏️ Provider OFAC (XML SDN). *Aceite:* parse round-trip contra fixture 2026-Q2 + golden test passa. *Entrega:* `pkg/sanctions/ofac/provider.go`. *Escopo:* `pkg/sanctions/ofac/`. *Depende:* `RTSK.024.1201.01`. *Espera:* sessão dona — implementação. [registro](../registro/README.md)
- **1.4** `RTSK.024.1204.01` ✏️ Provider UN (XML 1267). *Aceite:* parse + golden test. *Entrega:* `pkg/sanctions/un/provider.go`. *Escopo:* `pkg/sanctions/un/`. *Depende:* `RTSK.024.1201.01`. *Espera:* sessão dona — implementação. [registro](../registro/README.md)
- **1.5** `RTSK.024.1205.01` ✅ Provider EU (CSV restrictive measures). *Aceite:* parse + golden test. *Entrega:* `pkg/sanctions/eu/provider.go`. *Escopo:* `pkg/sanctions/eu/`. *Depende:* `RTSK.024.1201.01`. [registro](../registro/ms-024d/2026-11-21-eu-provada-4285.md)
- **1.6** `RTSK.024.1206.01` ✅ Provider COAF (XLSX). *Aceite:* parse + golden test. *Entrega:* `pkg/sanctions/coaf/provider.go`. *Escopo:* `pkg/sanctions/coaf/`. *Depende:* `RTSK.024.1201.01`. [registro](../registro/ms-024d/2026-11-21-coaf-provada-113b.md)

### Etapa 1.3 — Refresh + freshness

- **1.7** `RTSK.024.1207.01` ✅ Binário `cmd/sanctions-refresher/` atualiza 4 listas em stagger horário. *Aceite:* binário aceita `--providers all|ofac|un|eu|coaf`, executa refresh e logs duração. *Entrega:* `main.go`. *Escopo:* `cmd/sanctions-refresher/`. *Depende:* `RTSK.024.1203.01`, `RTSK.024.1204.01`, `RTSK.024.1205.01`, `RTSK.024.1206.01`. [registro](../registro/ms-024d/2026-11-21-refresher-provada-8246.md)
- **1.8** `RTSK.024.1208.01` ✅ SLO de frescor: alerta se lista > 24h sem refresh. *Aceite:* métrica `sanctions_list_age_seconds{list}` exposta, alerta ao ultrapassar 86400. *Entrega:* instrumentação + regra em `deploy/helm/`. *Escopo:* `cmd/sanctions-refresher/`, `deploy/helm/`. *Depende:* `RTSK.024.1207.01`. [registro](../registro/ms-024d/2026-11-21-frescor-provada-485e.md)
- **1.9** `RTSK.024.1209.01` ✅ Fallback para snapshot cacheado quando upstream inalcançável (max 24h stale). *Aceite:* indisponibilidade de upstream não derruba Match; snapshot > 24h bloqueia e alerta. *Entrega:* lógica em `cmd/sanctions-refresher/`. *Escopo:* `cmd/sanctions-refresher/`. *Depende:* `RTSK.024.1207.01`. [registro](../registro/ms-024d/2026-11-21-fallback-provada-24f3.md)
- **1.10** `RTSK.024.1210.01` ✏️ Helm CronJob `sanctions-refresher-cronjob.yaml` (hourly). *Aceite:* manifesto renderiza, agenda aplica. *Entrega:* `deploy/helm/exchangeos/templates/sanctions-refresher-cronjob.yaml`. *Escopo:* `deploy/helm/exchangeos/`. *Depende:* `RTSK.024.1207.01`. *Espera:* Baremetal — pipeline do Helm. [registro](../registro/README.md)

### Etapa 1.4 — Auditoria + integração compliance

- **1.11** `RTSK.024.1211.01` ✅ Logging de hits (inclusive sub-threshold) como audit event para fluxo COS. *Aceite:* todo match gera `audit_event(type='SANCTIONS_HIT', ...)` com score + fonte. *Entrega:* instrumentação em `pkg/sanctions/cache.go`. *Escopo:* `pkg/sanctions/`, `pkg/audit/`. *Depende:* `RTSK.024.1202.01`. [registro](../registro/ms-024d/2026-11-21-audit-hits-provada-b2f7.md)
- **1.12** `RTSK.024.1212.01` ✅ Compliance `ScreenCounterparty` consome providers reais via DI. *Aceite:* chamada bate em 4 providers, hit maior score ganha. *Entrega:* `modules/compliance/application/service.go` atualizado. *Escopo:* `modules/compliance/application/`. *Depende:* `RTSK.024.1202.01`. [registro](../registro/ms-024d/2026-11-21-screen-providers-provada-ca20.md)

### Etapa 1.5 — Documentação + ameaça

- **1.13** `RTSK.024.1213.01` ✏️ Documentar vendor + URL + método de auth por lista. *Aceite:* `.base/docs/security/sanctions-sources.md` com 4 seções e credencial em Vault path. *Entrega:* `.base/docs/security/sanctions-sources.md`. *Escopo:* `.base/docs/security/`. *Depende:* `RTSK.024.1203.01`, `RTSK.024.1204.01`, `RTSK.024.1205.01`, `RTSK.024.1206.01`. *Espera:* dono — definição de contratos com vendors. [registro](../registro/README.md)
- **1.14** `RTSK.024.1214.01` ✏️ STRIDE: adicionar ameaça de list-poisoning + verificação (fontes assinadas). *Aceite:* modelo atualizado com mitigação (checksum ou signature verify). *Entrega:* `.base/docs/security/threat-model.md`. *Escopo:* `.base/docs/security/`. *Depende:* `RTSK.024.1213.01`. *Espera:* dono — definição de signatário confiável. [registro](../registro/README.md)
- **1.15** `RTSK.024.1215.01` ✏️ Integração com fixtures sintéticas no formato oficial, nomes inventados. *Aceite:* 4 providers parseiam a fixture e Match acha entrada conhecida. *Entrega:* `tests/integration/sanctions_test.go`. *Escopo:* `tests/integration/`. *Depende:* `RTSK.024.1203.01`, `RTSK.024.1204.01`, `RTSK.024.1205.01`, `RTSK.024.1206.01`, `RTSK.024.1212.01`. *Espera:* gate — testes sem banco. [registro](../registro/README.md)
- **1.16** `RTSK.024.1218.01` ✅ `GoString()` e JSON redigido no `MatchQuery`. *Aceite:* `%#v` e `json.Marshal` não imprimem o Name; teste com controle negativo. *Entrega:* `pkg/sanctions/provider.go` + teste. *Escopo:* `pkg/sanctions/`. [registro](../registro/ms-024d/2026-11-21-gostring-provada-8850.md)
- **1.17** `RTSK.024.1219.01` ✅ Zera os 46 achados novos do golangci-lint (ratchet) no código da MS-024d, sem mudar comportamento (dono, 21/11). *Aceite:* lint 0; testes verdes; revisão IdentityOS (pii); `mudanca` (N1) e `run.sh` verdes. *Entrega:* ramo. *Escopo:* `pkg/sanctions/`, `cmd/sanctions-refresher/`. [registro](../registro/ms-024d/2026-11-21-lint-ratchet-provada-70cb.md)
- **1.18** `RTSK.024.1220.01` ✅ O aceite de 10 ms do cache (1.2) só roda com `EXCHANGEOS_PERF=1`: na catraca, sem -race, caía por carga (p99 10,6–11,5 ms, antes e depois da 1.17; dono, 21/11). *Aceite:* pula por padrão; roda com a variável; N2 verde; medição de 10 ms com a máquina livre no fechamento do plano. *Entrega:* ramo. *Escopo:* `pkg/sanctions/`. [registro](../registro/ms-024d/2026-11-21-perf-gate-provada-288d.md)
- **1.19** `RTSK.024.1221.01` ✅ `TestCache_Load100k` sem limite de tempo: Load de 100k e 1000 Match sem erro, e o nome com erro de digitação acha a própria entrada; devolve à N2 a escala que a 1.18 tirou (nota da IdentityOS; dono, 22/11). *Aceite:* teste verde com e sem -race; `mudanca` (N1) verde. *Entrega:* ramo. *Escopo:* `pkg/sanctions/`. [registro](../registro/ms-024d/2026-11-22-load100k-provada-5b19.md)

### Etapa 1.6 — Fonte única de listas (par da MS-Y)

- **1.20** `RTSK.024.1222.01` ✏️ Linha-par da **MS-Y** das costuras (OnboardOS, REG-06 da auditoria profunda da Core, 2026-11-28; decisão do dono nesta sessão, Allenty seq 4628): o snapshot das listas que o `cmd/sanctions-refresher` ingere (OFAC, ONU, UE e COAF) passa a ser a fonte única da plataforma, publicado por contrato e com evento de atualização, no lugar do stub do onboardos (`modules/screening/app/command/update_watchlists.go:44-60`). O desenho é combinado com a OnboardOS antes do código. A proposta da Revenu Common (2026-11-28) é esta: (a) o pacote `compliance` da common **não** serve, porque é o registro de controles SOC 2; (b) o evento de atualização vai pelo catálogo: definição no msgrepo do ledgeros, com o exchangeos como dono e emissor e com `snapshot_version` e hash no payload, e a common regera o registry e o dict a partir do SHA do ledgeros; (c) os tipos da consulta (pedido, `Match` com a lista de origem, score e versão do snapshot, e o resultado com «sem achado» e «fonte indisponível» explícitos) vão num pacote novo da common, `restritivas/`, que pede decisão do dono na sessão Revenu Common e RTSK da Allenty; (d) falha fechada: «fonte indisponível» nunca é lida como «limpo» (REG-01); (e) o algoritmo e os provedores ficam no exchangeos. Posição da OnboardOS (2026-11-28): consumo pelos **dois caminhos**. O gRPC `Match` serve a triagem síncrona do cadastro, e o evento com a versão do snapshot serve a reavaliação da base para o congelamento imediato da Lei 13.810. O `Match` devolve a versão do snapshot e o frescor, e com snapshot vencido responde erro. Consumidores previstos: a triagem e o congelamento do onboardos, o portão do paymentos e, pela REG-05, o monitoramento do authorityos. O evento não leva nome nem documento: só versão, hash e contagem por lista. **Campos finais** (Revenu Common, 2026-11-28; pacote aberto em rascunho pelo dono na revenu-common MS-014, `RMLS.610.014.01`, tarefa 1.1): `restritivas.MatchRequest{NomeNormalizado, Documento?, TipoPessoa, Listas}`, com tenant e quem consulta no `ctx`; `restritivas.Resultado` {`RESULTADO_UNSPECIFIED`=0, `SEM_ACHADO`, `ACHADO`, `FONTE_INDISPONIVEL`}; `restritivas.MatchResult{Resultado, Achados[]{Lista, EntradaID, NomeNaLista, ScorePB}, Snapshot{Versao, GeradoEm, Vencido}}`. Três regras: o score é inteiro em pontos-base (0–10000), e o exchangeos converte o Jaro-Winkler na borda; `MatchResult.Limpo()` é a única leitura que libera (verdadeira só com `SEM_ACHADO` e `!Vencido`); nome e documento ficam mascarados em `String()` e `LogValue()`. *Aceite:* contrato e evento registrados; teste: atualização das listas publica o evento com a versão do snapshot; `Match` com snapshot vencido devolve `Limpo()` falso; o score em pontos-base reproduz o limiar atual. *Entrega:* contrato + publicador + teste. *Escopo:* `cmd/sanctions-refresher/`, `pkg/sanctions/`. *Depende:* `RTSK.024.1203.01`, `RTSK.024.1204.01`, revenu-common MS-014 1.1 (`restritivas/`). *Par:* onboardos MS-221 1.3 `RTSK.400.203.01` (`RMLS.400.002.01`, MS-Y: fonte única pelos dois caminhos); a REG-01 (dublê recusado) é a onboardos 1.1 `RTSK.400.201.01`. *Evento feito no ramo* `work/ms-024d-1.20-evento-snapshot` (`81992a9` + `1905409`, N1 unitária verde em `1905409`, 947 pass, 0 fail; 28 mutantes manuais reprovados; revisão da LedgerOS em 2026-12-01; início decidido pelo dono em 2026-12-01, Allenty 5537): a definição `xkyc.027.001.01` está na origin do ledgeros (`776a16a35`, Allenty 5475) e na revenu-common v0.76.0 (Allenty 5530); o `cmd/sanctions-refresher` compõe os arquivos das listas num snapshot da plataforma e emite `sanctions.snapshot_updated` (`MustID`) em `revenu.xkyc.027`, direto no Kafka (decisão do dono, Allenty 5537: o CronJob não tem banco e o fato não tem tenant), com o envelope `envelope/legado` da common sem `tenant_id`; a versão global, com as listas congeladas, vive em `snapshot-state.json`, e só fica publicada depois do ack. *Primeira subida:* parte de `snapshot-state.json` ausente (estado vazio); nunca copiar um estado de ensaio para o volume, porque um estado com versão e sem `lists` é recusado na leitura (revisão da LedgerOS de `1905409`). *Desvio registrado:* a `versao` de cada lista é o instante RFC 3339 UTC da coleta (a fonte não dá versão hoje); a LedgerOS leva ao dono a troca do texto da definição. *Falta:* o gRPC `restritivas.Match` (pacote `restritivas/` da common) e, depois do push, o registro do exchangeos em `emissores:` (LedgerOS, select do dono). *Espera:* dono — merge e push do evento; sessão Revenu Common — pacote `restritivas/`. [registro](../registro/README.md)

## Fase 2 — Aceite

- **2.1** `RTSK.024.1216.01` ✏️ Rodar aceite da MS em staging. *Aceite:* todas as tarefas da Fase 1 cumpridas + 1 ciclo horário de refresh em staging sem falha + 1 hit conhecido reproduzido por fixture. *Entrega:* relatório em `registro/ms-024d/`. *Escopo:* módulo inteiro + staging. *Espera:* gate — rodada `lote` do head de integração. [registro](../registro/README.md)

## Fase 3 — Fechamento

- **3.1** `RTSK.024.1217.01` ✏️ Mover MS para `delivered/` e atualizar `milestones/index.md`. *Aceite:* MS em `delivered/`, índice sem referência em backlog. *Entrega:* commit de fechamento. *Escopo:* `.base/plans/milestones/`. *Espera:* dono — aprovação final. [registro](../registro/README.md)

## Referências

- `.base/docs/integrations/complos.md` — substituição eventual por ComplOS
- `modules/compliance/domain/screening.go` — RN_FX_039 SISCOAF COS
- ISO 27001 controle 5.7 (threat intelligence)
- BACEN Circ 3.978 (CCS PLD-FT)
