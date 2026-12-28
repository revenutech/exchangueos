package fxtr_test

import (
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/revenutech/exchangeos/pkg/iso20022/fxtr"
	"github.com/revenutech/exchangeos/pkg/iso20022/marshaller"
	"github.com/revenutech/exchangeos/pkg/iso20022/registry"
)

func sampleFxtr014() fxtr.ForeignExchangeTradeInstructionV05 {
	// Midnight, not 14:00. TradDt and SttlmDt are ISODate (ISO 20022 date, no
	// time of day), so the marshaller correctly drops any time component —
	// seeding one made the round-trip comparison fail against the marshaller
	// doing the right thing.
	tradeDate := time.Date(2026, 5, 24, 0, 0, 0, 0, time.UTC)
	return fxtr.ForeignExchangeTradeInstructionV05{
		TradeInformation: fxtr.TradeAgreement14{
			TradeDate:     fxtr.ISODate{Time: tradeDate},
			OriginatorRef: "OURREF-001",
			CommonRef:     "CLS-CMN-9999",
		},
		TradingSide: fxtr.TradePartyIdentification8{
			SubmittingParty: fxtr.PartyIdentification242Choice{
				PartyID: &fxtr.PartyIdentification266{
					PartyName: "Deutsche Bank AG",
					AnyBIC:    &fxtr.PartyIdentification265{AnyBIC: "DEUTDEFF"},
					LEI:       "7LTWFZYICNSX8D621K86",
				},
			},
		},
		CounterpartySide: anyBICSide("CHASUS33"),
		TradeAmounts: fxtr.AmountsAndValueDate6{
			TradingSideBuyAmount:  fxtr.CurrencyOrDigitalTokenAmount1Choice{Amount: fxtr.Amount{Currency: "EUR", Value: decimal.NewFromInt(1_000_000)}},
			TradingSideSellAmount: fxtr.CurrencyOrDigitalTokenAmount1Choice{Amount: fxtr.Amount{Currency: "USD", Value: decimal.RequireFromString("1080123.45678")}},
			SettlementDate:        fxtr.ISODate{Time: tradeDate.Add(48 * time.Hour)},
		},
		AgreedRate: fxtr.AgreedRate3{
			ExchangeRate:   fxtr.Rate{Value: decimal.RequireFromString("1.0801234567")},
			UnitCurrency:   "EUR",
			QuotedCurrency: "USD",
		},
	}
}

func TestRoundTrip_Fxtr014_ViaMarshaller(t *testing.T) {
	reg := registry.Default()
	desc, ok := reg.LookupByURN(fxtr.Namespace014)
	if !ok {
		t.Fatalf("registry lookup miss for %s", fxtr.Namespace014)
	}

	in := sampleFxtr014()
	header := marshaller.BAH{
		From:      "DEUTDEFF",
		To:        "CLSBUS33",
		BizMsgIdr: "BIZ-T-2026-0001",
		CreDt:     "2026-05-24T14:00:00Z",
	}

	raw, err := marshaller.Marshal(desc, header, in, marshaller.MarshalOptions{Indent: "  "})
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	xmlStr := string(raw)

	// Sanity checks on the envelope.
	for _, want := range []string{
		"<?xml",
		"BusinessMessage",
		"AppHdr",
		"BizMsgIdr",
		"DEUTDEFF",
		"CLSBUS33",
		"MsgDefIdr",
		"fxtr.014.001.05",
		"FXTradInstr",
		"1.0801234567",
		"1080123.45678",
		"EUR",
		"USD",
		"2026-05-24",
	} {
		if !strings.Contains(xmlStr, want) {
			t.Errorf("envelope missing %q\n--- xml ---\n%s", want, xmlStr)
		}
	}

	// Round-trip via marshaller.Unmarshal — populates BAH + body.
	var out fxtr.ForeignExchangeTradeInstructionV05
	gotDesc, gotHdr, err := marshaller.Unmarshal(reg, raw, &out)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if gotDesc.URN() != desc.URN() {
		t.Errorf("descriptor URN: got %s want %s", gotDesc.URN(), desc.URN())
	}
	if gotHdr.BizMsgIdr != header.BizMsgIdr {
		t.Errorf("BizMsgIdr round-trip: got %s want %s", gotHdr.BizMsgIdr, header.BizMsgIdr)
	}
	if got, want := gotHdr.MsgDefIdr, "fxtr.014.001.05"; got != want {
		t.Errorf("MsgDefIdr: got %s want %s", got, want)
	}

	// Body equality checks (don't require full struct equality — focus on the dealt values).
	if got, want := out.TradeInformation.OriginatorRef, in.TradeInformation.OriginatorRef; got != want {
		t.Errorf("OriginatorRef: got %s want %s", got, want)
	}
	if got, want := out.TradeAmounts.TradingSideBuyAmount.Amount.Value, in.TradeAmounts.TradingSideBuyAmount.Amount.Value; !got.Equal(want) {
		t.Errorf("BuyAmount: got %s want %s", got, want)
	}
	if got, want := out.TradeAmounts.TradingSideSellAmount.Amount.Value, in.TradeAmounts.TradingSideSellAmount.Amount.Value; !got.Equal(want) {
		t.Errorf("SellAmount: got %s want %s", got, want)
	}
	if got, want := out.AgreedRate.ExchangeRate.Value, in.AgreedRate.ExchangeRate.Value; !got.Equal(want) {
		t.Errorf("Rate: got %s want %s", got, want)
	}
	if got, want := out.TradeInformation.TradeDate.Time, in.TradeInformation.TradeDate.Time; !got.Equal(want) {
		t.Errorf("TradeDate: got %v want %v", got, want)
	}
	if got, want := out.TradeAmounts.SettlementDate.Time, in.TradeAmounts.SettlementDate.Time; !got.Equal(want) {
		t.Errorf("SettlementDate: got %v want %v", got, want)
	}
	party := out.TradingSide.SubmittingParty.PartyID
	if party == nil || party.AnyBIC == nil || party.AnyBIC.AnyBIC != "DEUTDEFF" {
		t.Errorf("Trading-side BIC: got %+v want DEUTDEFF", party)
	}
}

func TestUnmarshal_UnknownURN_ReturnsError(t *testing.T) {
	reg := registry.Default()
	bogus := []byte(`<?xml version="1.0"?>
<BusinessMessage xmlns="urn:iso:std:iso:20022:tech:xsd:head.001.001.03">
  <AppHdr>
    <Fr><FIId><FinInstnId><BICFI>DEUTDEFF</BICFI></FinInstnId></FIId></Fr>
    <To><FIId><FinInstnId><BICFI>CLSBUS33</BICFI></FinInstnId></FIId></To>
    <BizMsgIdr>BIZ-X</BizMsgIdr>
    <MsgDefIdr>fxtr.999.001.99</MsgDefIdr>
    <CreDt>2026-05-24T14:00:00Z</CreDt>
  </AppHdr>
  <Body/>
</BusinessMessage>`)
	_, _, err := marshaller.Unmarshal(reg, bogus, nil)
	if err == nil || !strings.Contains(err.Error(), "unknown URN") {
		t.Fatalf("expected unknown-URN error, got %v", err)
	}
}
