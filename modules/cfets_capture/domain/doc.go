// Package domain — CFETS Trade Capture bounded context.
//
// Lifecycle:
//
//	DRAFT → SUBMITTED → ACK         (CFETS accepted capture; deal_id assigned)
//	                 → REJECTED     (CFETS rejected; reason captured)
//	ACK → NOTIFIED (counterparty side notified; informational)
//
// Submit maps to fxtr.031. The ack and the notification have no ISO message
// assigned: fxtr.032 is the report request and fxtr.033 the report
// acknowledgement (Allenty 18054).
package domain
