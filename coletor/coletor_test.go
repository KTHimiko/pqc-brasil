package main

import (
	"crypto/tls"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
)

// These tests need no network. Run them with: go test ./...

func TestClassify(t *testing.T) {
	yes, no := boolPtr(true), boolPtr(false)
	cases := []struct {
		name    string
		pq      map[tls.CurveID]*bool
		browser string // group chosen in the browser-like handshake ("" = failed)
		want    string
	}{
		{"x25519 hybrid accepted", map[tls.CurveID]*bool{tls.X25519MLKEM768: yes, tls.SecP256r1MLKEM768: no, tls.MLKEM1024: no}, "", ClassPQCHybrid},
		{"p256 hybrid accepted", map[tls.CurveID]*bool{tls.X25519MLKEM768: no, tls.SecP256r1MLKEM768: yes, tls.MLKEM1024: no}, "", ClassPQCHybrid},
		{"only pure accepted", map[tls.CurveID]*bool{tls.X25519MLKEM768: no, tls.SecP256r1MLKEM768: no, tls.MLKEM1024: yes}, "", ClassPQCPure},
		{"all rejected", map[tls.CurveID]*bool{tls.X25519MLKEM768: no, tls.SecP256r1MLKEM768: no, tls.MLKEM1024: no}, "", ClassClassical},
		{"rejected plus unknown", map[tls.CurveID]*bool{tls.X25519MLKEM768: no, tls.SecP256r1MLKEM768: nil, tls.MLKEM1024: no}, "", ClassInconclusive},
		{"browser picks hybrid, PQ-only test reset", map[tls.CurveID]*bool{tls.X25519MLKEM768: nil, tls.SecP256r1MLKEM768: nil, tls.MLKEM1024: nil}, "X25519MLKEM768", ClassPQCHybrid},
		{"browser picks x25519, PQ-only tests reset", map[tls.CurveID]*bool{tls.X25519MLKEM768: nil, tls.SecP256r1MLKEM768: nil, tls.MLKEM1024: nil}, "X25519", ClassClassical},
		{"browser picks x25519, all rejected", map[tls.CurveID]*bool{tls.X25519MLKEM768: no, tls.SecP256r1MLKEM768: no, tls.MLKEM1024: no}, "X25519", ClassClassical},
		{"browser picks x25519 but pure accepted", map[tls.CurveID]*bool{tls.X25519MLKEM768: no, tls.SecP256r1MLKEM768: no, tls.MLKEM1024: yes}, "X25519", ClassPQCPure},
		{"accepted wins over unknown", map[tls.CurveID]*bool{tls.X25519MLKEM768: yes, tls.SecP256r1MLKEM768: nil, tls.MLKEM1024: nil}, "", ClassPQCHybrid},
	}
	for _, c := range cases {
		if got := classify(c.pq, c.browser); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

func TestIsServerRejection(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"TLS alert from server", &net.OpError{Op: "remote error", Err: errors.New("tls: handshake failure")}, true},
		{"DNS error", &net.OpError{Op: "dial", Err: &net.DNSError{Err: "no such host", Name: "x.invalid"}}, false},
		{"connection reset", &net.OpError{Op: "read", Err: errors.New("connection reset by peer")}, false},
		{"connection closed", io.EOF, false},
		{"local TLS error", errors.New("tls: server selected unsupported group"), true},
	}
	for _, c := range cases {
		if got := isServerRejection(c.err); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestSampleTargets(t *testing.T) {
	var all []Target
	for _, d := range []string{"a.br", "b.br", "c.br", "d.br", "e.br", "f.br", "g.br", "h.br"} {
		all = append(all, Target{Domain: d})
	}
	first := sampleTargets(all, 3, "seed-1")
	again := sampleTargets(all, 3, "seed-1")
	if len(first) != 3 {
		t.Fatalf("got %d targets, want 3", len(first))
	}
	for i := range first {
		if first[i] != again[i] {
			t.Fatalf("same seed gave different samples: %v vs %v", first, again)
		}
	}
	if all[0].Domain != "a.br" {
		t.Error("sampleTargets must not reorder the input slice")
	}
	if got := sampleTargets(all, 100, "x"); len(got) != len(all) {
		t.Errorf("n larger than list: got %d, want %d", len(got), len(all))
	}
}

func TestReadList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "list.csv")
	content := "domain,sector,source\n# a comment\nExample.com.br, government, manual\nexample.com.br,government,duplicate\n\nother.br,health,manual\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	targets, err := readList(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 2 {
		t.Fatalf("got %d targets, want 2: %+v", len(targets), targets)
	}
	if targets[0].Domain != "example.com.br" || targets[0].Sector != "government" {
		t.Errorf("unexpected first target: %+v", targets[0])
	}

	bad := filepath.Join(t.TempDir(), "bad.csv")
	os.WriteFile(bad, []byte("dominio,setor,fonte\nx.br,a,b\n"), 0o644)
	if _, err := readList(bad); err == nil {
		t.Error("expected an error for a wrong header")
	}
}
