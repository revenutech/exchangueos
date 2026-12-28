package fxtr

import "encoding/xml"

// Namespace015 — pinned schema namespace for fxtr.015.001.05.
const Namespace015 = "urn:iso:std:iso:20022:tech:xsd:fxtr.015.001.05"

// ForeignExchangeTradeInstructionAmendmentV05 — fxtr.015.001.05: amends a trade
// instructed before by fxtr.014. The 4-eyes gate of RN_FX_013 runs in the
// application layer; the message has no field for it.
//
// Omits NDFConds, TradgSdSttlmInstrs, CtrPtySdSttlmInstrs, OptnlGnlInf and
// RgltryRptg (all optional). An NDF needs NDFConds added first.
type ForeignExchangeTradeInstructionAmendmentV05 struct {
	XMLName xml.Name `xml:"urn:iso:std:iso:20022:tech:xsd:fxtr.015.001.05 FXTradInstrAmdmnt"`

	TradeInformation  TradeAgreement15          `xml:"TradInf"`
	TradingSide       TradePartyIdentification8 `xml:"TradgSdId"`
	CounterpartySide  TradePartyIdentification8 `xml:"CtrPtySdId"`
	TradeAmounts      AmountsAndValueDate6      `xml:"TradAmts"`
	AgreedRate        AgreedRate3               `xml:"AgrdRate"`
	SupplementaryData []SupplementaryData1      `xml:"SplmtryData,omitempty"`
}
