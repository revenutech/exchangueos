package registry

// Default catalog wiring for ExchangeOS — 17 schemas pinned by version.
// XSDs are NOT bundled in the binary; URLs feed scripts/download-xsd.sh + CI verification.
//
// References:
//   - ISO 20022 official: https://www.iso20022.org/iso-20022-message-definitions
//   - CLS: https://www.cls-group.com/products/cls-data/iso-20022/
//   - CFETS: https://www.chinamoney.com.cn/english/
//
// Versions chosen are the latest stable as of 2026-05-24 — bump deliberately
// when CLS / CFETS publish new variants.
//
// URLS ARE EXPLICIT LITERALS (no string concatenation). The download-xsd.sh
// script greps this file for `XSDSourceURL:` lines — if you add concatenation,
// you break the catalog tooling.

// Default returns a Registry pre-populated with the 17 ExchangeOS schemas.
func Default() *Registry {
	r := New()

	// ── fxtr CLS (6) ────────────────────────────────────────────────────
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessFXTR, MessageDef: "008", Variant: "001", Version: "07",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/fxtr/schemas/fxtr.008.001.07.xsd",
		Description:  "Foreign Exchange Trade Notification (CLS settlement queue)"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessFXTR, MessageDef: "013", Variant: "001", Version: "03",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/fxtr/schemas/fxtr.013.001.03.xsd",
		Description:  "Trade Withdrawal Notification (CLS)"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessFXTR, MessageDef: "014", Variant: "001", Version: "05",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/fxtr/schemas/fxtr.014.001.05.xsd",
		Description:  "FX Trade Capture Confirmation (CLS) — primary spot/forward confirmation"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessFXTR, MessageDef: "015", Variant: "001", Version: "05",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/fxtr/schemas/fxtr.015.001.05.xsd",
		Description:  "FX Trade Amendment Confirmation (CLS)"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessFXTR, MessageDef: "016", Variant: "001", Version: "05",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/fxtr/schemas/fxtr.016.001.05.xsd",
		Description:  "FX Trade Cancellation Confirmation (CLS)"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessFXTR, MessageDef: "017", Variant: "001", Version: "05",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/fxtr/schemas/fxtr.017.001.05.xsd",
		Description:  "FX Trade Status Report (CLS)"})

	// ── fxtr CFETS (2) ──────────────────────────────────────────────────
	r.MustRegister(Descriptor{Organisation: OrgCFETS, Domain: BusinessFXTR, MessageDef: "031", Variant: "001", Version: "02",
		XSDSourceURL: "https://www.chinamoney.com.cn/iso/fxtr.031.001.02.xsd",
		Description:  "CFETS Trade Capture Request (PTPP)"})
	r.MustRegister(Descriptor{Organisation: OrgCFETS, Domain: BusinessFXTR, MessageDef: "034", Variant: "001", Version: "02",
		XSDSourceURL: "https://www.chinamoney.com.cn/iso/fxtr.034.001.02.xsd",
		Description:  "CFETS Trade Confirmation Request"})

	// ── admi CLS (5) ────────────────────────────────────────────────────
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessADMI, MessageDef: "002", Variant: "001", Version: "01",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/admi/schemas/admi.002.001.01.xsd",
		Description:  "admi.002 — Message Reject"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessADMI, MessageDef: "004", Variant: "001", Version: "02",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/admi/schemas/admi.004.001.02.xsd",
		Description:  "admi.004 — System Event Notification"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessADMI, MessageDef: "009", Variant: "001", Version: "01",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/admi/schemas/admi.009.001.01.xsd",
		Description:  "admi.009 — Static Data Request"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessADMI, MessageDef: "010", Variant: "001", Version: "01",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/admi/schemas/admi.010.001.01.xsd",
		Description:  "admi.010 — Static Data Report"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessADMI, MessageDef: "011", Variant: "001", Version: "01",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/admi/schemas/admi.011.001.01.xsd",
		Description:  "admi.011 — System Event Acknowledgement"})

	// ── camt CLS NetReport (1) ────────────────────────────────────────────
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessCAMT, MessageDef: "088", Variant: "001", Version: "03",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/camt/schemas/camt.088.001.03.xsd",
		Description:  "camt.088 — Net Report (CLS settlement summary)"})

	// ── head + supporting (3) ───────────────────────────────────────────
	r.MustRegister(Descriptor{Organisation: OrgISO, Domain: BusinessHEAD, MessageDef: "001", Variant: "001", Version: "03",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/head/schemas/head.001.001.03.xsd",
		Description:  "Business Application Header (BAH)"})
	r.MustRegister(Descriptor{Organisation: OrgISO, Domain: BusinessHEAD, MessageDef: "002", Variant: "001", Version: "01",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/head/schemas/head.002.001.01.xsd",
		Description:  "BAH Acknowledgement"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessADMI, MessageDef: "024", Variant: "001", Version: "01",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/admi/schemas/admi.024.001.01.xsd",
		Description:  "admi.024 — Notification of Correspondence (CLS member ops)"})

	return r
}
