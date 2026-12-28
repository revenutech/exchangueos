package fxtr_test

import (
	"encoding/xml"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/revenutech/exchangeos/pkg/iso20022/fxtr"
)

func anyBICSide(bic string) fxtr.TradePartyIdentification8 {
	return fxtr.TradePartyIdentification8{
		SubmittingParty: fxtr.PartyIdentification242Choice{
			AnyBIC: &fxtr.PartyIdentification265{AnyBIC: bic},
		},
	}
}

// conformityCase pins what the official XSD requires of one message: want is
// the full element sequence of the sample, copied by hand from the XSD order.
type conformityCase struct {
	id   string
	msg  any
	want string
}

func conformityCases() []conformityCase {
	day := fxtr.ISODate{Time: time.Date(2026, 5, 26, 0, 0, 0, 0, time.UTC)}
	at := fxtr.ISODateTime{Time: time.Date(2026, 5, 24, 14, 0, 0, 0, time.UTC)}
	rate := fxtr.AgreedRate3{ExchangeRate: fxtr.Rate{Value: decimal.RequireFromString("1.0801")}, UnitCurrency: "EUR", QuotedCurrency: "USD"}
	eur := fxtr.Amount{Currency: "EUR", Value: decimal.NewFromInt(1_000_000)}
	usd := fxtr.Amount{Currency: "USD", Value: decimal.NewFromInt(1_080_100)}
	amounts := fxtr.AmountsAndValueDate6{
		TradingSideBuyAmount:  fxtr.CurrencyOrDigitalTokenAmount1Choice{Amount: eur},
		TradingSideSellAmount: fxtr.CurrencyOrDigitalTokenAmount1Choice{Amount: usd},
		SettlementDate:        day,
	}
	ours, theirs := anyBICSide("DEUTDEFF"), anyBICSide("CHASUS33")
	settled := fxtr.StatusAndSubStatus2{StatusCode: fxtr.Status27Choice{Code: fxtr.StatusSTLD}}
	change := fxtr.TradeAgreement15{
		TradeDate:         day,
		OriginatorRef:     "OURREF-001",
		MatchingSystemRef: fxtr.MatchingSystemReference1Choice{MatchingSysUniqueRef: "CLS-MATCH-1"},
	}
	header := fxtr.Header23{
		FormatVersion:   "1.0",
		ExchangeID:      "101",
		InitiatingParty: fxtr.GenericIdentification32{ID: "ICBKCNBJ"},
		SequenceNumber:  1,
		CreatedAt:       at,
	}
	details := &fxtr.Trade3{
		ExecutionPrice: usd, LastQuantity: eur, SettlementType: "TTWO", SettlementDate: day,
		ValuationRate: rate, CalculatedCounterpartyQuantity: usd, ValueDate: day, RiskAmount: usd,
		SecurityID: fxtr.SecurityIdentification18{Source: "CFET", ID: "EURUSD"},
	}

	const (
		sides   = "TradgSdId SubmitgPty AnyBIC AnyBIC CtrPtySdId SubmitgPty AnyBIC AnyBIC "
		amts    = "TradAmts TradgSdBuyAmt Amt TradgSdSellAmt Amt SttlmDt "
		agreed  = "AgrdRate XchgRate UnitCcy QtdCcy "
		hdr     = "Hdr FrmtVrsn XchgId InitgPty Id MsgSeqNb CreDtTm "
		fxDtls  = "FXDtls ExctnPric LastQty SttlmTp SttlmDt ValtnRate XchgRate UnitCcy QtdCcy ClctdCtrPtyCcyLastQty ValDt RskAmt SctyId SctyIdSrc SctyId "
		changed = "TradInf TradDt OrgtrRef MtchgSysRef MtchgSysUnqRef "
	)

	return []conformityCase{
		{"fxtr.008.001.07", &fxtr.ForeignExchangeTradeStatusNotificationV07{
			TradeData: fxtr.TradeData15{MessageID: "MSG-1", MatchingSysUniqueRef: "CLS-MATCH-1", CurrentStatus: settled, CurrentStatusAt: &at},
		}, "FXTradStsNtfctn TradData MsgId MtchgSysUnqRef CurSts StsCd Cd CurStsDtTm"},
		{"fxtr.014.001.05", &fxtr.ForeignExchangeTradeInstructionV05{
			TradeInformation: fxtr.TradeAgreement14{TradeDate: day, OriginatorRef: "OURREF-001"},
			TradingSide:      ours, CounterpartySide: theirs, TradeAmounts: amounts, AgreedRate: rate,
		}, "FXTradInstr TradInf TradDt OrgtrRef " + sides + amts + agreed},
		{"fxtr.015.001.05", &fxtr.ForeignExchangeTradeInstructionAmendmentV05{
			TradeInformation: change, TradingSide: ours, CounterpartySide: theirs, TradeAmounts: amounts, AgreedRate: rate,
		}, "FXTradInstrAmdmnt " + changed + sides + amts + agreed},
		{"fxtr.016.001.05", &fxtr.ForeignExchangeTradeInstructionCancellationV05{
			TradeInformation: change, TradingSide: ours, CounterpartySide: theirs, AgreedRate: &rate, TradeAmounts: amounts,
		}, "FXTradInstrCxl " + changed + sides + agreed + amts},
		{"fxtr.017.001.05", &fxtr.ForeignExchangeTradeStatusAndDetailsNotificationV05{
			StatusDetails:    fxtr.TradeData14{MatchingSysUniqueRef: "CLS-MATCH-1", CurrentStatus: settled},
			TradeInformation: fxtr.TradeAgreement12{TradeDate: day, MessageID: "MSG-1", OriginatorRef: "OURREF-001"},
			TradingSide:      ours, CounterpartySide: theirs, TradeAmounts: amounts, AgreedRate: rate,
		}, "FXTradStsAndDtlsNtfctn StsDtls MtchgSysUnqRef CurSts StsCd Cd " +
			"TradInf TradDt MsgId OrgtrRef SpltTradInd " + sides + amts + agreed},
		{"fxtr.031.001.01", &fxtr.ForeignExchangeTradeCaptureReportV01{
			Header: header,
			TradeDetail: &fxtr.Trade1{
				TradeID: "T-1", DateAndTime: at, Product: "SPOT", TradingMethod: "BITR", TradingMode: "BILA",
				ClearingMethod: "NENE", ExecutionType: "NEWW", Symbol: "EURUSD", FXDetails: details,
			},
		}, "FXTradCaptrRpt " + hdr + "TradDtl TradId DtAndTm FXTradPdct TradgMtd TradgMd ClrMtd ExctnTp Symb " + fxDtls + "ReqRspndr"},
		{"fxtr.034.001.01", &fxtr.ForeignExchangeTradeConfirmationRequestV01{
			Header:    header,
			RequestID: fxtr.MessageIdentification1{ID: "REQ-1", CreatedAt: at},
			TradeDetail: fxtr.Trade2{
				TradeID: "T-1", TradeDate: day, Product: "SPOT", TradingMode: "BILA", ClearingMethod: "NENE", FXDetails: details,
			},
			ConfirmationType: "CONF",
			QueryPeriod: fxtr.Period4{
				Start: fxtr.DateFormat18Choice{Date: &fxtr.DateAndDateTimeChoice{Date: &day}},
				End:   fxtr.DateFormat18Choice{NotSpecified: "ONGO"},
			},
			QueryStartNumber: "1",
			QueryTradeStatus: "QAST",
		}, "FXTradConfReq " + hdr + "ReqId Id CreDtTm TradDtl TradId TradDt FXTradPdct TradgMd ClrMtd " + fxDtls +
			"ConfTp QryPrd StartDt Dt Dt EndDt NotSpcfdDt QryStartNb QryTradSts"},
	}
}

func TestConformity_RootNamespaceAndElementOrder(t *testing.T) {
	for _, tc := range conformityCases() {
		t.Run(tc.id, func(t *testing.T) {
			raw, err := xml.Marshal(tc.msg)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			ns, got := elementSequence(t, raw)
			if want := "urn:iso:std:iso:20022:tech:xsd:" + tc.id; ns != want {
				t.Errorf("namespace: got %s want %s", ns, want)
			}
			if want := strings.Fields(tc.want); !reflect.DeepEqual(got, want) {
				t.Errorf("elements:\n got %v\nwant %v", got, want)
			}

			// What was written must be read back without loss.
			back := reflect.New(reflect.TypeOf(tc.msg).Elem()).Interface()
			if err := xml.Unmarshal(raw, back); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			again, err := xml.Marshal(back)
			if err != nil {
				t.Fatalf("marshal again: %v", err)
			}
			if string(again) != string(raw) {
				t.Errorf("round trip changed the message:\n got %s\nwant %s", again, raw)
			}
		})
	}
}

// elementSequence returns the root namespace and every element name in order.
func elementSequence(t *testing.T, raw []byte) (string, []string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(string(raw)))
	var ns string
	var names []string
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return ns, names
		}
		if err != nil {
			t.Fatalf("scan: %v", err)
		}
		if se, ok := tok.(xml.StartElement); ok {
			if len(names) == 0 {
				ns = se.Name.Space
			}
			names = append(names, se.Name.Local)
		}
	}
}
