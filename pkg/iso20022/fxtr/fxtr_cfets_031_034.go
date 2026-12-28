package fxtr

import "encoding/xml"

// CFETS post-trade messages, written from the official ISO 20022 XSDs.
//
// Coverage:
//
//	fxtr.031.001.01  ForeignExchangeTradeCaptureReport
//	fxtr.034.001.01  ForeignExchangeTradeConfirmationRequest
//
// Version .001.01 is the one in the ledgeros archive
// (.base/knowledge/iso-20022/fx/fxtr). A .001.02 of both is listed in the
// platform catalogue, but its XSD is not in the archive, and no source in this
// repository says which version CFETS requires.
//
// The other CFETS messages have no struct here (Allenty 18054). In ISO 20022
// their numbers mean: 032 capture report request, 033 capture report
// acknowledgement, 035 amendment and 036 cancellation of the confirmation
// request, 037 confirmation status advice, 038 acknowledgement of that advice.

// ─── Components shared by both messages ────────────────────────────────────

// Header23 — message header carried inside the business message.
type Header23 struct {
	FormatVersion   string                   `xml:"FrmtVrsn"` // up to 6 characters
	ExchangeID      string                   `xml:"XchgId"`   // up to 3 digits
	InitiatingParty GenericIdentification32  `xml:"InitgPty"`
	RecipientParty  *GenericIdentification32 `xml:"RcptPty,omitempty"`
	SequenceNumber  uint64                   `xml:"MsgSeqNb"`
	CreatedAt       ISODateTime              `xml:"CreDtTm"`
}

// GenericIdentification32 — party identifier of the header.
type GenericIdentification32 struct {
	ID        string `xml:"Id"`
	Type      string `xml:"Tp,omitempty"`
	Issuer    string `xml:"Issr,omitempty"`
	ShortName string `xml:"ShrtNm,omitempty"`
}

// MessageIdentification1 — identifier and creation instant.
type MessageIdentification1 struct {
	ID        string      `xml:"Id"`
	CreatedAt ISODateTime `xml:"CreDtTm"`
}

// Trade3 — FX economics.
//
// Omits FwdPts, FxgCcy, FxgDt, OptnInd, DltaInd and AssoctdTradRef (optional).
type Trade3 struct {
	ExecutionPrice                 Amount                   `xml:"ExctnPric"`
	LastQuantity                   Amount                   `xml:"LastQty"`
	SettlementType                 string                   `xml:"SttlmTp"` // SettlementDateCode, e.g. TTWO
	SettlementDate                 ISODate                  `xml:"SttlmDt"`
	ValuationRate                  AgreedRate3              `xml:"ValtnRate"`
	CalculatedCounterpartyQuantity Amount                   `xml:"ClctdCtrPtyCcyLastQty"`
	ValueDate                      ISODate                  `xml:"ValDt"`
	RiskAmount                     Amount                   `xml:"RskAmt"`
	SecurityID                     SecurityIdentification18 `xml:"SctyId"`
}

// SecurityIdentification18 — Source is one of CDCO, CFET, RICC, USDE.
type SecurityIdentification18 struct {
	Source string `xml:"SctyIdSrc"`
	ID     string `xml:"SctyId"`
}

// ─── fxtr.031.001.01 — ForeignExchangeTradeCaptureReport ───────────────────

// Namespace031 — pinned schema namespace for fxtr.031.001.01.
const Namespace031 = "urn:iso:std:iso:20022:tech:xsd:fxtr.031.001.01"

// ForeignExchangeTradeCaptureReportV01 — fxtr.031.001.01.
//
// Omits TradgSdId, CtrPtySdId, Ref, QryRjctRsn, TtlNbTrds and LastRptReqd (all
// optional): the two sides cannot be sent until the first two are added.
type ForeignExchangeTradeCaptureReportV01 struct {
	XMLName xml.Name `xml:"urn:iso:std:iso:20022:tech:xsd:fxtr.031.001.01 FXTradCaptrRpt"`

	Header            Header23                `xml:"Hdr"`
	ReportID          *MessageIdentification1 `xml:"RptId,omitempty"`
	TradeDetail       *Trade1                 `xml:"TradDtl,omitempty"`
	RequestResponder  bool                    `xml:"ReqRspndr"`
	RequestRejected   *bool                   `xml:"ReqRjctd,omitempty"`
	SupplementaryData []SupplementaryData1    `xml:"SplmtryData,omitempty"`
}

// Trade1 — the captured trade.
//
// Omits TradgCcy, SttlmCcy, PlcOfConf, TxTm, SwpLeg, Optn and PdctId (optional).
type Trade1 struct {
	TradeID        string      `xml:"TradId"`
	DateAndTime    ISODateTime `xml:"DtAndTm"`
	Product        string      `xml:"FXTradPdct,omitempty"` // FORW, NDFO, SPOT, SWAP
	TradingMethod  string      `xml:"TradgMtd"`             // TradingMethodType1Code, e.g. BITR
	TradingMode    string      `xml:"TradgMd,omitempty"`    // TradingModeType1Code, e.g. BILA
	ClearingMethod string      `xml:"ClrMtd"`               // GRNE, NEMA, NENE
	ExecutionType  string      `xml:"ExctnTp"`              // OrderStatus8Code, e.g. NEWW
	Symbol         string      `xml:"Symb"`
	FXDetails      *Trade3     `xml:"FXDtls,omitempty"`
}

// ─── fxtr.034.001.01 — ForeignExchangeTradeConfirmationRequest ─────────────

// Namespace034 — pinned schema namespace for fxtr.034.001.01.
const Namespace034 = "urn:iso:std:iso:20022:tech:xsd:fxtr.034.001.01"

// ForeignExchangeTradeConfirmationRequestV01 — fxtr.034.001.01.
type ForeignExchangeTradeConfirmationRequestV01 struct {
	XMLName xml.Name `xml:"urn:iso:std:iso:20022:tech:xsd:fxtr.034.001.01 FXTradConfReq"`

	Header            Header23               `xml:"Hdr"`
	RequestID         MessageIdentification1 `xml:"ReqId"`
	TradeDetail       Trade2                 `xml:"TradDtl"`
	ConfirmationType  string                 `xml:"ConfTp"` // CONF, CNRR, STAT
	QueryPeriod       Period4                `xml:"QryPrd"`
	QueryStartNumber  string                 `xml:"QryStartNb"`
	QueryTradeStatus  string                 `xml:"QryTradSts"` // QAST, QCTR, QCIR, QETR, QNTR, QRTR
	SupplementaryData []SupplementaryData1   `xml:"SplmtryData,omitempty"`
}

// Trade2 — the trade to confirm.
//
// Omits TradgCcy, SttlmCcy, TradgMtd, PlcOfConf, SwpLeg, PdctId and
// AssoctdTradRef (optional).
type Trade2 struct {
	TradeID        string  `xml:"TradId"`
	TradeDate      ISODate `xml:"TradDt"`
	Product        string  `xml:"FXTradPdct"` // FORW, NDFO, SPOT, SWAP
	TradingMode    string  `xml:"TradgMd"`    // TradingModeType1Code, e.g. BILA
	ClearingMethod string  `xml:"ClrMtd"`     // GRNE, NEMA, NENE
	Symbol         string  `xml:"Symb,omitempty"`
	FXDetails      *Trade3 `xml:"FXDtls,omitempty"`
}

// Period4 — start and end of the query.
type Period4 struct {
	Start DateFormat18Choice `xml:"StartDt"`
	End   DateFormat18Choice `xml:"EndDt"`
}

// DateFormat18Choice — xs:choice; set exactly one field.
type DateFormat18Choice struct {
	Date         *DateAndDateTimeChoice `xml:"Dt,omitempty"`
	NotSpecified string                 `xml:"NotSpcfdDt,omitempty"` // UKWN, ONGO
}

// DateAndDateTimeChoice — xs:choice; set exactly one field.
type DateAndDateTimeChoice struct {
	Date     *ISODate     `xml:"Dt,omitempty"`
	DateTime *ISODateTime `xml:"DtTm,omitempty"`
}
