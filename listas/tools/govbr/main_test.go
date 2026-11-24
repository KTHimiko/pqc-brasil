package main

import "testing"

func TestCitySlugs(t *testing.T) {
	cases := []struct{ name, concat, hyphen string }{
		{"Águas de Lindóia", "aguasdelindoia", "aguas-de-lindoia"},
		{"Alta Floresta D'Oeste", "altaflorestadoeste", "alta-floresta-doeste"},
		{"Xapuri", "xapuri", "xapuri"},
		{"Embu-Guaçu", "embuguacu", "embu-guacu"},
		{"São João del-Rei", "saojoaodelrei", "sao-joao-del-rei"},
	}
	for _, c := range cases {
		concat, hyphen := citySlugs(c.name)
		if concat != c.concat || hyphen != c.hyphen {
			t.Errorf("%q: got (%q, %q), want (%q, %q)", c.name, concat, hyphen, c.concat, c.hyphen)
		}
	}
}

func TestParseRegistry(t *testing.T) {
	raw := "\ufeffdominio;documento;nome\nExemplo.gov.br;1;A\nexemplo.gov.br;1;A\nnot-gov.com.br;2;B\nbroken\n"
	got, err := parseRegistry([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "exemplo.gov.br" {
		t.Errorf("got %v, want [exemplo.gov.br]", got)
	}
}

func TestParseCancelled(t *testing.T) {
	got := parseCancelled([]byte("\ufeffDominio\r\nA.gov.br\r\nb.gov.br\n"))
	if !got["a.gov.br"] || !got["b.gov.br"] || len(got) != 2 {
		t.Errorf("unexpected result: %v", got)
	}
}
