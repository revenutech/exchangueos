package fxtr

import "encoding/xml"

// Namespace017 — pinned schema namespace for fxtr.017.001.05.
const Namespace017 = "urn:iso:std:iso:20022:tech:xsd:fxtr.017.001.05"

// ForeignExchangeTradeStatusAndDetailsNotificationV05 — fxtr.017.001.05: status
// of one trade together with its details.
//
// Omits NDFConds, TradgSdSttlmInstrs, CtrPtySdSttlmInstrs, GnlInf, SpltTradInf
// and RgltryRptg (all optional).
type ForeignExchangeTradeStatusAndDetailsNotificationV05 struct {
	XMLName xml.Name `xml:"urn:iso:std:iso:20022:tech:xsd:fxtr.017.001.05 FXTradStsAndDtlsNtfctn"`

	StatusDetails     TradeData14               `xml:"StsDtls"`
	TradeInformation  TradeAgreement12          `xml:"TradInf"`
	TradingSide       TradePartyIdentification8 `xml:"TradgSdId"`
	CounterpartySide  TradePartyIdentification8 `xml:"CtrPtySdId"`
	TradeAmounts      AmountsAndValueDate6      `xml:"TradAmts"`
	AgreedRate        AgreedRate3               `xml:"AgrdRate"`
	SupplementaryData []SupplementaryData1      `xml:"SplmtryData,omitempty"`
}

// TradeData14 — status of the trade in the matching system.
type TradeData14 struct {
	MatchingSysUniqueRef      string              `xml:"MtchgSysUnqRef"`
	MatchingSysMatchingRef    string              `xml:"MtchgSysMtchgRef,omitempty"`
	MatchingSysMatchedSideRef string              `xml:"MtchgSysMtchdSdRef,omitempty"`
	StatusOriginator          string              `xml:"StsOrgtr,omitempty"`
	CurrentStatus             StatusAndSubStatus2 `xml:"CurSts"`
	CurrentStatusSubType      string              `xml:"CurStsSubTp,omitempty"` // SMDY
	CurrentStatusAt           *ISODateTime        `xml:"CurStsDtTm,omitempty"`
	PreviousStatus            *Status28Choice     `xml:"PrvsSts,omitempty"`
	AllegedTrade              *bool               `xml:"AllgdTrad,omitempty"`
	PreviousStatusSubType     string              `xml:"PrvsStsSubTp,omitempty"` // SMDY
}

// TradeAgreement12 — trade date and references of the notified trade.
type TradeAgreement12 struct {
	TradeDate                    ISODate `xml:"TradDt"`
	MessageID                    string  `xml:"MsgId"`
	OriginatorRef                string  `xml:"OrgtrRef"`
	CommonRef                    string  `xml:"CmonRef,omitempty"`
	AmendOrCancelReason          string  `xml:"AmdOrCclRsn,omitempty"`
	RelatedRef                   string  `xml:"RltdRef,omitempty"`
	ProductType                  string  `xml:"PdctTp,omitempty"`
	OperationType                string  `xml:"OprTp,omitempty"`
	OperationScope               string  `xml:"OprScp,omitempty"`
	SettlementSessionID          string  `xml:"SttlmSsnIdr,omitempty"`
	SplitTrade                   bool    `xml:"SpltTradInd"`
	PaymentVersusPaymentRequired *bool   `xml:"PmtVrssPmtInd,omitempty"`
}
