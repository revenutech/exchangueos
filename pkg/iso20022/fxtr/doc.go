// Package fxtr contains Go structs for the ISO 20022 fxtr (Foreign Exchange Trade) namespace.
//
// Coverage, with the message names of ISO 20022:
//
//	fxtr.008.001.07  ForeignExchangeTradeStatusNotificationV07           (CLS)
//	fxtr.013.001.03  ForeignExchangeTradeWithdrawalNotificationV03       (CLS)
//	fxtr.014.001.05  ForeignExchangeTradeInstructionV05                  (CLS)
//	fxtr.015.001.05  ForeignExchangeTradeInstructionAmendmentV05         (CLS)
//	fxtr.016.001.05  ForeignExchangeTradeInstructionCancellationV05      (CLS)
//	fxtr.017.001.05  ForeignExchangeTradeStatusAndDetailsNotificationV05 (CLS)
//	fxtr.031.001.01  ForeignExchangeTradeCaptureReportV01                (CFETS)
//	fxtr.034.001.01  ForeignExchangeTradeConfirmationRequestV01          (CFETS)
//
// fxtr.030, 032, 033 and 035-038 have no struct: the ones written here carried
// another meaning than the ISO 20022 one and were removed (Allenty 18054). A new
// one starts from the official XSD of its own identifier.
//
// Design notes:
//
//   - Root, namespace, element names, order and required elements follow the
//     official XSDs archived in ledgeros .base/knowledge/iso-20022/fx/fxtr;
//     conformity_test.go pins them. Some optional elements are left out, and the
//     comment of each struct lists which.
//   - The structs carry no length or digit limits: the emitter must respect the
//     ones of the XSD. No production code emits these messages yet.
//   - All monetary amounts use `decimal.Decimal` (shopspring/decimal). XML
//     marshalling goes through helper types `Amount` and `Rate` which serialise
//     as plain decimal strings — NEVER float — preserving precision.
//   - Date/time fields use `ISODate` and `ISODateTime` helpers that round-trip
//     to the canonical ISO 20022 lexical forms (YYYY-MM-DD and YYYY-MM-DDTHH:mm:ss.fffZ).
//
// XSD pinning: see ../registry/sources.go. Actual XSDs are downloaded by
// scripts/download-xsd.sh into .cache/xsd/ and never embedded in the binary.
package fxtr
