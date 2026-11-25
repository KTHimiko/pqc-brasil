package main

import (
	"crypto/tls"
	"errors"
	"io"
	"net"
	"strings"
	"time"
)

// Classification values stored in the database (see PRE_PROJETO_TCC.md, section 7).
const (
	ClassPQCHybrid    = "PQC_HYBRID"   // accepted X25519MLKEM768 or SecP256r1MLKEM768
	ClassPQCPure      = "PQC_PURE"     // accepted only MLKEM1024
	ClassClassical    = "CLASSICAL"    // TLS 1.3 works, but no PQ group was accepted (see classify)
	ClassNoTLS13      = "NO_TLS13"     // server speaks only TLS 1.2 or older
	ClassUnreachable  = "UNREACHABLE"  // DNS error, timeout or connection refused
	ClassInconclusive = "INCONCLUSIVE" // no PQ group accepted, but some test hit a network error
)

// pqGroups are the post-quantum groups we test, one handshake each.
var pqGroups = []tls.CurveID{
	tls.X25519MLKEM768,    // hybrid: X25519 + ML-KEM-768 (the one browsers use)
	tls.SecP256r1MLKEM768, // hybrid: P-256 + ML-KEM-768
	tls.MLKEM1024,         // pure post-quantum
}

// classicalGroups are offered in the reference handshake. PQ groups are left
// out on purpose, so the reference tells us the classical group the server picks.
var classicalGroups = []tls.CurveID{tls.X25519, tls.CurveP256, tls.CurveP384, tls.CurveP521}

// browserGroups imitate what Chrome and Firefox offer today: the hybrid group
// first, then classical ones. With this list Go sends TWO key shares in the
// same ClientHello (X25519MLKEM768 and an X25519 fallback), like a browser.
// Checked in crypto/tls/handshake_client.go (Go 1.27): "All the PQ hybrids
// sort first, and produce a fallback ECDH share."
var browserGroups = []tls.CurveID{tls.X25519MLKEM768, tls.X25519, tls.CurveP256, tls.CurveP384}

// Measurement is everything we learn about one domain in one run.
// It maps to one row of the "measurements" table.
type Measurement struct {
	MeasuredAt       time.Time
	Domain           string
	Sector           string
	Host             string // the name actually tested: domain or www.domain
	IP               string
	TLSVersion       string
	ClassicalGroup   string
	PQ               map[tls.CurveID]*bool // true = accepted, false = rejected, nil = unknown
	BrowserOK        *bool                 // browser-like handshake: true = worked, false = rejected, nil = network error
	BrowserGroup     string                // group the server chose in the browser-like handshake
	CertSignatureAlg string
	Classification   string
	Errors           []string
	Elapsed          time.Duration
}

// Prober runs the TLS tests. Every connection waits for the shared rate
// limiter first, so the whole program never exceeds the configured rate.
// The limiter is a channel, so several goroutines can share one Prober.
type Prober struct {
	Timeout time.Duration
	Limiter <-chan time.Time
	// Gap is the minimum time between two connections to the SAME domain,
	// so one server never sees a burst of handshakes (some firewalls block
	// that; see PRE_PROJETO_TCC.md, section 8).
	Gap time.Duration
}

// Probe measures one domain (at most 6 connections, at least Gap apart):
//  1. reference handshake (classical groups) on domain, then www.domain if needed;
//  2. if the server speaks TLS 1.3, one browser-like handshake (hybrid + classical);
//  3. one handshake per post-quantum group, offering only that group;
//  4. classification.
//
// The result is a named return value ("m") so that the deferred function
// below can set the total time after every "return".
func (p *Prober) Probe(domain, sector string) (m Measurement) {
	start := time.Now()
	m = Measurement{
		MeasuredAt: start.UTC(),
		Domain:     domain,
		Sector:     sector,
		PQ:         map[tls.CurveID]*bool{},
	}
	defer func() { m.Elapsed = time.Since(start) }()

	// connect waits for the per-domain gap, then for the global rate limit.
	var last time.Time
	connect := func(host string, config *tls.Config) (tls.ConnectionState, net.Addr, error) {
		if !last.IsZero() {
			if wait := p.Gap - time.Since(last); wait > 0 {
				time.Sleep(wait)
			}
		}
		state, addr, err := p.handshake(host, config)
		last = time.Now()
		return state, addr, err
	}

	// Step 1: reference handshake. Many sites only answer on "www.", so we
	// try it as a second option.
	hosts := []string{domain}
	if !strings.HasPrefix(domain, "www.") {
		hosts = append(hosts, "www."+domain)
	}
	var ref tls.ConnectionState
	var refErr error
	for _, host := range hosts {
		var addr net.Addr
		ref, addr, refErr = connect(host, referenceConfig(host))
		if refErr == nil {
			m.Host = host
			if tcp, ok := addr.(*net.TCPAddr); ok {
				m.IP = tcp.IP.String()
			}
			break
		}
		m.Errors = append(m.Errors, "reference "+host+": "+refErr.Error())
	}
	if refErr != nil {
		m.Classification = ClassUnreachable
		return m
	}

	m.TLSVersion = tls.VersionName(ref.Version)
	m.ClassicalGroup = ref.CurveID.String()
	if len(ref.PeerCertificates) > 0 {
		m.CertSignatureAlg = ref.PeerCertificates[0].SignatureAlgorithm.String()
	}
	if ref.Version < tls.VersionTLS13 {
		// PQ groups need TLS 1.3, so there is no point in testing them.
		m.Classification = ClassNoTLS13
		return m
	}

	// Step 2: browser-like handshake. It shows what a real visitor gets, and
	// it separates servers that do not support PQ (they pick X25519 here)
	// from servers that break when a PQ key share is present.
	browser, _, err := connect(m.Host, browserConfig(m.Host))
	switch {
	case err == nil:
		m.BrowserOK = boolPtr(true)
		m.BrowserGroup = browser.CurveID.String()
	case isServerRejection(err):
		m.BrowserOK = boolPtr(false)
		m.Errors = append(m.Errors, "browser-like: "+err.Error())
	default:
		m.Errors = append(m.Errors, "browser-like: "+err.Error())
	}

	// Step 3: one handshake per post-quantum group, on the host that worked.
	for _, group := range pqGroups {
		_, _, err := connect(m.Host, pqConfig(m.Host, group))
		switch {
		case err == nil:
			m.PQ[group] = boolPtr(true)
		case isServerRejection(err):
			m.PQ[group] = boolPtr(false)
		default:
			m.PQ[group] = nil // network problem: we do not know the answer
			m.Errors = append(m.Errors, group.String()+": "+err.Error())
		}
	}

	// Step 4: classification.
	m.Classification = classify(m.PQ, m.BrowserGroup)
	return m
}

// handshake opens one TLS connection, reads its state and closes it.
// The timeout covers both the TCP connection and the TLS handshake.
func (p *Prober) handshake(host string, config *tls.Config) (tls.ConnectionState, net.Addr, error) {
	<-p.Limiter // wait for our turn (rate limit)
	dialer := &net.Dialer{Timeout: p.Timeout}
	conn, err := tls.DialWithDialer(dialer, "tcp", net.JoinHostPort(host, "443"), config)
	if err != nil {
		return tls.ConnectionState{}, nil, err
	}
	defer conn.Close()
	return conn.ConnectionState(), conn.RemoteAddr(), nil
}

// referenceConfig is a "normal" connection that accepts old TLS versions and
// old cipher suites, so that old servers show up as NO_TLS13 and not as
// UNREACHABLE. Only classical groups are offered.
func referenceConfig(host string) *tls.Config {
	var suites []uint16
	for _, s := range tls.CipherSuites() {
		suites = append(suites, s.ID)
	}
	for _, s := range tls.InsecureCipherSuites() {
		suites = append(suites, s.ID) // only to detect old servers; we send no data
	}
	return &tls.Config{
		ServerName:         host,
		MinVersion:         tls.VersionTLS10,
		MaxVersion:         tls.VersionTLS13,
		CipherSuites:       suites,
		CurvePreferences:   classicalGroups,
		InsecureSkipVerify: true, // we measure key exchange, not certificate validity
	}
}

// pqConfig offers exactly ONE post-quantum group over TLS 1.3. If the
// handshake completes, the server supports that group.
func pqConfig(host string, group tls.CurveID) *tls.Config {
	return &tls.Config{
		ServerName:         host,
		MinVersion:         tls.VersionTLS13,
		MaxVersion:         tls.VersionTLS13,
		CurvePreferences:   []tls.CurveID{group},
		InsecureSkipVerify: true,
	}
}

// isServerRejection tells a real "no" from the server apart from a network
// problem. Checked on Go 1.27.3:
//   - a TLS alert from the server comes as *net.OpError with Op "remote error"
//     (e.g. "remote error: tls: handshake failure") -> rejection;
//   - DNS errors, refused connections, resets and timeouts come as
//     *net.OpError with other Ops (or as io.EOF) -> network problem;
//   - other local TLS errors (e.g. the server asked for a group we did not
//     offer) -> rejection.
func isServerRejection(err error) bool {
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return opErr.Op == "remote error"
	}
	var netErr net.Error
	if errors.As(err, &netErr) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return false
	}
	return true
}

// browserConfig imitates a browser offer: TLS 1.3 with a hybrid key share
// AND a classical fallback key share in the same ClientHello.
func browserConfig(host string) *tls.Config {
	return &tls.Config{
		ServerName:         host,
		MinVersion:         tls.VersionTLS13,
		MaxVersion:         tls.VersionTLS13,
		CurvePreferences:   browserGroups,
		InsecureSkipVerify: true,
	}
}

// classify turns the results into one label. browserGroup is the group the
// server chose in the browser-like handshake ("" if it failed).
//
// Rules, in order:
//  1. PQC_HYBRID if a hybrid group was accepted, in its own test or in the
//     browser-like test;
//  2. PQC_PURE if only MLKEM1024 was accepted;
//  3. CLASSICAL if the browser-like test chose a classical group: the server
//     saw X25519MLKEM768 and preferred X25519, so a real visitor gets a
//     classical key exchange (even if a PQ-only test hit a network error);
//  4. INCONCLUSIVE if some PQ test hit a network error;
//  5. CLASSICAL otherwise (every PQ group was rejected).
func classify(pq map[tls.CurveID]*bool, browserGroup string) string {
	accepted := func(g tls.CurveID) bool { return pq[g] != nil && *pq[g] }
	switch {
	case accepted(tls.X25519MLKEM768) || accepted(tls.SecP256r1MLKEM768) ||
		browserGroup == tls.X25519MLKEM768.String():
		return ClassPQCHybrid
	case accepted(tls.MLKEM1024):
		return ClassPQCPure
	case browserGroup != "":
		return ClassClassical
	}
	for _, g := range pqGroups {
		if pq[g] == nil {
			return ClassInconclusive
		}
	}
	return ClassClassical
}

func boolPtr(b bool) *bool { return &b }
