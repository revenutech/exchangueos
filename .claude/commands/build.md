---
description: Build all binaries (api, worker, cls-cycle, eod, mq-bridge, cred-rotator, migrator)
allowed-tools: [Bash]
---

# /build

Build cross-platform via Task (Taskfile.yml):

```bash
REVENU_GATE_SEM_BANCO=1 /private/tmp/revenu-gate-pesado.sh exchangeos task build
```

O build vai pela fila da máquina (Allenty 9544), nunca direto.

Builds (`Taskfile.yml`, tarefa `build`):
- bin/exchangeos-api
- bin/exchangeos-worker
- bin/exchangeos-cls-cycle
- bin/exchangeos-eod
- bin/exchangeos-mq-bridge
- bin/exchangeos-cred-rotator
- bin/exchangeos-migrator

`cmd/erasure-worker`, `cmd/healthcheck` e `cmd/sanctions-refresher` nao entram na tarefa `build`.
