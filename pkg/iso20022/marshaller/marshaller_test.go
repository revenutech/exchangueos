package marshaller

import (
	"bytes"
	"encoding/xml"
	"testing"

	"github.com/revenutech/exchangeos/pkg/iso20022/registry"
)

const nsHead = "urn:iso:std:iso:20022:tech:xsd:head.001.001.03"

type corpo struct {
	XMLName xml.Name `xml:"urn:iso:std:iso:20022:tech:xsd:admi.004.001.02 SysEvtNtfctn"`
	Codigo  string   `xml:"EvtCd"`
}

func espacos(t *testing.T, raw []byte) map[string]string {
	t.Helper()
	achados := map[string]string{}
	dec := xml.NewDecoder(bytes.NewReader(raw))
	for {
		tok, err := dec.Token()
		if err != nil {
			return achados
		}
		if se, ok := tok.(xml.StartElement); ok {
			achados[se.Name.Local] = se.Name.Space
		}
	}
}

func descritor(t *testing.T, reg *registry.Registry) registry.Descriptor {
	t.Helper()
	d, ok := reg.LookupByURN("urn:iso:std:iso:20022:tech:xsd:admi.004.001.02")
	if !ok {
		t.Fatal("admi.004.001.02 fora do registro")
	}
	return d
}

// A raiz do head.001.001.03 é o AppHdr: o invólucro não é da ISO e não pode
// levar o namespace dela.
func TestMarshal_NamespaceDoHeadSoNoAppHdr(t *testing.T) {
	reg := registry.Default()
	raw, err := Marshal(descritor(t, reg), BAH{From: "AAAABRSP", To: "BBBBUS33", BizMsgIdr: "M1", CreDt: "2026-12-29T23:00:00Z"},
		corpo{Codigo: "SYSU"}, MarshalOptions{})
	if err != nil {
		t.Fatal(err)
	}
	ns := espacos(t, raw)
	for nome, quer := range map[string]string{"BusinessMessage": "", "AppHdr": nsHead, "BizMsgIdr": nsHead} {
		if ns[nome] != quer {
			t.Errorf("%s no namespace %q, quero %q", nome, ns[nome], quer)
		}
	}
	var volta corpo
	_, hdr, err := Unmarshal(reg, raw, &volta)
	if err != nil {
		t.Fatal(err)
	}
	if volta.Codigo != "SYSU" || hdr.BizMsgIdr != "M1" || hdr.MsgDefIdr != "admi.004.001.02" {
		t.Errorf("ida e volta perdeu campo: %+v %+v", volta, hdr)
	}
}

// O formato anterior punha o namespace do head no BusinessMessage; segue lido.
func TestUnmarshal_LeOFormatoAnterior(t *testing.T) {
	raw := []byte(`<BusinessMessage xmlns="` + nsHead + `"><AppHdr><BizMsgIdr>M0</BizMsgIdr><MsgDefIdr>admi.004.001.02</MsgDefIdr></AppHdr>` +
		`<SysEvtNtfctn xmlns="urn:iso:std:iso:20022:tech:xsd:admi.004.001.02"><EvtCd>SYSU</EvtCd></SysEvtNtfctn></BusinessMessage>`)
	var volta corpo
	_, hdr, err := Unmarshal(registry.Default(), raw, &volta)
	if err != nil {
		t.Fatal(err)
	}
	if hdr.BizMsgIdr != "M0" || volta.Codigo != "SYSU" {
		t.Errorf("formato anterior: %+v %+v", hdr, volta)
	}
}
