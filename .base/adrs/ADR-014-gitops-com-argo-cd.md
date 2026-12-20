# ADR-014: GitOps com Argo CD no lugar de `kubectl` imperativo

**Code:** `RADR.024.014.01` · alias `ADR-014`
**Status:** PROPOSED — migrado de `legacy/0007` (MADR, «Accepted» pela equipe em 2026-05-24, sem decisão do dono registrada); aguarda o aceite do dono
**Fundamento:** a fundamentar (sem termo de ontologia aplicável; decisão de infraestrutura)
**Honra:** `FND-037.C01`, `FND-037.C02`

| | |
|---|---|
| **Data** | 2026-05-24 (legacy); migrado em 2026-12-19 |
| **Contexto** | `legacy/0007-gitops-argocd.md` (MADR) |
| **Supersede** | Nada |
| **Relacionados** | ADR-015 · `deploy/argocd/application.yaml` · `deploy/helm/exchangeos/` · `.base/docs/onboarding/README.md` · baremetal ADR-010 `RADR.071.001.01` (promoção por PR de digest) |

## Contexto

> **Nota da migração (medido em 2026-12-19).** `deploy/argocd/application.yaml` existe (com o `AppProject
> revenu-platform` no mesmo arquivo); `deploy/helm/exchangeos/values-production.yaml` **não existe**. O deploy
> da plataforma é o do baremetal: o Argo CD é o do baremetal, sob a `FND-037`, e a promoção segue a baremetal
> ADR-010 `RADR.071.001.01`. Os detalhes abaixo são os do desenho original.

Os deploys de produção precisam de:

1. **Reprodutibilidade:** todo estado do cluster derivável de uma ref do git.
2. **Trilha de auditoria:** quem mudou o quê, quando e por quê.
3. **Rollback:** voltar rápido ao estado anterior sem intervenção manual.
4. **Multi-cluster:** o mesmo chart implantável em dev, staging e produção com values diferentes.

`kubectl apply -f` a partir de um job de CI cobre o (1) e parte do (2), mas o (3) é manual e o (4) é propenso a erro.

## Decisão

**O Argo CD puxa o chart `deploy/helm/exchangeos/` deste repositório e reconcilia o estado vivo do cluster.**

`deploy/argocd/application.yaml` define:

- Origem: `deploy/helm/exchangeos` com `values-production.yaml`.
- Destino: `https://kubernetes.default.svc`, namespace `exchangeos`.
- Política de sync: `automated` com `prune: true` e `selfHeal: true`.
- Opções de sync: `CreateNamespace=true`, `ServerSideApply=true`, `ApplyOutOfSyncOnly=true`.
- Retry: 5× com backoff exponencial de 30 s a 5 min.

O `AppProject revenu-platform` faz whitelist dos repositórios de origem (`github.com/revenutech/*`), dos namespaces (`exchangeos*` e `observability`) e do papel RBAC `deployer` para o grupo platform-team.

## Consequências

**Positivas:**

- **Reprodutibilidade:** `git checkout v1.2.3` e `argocd app sync` recriam o estado exato.
- **Auto-correção:** mudanças fora de banda (`kubectl edit ...` de um operador) são reconciliadas de volta ao estado declarado.
- **Rollback fácil:** `git revert` e push disparam o sync automático para a versão anterior.
- **Multi-ambiente:** o mesmo chart com arquivos de values diferentes.
- **Trilha de auditoria:** toda mudança é um commit do git assinado por um autor identificável.

**Negativas / trade-offs:**

- **Curva de aprendizado:** quem opera passa de «aplica este YAML» para «faz merge de um PR».
- **Operador do Argo CD no cluster:** mais um componente para operar.
- **Mudanças fora de banda continuam possíveis:** o selfHeal acaba reconciliando, mas um atacante pode abrir uma janela curta de drift.

**Mitigações:**

- O onboarding de quem opera está em `.base/docs/onboarding/README.md`.
- O próprio Argo CD é implantado por Helm e GitOps a partir de um repositório de bootstrap (sem o problema do ovo e da galinha neste módulo).
- O RBAC nega à maioria dos usuários o `kubectl edit` no namespace `exchangeos`.

## Alternativas

| Alternativa | Por que foi rejeitada |
|---|---|
| `kubectl` imperativo | rápido, mas perde o (3) e o (4) |
| Flux | conjunto de recursos equivalente; o Argo CD ganhou pela maturidade da UI e pelo modelo RBAC de `AppProject` |
| Helmfile direto | deploy por push; perde a auto-correção |
