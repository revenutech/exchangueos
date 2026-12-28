package registry

// Default catalog wiring for ExchangeOS — 16 schemas pinned by version.
// XSDs are NOT bundled in the binary; URLs feed scripts/download-xsd.sh + CI verification.
//
// References:
//   - ISO 20022 official: https://www.iso20022.org/iso-20022-message-definitions
//   - CLS: https://www.cls-group.com/products/cls-data/iso-20022/
//   - CFETS: https://www.chinamoney.com.cn/english/
//
// Versions follow the XSDs archived in ledgeros .base/knowledge/iso-20022,
// because no source in this repository says which version CLS or CFETS requires.
// A version changes only together with the struct, from the official XSD.
//
// head.001 is the exception: the archive has no XSD for it. The pinned .001.03
// is the version revenu-common/iso20022 (BAH) also uses; it is still to be
// checked against the official XSD.
//
// URLS ARE EXPLICIT LITERALS (no string concatenation). The download-xsd.sh
// script greps this file for `XSDSourceURL:` lines — if you add concatenation,
// you break the catalog tooling.

// Default returns a Registry pre-populated with the 16 ExchangeOS schemas.
func Default() *Registry {
	r := New()

	// ── fxtr CLS (6) ────────────────────────────────────────────────────
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessFXTR, MessageDef: "008", Variant: "001", Version: "07",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/fxtr/schemas/fxtr.008.001.07.xsd",
		Description:  "fxtr.008 — FX Trade Status Notification"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessFXTR, MessageDef: "013", Variant: "001", Version: "03",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/fxtr/schemas/fxtr.013.001.03.xsd",
		Description:  "fxtr.013 — FX Trade Withdrawal Notification"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessFXTR, MessageDef: "014", Variant: "001", Version: "05",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/fxtr/schemas/fxtr.014.001.05.xsd",
		Description:  "fxtr.014 — FX Trade Instruction"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessFXTR, MessageDef: "015", Variant: "001", Version: "05",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/fxtr/schemas/fxtr.015.001.05.xsd",
		Description:  "fxtr.015 — FX Trade Instruction Amendment"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessFXTR, MessageDef: "016", Variant: "001", Version: "05",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/fxtr/schemas/fxtr.016.001.05.xsd",
		Description:  "fxtr.016 — FX Trade Instruction Cancellation"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessFXTR, MessageDef: "017", Variant: "001", Version: "05",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/fxtr/schemas/fxtr.017.001.05.xsd",
		Description:  "fxtr.017 — FX Trade Status and Details Notification"})

	// ── fxtr CFETS (2) ──────────────────────────────────────────────────
	r.MustRegister(Descriptor{Organisation: OrgCFETS, Domain: BusinessFXTR, MessageDef: "031", Variant: "001", Version: "01",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/fxtr/schemas/fxtr.031.001.01.xsd",
		Description:  "fxtr.031 — FX Trade Capture Report (CFETS)"})
	r.MustRegister(Descriptor{Organisation: OrgCFETS, Domain: BusinessFXTR, MessageDef: "034", Variant: "001", Version: "01",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/fxtr/schemas/fxtr.034.001.01.xsd",
		Description:  "fxtr.034 — FX Trade Confirmation Request (CFETS)"})

	// ── admi CLS (5) ────────────────────────────────────────────────────
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessADMI, MessageDef: "002", Variant: "001", Version: "01",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/admi/schemas/admi.002.001.01.xsd",
		Description:  "admi.002 — Message Reject"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessADMI, MessageDef: "004", Variant: "001", Version: "02",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/admi/schemas/admi.004.001.02.xsd",
		Description:  "admi.004 — System Event Notification"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessADMI, MessageDef: "009", Variant: "001", Version: "02",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/admi/schemas/admi.009.001.02.xsd",
		Description:  "admi.009 — Static Data Request"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessADMI, MessageDef: "010", Variant: "001", Version: "02",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/admi/schemas/admi.010.001.02.xsd",
		Description:  "admi.010 — Static Data Report"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessADMI, MessageDef: "011", Variant: "001", Version: "01",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/admi/schemas/admi.011.001.01.xsd",
		Description:  "admi.011 — System Event Acknowledgement"})

	// ── camt CLS NetReport (1) ────────────────────────────────────────────
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessCAMT, MessageDef: "088", Variant: "001", Version: "03",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/camt/schemas/camt.088.001.03.xsd",
		Description:  "camt.088 — Net Report (CLS settlement summary)"})

	// ── head + supporting (2) ───────────────────────────────────────────
	r.MustRegister(Descriptor{Organisation: OrgISO, Domain: BusinessHEAD, MessageDef: "001", Variant: "001", Version: "03",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/head/schemas/head.001.001.03.xsd",
		Description:  "Business Application Header (BAH)"})
	r.MustRegister(Descriptor{Organisation: OrgCLS, Domain: BusinessADMI, MessageDef: "024", Variant: "001", Version: "01",
		XSDSourceURL: "https://www.iso20022.org/sites/default/files/documents/messages/admi/schemas/admi.024.001.01.xsd",
		Description:  "admi.024 — Notification of Correspondence (CLS member ops)"})

	return r
}
