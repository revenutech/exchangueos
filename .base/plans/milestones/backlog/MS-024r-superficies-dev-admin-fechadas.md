# MS-024r — Superfícies de dev e admin fechadas

**Code:** `RMLS.024.023.01` — M alocado pelo exchangeos, dono do domínio 024 (§ 3.3.5 da CONVENTIONS); 23 conferido livre em todos os ramos do exchangeos em 2026-11-28; 1ª tarefa `RTSK.024.2301.01`.
**Status:** BACKLOG
**Owner:** Platform + Security
**Origem:** achado crítico **CIS-APP-01** da auditoria CISO de código (Core, 2026-11-28), bloco 4 do plano de harmonia (RPLN.050), que o exchangeos conduz. Decisão do dono nesta sessão em 2026-11-28 (DV seq 4631): MS nova, com a 1.1 e a 1.3 já implementadas e a 1.2 citando a linha espelhada 917.

## Por quê

Medido nesta sessão em 2026-11-28, só com leitura, na develop `9c1a7fc`:

- `cmd/api/main.go:250` registrava `/v1/admin/{table}` (um CRUD sobre todo o schema, `internal/adminapi`) olhando só a bandeira `EXCHANGEOS_ENABLE_ADMIN_API`, sem olhar o `EXCHANGEOS_ENV`;
- não há autenticação: o tenant vem do cabeçalho `X-Tenant-Id` e, sem ele, cai no tenant dev (`internal/adminapi/handler.go:24-26`); o POST também aceita o `tenant_id` no corpo;
- o erro devolvia o SQL (`handler.go:85`) e o erro cru do banco (`handler.go:92, 118, 125, 147, 166, 194`; o `errConflict` embrulha a mensagem do driver);
- o HTTP inteiro só tem `gin.Recovery()` (`main.go:185`), e o gRPC (`main.go:148`) não tem interceptor de autenticação;
- a bandeira só está ligada no compose local (`docker/compose/docker-compose.yml:234`), mas o `docker/api/Dockerfile:56` traz `EXCHANGEOS_ENV=dev` por omissão: uma imagem que suba sem definir o ambiente cai em dev;
- o `docs/operations/local-crud-guide.md` cita `api.adminApiEnabled` e um `oauth2-proxy` no Helm que **não existem** em `deploy/`.

## Fase 1 — Implementação

- **1.1** `RTSK.024.2301.01` ✏️ Recusar subir com a admin API fora de dev e de test (falha fechada). *Aceite:* `adminapi.Enabled(env, flag)` só aceita a bandeira com `EXCHANGEOS_ENV` exatamente `dev`, `development` ou `test`; em qualquer outro ambiente, ou com valor de bandeira diferente de `true`, `false` ou vazio, o `cmd/api` não sobe, antes de abrir qualquer listener; teste de tabela com controle negativo. *Entrega:* `internal/adminapi/guard.go` + `guard_test.go` + `cmd/api/main.go`. *Escopo:* `internal/adminapi/`, `cmd/api/`. *Espera:* dono — merge local e push. Ramo `work/ms-024r-admin-api-guard`, commits `b3d4bb3` + `a47fcf4` (o segundo corrige a revisão: ambiente lido cru, sem a omissão `dev` do config; mutante reprova), N1 unitária verde em `a47fcf4` (878 pass, 0 fail); **revisão T3 de tenant e PII aprovada pela IdentityOS** em 2026-11-28. [registro](../registro/README.md)
- **1.2** `RTSK.024.2302.01` ✏️ Autenticação e escopo no HTTP e no gRPC do módulo inteiro, com o tenant e a pessoa saindo do token, nunca do cabeçalho nem do corpo; a admin API, quando ligada em dev, também passa a exigir o escopo `exchangeos:admin`. *Não duplica:* é a linha espelhada `RTSK.080.917.01` (MS-165 9.1 do onboardos, JWKS no gRPC, middleware no HTTP, retirada dos «smoke endpoints»), que esta linha amplia para a admin API e o gRPC. **Prioridade igual à da 1.1** (recomendação da Core, 2026-11-28): sem interceptor, qualquer pod com rota até a porta gRPC chama tudo. No gRPC, mTLS com allowlist SPIFFE dos chamadores mais a verificação do JWT, pelos pacotes `grpctls` e `authn` da revenu-common. *Aceite:* sem token, 401 em toda rota HTTP fora de `/healthz`, `/readyz` e `/version`; token de outro tenant, 403; `X-Tenant-Id` ignorado; no gRPC, chamador fora da allowlist SPIFFE ou sem mTLS é recusado antes do handler, e o health check continua aberto. A reflexão do gRPC deixa de ligar por omissão (`internal/config/config.go:66`, hoje `true`; Anexo X CT 2.4): só liga com a bandeira explícita, e nunca fora de dev. *Entrega:* middleware + interceptor + testes. *Escopo:* `cmd/api/`, `internal/`, `go.mod` (revenu-common). *Depende:* `RTSK.080.917.01`. *Espera:* sessão IdentityOS e KeycloakOS — emissores, JWKS e escopos (o issuer `revenu-mobile` só no grupo `/mobile/v1`, DV 4427). [registro](../registro/README.md)
- **1.3** `RTSK.024.2303.01` ✏️ Tirar o SQL e o erro cru do banco das respostas. *Aceite:* `respondErr` devolve só `internal error`, `conflict` ou a mensagem própria de pedido inválido; o detalhe vai ao log do servidor; teste com erro de driver contendo SQL e SQLSTATE. *Entrega:* `internal/adminapi/handler.go` + `errors_test.go`. *Escopo:* `internal/adminapi/`. *Espera:* dono — merge local e push (mesmo ramo e commits da 1.1; o log leva só SQLSTATE, constraint e tabela, sem o `Detail` do driver; aprovada pela IdentityOS em 2026-11-28). [registro](../registro/README.md)
- **1.4** `RTSK.024.2304.01` ✏️ A imagem não cai em dev por omissão: o `docker/api/Dockerfile` e o `docker/worker/Dockerfile` deixam de trazer `EXCHANGEOS_ENV=dev`, e o processo recusa subir sem ambiente definido; o compose local passa a defini-lo (já define). O `local-crud-guide.md` deixa de citar o `api.adminApiEnabled` e o `oauth2-proxy`, que não existem. *Aceite:* subir a imagem sem `EXCHANGEOS_ENV` falha com mensagem clara; `git grep adminApiEnabled` vazio. *Entrega:* Dockerfiles + config + doc + teste. *Escopo:* `docker/`, `internal/config/`, `docs/operations/`. *Espera:* sessão dona — implementação. [registro](../registro/README.md)

## Fase 2 — Aceite

- **2.1** `RTSK.024.2305.01` ✏️ Rodar aceite da MS. *Aceite:* tarefas da Fase 1 cumpridas + N2 unitária verde. *Entrega:* relatório em `registro/ms-024r/`. *Escopo:* módulo inteiro. *Espera:* gate — rodada `lote` do head de integração. [registro](../registro/README.md)

## Fase 3 — Fechamento

- **3.1** `RTSK.024.2306.01` ✏️ Mover MS para `delivered/` e atualizar `milestones/index.md`. *Aceite:* MS em `delivered/`, índice sem referência em backlog. *Entrega:* commit de fechamento. *Escopo:* `.base/plans/milestones/`. *Espera:* dono — aprovação final. [registro](../registro/README.md)

## Referências

- CIS-APP-01 (auditoria CISO de código, Core, 2026-11-28) · plano de harmonia, bloco 4 (RPLN.050)
- `RTSK.080.917.01` (autenticação no módulo, espelho do onboardos) · MS-024p (borda mobile) · DV 4427 (issuer por contexto)
