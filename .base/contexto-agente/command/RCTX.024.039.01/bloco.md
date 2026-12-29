# RCTX.024.039.01 — /security-scan (`command`)

**Code:** `RCTX.024.039.01` · subtipo `command`
**Estado:** DRAFT — 2026-12-29, a MS-011 4.3 do allenty (`RMLS.092.002.01`; decisão do arquiteto, Allenty 18507): o texto que estava à mão em `.claude/commands/security-scan.md` passa a morar aqui, e o arquivo sai daqui. Só o arquiteto promove.
**Âmbito:** repo
**Repo dono:** `exchangeos`
**Origem:** `exchangeos:.claude/commands/security-scan.md` em `b5f7e8e8e9d5`.
**Projeta em:** `.claude/commands/security-scan.md`

## O que o arquivo diz

```markdown
---
description: Run full security scan (SAST + SCA + secrets + container + IaC)
allowed-tools: [Bash]
---

# /security-scan

Roda full security pipeline (Tier 2 equivalent):
- gosec (SAST)
- govulncheck (CVE Go deps)
- osv-scanner (CVE lockfiles)
- gitleaks (secrets)
- trivy fs (filesystem CVE)
- trivy image (container scan se imagem built)
- checkov + tfsec (IaC se Terraform mudou)
```
