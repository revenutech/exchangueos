package fxtr

import (
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// ─────────────────────────────────────────────────────────────────────────────
// Amount — ActiveCurrencyAndAmount / ActiveOrHistoricCurrencyAndAmount
//   <Amt Ccy="USD">1234567.89</Amt>
// ─────────────────────────────────────────────────────────────────────────────

type Amount struct {
	Currency string          `xml:"Ccy,attr"`
	Value    decimal.Decimal `xml:",chardata"`
}

func (a Amount) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if a.Currency != "" {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "Ccy"}, Value: a.Currency})
	}
	if err := e.EncodeToken(start); err != nil {
		return err
	}
	if err := e.EncodeToken(xml.CharData(a.Value.String())); err != nil {
		return err
	}
	return e.EncodeToken(start.End())
}

func (a *Amount) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	for _, attr := range start.Attr {
		if attr.Name.Local == "Ccy" {
			a.Currency = attr.Value
		}
	}
	var raw string
	if err := d.DecodeElement(&raw, &start); err != nil {
		return err
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		a.Value = decimal.Zero
		return nil
	}
	v, err := decimal.NewFromString(raw)
	if err != nil {
		return fmt.Errorf("fxtr.Amount: %w", err)
	}
	a.Value = v
	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Rate — BaseOneRate / PercentageRate
//   <Rate>1.0843</Rate>
// ─────────────────────────────────────────────────────────────────────────────

type Rate struct{ Value decimal.Decimal }

func (r Rate) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	return e.EncodeElement(r.Value.String(), start)
}

func (r *Rate) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var raw string
	if err := d.DecodeElement(&raw, &start); err != nil {
		return err
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		r.Value = decimal.Zero
		return nil
	}
	v, err := decimal.NewFromString(raw)
	if err != nil {
		return fmt.Errorf("fxtr.Rate: %w", err)
	}
	r.Value = v
	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// ISODate — yyyy-MM-dd
// ─────────────────────────────────────────────────────────────────────────────

type ISODate struct{ Time time.Time }

const isoDateLayout = "2006-01-02"

func (t ISODate) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	return e.EncodeElement(t.Time.UTC().Format(isoDateLayout), start)
}

func (t *ISODate) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var raw string
	if err := d.DecodeElement(&raw, &start); err != nil {
		return err
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	v, err := time.Parse(isoDateLayout, raw)
	if err != nil {
		return fmt.Errorf("fxtr.ISODate: %w", err)
	}
	t.Time = v
	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// ISODateTime — yyyy-MM-ddTHH:mm:ss(.fff)Z
// ─────────────────────────────────────────────────────────────────────────────

type ISODateTime struct{ Time time.Time }

func (t ISODateTime) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	return e.EncodeElement(t.Time.UTC().Format(time.RFC3339Nano), start)
}

func (t *ISODateTime) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var raw string
	if err := d.DecodeElement(&raw, &start); err != nil {
		return err
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	v, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		// fallback to non-nano variant
		v, err = time.Parse(time.RFC3339, raw)
		if err != nil {
			return fmt.Errorf("fxtr.ISODateTime: %w", err)
		}
	}
	t.Time = v
	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Components shared by the CLS messages (fxtr.008, 014, 015, 016, 017).
//
// Names, element names, order and cardinality come from the official XSDs. A
// comment says which optional elements are left out; no other name is allowed.
// ─────────────────────────────────────────────────────────────────────────────

// PartyIdentification242Choice — xs:choice; set exactly one field.
type PartyIdentification242Choice struct {
	NameAndAddress *NameAndAddress8        `xml:"NmAndAdr,omitempty"`
	AnyBIC         *PartyIdentification265 `xml:"AnyBIC,omitempty"`
	PartyID        *PartyIdentification266 `xml:"PtyId,omitempty"`
}

// NameAndAddress8 — omits Adr and AltrntvIdr (optional).
type NameAndAddress8 struct {
	Name string `xml:"Nm"`
}

// PartyIdentification265 — BIC plus alternative identifiers.
type PartyIdentification265 struct {
	AnyBIC         string   `xml:"AnyBIC"`
	AlternativeIDs []string `xml:"AltrntvIdr,omitempty"`
}

// PartyIdentification266 — omits AcctNb, Adr and ClrSysId (optional).
type PartyIdentification266 struct {
	PartyName string                  `xml:"PtyNm,omitempty"`
	AnyBIC    *PartyIdentification265 `xml:"AnyBIC,omitempty"`
	LEI       string                  `xml:"LglNttyIdr,omitempty"`
}

// TradePartyIdentification8 — one side of the trade; omits FndId (optional).
type TradePartyIdentification8 struct {
	SubmittingParty PartyIdentification242Choice  `xml:"SubmitgPty"`
	TradeParty      *PartyIdentification242Choice `xml:"TradPty,omitempty"`
}

// CurrencyOrDigitalTokenAmount1Choice — only the currency branch (Amt). The
// other branch, DgtlTknAmt, is left out: exchangeos trades currencies.
//
// The XSD allows at most 18 digits, 5 of them after the point.
type CurrencyOrDigitalTokenAmount1Choice struct {
	Amount Amount `xml:"Amt"`
}

// AmountsAndValueDate6 — the two legs, seen from the trading side.
type AmountsAndValueDate6 struct {
	TradingSideBuyAmount  CurrencyOrDigitalTokenAmount1Choice `xml:"TradgSdBuyAmt"`
	TradingSideSellAmount CurrencyOrDigitalTokenAmount1Choice `xml:"TradgSdSellAmt"`
	SettlementDate        ISODate                             `xml:"SttlmDt"`
}

// AgreedRate3 — the rate as units of QuotedCurrency for one UnitCurrency.
//
// The XSD allows at most 11 digits, 10 of them after the point.
type AgreedRate3 struct {
	ExchangeRate   Rate   `xml:"XchgRate"`
	UnitCurrency   string `xml:"UnitCcy,omitempty"`
	QuotedCurrency string `xml:"QtdCcy,omitempty"`
}

// MatchingSystemReference1Choice — xs:choice; set exactly one field.
type MatchingSystemReference1Choice struct {
	MatchingSysUniqueRef string `xml:"MtchgSysUnqRef,omitempty"`
	RelatedRef           string `xml:"RltdRef,omitempty"`
}

// TradeAgreement15 — trade reference of an amendment or a cancellation.
type TradeAgreement15 struct {
	TradeDate                    ISODate                        `xml:"TradDt"`
	OriginatorRef                string                         `xml:"OrgtrRef"`
	MatchingSystemRef            MatchingSystemReference1Choice `xml:"MtchgSysRef"`
	CommonRef                    string                         `xml:"CmonRef,omitempty"`
	AmendOrCancelReason          string                         `xml:"AmdOrCclRsn,omitempty"`
	OperationType                string                         `xml:"OprTp,omitempty"`
	OperationScope               string                         `xml:"OprScp,omitempty"`
	ProductType                  string                         `xml:"PdctTp,omitempty"`
	SettlementSessionID          string                         `xml:"SttlmSsnIdr,omitempty"`
	PaymentVersusPaymentRequired *bool                          `xml:"PmtVrssPmtInd,omitempty"`
}

// TradeStatus6Code — current status of a trade in the matching system.
type TradeStatus6Code string

// Values of TradeStatus6Code. The XSD lists the codes without their names.
const (
	StatusINVA TradeStatus6Code = "INVA"
	StatusFMTC TradeStatus6Code = "FMTC"
	StatusSMAP TradeStatus6Code = "SMAP"
	StatusRJCT TradeStatus6Code = "RJCT"
	StatusRSCD TradeStatus6Code = "RSCD"
	StatusSTLD TradeStatus6Code = "STLD"
	StatusSPLI TradeStatus6Code = "SPLI"
	StatusUMTC TradeStatus6Code = "UMTC"
	StatusSMAT TradeStatus6Code = "SMAT"
	StatusFUMT TradeStatus6Code = "FUMT"
	StatusNETT TradeStatus6Code = "NETT"
	StatusPFIX TradeStatus6Code = "PFIX"
	StatusOMTC TradeStatus6Code = "OMTC"
)

// Status27Choice — xs:choice; set exactly one field.
type Status27Choice struct {
	Code        TradeStatus6Code `xml:"Cd,omitempty"`
	Proprietary string           `xml:"Prtry,omitempty"`
}

// Status28Choice — xs:choice; Code is a TradeStatus7Code (INVA, UMTC, FMTC,
// SMAT, SUSP, SMAP, PFIX, FUMT).
type Status28Choice struct {
	Code        string `xml:"Cd,omitempty"`
	Proprietary string `xml:"Prtry,omitempty"`
}

// StatusAndSubStatus2 — status plus an optional 4-character sub-status.
type StatusAndSubStatus2 struct {
	StatusCode    Status27Choice `xml:"StsCd"`
	SubStatusCode string         `xml:"SubStsCd,omitempty"`
}
