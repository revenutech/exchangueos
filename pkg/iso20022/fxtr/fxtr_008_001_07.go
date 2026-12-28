package fxtr

import "encoding/xml"

// Namespace008 — pinned schema namespace for fxtr.008.001.07.
const Namespace008 = "urn:iso:std:iso:20022:tech:xsd:fxtr.008.001.07"

// ForeignExchangeTradeStatusNotificationV07 — fxtr.008.001.07: the matching
// system tells a participant the status of one trade.
//
// Omits RgltryRptg (optional).
type ForeignExchangeTradeStatusNotificationV07 struct {
	XMLName xml.Name `xml:"urn:iso:std:iso:20022:tech:xsd:fxtr.008.001.07 FXTradStsNtfctn"`

	TradeData         TradeData15          `xml:"TradData"`
	SupplementaryData []SupplementaryData1 `xml:"SplmtryData,omitempty"`
}

// TradeData15 — identification and status of the trade.
type TradeData15 struct {
	MessageID                 string              `xml:"MsgId"`
	OriginatorRef             string              `xml:"OrgtrRef,omitempty"`
	MatchingSysUniqueRef      string              `xml:"MtchgSysUnqRef"`
	MatchingSysMatchingRef    string              `xml:"MtchgSysMtchgRef,omitempty"`
	MatchingSysMatchedSideRef string              `xml:"MtchgSysMtchdSdRef,omitempty"`
	StatusOriginator          string              `xml:"StsOrgtr,omitempty"`
	CurrentStatus             StatusAndSubStatus2 `xml:"CurSts"`
	CurrentStatusSubType      string              `xml:"CurStsSubTp,omitempty"` // SMDY
	CurrentStatusAt           *ISODateTime        `xml:"CurStsDtTm,omitempty"`
	PreviousStatus            *Status28Choice     `xml:"PrvsSts,omitempty"`
	PreviousStatusSubType     string              `xml:"PrvsStsSubTp,omitempty"` // SMDY
	PreviousStatusAt          *ISODateTime        `xml:"PrvsStsDtTm,omitempty"`
	ProductType               string              `xml:"PdctTp,omitempty"`
	SettlementSessionID       string              `xml:"SttlmSsnIdr,omitempty"`
	SplitTrade                *bool               `xml:"SpltTradInd,omitempty"`
}
