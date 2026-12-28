// Package admi — ISO 20022 Administration messages, written from the official XSDs.
//
// Coverage:
//
//	admi.002.001.01  MessageReject
//	admi.004.001.02  SystemEventNotification
//	admi.009.001.02  StaticDataRequest
//	admi.010.001.02  StaticDataReport
//	admi.011.001.01  SystemEventAcknowledgement
//	admi.024.001.01  NotificationOfCorrespondence
//
// Element names, order and cardinality follow the XSDs of the ledgeros archive
// (.base/knowledge/iso-20022/generic/admi). A comment says which optional
// elements are left out.
package admi

import "encoding/xml"

// ── Common types ───────────────────────────────────────────────────────────

// ISODateTime — RFC 3339 text; callers parse and normalise it.
type ISODateTime struct {
	Value string `xml:",chardata"`
}

// SupplementaryData1 — ISO 20022 generic extension envelope.
type SupplementaryData1 struct {
	PlaceAndName string                     `xml:"PlcAndNm,omitempty"`
	Envelope     SupplementaryDataEnvelope1 `xml:"Envlp"`
}

// SupplementaryDataEnvelope1 — opaque xs:any content.
type SupplementaryDataEnvelope1 struct {
	InnerXML string `xml:",innerxml"`
}

// ── admi.002.001.01 — MessageReject ────────────────────────────────────────

const Namespace002 = "urn:iso:std:iso:20022:tech:xsd:admi.002.001.01"

// MessageRejectV01 — in this XSD the element is named after the message
// identifier, not after the message name.
type MessageRejectV01 struct {
	XMLName          xml.Name         `xml:"urn:iso:std:iso:20022:tech:xsd:admi.002.001.01 admi.002.001.01"`
	RelatedReference MessageReference `xml:"RltdRef"`
	Reason           RejectionReason2 `xml:"Rsn"`
}

// MessageReference — reference of the rejected message.
type MessageReference struct {
	Reference string `xml:"Ref"`
}

// RejectionReason2 — why the message was rejected.
type RejectionReason2 struct {
	RejectingPartyReason string       `xml:"RjctgPtyRsn"`
	RejectedAt           *ISODateTime `xml:"RjctnDtTm,omitempty"`
	ErrorLocation        string       `xml:"ErrLctn,omitempty"`
	Description          string       `xml:"RsnDesc,omitempty"`
	AdditionalData       string       `xml:"AddtlData,omitempty"`
}

// ── admi.004.001.02 — SystemEventNotification ──────────────────────────────

const Namespace004 = "urn:iso:std:iso:20022:tech:xsd:admi.004.001.02"

type SystemEventNotificationV02 struct {
	XMLName          xml.Name `xml:"urn:iso:std:iso:20022:tech:xsd:admi.004.001.02 SysEvtNtfctn"`
	EventInformation Event2   `xml:"EvtInf"`
}

// Event2 — EventCode has up to 4 characters; the XSD lists no values.
type Event2 struct {
	EventCode   string       `xml:"EvtCd"`
	Parameters  []string     `xml:"EvtParam,omitempty"`
	Description string       `xml:"EvtDesc,omitempty"`
	OccurredAt  *ISODateTime `xml:"EvtTm,omitempty"`
}

// ── admi.009.001.02 — StaticDataRequest ────────────────────────────────────

const Namespace009 = "urn:iso:std:iso:20022:tech:xsd:admi.009.001.02"

type StaticDataRequestV02 struct {
	XMLName             xml.Name             `xml:"urn:iso:std:iso:20022:tech:xsd:admi.009.001.02 StatcDataReq"`
	MessageID           string               `xml:"MsgId"`
	SettlementSessionID string               `xml:"SttlmSsnIdr,omitempty"`
	RequestDetails      RequestDetails3      `xml:"DataReqDtls"`
	SupplementaryData   []SupplementaryData1 `xml:"SplmtryData,omitempty"`
}

// RequestDetails3 — type of static data and, optionally, one key.
type RequestDetails3 struct {
	Type string `xml:"Tp"`
	Key  string `xml:"Key,omitempty"`
}

// ── admi.010.001.02 — StaticDataReport ─────────────────────────────────────

const Namespace010 = "urn:iso:std:iso:20022:tech:xsd:admi.010.001.02"

type StaticDataReportV02 struct {
	XMLName             xml.Name             `xml:"urn:iso:std:iso:20022:tech:xsd:admi.010.001.02 StatcDataRpt"`
	MessageID           string               `xml:"MsgId"`
	SettlementSessionID string               `xml:"SttlmSsnIdr,omitempty"`
	ReportDetails       RequestDetails5      `xml:"RptDtls"`
	SupplementaryData   []SupplementaryData1 `xml:"SplmtryData,omitempty"`
}

// RequestDetails5 — answers the request named in RequestReference. The XSD asks
// for at least one ReportKey.
type RequestDetails5 struct {
	Type             string            `xml:"Tp"`
	RequestReference string            `xml:"ReqRef"`
	ReportKeys       []RequestDetails4 `xml:"RptKey"`
}

// RequestDetails4 — one key and its data.
type RequestDetails4 struct {
	Key        string             `xml:"Key"`
	ReportData []ReportParameter1 `xml:"RptData,omitempty"`
}

// ReportParameter1 — name and value pair.
type ReportParameter1 struct {
	Name  string `xml:"Nm"`
	Value string `xml:"Val"`
}

// ── admi.011.001.01 — SystemEventAcknowledgement ───────────────────────────

const Namespace011 = "urn:iso:std:iso:20022:tech:xsd:admi.011.001.01"

type SystemEventAcknowledgementV01 struct {
	XMLName                xml.Name             `xml:"urn:iso:std:iso:20022:tech:xsd:admi.011.001.01 SysEvtAck"`
	MessageID              string               `xml:"MsgId"`
	OriginatorRef          string               `xml:"OrgtrRef,omitempty"`
	SettlementSessionID    string               `xml:"SttlmSsnIdr,omitempty"`
	AcknowledgementDetails *Event1              `xml:"AckDtls,omitempty"`
	SupplementaryData      []SupplementaryData1 `xml:"SplmtryData,omitempty"`
}

// Event1 — the acknowledged event.
type Event1 struct {
	EventCode   string       `xml:"EvtCd"`
	Parameters  []string     `xml:"EvtParam,omitempty"`
	Description string       `xml:"EvtDesc,omitempty"`
	OccurredAt  *ISODateTime `xml:"EvtTm,omitempty"`
}

// ── admi.024.001.01 — NotificationOfCorrespondence ─────────────────────────

const Namespace024 = "urn:iso:std:iso:20022:tech:xsd:admi.024.001.01"

// NotificationOfCorrespondenceV01 omits GrpHdr (optional). The XSD asks for at
// least one Notification.
type NotificationOfCorrespondenceV01 struct {
	XMLName           xml.Name                      `xml:"urn:iso:std:iso:20022:tech:xsd:admi.024.001.01 NtfctnOfCrspdc"`
	Notifications     []CorrespondenceNotification1 `xml:"NtfctnData"`
	SupplementaryData []SupplementaryData1          `xml:"SplmtryData,omitempty"`
}

// CorrespondenceNotification1 omits NtfctnSubTp, NclsdFile and RltdNtfctnData
// (optional).
type CorrespondenceNotification1 struct {
	SenderNotificationID string                  `xml:"SndrNtfctnId"`
	Type                 NotificationType1Choice `xml:"NtfctnTp"`
	Narrative            []string                `xml:"NtfctnNrrtv,omitempty"`
}

// NotificationType1Choice — xs:choice; set exactly one field.
type NotificationType1Choice struct {
	Code        string `xml:"Cd,omitempty"`
	Proprietary string `xml:"Prtry,omitempty"`
}
