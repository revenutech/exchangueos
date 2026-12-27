# ADR-013: Workload Identity Federation no lugar de chaves JSON de service account

**Code:** `RADR.024.013.01` · alias `ADR-013`
**Status:** DRAFT — migrado de `legacy/0006`; o alvo GCP foi trocado pelo baremetal (OpenBao, CockroachDB Cloud: baremetal ADR-020 `RADR.083.001.01`), aguarda o dono decidir entre DEPRECATED e reescrita
**Fundamento:** a fundamentar (sem termo de ontologia aplicável; decisão de infraestrutura)
**Honra:** `FND-035.C01`

| | |
|---|---|
| **Data** | 2026-05-24 (legacy); migrado em 2026-12-19 |
| **Contexto** | `legacy/0006-wif-zero-keys.md` (MADR, «Accepted» pela equipe em 2026-05-24, sem decisão do dono registrada) |
| **Supersede** | Nada |
| **Relacionados** | `deploy/terraform/modules/exchangeos-iam/main.tf` · baremetal ADR-020 `RADR.083.001.01` |

## Contexto

> **Nota da migração (2026-12-19).** Esta decisão foi escrita para o GKE. Desde então a plataforma corre no
> baremetal: segredos no OpenBao e bancos na CockroachDB Cloud (baremetal ADR-020 `RADR.083.001.01`). O
> mecanismo GCP abaixo não tem alvo na plataforma atual. O princípio (nenhuma credencial estática de longa
> duração) segue valendo; o dono decide se esta ADR vira DEPRECATED ou é reescrita para o baremetal.

Os pods precisam de credenciais de API do GCP (logging, monitoring, decrypt no KMS, leitura no Secret Manager). A abordagem antiga monta uma chave JSON de service account como Secret do Kubernetes. Chaves JSON são credenciais estáticas de longa duração que:

- vazam com frequência para repositórios, Slack e logs;
- não rotacionam sem ação de quem opera;
- não podem ser revogadas sem quebrar as cargas em execução.

## Decisão

**Workload Identity Federation (WIF).** Ligar o ServiceAccount `exchangeos` do K8s, no namespace `exchangeos`, a uma ServiceAccount do GCP por `roles/iam.workloadIdentityUser`. Os pods se autenticam pela identidade ambiente do K8s, sem material secreto para gerenciar.

Binding em Terraform em `deploy/terraform/modules/exchangeos-iam/main.tf`:

```hcl
resource "google_service_account_iam_member" "wif" {
  service_account_id = google_service_account.exchangeos.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "serviceAccount:${var.project_id}.svc.id.goog[${var.namespace}/${var.k8s_service_account}]"
}
```

Anotação do ServiceAccount nos values do Helm:

```yaml
serviceAccount:
  annotations:
    iam.gke.io/gcp-service-account: exchangeos@revenu-platform.iam.gserviceaccount.com
```

## Consequências

**Positivas:**

- **Zero segredos para gerenciar:** nenhuma chave JSON é gerada.
- **Rotação automática:** tokens OIDC de vida curta, renovados pelo metadata server.
- **Escopo por namespace e por SA:** mínimo privilégio granular.
- **Revogação imediata:** basta apagar o binding de IAM.

**Negativas / trade-offs:**

- **Específico do GKE:** não funciona em K8s bare-metal (o original dizia «não é preocupação para nós»; deixou de ser verdade, ver a nota no Contexto).
- **Setup inicial mais complexo:** exige Workload Identity Pool e configuração de provider.
- **Menos universal que chaves JSON:** ferramentas de terceiros às vezes só documentam JSON.

**Mitigações:**

- O módulo Terraform captura o setup do WIF; módulos novos copiam o mesmo padrão.
- O documento de onboarding referencia esta ADR.

## Alternativas

| Alternativa | Por que foi rejeitada |
|---|---|
| Chaves JSON de service account | 90% dos incidentes de vazamento de segredo no mundo real |
| Vault → credenciais dinâmicas GCP | sobreposto ao WIF; uma peça móvel a mais |
| Metadata de instância no estilo AWS | o equivalente do GCP no GKE É o WIF |
