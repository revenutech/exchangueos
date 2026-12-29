---
description: Run full security scan (SAST + SCA + secrets + container + IaC)
allowed-tools: [Bash]
---
<!-- GERADO por contexto project · fonte RCTX.024.039.01 (exchangeos:.base/contexto-agente/command/RCTX.024.039.01/bloco.md) · sha256 bb37c6e2fccde20c1ea3f606ba623cdb2dc60b2126d00762db515232b077ca2d · 2026-12-29 BRT · não editar: altere o canónico -->

# /security-scan

Roda full security pipeline (Tier 2 equivalent):
- gosec (SAST)
- govulncheck (CVE Go deps)
- osv-scanner (CVE lockfiles)
- gitleaks (secrets)
- trivy fs (filesystem CVE)
- trivy image (container scan se imagem built)
- checkov + tfsec (IaC se Terraform mudou)
