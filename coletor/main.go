// Command coletor checks whether a website accepts post-quantum key exchange.
//
// F1 (proof of concept): it opens one TLS 1.3 connection to <domain>:443
// offering ONLY the hybrid group X25519MLKEM768. If the handshake completes,
// the server supports it; if it fails, it does not (or the site is down).
//
// Usage: go run . <domain>
package main

import (
	"crypto/tls"
	"fmt"
	"net"
	"os"
	"time"
)

// connectTimeout limits how long we wait for the server, so a dead site
// cannot hang the program.
const connectTimeout = 10 * time.Second

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: coletor <domain>   (example: coletor cloudflare.com)")
		os.Exit(1)
	}

	domain := os.Args[1]
	fmt.Printf("Testing: %s\n", domain)

	config := &tls.Config{
		// ServerName is sent in the handshake (SNI) so the server knows
		// which site we want, like a browser does.
		ServerName: domain,

		// Post-quantum groups only exist in TLS 1.3.
		MinVersion: tls.VersionTLS13,
		MaxVersion: tls.VersionTLS13,

		// Offer ONLY the post-quantum hybrid group. When this list is set,
		// Go uses exactly these groups instead of its defaults.
		CurvePreferences: []tls.CurveID{tls.X25519MLKEM768},

		// We measure key exchange, not certificate validity. Without this,
		// a site with an expired certificate would look like "no PQC".
		// Safe here because we send no data over the connection.
		// openssl s_client behaves the same way (it reports, but continues).
		InsecureSkipVerify: true,
	}

	dialer := &net.Dialer{Timeout: connectTimeout}
	address := net.JoinHostPort(domain, "443")

	start := time.Now()
	conn, err := tls.DialWithDialer(dialer, "tcp", address, config)
	elapsed := time.Since(start)

	if err != nil {
		fmt.Println("Result:   NOT ACCEPTED (handshake with X25519MLKEM768 failed)")
		fmt.Printf("Error:    %v\n", err)
		fmt.Printf("Time:     %d ms\n", elapsed.Milliseconds())
		os.Exit(2)
	}
	defer conn.Close()

	state := conn.ConnectionState()
	fmt.Println("Result:   ACCEPTED")
	fmt.Printf("TLS:      %s\n", tls.VersionName(state.Version))
	fmt.Printf("Group:    %s\n", state.CurveID)
	fmt.Printf("Time:     %d ms\n", elapsed.Milliseconds())
}
