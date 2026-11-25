package main

import (
	"errors"
	"reflect"
	"sort"
	"testing"
)

func TestNormalizeHost(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"WWW.BANCOFIAT.COM.BR", "bancofiat.com.br", true},
		{"HTTPS://WWW.SAFRA.COM.BR/CHAT-OUVIDORIA.HTM", "safra.com.br", true},
		{`HTTP:\\WWW.HRDIGITALSCD.COM.BR`, "hrdigitalscd.com.br", true},
		{"https://api.whatsapp.com/send?phone=551128895367", "api.whatsapp.com", true},
		{"WWW2.BMFBOVESPA.COM.BR/BANCOB3/PT-BR/INDEX.HTML", "www2.bmfbovespa.com.br", true},
		{"  zro.global/brasil ", "zro.global", true},
		{"x.com.br:443", "x.com.br", true},
		{"x.com.br.", "x.com.br", true},
		{"", "", false},
		{"NAO POSSUI", "", false},
		{"localhost", "", false},
	}
	for _, c := range cases {
		got, ok := normalizeHost(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("normalizeHost(%q) = %q, %v; want %q, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestOwnDomainsOrder(t *testing.T) {
	rows := []verifiedDomain{
		{CNPJ: "00000208", Domain: "financeira.brb.com.br", Type: verifiedOwnType},
		{CNPJ: "00000208", Domain: "dtvm.brb.com.br", Type: verifiedOwnType},
		{CNPJ: "00000208", Domain: "brb.com.br", Type: verifiedOwnType},
		{CNPJ: "00000208", Domain: "other.com.br", Type: "Domínio de intregrante do conglomerado"},
	}
	got := ownDomains(rows)["00000208"]
	want := []string{"brb.com.br", "dtvm.brb.com.br", "financeira.brb.com.br"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ownDomains = %v; want %v", got, want)
	}
}

// fakeDNS answers from a fixed set of existing names.
type fakeDNS map[string]bool

func (f fakeDNS) ExistsWithWWW(name string) (bool, error) {
	if name == "broken.com.br" {
		return false, errors.New("SERVFAIL")
	}
	return f[name], nil
}

func TestBuild(t *testing.T) {
	insts := []institution{
		{CNPJ: "1", Name: "A", Website: "HTTPS://WWW.SHARED.COM.BR/"},
		{CNPJ: "2", Name: "B", Website: "shared.com.br/ouvidoria"},
		{CNPJ: "3", Name: "C", Website: "https://wa.me/5511999999999"}, // third party -> verified
		{CNPJ: "4", Name: "D", Website: "gone.com.br"},                 // not in DNS -> verified
		{CNPJ: "5", Name: "E", Website: "https://bit.ly/x"},            // third party, no verified
		{CNPJ: "6", Name: "F", Website: ""},                            // nothing declared
		{CNPJ: "7", Name: "G", Website: "broken.com.br"},               // DNS error, no verified
	}
	own := map[string][]string{
		"3": {"c-bank.com.br"},
		"4": {"d-bank.com.br"},
	}
	dns := fakeDNS{"shared.com.br": true, "c-bank.com.br": true, "d-bank.com.br": true}

	entries, st := build(insts, own, dns)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Domain < entries[j].Domain })
	want := []entry{
		{"c-bank.com.br", "bcb-verified:3"},
		{"d-bank.com.br", "bcb-verified:4"},
		{"shared.com.br", "bcb-declared:1 2"},
	}
	if !reflect.DeepEqual(entries, want) {
		t.Errorf("entries = %v; want %v", entries, want)
	}
	if st.institutions != 7 || st.declared != 6 || st.discarded != 2 ||
		st.viaDeclared != 2 || st.viaVerified != 2 || len(st.without) != 3 || st.dnsErrors != 1 {
		t.Errorf("unexpected stats: %+v", st)
	}
}
