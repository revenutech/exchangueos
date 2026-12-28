package registry

import (
	"strings"
	"testing"
)

func TestDefaultRegistry_HasExactly16Schemas(t *testing.T) {
	r := Default()
	got := len(r.List())
	want := 16
	if got != want {
		t.Fatalf("Default() registered %d schemas, want %d", got, want)
	}
}

func TestDefaultRegistry_CoversCLSAndCFETS(t *testing.T) {
	r := Default()
	if n := len(r.FilterByOrganisation(OrgCLS)); n != 13 {
		t.Errorf("CLS variants: got %d, want exactly 13", n)
	}
	if n := len(r.FilterByOrganisation(OrgCFETS)); n != 2 {
		t.Errorf("CFETS variants: got %d, want exactly 2", n)
	}
}

// Identifiers this toolkit once used for another meaning than the ISO 20022 one
// (Allenty 18054), or in a version that no archived XSD backs. An identifier
// leaves this list only together with a struct written from its official XSD.
func TestDefaultRegistry_OmitsIdentifiersThatCarriedAnotherMeaning(t *testing.T) {
	r := Default()
	for _, id := range []string{
		"camt.061.001.01", "camt.062.001.01", "camt.063.001.01",
		"reda.060.001.01", "reda.061.001.01", "reda.066.001.01", "reda.067.001.01",
		"fxtr.030.001.05", "fxtr.032.001.02", "fxtr.033.001.02", "fxtr.035.001.02",
		"fxtr.036.001.02", "fxtr.037.001.02", "fxtr.038.001.02",
		"admi.017.001.02",
		"admi.009.001.01", "admi.010.001.01", "fxtr.031.001.02", "fxtr.034.001.02",
		"head.002.001.01",
	} {
		if d, ok := r.LookupByURN("urn:iso:std:iso:20022:tech:xsd:" + id); ok {
			t.Errorf("%s is registered again as %q", id, d.Description)
		}
	}
}

func TestDescriptor_URN(t *testing.T) {
	d := Descriptor{
		Organisation: OrgCLS,
		Domain:       BusinessFXTR,
		MessageDef:   "014",
		Variant:      "001",
		Version:      "05",
		XSDSourceURL: "https://example/x.xsd",
	}
	want := "urn:iso:std:iso:20022:tech:xsd:fxtr.014.001.05"
	if got := d.URN(); got != want {
		t.Fatalf("URN: got %s, want %s", got, want)
	}
}

func TestRegistry_DuplicateRejected(t *testing.T) {
	r := New()
	d := Descriptor{
		Organisation: OrgISO, Domain: BusinessHEAD, MessageDef: "001", Variant: "001", Version: "03",
		XSDSourceURL: "https://example/h.xsd",
	}
	if err := r.Register(d); err != nil {
		t.Fatalf("first register: %v", err)
	}
	if err := r.Register(d); err == nil || !strings.Contains(err.Error(), "already registered") {
		t.Fatalf("expected duplicate err, got %v", err)
	}
}

func TestRegistry_RejectsInvalidOrganisation(t *testing.T) {
	r := New()
	d := Descriptor{
		Organisation: "BOGUS", Domain: BusinessHEAD, MessageDef: "001", Variant: "001", Version: "03",
		XSDSourceURL: "https://example/h.xsd",
	}
	if err := r.Register(d); err == nil {
		t.Fatal("expected unknown-organisation error")
	}
}

func TestRegistry_LookupByURN(t *testing.T) {
	r := Default()
	d, ok := r.LookupByURN("urn:iso:std:iso:20022:tech:xsd:fxtr.014.001.05")
	if !ok {
		t.Fatal("LookupByURN miss")
	}
	if d.Organisation != OrgCLS {
		t.Fatalf("organisation: got %s want CLSBUS33", d.Organisation)
	}
}

func TestOrganisationRouter(t *testing.T) {
	router := NewOrganisationRouter([]string{"DEUTDEFF", "CHASUS33"}, "")

	tests := []struct {
		name    string
		bic     string
		country string
		want    Organisation
		wantErr bool
	}{
		{"CLS direct", "CLSBUS33", "US", OrgCLS, false},
		{"CLS member", "DEUTDEFF", "DE", OrgCLS, false},
		{"CLS member case-insensitive", "chasus33", "US", OrgCLS, false},
		{"CFETS by prefix", "CFETSCN00", "CN", OrgCFETS, false},
		{"CFETS by country", "ICBKCNBJ", "CN", OrgCFETS, false},
		{"ISO fallback", "ITAUBRSP", "BR", OrgISO, false},
		{"empty BIC", "", "BR", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := router.RouteParty(tc.bic, tc.country)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}
