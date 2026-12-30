# MDR — xkyc.027.001.01

<!-- GERADO por `msgrepo mdr xkyc.027.001.01`. Não edite à mão: a fonte é
     messages/xkyc.027.001.01/definition.yaml. -->

**snapshot novo das listas restritivas publicado**

O refresher de listas do exchangeos publicou um snapshot novo das listas restritivas públicas (OFAC, UN, EU e COAF), com a versão global do snapshot, o hash do conteúdo e a versão e a contagem de cada lista. Um único refresher monta o snapshot para a plataforma inteira: o corpo não tem tenant nem dado de pessoa. A consulta continua pelo gRPC restritivas.Match da revenu-common; o consumidor invalida o cache e, se o snapshot vencer, responde FONTE_INDISPONIVEL, sempre falhando fechado.

## Identificação

| | |
|---|---|
| Identificador | `xkyc.027.001.01` |
| Business area | `xkyc` — Onboarding, KYC/KYB, AML, screening, cliente e entidade |
| Classe | C — própria sem parente |
| URN | `urn:revenu:msg:xsd:xkyc.027.001.01` |
| Tópico Kafka | `revenu.xkyc.027` |
| Subject | `revenu.xkyc.027-tech.revenu.xkyc.SnapshotNovoDasListasRestritivasPublicado_027_001_01` |
| Status | REGISTERED |
| Business Justification | BJ-045 |

## Emissão e consumo

O emissor **não** faz parte do identificador: vive no BAH `head.001`, campo `Fr`
(RN_MSG_003). É isso que permite esta definição servir a mais de um emissor.

| Papel | Módulos |
|---|---|
| Emite | `exchangeos` |
| Consome | — |

## Payload

Todo campo referencia um Business Component do Data Dictionary
(RN_MSG_005). Tipo primitivo solto não é permitido.

| Campo | Business Component | Obrigatório | Classificação | Criticidade |
|---|---|---|---|---|
| `snapshotVersion` | `SnapshotDeListasRestritivas.versaoDoSnapshot` | sim | OPERATIONAL | TIER_2 (SLO >= 99,5%) |
| `hash` | `SnapshotDeListasRestritivas.hashDoSnapshot` | sim | OPERATIONAL | TIER_2 (SLO >= 99,5%) |
| `geradoEm` | `SnapshotDeListasRestritivas.instanteDaGeracao` | sim | OPERATIONAL | TIER_2 (SLO >= 99,5%) |
| `listas` | `ListaRestritivaNoSnapshot` (lista) | sim | — | — |

## Evolução

| Mudança | Resultado |
|---|---|
| Campo opcional novo | nada — mesma versão |
| Campo removido, tipo alterado, opcional vira obrigatório | `version` +1 → `xkyc.027.001.02` |
| Perfil mais estreito para mercado ou tenant | `variant` +1 → `xkyc.027.002.01` |
| Semântica diferente | mensagem nova, não versão nem variante |

O modo de compatibilidade do Schema Registry é o gate mecânico; `version` é a
decisão semântica. O registry é piso, não teto — ver `RA.md` §6.
