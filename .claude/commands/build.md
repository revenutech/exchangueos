---
description: Build all binaries (api, worker, cls-cycle, eod, mq-bridge, cred-rotator, migrator)
allowed-tools: [Bash]
---

# /build

Build cross-platform via Task (Taskfile.yml):

```bash
task build
```

Builds (`Taskfile.yml`, tarefa `build`):
- bin/exchangeos-api
- bin/exchangeos-worker
- bin/exchangeos-cls-cycle
- bin/exchangeos-eod
- bin/exchangeos-mq-bridge
- bin/exchangeos-cred-rotator
- bin/exchangeos-migrator

`cmd/erasure-worker`, `cmd/healthcheck` e `cmd/sanctions-refresher` nao entram na tarefa `build`.
