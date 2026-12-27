<!-- GERADO por contexto project · fonte RRUL.091.028.01, RRUL.091.029.01, RFND (cláusulas ACEITES) · sha256 adcf26c7127e9a7213db60243bfb9ba6725dcd45ae143a60cf72a0ace29626c5 · 2026-12-27 BRT · não editar: altere o canónico -->
# Conferir as fundações antes de propor um ADR ou um desenho (exchangeos)

Antes de propor um ADR, um padrão, uma regra, um fluxo ou um desenho neste repo:

1. Confira as cláusulas ACEITES abaixo. Nenhuma proposta as contraria (`RRUL.091.028.01` (RN_CTX_028)): o lint recusa a que contraria sem emenda aprovada.
2. Se a proposta toca uma cláusula, declare-a no artefato: `**Honra:** FND-NNN.Cnn`.
3. Se a proposta precisa de contrariar uma cláusula, pare e diga qual, pelo código. A única saída é a emenda pelo `RFLW.091.033` (ADR com `**Contraria:**`, decisão do dono, linha APROVADA no `EMENDAS.md`). Nunca por exceção local, `nolint`, flag ou texto que reinterpreta a cláusula.
4. Na dúvida, pergunte ao `revenu-mcp` (`revenu_precedencia`, `revenu_contexto`) antes de escrever.
5. Uma cláusula `PROPOSTA` ou de visão não bloqueia: só as ACEITES desta lista obrigam, e a emendada marcada como sem substituta ACEITE, cuja versão antiga continua a obrigar (`RRUL.091.028.01` (RN_CTX_028) cl.5).
6. A lista abaixo é um índice: o código completo é `FND-NNN.Cnn`, e o texto pode ser só um rótulo. Antes de propor algo que toque uma destas cláusulas, busque o que ela exige: `revenu_contexto` no `revenu-mcp`, com o código na pergunta. Se a base não responder, leia a linha da cláusula, com a coluna «Verificador», em `git show main:.base/foundations/CLAUSULAS.md` no repo `baremetal`; `git show main:.base/foundations/CLAUSULAS.md` no repo `cardos-revenu`. Sem ler a cláusula, não proponha.

## Cláusulas ACEITES que valem para exchangeos (201)

### baremetal (plataforma, valem para todo módulo; `baremetal@main`, 198)

- `FND-030` — **C02** Nenhum segredo em Git · **C03** Reconstrução do zero · **C04** Camadas respeitadas · **C05** Decisões registradas · **C06** Open source verificado · **C07** Monitoramento de licenças · **C08** Evidência nas decisões
- `FND-031` — **C01** Todo host do inventário responde no BMC · **C03** Virtualização e IOMMU · **C04** Memória ECC · **C05** Disco de etcd (CP) · **C06** Disco de dados (`data`) · **C07** Todo host tem SO/imagem na versão declarada · **C09** Boot do SO saudável · **C11** Contrato de nó · **C12** Reinstalação idempotente · **C13** Sobressalente por pool · **C14** Cluster de gestão
- `FND-032` — **C01** Bond redundante · **C02** PXE com bond · **C03** Isolamento entre VLANs · **C04** VIP funcional · **C05** Failover de VIP · **C06** Gateway HA · **C07** DNS interno · **C08** Egress controlado · **C09** NetworkPolicy default-deny · **C10** Matriz de fluxos · **C11** Teste de segmentação · **C12** MTU consistente
- `FND-033` — **C01** Classes canônicas existem · **C02** Réplica real · **C03** Performance local (`local-nvme` thick) · **C04** Performance replicada · **C05** Snapshot/restore · **C06** RWX Block · **C07** Object storage · **C08** Bucket `regulatory` · **C09** Expansão · **C10** Capacidade visível · **C11** Off-site
- `FND-034` — **C01** HA do control plane · **C02** Perda de worker · **C03** etcd · **C05** Upgrade · **C06** Snapshot etcd · **C07** Node pools · **C08** Segmentação · **C09** Gateway HA · **C10** KMS v2 · **C11** Cluster de gestão fora · **C12** Add-ons · **C13** `exec` em produção
- `FND-035` — **C01** Sem segredos em Git · **C02** OpenBao HA · **C03** Rotação de cert · **C04** Policies ativas · **C05** Assinatura · **C06** Falco → SIEM · **C07** OIDC · **C08** Audit log · **C09** Break-glass · **C12** BMC · **C13** `exec` em produção · **C14** PKI · **C15** Pentest
- `FND-036` — **C01** Cobertura · **C02** Correlação · **C03** Alertas com runbook · **C04** Retenção · **C05** Perda de coletor · **C06** Hardware · **C07** Dead man's switch · **C08** Cluster de gestão fora · **C09** Sondas independentes · **C10** Cardinalidade · **C11** PII · **C12** Grafana · **C13** SLO
- `FND-037` — **C01** Drift detectado · **C02** Sem apply manual · **C03** Sync windows · **C04** Registry interno · **C05** Assinatura + proveniência · **C06** Rollback · **C07** Ondas · **C08** Promoção · **C09** Reconstrução do zero · **C10** Cluster de gestão fora · **C11** Build reproduzível · **C12** Imagem de nó · **C13** Renovate · **C14** Contrato no CI · **C15** Manifesto de release
- `FND-038` — **C01** CRDB sobrevive a 1 nó · **C02** Kafka sobrevive a 1 broker · **C03** Valkey failover · **C04** PostgreSQL failover · **C05** Backup/restore CRDB · **C06** Operador parado 1 h · **C07** TLS · **C08** Credenciais · **C09** Cifra de campo · **C10** Licença CRDB · **C11** Plano de saída X1 · **C12** Performance
- `FND-039` — **C01** Contrato cumprido · **C02** Anti-affinity e spread · **C03** PDB correto · **C04** Reescalonamento · **C05** Policies · **C06** Imagem · **C07** NetworkPolicy · **C08** Segmentação por sensibilidade · **C09** Labels de dados · **C10** Rotação sem restart · **C11** Fluxo fim a fim · **C12** Perda de host · **C13** Observabilidade
- `FND-040` — **C01** Cluster de gestão independente · **C02** Restore CRDB · **C03** Restore etcd · **C04** Restore Velero · **C05** Restore OpenBao/Harbor/PG · **C06** Off-site · **C07** Bucket `regulatory` · **C08** Runbooks · **C09** Capacidade · **C10** Patching · **C11** Chaos · **C12** Segmentação · **C14** On-call · **C15** Plano de saída
- `FND-041` — **C01** Pré-requisitos plantados · **C02** Off-site · **C03** Labels de topologia · **C04** Locality · **C05** Clusters como código (E0.5) · **C06** Ensaio de upgrade/DR · **C07** Vocabulário · **C08** Multi-cluster (E1+) · **C09** DR de site (E1+)
- `FND-042` — **C01** Glossário existe e é referenciado · **C02** Papéis atribuídos · **C03** Partes interessadas · **C04** Mapeamento CCRA completo · **C05** Aspectos transversais · **C06** Consistência terminológica · **C07** Modelo declarado
- `FND-043` — **C01** SLA existe e está versionado · **C02** Conformidade 19086-3 · **C03** Métricas formais · **C04** Medição automática · **C05** Alvos reconciliados · **C06** Suporte sustentável · **C07** Segurança/PII · **C08** Showback · **C09** Auditoria interna
- `FND-044` — **C01** Matriz de responsabilidade · **C02** Controles de cloud evidenciados · **C03** Inventário de PII · **C04** Fornecedores · **C05** Regulação 5.274/538 · **C06** Risco · **C07** Hardening · **C08** Exclusão verificável · **C09** Auditoria interna 27017 · **C10** Compensações
- `FND-045` — **C01** ADRs com facetas · **C02** Plano de saída testado · **C03** Sem extensão proprietária · **C04** Exportação testada · **C05** Labels de categoria e qualificador · **C06** Tratamento derivado · **C07** Fluxos mapeados · **C08** Offboarding
- `FND-046` — **C01** Classes declaradas · **C02** Evidência do CSN · **C03** Dual-feed real · **C04** Medição nível 3 · **C05** PUE medido · **C06** ITEUsv · **C07** BIA completa · **C08** Cenários com plano · **C09** Riscos · **C10** Acesso físico
- `FND-047` — **C01** Escopo do SMS declarado · **C02** Catálogo publicado · **C03** Incidentes rastreados · **C04** Mudanças rastreadas · **C05** Emergencial registrada · **C06** Automação com guardrails · **C07** Playbooks testados · **C08** Notificação · **C09** Relatório de governança · **C10** Obrigações BCB · **C11** Auditoria interna · **C12** Melhoria contínua

### cardos-revenu (âmbito plataforma, valem para todo módulo (Allenty 8087); `cardos-revenu@main`, 3)

- `FND-020` — **C05** Dinheiro nunca em ponto flutuante: `decimal` com a moeda junto (`Money`)
- `FND-022` — **C09** (I-04) O PAN cru nunca aparece em logs, eventos, respostas (só mascarado) nem mensagens de erro
- `FND-023` — **C01** O CVV/CVC2 nunca é persistido

## Fora desta lista

- As cláusulas do ledgeros (FND-001…019) não se leem por decisão do dono (O224). Se a proposta toca o razão, a contabilidade ou o que o ledgeros fundamenta, pergunte à sessão LedgerOS antes.
- Esta regra é gerada da base. Não a edite aqui: uma correção vai ao canónico (`RFLW.091.016`).
