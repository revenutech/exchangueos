package fxtr

import "encoding/xml"

// Namespace016 — pinned schema namespace for fxtr.016.001.05.
const Namespace016 = "urn:iso:std:iso:20022:tech:xsd:fxtr.016.001.05"

// ForeignExchangeTradeInstructionCancellationV05 — fxtr.016.001.05: cancels a
// trade instructed before by fxtr.014. The domain forbids cancelling once the
// trade is SETTLING (modules/trade/domain, FXTrade.Cancel).
//
// The rate is optional here and comes before the amounts, unlike fxtr.014/015.
// Omits NDFConds, TradgSdSttlmInstrs, CtrPtySdSttlmInstrs, OptnlGnlInf and
// RgltryRptg (all optional). An NDF needs NDFConds added first.
type ForeignExchangeTradeInstructionCancellationV05 struct {
	XMLName xml.Name `xml:"urn:iso:std:iso:20022:tech:xsd:fxtr.016.001.05 FXTradInstrCxl"`

	TradeInformation  TradeAgreement15          `xml:"TradInf"`
	TradingSide       TradePartyIdentification8 `xml:"TradgSdId"`
	CounterpartySide  TradePartyIdentification8 `xml:"CtrPtySdId"`
	AgreedRate        *AgreedRate3              `xml:"AgrdRate,omitempty"`
	TradeAmounts      AmountsAndValueDate6      `xml:"TradAmts"`
	SupplementaryData []SupplementaryData1      `xml:"SplmtryData,omitempty"`
}
