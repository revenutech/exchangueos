---
paths:
  - "**/*{event,Event,messag,Messag,mensag,Mensag,kafka,Kafka,topic,Topic,outbox,Outbox,publish,Publish,consum,Consum,producer,Producer,envelope,Envelope,iso20022,Iso20022,avro,Avro,catalog,Catalog}*"
  - "**/*{event,Event,messag,Messag,mensag,Mensag,kafka,Kafka,topic,Topic,outbox,Outbox,publish,Publish,consum,Consum,producer,Producer,envelope,Envelope,iso20022,Iso20022,avro,Avro,catalog,Catalog}*/**"
  - "**/*.avsc"
  - ".base/aasc/**"
  - ".base/events/**"
  - "cmd/sanctions-refresher/announce.go"
  - "cmd/worker/main.go"
  - "docker/compose/docker-compose.yml"
  - "modules/cls_settlement/api/**"
  - "modules/netreport/domain/**"
  - "pkg/sanctions/announce.go"
  - "proto/exchangeos/v1/**"
  - "seeds/08_trades_amendments.sql"
  - "seeds/12_compliance_admin.sql"
---

<!-- GERADO de ledgeros .base/rules/identificadores-de-mensagem.md @ 4255aed6e686 (sha256 db43fb605dbf) · corpo a378bd4520a1 por allenty tools/contexto/regra_mensagens.py. Não edite à mão: mude a regra no ledgeros (Allenty 17367). -->
# Regra: Identificadores de mensagem não se substituem

> `RRUL.060.027.01` · PROPOSED · dona da norma: LedgerOS. Os caminhos sem repositório são do ledgeros.

## 1. Princípio

Um identificador `AAAA.NNN.NNN.NN` significa **uma** mensagem. Nem o da ISO 20022 nem o próprio da Revenu podem receber semântica diferente da registrada, e a regra vale para os dois igualmente.

`acmt.019.001.04` é AccountClosingRequest para qualquer sistema do mundo que fale ISO 20022, e `blkg.008.001.01` é o início de bloqueio judicial para qualquer sistema da Revenu. Reaproveitar um identificador para outra coisa não é escolha de nome: é fazer o contrato mentir.

O envelope segue a mesma lógica: header divergente entrega o mesmo resultado que identificador errado, e ninguém recebe.

**Fonte:** ledgeros:ADR-060 (`RADR.060.045.01`) e ledgeros:ADR-061 (`RADR.060.046.01`) em `ledgeros:.base/plans/00-governance/decision-records/`; catálogo em `ledgeros:.base/aasc/iso20022/`.

### 1.1 A premissa, e o que a torna verificável

A regra é sobre o identificador. A premissa que ela serve é maior, e está no `README.md` do catálogo:

> **Um fato de negócio tem UMA definição, independentemente de quantos módulos o emitem.** (`RRUL.060.071.01`, RN_MSG_004)

O emissor não entra no identificador: vive no BAH, campo `Fr`. É isso que permite que uma definição sirva a vários módulos em vez de gerar uma por emissor.

Três camadas sustentam a premissa, e elas não têm a mesma força:

| Camada | Quem garante | Força |
|---|---|---|
| unicidade do **identificador** | um diretório por identificador | inviolável |
| duas definições com o mesmo **nome** | `RRUL.060.071.01` (RN_MSG_004), igualdade de string normalizada | heurística: não pega duplicação semântica, e isso é julgamento do SEG |
| o nome do **evento** | campo `eventos:` + `msgrepo events` | desde 2026-08-01 |

A terceira é a que liga o catálogo ao código. O `definition.yaml` declarava `emissores` e `consumidores` (nomes de MÓDULO) e nada sobre o nome do evento; a correspondência vivia só no mapa Go de cada módulo, e todo comando do `msgrepo` recebia `--module`. Nenhum cruzava dois módulos, então nenhum podia comparar. Ao registrar mensagem, declare `--events` com o nome canônico do fato no código: sem ele, o catálogo sabe que a mensagem existe e não sabe que fato ela representa.

## 2. As três metades da regra

### 2.1 Domínio ISO 20022 nativo — `AAAA.NNN.NNN.NN`

| Proibido | Por quê |
|---|---|
| Declarar `urn:iso:std:iso:20022:tech:xsd:X` para XML que não valida contra o XSD de `X` | Uma contraparte que resolva o namespace espera uma mensagem e recebe outra |
| Usar um identificador ISO com significado próprio | O identificador é global; o significado não é nosso para redefinir |
| Alocar identificador dentro de business area da ISO | `RRUL.060.075.01` (RN_MSG_008): a ISO pode alocar o mesmo número amanhã |
| Trocar a versão sem trocar o identificador | Em `AAAA.NNN.NNN.NN` o último par É a versão; mudança incompatível vira `+1` |

**Obrigatório:** mensagem ISO entra como **classe A**, adotada por referência, com o XSD oficial versionado e verificável. O `msgrepo xsd` confere.

### 2.2 Domínio próprio da Revenu

A mesma regra, sem exceção. `blkg.008.001.01` não é menos contrato por ser nosso: é contrato entre nossos módulos, e trocá-lo por baixo quebra o consumidor do mesmo jeito.

| Proibido | Por quê |
|---|---|
| Reaproveitar identificador `WITHDRAWN` | Um consumidor antigo interpretaria a mensagem nova com o schema velho |
| Mudar o significado de um identificador registrado | Registrar é publicar; republicar outra coisa no mesmo endereço é o defeito |
| Criar uma segunda definição para um fato já registrado | `RRUL.060.071.01` (RN_MSG_004): um fato, uma definição. O emissor vive no BAH, não no identificador |
| Usar o nome do evento como nome de tópico e vice-versa | São coisas diferentes: o tópico deriva da BASE do identificador, o subject do identificador completo |

**Renomear a ÁREA é permitido** enquanto a mensagem não estiver registrada; depois, é `msgrepo realloc`, e só até o marco de imutabilidade.

### 2.3 O envelope também é contrato

O identificador diz QUAL mensagem é; o envelope diz como o consumidor a encontra. Acertar o primeiro e errar o segundo entrega o mesmo resultado que errar os dois: ninguém recebe.

| Proibido | Por quê |
|---|---|
| Produtor e consumidor com nomes de header diferentes para o mesmo campo | O consumidor lê, não acha, descarta (ledgeros:ADR-061 (`RADR.060.046.01`)) |
| Descartar mensagem por header ausente em log `Debug` | Em `info`, o padrão, o descarte é invisível: o offset comita, o lag zera e o dado some sem sinal |
| Publicar sem `msg_def_idr` | É o identificador viajando na mensagem; sem ele o consumidor não tem como resolver o contrato pelo catálogo |

## 3. Quando não existe identificador certo

Não force. Nesta ordem:

1. **Existe mensagem ISO que cobre o fato?** → classe **A**, por referência.
2. **Existe mensagem ISO parecida, mas o conteúdo é nosso?** → classe **B** em área própria, com `relatedTo` apontando a ISO. O parente fica declarado, e o namespace é `urn:revenu:msg:xsd:`.
3. **Não existe nada parecido?** → classe **C**, área própria, sem `relatedTo`.

O erro que esta regra existe para impedir é pular direto para «uso o identificador da ISO que mais parece».

## 4. Como verificar

A partir de `tools/msgrepo` do ledgeros:

| Comando | O que confere |
|---|---|
| `go run . xsd --repo ../../.base/aasc/iso20022` | o identificador existe e o XSD confere (classe A) |
| `go run . validate --repo ../../.base/aasc/iso20022` | as invariantes do catálogo, incluindo `RRUL.060.071.01` (RN_MSG_004), `RRUL.060.075.01` (RN_MSG_008) e `RRUL.060.088.01` (RN_MSG_021) |
| `go run . drift --module <módulo> --src <caminho> --repo ../../.base/aasc/iso20022` | o código não emite evento fora do catálogo |
| `go run . events --repo ../../.base/aasc/iso20022` | o MESMO evento em dois módulos: a única varredura cruzada do CLI, que lê o `modules.yaml` e cruza os repositórios |

O `events` reporta quatro achados: **E1** o mesmo evento em dois identificadores; **E2** evento no código de módulo que não é emissor nem consumidor; **E3** emissor declarado cujo código não contém a string; **E4** definição com emissor e `eventos: []`.

**E5 (fato medido, sem decisão).** O código também reporta o **E5**: emissor declarado cujo código CONTÉM o nome do evento e nunca o PRODUZ, medido por parse de AST, a segunda pergunta depois do E3 (`ledgeros:tools/msgrepo/events.go:52`, desde `08305d9b4`, 2026-10-06).

**E3 por emissor (`eventos_por_emissor`, desde 3.340.0).** Quando os emissores não publicam os mesmos fatos (a `blkg.002`, em que o investos só responde à ordem e nunca a aceita), a definição declara o mapa `eventos_por_emissor`, que diz quais `eventos:` cada emissor publica; o E3 (e o E5) cobram de cada emissor só esses. Sem o mapa, todo emissor responde por todos os eventos. O E2 não muda. O `validate` reprova o mapa que não fecha (`RRUL.060.088.01` (RN_MSG_021): chave fora de `emissores:`, evento fora de `eventos:`, evento sem emissor, emissor sem entrada). **Não omita um emissor real para calar um E3**: declare o mapa.

O `MustID` do `revenu-common` derruba o processo no init se o identificador não estiver no catálogo. É deliberado: processo que sobe emitindo mensagem fora do catálogo é pior que processo que não sobe.

### 4.1 O envelope não tem gate no `msgrepo`

Nenhum dos comandos acima confere ENVELOPE: todos param no identificador, e a divergência de header do ledgeros:ADR-061 (`RADR.060.046.01`) passou por todos eles em verde. Onde não houver gate no módulo (o do socketos está no campo «Imposta por»), a verificação é observar o consumidor de fato receber:

- os tópicos que o gateway assina, incluindo os derivados do catálogo (computados, sem literal no fonte), saem de `go run ./cmd/topics` no `src/` do consumidor;
- `kafka-consumer-groups.sh --describe --group <grupo>` mostra se o grupo consumiu. Três armadilhas medidas em 2026-09-30, que falham de maneira que se lê como resultado: (a) na bancada local o broker atende texto simples na **:9092**, e a :9094 é SASL, onde o comando morre num timeout que parece «broker em baixo»; (b) os grupos do gateway são por **domínio** (`wssgateway-onboarding`, `-identity`, `-ledger`, `-charge`…), e procurar por nome de módulo devolve nada, que parece «não há consumidor»; (c) as ferramentas do broker precisam de `KAFKA_OPTS=` neutralizado, senão a listagem morre num rastreio de Java e imprime 0 tópicos;
- **`LAG 0` mede CONSUMO, nunca ENTREGA.** Medido ao vivo em 2026-09-30: de 6 mensagens plantadas, o grupo consumiu as 6 com `LAG 0` e o offset andando, e 2 chegaram ao cliente WebSocket; as outras quatro foram descartadas por envelope divergente, com o corpo na dead-letter contendo o nome do evento que o consumidor procurava no header. **A única prova de entrega é um cliente recebendo o frame.**

## 5. Racional: os incidentes que originaram a regra

**InvestOS (`RMLS.060.071.01` (ledgeros:MS-058) § 20).** Catorze de dezessete declarações emitiam elemento raiz inexistente no schema declarado. `secl.010` dizia `ClrMmbrRpt` quando o oficial é `SttlmOblgtnRpt`; `reda.014` dizia `SctiesRpt` quando aquele identificador é `PartyCreationRequest`, mensagem de outro assunto. O XML declarava o namespace da ISO e não validava contra ele. O defeito era latente: nada importava o pacote, então nenhum XML saía. Viraria incidente no dia em que alguém ligasse o builder a um adaptador.

**LedgerOS × AccountOS (`RMLS.060.055.01` (MS-057) § 13).** `account.opening_requested` era canônico no `accountos`, onde carrega `acmt.007.001.05`, e canônico no `ledgeros`, onde não carregava identificador nenhum e saía em `ledgeros.account`. A absorção do `RMLS.060.047.01` (MS-048) trouxe as mesmas 52 constantes de evento com zero referências a `iso20022`. Os dois gates ficaram verdes, porque cada um olhava um módulo: o `RRUL.060.083.01` (RN_MSG_016) confere que o identificador aparece no código do `accountos`, e aparecia. Um consumidor que assinasse `revenu.acmt.007` não recebia nada do binário do LedgerOS. No mesmo incidente, o espelho: o `wss-gateway` mapeava eventos canônicos em `event_mapper.go` sem o catálogo declará-lo consumidor; havia gate para consumidor declarado que não consome (`RRUL.060.086.01`, RN_MSG_019) e nenhum para o contrário. (Esse espelho está encerrado desde 2026-09-17, RI-1371: o catálogo declara o gateway em `consumidores:` em ~139 definições, nunca como emissor, e a safra RI-1355 a 1365 ligou 125 eventos ao catálogo do gateway via `MustID`.)

**AuthorityOS (`RMLS.060.071.01` (ledgeros:MS-058) § 19).** Transferência de reservas modelada em três lugares, duas delas com entidades Go distintas dentro do mesmo módulo, e sem UETR. A pergunta «esta transferência já aconteceu?» tinha duas respostas possíveis.

**onboardos × wss-gateway (ledgeros:ADR-061 (`RADR.060.046.01`)).** O `onboardos` publicava em `revenu.xkyc.001` com headers CloudEvents (`ce_type`, `ce_source`, `ce_id`) mais `msg_def_idr`; o `wss-gateway` lia `event_type`, `aggregate_id` e `tenant_id`. Tópico certo, identificador certo, catálogo declarando o gateway como consumidor, e o evento descartado em silêncio. Nenhum sinal usual acusava: o produtor logava sucesso, o tópico tinha a mensagem, o grupo de consumo mostrava `LAG 0`, e o `LAG 0` era literalmente verdade: o gateway consumia e jogava fora.

## 6. Anti-padrões

| Evitar | Preferir |
|---|---|
| `urn:iso:...:reda.014` para um relatório de títulos | `reda.012`, que **é** SecurityReport |
| Escolher o identificador pelo nome que soa parecido | Conferir o elemento raiz contra o XSD oficial |
| Inventar área de 4 letras dentro do espaço da ISO | Área própria declarada em `business-areas.yaml` |
| Constante de tópico com o texto do tipo de evento | Tópico derivado do identificador |
| Reusar número de mensagem retirada | Alocar o próximo; retirado não volta |
| Registrar sem `--events` | Declarar o fato que a mensagem representa; sem isso o catálogo não tem como cruzar com o código |
| Copiar constantes de evento de outro módulo | Consumir a definição; duas cópias do mesmo fato divergem sem nada acusar |
| Consumidor lendo header com nome próprio | Ler o que o catálogo manda carimbar: `msg_def_idr` resolve o contrato; o nome de evento é derivado |
| Tratar mensagem descartada como caso normal | Consumir e jogar fora é anomalia: `Warn`, não `Debug`, senão some sem sinal |

## Exceções

### E-1 — A trilha de auditoria do identityos fica fora do catálogo (Allenty 16375)

- **Tópico:** só `identityos.audit` (o produtor é o `AuditKafkaProducer` do identityos). Os outros tópicos legados do identityos NÃO entram: `identityos.session` passa à `xidn.025.001.01`, `identityos.consent` à `xidn.026.001.01` e `identityos.document` sai.
- **O que é:** a trilha de auditoria, e não fato de domínio. Cada linha da tabela de auditoria (só inserção, encadeada por hash) sai pelo changefeed. O vocabulário é o das ações de auditoria (`UPPER_SNAKE_CASE`, incluindo os prefixos `KC_<tipo>` do Keycloak), que não é enumerável pelo catálogo.
- **Permite:** publicar sem `msg_def_idr` e sem definição no catálogo, com o envelope próprio da trilha; consumir para AVISO ao usuário (socketos) e para observabilidade e segurança (SIEM).
- **Proíbe:**
  1. consumir a trilha para disparar lógica de negócio ou mudança de estado em outro módulo: fato de negócio tem identificador no catálogo;
  2. usar uma ação da trilha como substituta de um fato que já tem definição;
  3. dado pessoal direto no corpo além do que a trilha já carrega pelas regras de PII do identityos;
  4. criar outro tópico «de auditoria» sob esta exceção.
- **Consumidor hoje:** o socketos, para avisos de segurança no `/ws/identity/stream`. O uso de `SESSION_EXPIRED` e `CONSENT_EXPIRED` dali sai quando a socketos migrar para a `xidn.025` e a `xidn.026`.
- **Saída:** a exceção é revista quando a decisão de plataforma do SIEM (Allenty 16168) definir o transporte da trilha. E cai, ação por ação, para qualquer ação que um módulo passe a usar como gatilho de negócio: essa ação vira fato catalogado.
