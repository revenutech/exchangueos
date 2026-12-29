---
description: Build all binaries (api, worker, cls-cycle, eod, mq-bridge, cred-rotator, migrator)
allowed-tools: [Bash]
---
<!-- GERADO por contexto project · fonte RCTX.024.034.01 (exchangeos:.base/contexto-agente/command/RCTX.024.034.01/bloco.md) · sha256 755adb81e2fc50692ce077209814ccbecc2d8713cde7c43f0f3e828d06c52aa9 · 2026-12-29 BRT · não editar: altere o canónico -->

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
