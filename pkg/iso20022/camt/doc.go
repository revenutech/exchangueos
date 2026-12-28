// Package camt — ISO 20022 Cash Management messages (CLS NetReport).
//
// Coverage:
//
//	camt.088.001.03  NetReportV03 — end-of-cycle net settlement summary
//
// The old NetReportV02 (camt.088.001.02) matched no official schema, had no
// caller and was removed; NetReportV03 replaced it.
//
// The PayIn cycle has no struct here. In ISO 20022, camt.061 is PayInCall,
// camt.062 is PayInSchedule and camt.063 is PayInEventAcknowledgement; a future
// struct starts from the official XSD of its own identifier (Allenty 18054).
package camt

import "github.com/shopspring/decimal"

// Amount — ActiveCurrencyAndAmount.
type Amount struct {
	Currency string          `xml:"Ccy,attr"`
	Value    decimal.Decimal `xml:",chardata"`
}

// ISODateTime — minimal wrapper (callers normalise to RFC3339).
type ISODateTime struct {
	Value string `xml:",chardata"`
}
