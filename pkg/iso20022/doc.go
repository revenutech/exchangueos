// Package iso20022 hosts ExchangeOS's ISO 20022 FX message toolkit.
//
// Coverage (16 schemas):
//
//	fxtr (8) — CLS variants: 008, 013, 014, 015, 016, 017
//	         — CFETS variants: 031, 034
//	admi (6) — CLS system events: 002, 004, 009, 010, 011  +  notification: 024
//	camt (1) — NetReport: 088
//	head (1) — BAH: 001 (no archived XSD yet; see registry/sources.go)
//
// Fifteen more were removed because their content had another meaning than the
// ISO 20022 one (Allenty 18054): camt.061-063, reda.060, 061, 066 and 067,
// fxtr.030, 032, 033 and 035-038, and admi.017. head.002 was removed too: it was
// registered as a "BAH acknowledgement", with no struct, no caller and no XSD.
//
// IMPORTANT: ISO 20022 publishes ONLY `fxtr` for FX trade messages. There is
// NO `fxti` and NO `fxmt` namespace. Quote/Amendment are internal-only Revenu
// services (gRPC) that translate to fxtr.014/015/016 (CLS) or fxtr.031/035/036
// (CFETS) on the boundary (035 and 036 have no struct yet).
//
// Submodules:
//
//	registry/    Version Registry — schema URN → version → struct factory
//	             Organisation Router — CLSBUS33 vs CFETS dispatcher
//	validator/   XSD + business-rule (SHACL-aligned) validators
//	marshaller/  Canonical XML marshal/unmarshal with namespace handling
//	fxtr/        Per-message Go structs (one file per CLS+CFETS variant)
//	admi/        Per-message Go structs (CLS system events)
//	camt/        Per-message Go structs (NetReport)
//
// XSDs are pinned by version in registry/sources.go and downloaded at build time
// (see scripts/download-xsd.sh) — never embedded as binary blobs in this package.
package iso20022
