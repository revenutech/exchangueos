# RCTX.024.034.01 — /build (`command`)

**Code:** `RCTX.024.034.01` · subtipo `command`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/commands/build.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/commands/build.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/commands/build.md`

## O que o arquivo diz

````markdown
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
````
