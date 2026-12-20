# ADR-012: Integrações opcionais atrás de build tag (`grpcgen`, `kafka`)

**Code:** `RADR.024.012.01` · alias `ADR-012`
**Status:** PROPOSED — migrado de `legacy/0004` (MADR, «Accepted» pela equipe em 2026-05-24, sem decisão do dono registrada); aguarda o aceite do dono
**Fundamento:** a fundamentar (sem termo de ontologia aplicável; decisão de infraestrutura)
**Honra:** —

| | |
|---|---|
| **Data** | 2026-05-24 (legacy); migrado em 2026-12-19 |
| **Contexto** | `legacy/0004-build-tag-gated-bindings.md` (MADR) |
| **Supersede** | Nada |
| **Relacionados** | ADR-010 · ADR-011 · `cmd/api/grpc_register_proto.go` · `cmd/api/grpc_register_default.go` · `pkg/outbox/kafka/publisher.go` · `cmd/worker/publisher_kafka.go` · `cmd/worker/publisher_default.go` · padrão FX-GP-005 |

## Contexto

Duas integrações trazem dependências pesadas que queremos manter fora do build padrão:

- **Binding do adaptador gRPC:** depende de `proto/gen/`, materializado pelo `buf generate`. Trazer o pacote gerado sempre obrigaria todo contribuidor a rodar o buf localmente.
- **Cliente Kafka:** `franz-go/kgo` tem cerca de 150 kLOC mais dependências transitivas. Os testes e os fluxos só locais não precisam dele.

## Decisão

**Build tags com pares de arquivo no-op e real.**

Duas convenções de tag:

- `//go:build grpcgen`: adaptadores gRPC em `modules/<bc>/api/grpc_server.go` e registro dos serviços em `cmd/api/grpc_register_proto.go`. Par no-op: `cmd/api/grpc_register_default.go`, sem tag.
- `//go:build kafka`: `pkg/outbox/kafka/publisher.go` e `cmd/worker/publisher_kafka.go`. Par no-op: `cmd/worker/publisher_default.go`, sem tag (só registra em log).

O `go build` padrão funciona sem flags; para ligar:

```bash
task proto:gen          # produce proto/gen
go build -tags grpcgen ./...
go build -tags kafka ./...
go build -tags "grpcgen kafka" ./...
```

## Consequências

**Positivas:**

- **Build padrão rápido:** sem buf nem franz-go no caminho de código padrão.
- **Árvore de dependências limpa** para `go vet`, `golangci-lint` e indexação da IDE.
- **Opt-in explícito:** quem opera escolhe o que ligar no seu deploy.
- **Sem imports condicionais:** o padrão de arquivos pareados deixa cada arquivo sem ambiguidade.

**Negativas / trade-offs:**

- **Dois arquivos por integração:** um pouco de boilerplate.
- **O CI precisa rodar as duas build tags:** tratado na matriz do `.github/workflows/ci.yml`.
- **Quem contribui pela primeira vez precisa entender o padrão:** tratado no documento de onboarding e no catálogo de padrões (`FX-GP-005`).

## Alternativas

| Alternativa | Por que foi rejeitada |
|---|---|
| Imports sempre ligados | rápido para começar, mas incha o binário e deixa o lint lento |
| Plugins (shared objects Go) | custo em runtime e dor de linkagem dinâmica em multi-arch |
| Módulos separados | forçaria repositório multi-módulo e `go.work`; a complexidade supera o benefício no nosso tamanho |
