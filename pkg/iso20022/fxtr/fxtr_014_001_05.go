package fxtr

import "encoding/xml"

// Namespace014 — pinned schema namespace for fxtr.014.001.05.
const Namespace014 = "urn:iso:std:iso:20022:tech:xsd:fxtr.014.001.05"

// ForeignExchangeTradeInstructionV05 — fxtr.014.001.05: a participant instructs
// a new trade to the matching system.
//
// Omits NDFConds, TradgSdSttlmInstrs, CtrPtySdSttlmInstrs, OptnlGnlInf and
// RgltryRptg (all optional). An NDF needs NDFConds added first.
type ForeignExchangeTradeInstructionV05 struct {
	XMLName xml.Name `xml:"urn:iso:std:iso:20022:tech:xsd:fxtr.014.001.05 FXTradInstr"`

	TradeInformation  TradeAgreement14          `xml:"TradInf"`
	TradingSide       TradePartyIdentification8 `xml:"TradgSdId"`
	CounterpartySide  TradePartyIdentification8 `xml:"CtrPtySdId"`
	TradeAmounts      AmountsAndValueDate6      `xml:"TradAmts"`
	AgreedRate        AgreedRate3               `xml:"AgrdRate"`
	SupplementaryData []SupplementaryData1      `xml:"SplmtryData,omitempty"`
}

// TradeAgreement14 — trade date and references.
type TradeAgreement14 struct {
	TradeDate                    ISODate `xml:"TradDt"`
	OriginatorRef                string  `xml:"OrgtrRef"`
	CommonRef                    string  `xml:"CmonRef,omitempty"`
	OperationType                string  `xml:"OprTp,omitempty"`
	OperationScope               string  `xml:"OprScp,omitempty"`
	ProductType                  string  `xml:"PdctTp,omitempty"`
	SettlementSessionID          string  `xml:"SttlmSsnIdr,omitempty"`
	PaymentVersusPaymentRequired *bool   `xml:"PmtVrssPmtInd,omitempty"`
}
