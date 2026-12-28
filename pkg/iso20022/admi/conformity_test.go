package admi_test

import (
	"encoding/xml"
	"testing"

	"github.com/revenutech/exchangeos/pkg/iso20022/admi"
)

// The expected text follows the official XSD of each message: root, namespace,
// element names and order.
func TestConformity(t *testing.T) {
	const ns = "urn:iso:std:iso:20022:tech:xsd:"
	at := &admi.ISODateTime{Value: "2026-05-24T14:00:00Z"}

	for _, tc := range []struct {
		id   string
		msg  any
		want string
	}{
		{"admi.002.001.01", admi.MessageRejectV01{
			RelatedReference: admi.MessageReference{Reference: "MSG-1"},
			Reason:           admi.RejectionReason2{RejectingPartyReason: "R01", RejectedAt: at},
		}, `<admi.002.001.01 xmlns="` + ns + `admi.002.001.01"><RltdRef><Ref>MSG-1</Ref></RltdRef>` +
			`<Rsn><RjctgPtyRsn>R01</RjctgPtyRsn><RjctnDtTm>2026-05-24T14:00:00Z</RjctnDtTm></Rsn></admi.002.001.01>`},
		{"admi.004.001.02", admi.SystemEventNotificationV02{
			EventInformation: admi.Event2{EventCode: "E001", Parameters: []string{"P1"}, Description: "cycle open", OccurredAt: at},
		}, `<SysEvtNtfctn xmlns="` + ns + `admi.004.001.02"><EvtInf><EvtCd>E001</EvtCd><EvtParam>P1</EvtParam>` +
			`<EvtDesc>cycle open</EvtDesc><EvtTm>2026-05-24T14:00:00Z</EvtTm></EvtInf></SysEvtNtfctn>`},
		{"admi.009.001.02", admi.StaticDataRequestV02{
			MessageID: "MSG-1", RequestDetails: admi.RequestDetails3{Type: "BIC", Key: "DEUTDEFF"},
		}, `<StatcDataReq xmlns="` + ns + `admi.009.001.02"><MsgId>MSG-1</MsgId>` +
			`<DataReqDtls><Tp>BIC</Tp><Key>DEUTDEFF</Key></DataReqDtls></StatcDataReq>`},
		{"admi.010.001.02", admi.StaticDataReportV02{
			MessageID: "MSG-2",
			ReportDetails: admi.RequestDetails5{Type: "BIC", RequestReference: "MSG-1", ReportKeys: []admi.RequestDetails4{
				{Key: "DEUTDEFF", ReportData: []admi.ReportParameter1{{Name: "City", Value: "Frankfurt"}}},
			}},
		}, `<StatcDataRpt xmlns="` + ns + `admi.010.001.02"><MsgId>MSG-2</MsgId><RptDtls><Tp>BIC</Tp><ReqRef>MSG-1</ReqRef>` +
			`<RptKey><Key>DEUTDEFF</Key><RptData><Nm>City</Nm><Val>Frankfurt</Val></RptData></RptKey></RptDtls></StatcDataRpt>`},
		{"admi.011.001.01", admi.SystemEventAcknowledgementV01{
			MessageID: "MSG-3", OriginatorRef: "MSG-1", AcknowledgementDetails: &admi.Event1{EventCode: "E001"},
		}, `<SysEvtAck xmlns="` + ns + `admi.011.001.01"><MsgId>MSG-3</MsgId><OrgtrRef>MSG-1</OrgtrRef>` +
			`<AckDtls><EvtCd>E001</EvtCd></AckDtls></SysEvtAck>`},
		{"admi.024.001.01", admi.NotificationOfCorrespondenceV01{
			Notifications: []admi.CorrespondenceNotification1{{
				SenderNotificationID: "NTF-1", Type: admi.NotificationType1Choice{Proprietary: "OPS"}, Narrative: []string{"text"},
			}},
		}, `<NtfctnOfCrspdc xmlns="` + ns + `admi.024.001.01"><NtfctnData><SndrNtfctnId>NTF-1</SndrNtfctnId>` +
			`<NtfctnTp><Prtry>OPS</Prtry></NtfctnTp><NtfctnNrrtv>text</NtfctnNrrtv></NtfctnData></NtfctnOfCrspdc>`},
	} {
		t.Run(tc.id, func(t *testing.T) {
			raw, err := xml.Marshal(tc.msg)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if string(raw) != tc.want {
				t.Errorf("got  %s\nwant %s", raw, tc.want)
			}
		})
	}
}
