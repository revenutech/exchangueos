package fxtr

import "encoding/xml"

// CFETS PTPP (Post-Trade Processing Platform) fxtr family — variant `.001.02`.
// References: https://www.chinamoney.com.cn/english/  (CFETS publications).
//
// Coverage:
//
//	fxtr.031 Trade Capture Request       (member → CFETS)
//	fxtr.034 Trade Confirmation Request  (member → CFETS)
//
// The other CFETS messages have no struct here (Allenty 18054). In ISO 20022
// their numbers mean: 032 capture report request, 033 capture report
// acknowledgement, 035 amendment and 036 cancellation of the confirmation
// request, 037 confirmation status advice, 038 acknowledgement of that advice.

// ─────────────────────────────────────────────────────────────────────────────
// Shared CFETS payload — both messages carry the same trade identification +
// economics block.
// ─────────────────────────────────────────────────────────────────────────────

// CFETSTradeIdentification — CFETS uses its own deal id alongside the submitter's ref.
type CFETSTradeIdentification struct {
	CFETSDealID  string      `xml:"CfetDealId"` // 16-char CFETS deal id
	SubmitterRef string      `xml:"SubmRef,omitempty"`
	CapturedAt   ISODateTime `xml:"CaptrDtTm,omitempty"`
}

// CFETSEconomics — common trade economics block.
type CFETSEconomics struct {
	TradeDate  ISODate       `xml:"TradDt"`
	ValueDate  ISODate       `xml:"ValDt"`
	TradedAmts TradedAmounts `xml:"TraddAmts"`
	AgreedRate AgreedRate    `xml:"AgrdRate"`
}

// ─── fxtr.031.001.02 — Trade Capture Request ───────────────────────────────

const Namespace031 = "urn:iso:std:iso:20022:tech:xsd:fxtr.031.001.02"

type FXTradeCaptureRequest031V02 struct {
	XMLName xml.Name `xml:"urn:iso:std:iso:20022:tech:xsd:fxtr.031.001.02 FXTradCaptrReq"`

	TradeID  CFETSTradeIdentification `xml:"TradId"`
	Trading  SideIdentification       `xml:"TradgSdIdr"`
	Counterp SideIdentification       `xml:"CtrPtySdIdr"`
	Econ     CFETSEconomics           `xml:"Econs"`
}

// ─── fxtr.034.001.02 — Trade Confirmation Request ──────────────────────────

const Namespace034 = "urn:iso:std:iso:20022:tech:xsd:fxtr.034.001.02"

type FXTradeConfirmationRequest034V02 struct {
	XMLName xml.Name `xml:"urn:iso:std:iso:20022:tech:xsd:fxtr.034.001.02 FXTradConfReq"`

	TradeID  CFETSTradeIdentification `xml:"TradId"`
	Trading  SideIdentification       `xml:"TradgSdIdr"`
	Counterp SideIdentification       `xml:"CtrPtySdIdr"`
	Econ     CFETSEconomics           `xml:"Econs"`
}
