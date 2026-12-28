// Package domain — CFETS Trade Confirmation bounded context.
//
// Lifecycle:
//
//	CONFIRMING → CONFIRMED       (CFETS returns PAIRED status)
//	          → UNPAIRED         (CFETS returns UNPAIRED status; awaiting counterparty)
//	          → REJECTED         (CFETS rejected the confirmation)
//
// The request maps to fxtr.034. The confirmation and its status have no ISO
// struct: fxtr.035 and fxtr.036 amend and cancel the request, and the status
// advice is fxtr.037 (Allenty 18054).
package domain
