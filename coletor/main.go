// Command coletor measures post-quantum key exchange support of websites.
//
// For each domain it makes one "reference" TLS handshake (classical groups
// only) and, if the server speaks TLS 1.3, one handshake per post-quantum
// group. Only TLS handshakes on port 443 are made: no data is sent, no
// ports are scanned (see PRE_PROJETO_TCC.md, section 8).
//
// Single domain (prints the result, saves nothing):
//
//	go run . cloudflare.com
//
// Batch (reads a CSV list, saves to SQLite):
//
//	go run . -list ../listas/test-sample.csv -db ../dados/measurements.db -run 2026-11-test
package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// maxRate is a hard ethical limit: never more than this many connections
// per second, whatever the -rate flag says.
const maxRate = 5

// maxWorkers caps the number of goroutines. More workers do not mean more
// connections per second (the shared limiter decides that); they only let
// other domains use the rate while one domain waits for a slow server.
const maxWorkers = 32

func main() {
	listPath := flag.String("list", "", "CSV list of domains (header: domain,sector,source)")
	dbPath := flag.String("db", "../dados/measurements.db", "SQLite file to write results to")
	runID := flag.String("run", time.Now().UTC().Format("2006-01-02"), "name of this collection (rows are grouped by it)")
	rate := flag.Int("rate", 2, fmt.Sprintf("TLS connections per second, in total (1 to %d)", maxRate))
	timeout := flag.Duration("timeout", 10*time.Second, "time limit for each connection (TCP + TLS handshake)")
	sample := flag.Int("sample", 0, "test only N domains, chosen reproducibly from the list (0 = all)")
	seed := flag.String("seed", "tcc-pqc-brasil", "seed for -sample (same seed = same sample)")
	workers := flag.Int("workers", 8, fmt.Sprintf("domains tested at the same time (1 to %d); the total rate is still limited by -rate", maxWorkers))
	gap := flag.Duration("gap", time.Second, "minimum time between two connections to the same domain")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage:")
		fmt.Fprintln(os.Stderr, "  coletor <domain>                 test one domain and print the result")
		fmt.Fprintln(os.Stderr, "  coletor -list <file.csv> [flags] test a list and save to SQLite")
		fmt.Fprintln(os.Stderr, "Flags:")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *rate < 1 || *rate > maxRate {
		fmt.Fprintf(os.Stderr, "-rate must be between 1 and %d\n", maxRate)
		os.Exit(1)
	}
	if *workers < 1 || *workers > maxWorkers {
		fmt.Fprintf(os.Stderr, "-workers must be between 1 and %d\n", maxWorkers)
		os.Exit(1)
	}

	// One shared ticker = one shared rate limit for every connection.
	ticker := time.NewTicker(time.Second / time.Duration(*rate))
	defer ticker.Stop()
	prober := &Prober{Timeout: *timeout, Limiter: ticker.C, Gap: *gap}

	switch {
	case *listPath != "":
		if err := runBatch(prober, *listPath, *dbPath, *runID, *sample, *seed, *workers); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case flag.NArg() == 1:
		printMeasurement(prober.Probe(strings.ToLower(flag.Arg(0)), "manual"))
	default:
		flag.Usage()
		os.Exit(1)
	}
}

// runBatch tests every domain of the list and saves one row per domain.
// Domains already measured in the same run are skipped, so an interrupted
// collection can be restarted with the same command.
//
// Concurrency: "workers" goroutines take domains from the jobs channel and
// probe them. All of them wait on the same rate limiter, so the total number
// of connections per second never changes. Only this function (one goroutine)
// writes to SQLite, reading finished measurements from the results channel.
func runBatch(prober *Prober, listPath, dbPath, runID string, sample int, seed string, workers int) error {
	targets, err := readList(listPath)
	if err != nil {
		return err
	}
	if sample > 0 {
		total := len(targets)
		targets = sampleTargets(targets, sample, seed)
		fmt.Printf("Sample: %d of %d domains (seed %q)\n", len(targets), total, seed)
	}
	store, err := openStore(dbPath)
	if err != nil {
		return err
	}
	defer store.Close()

	var pending []Target
	for _, t := range targets {
		done, err := store.Done(runID, t.Domain)
		if err != nil {
			return err
		}
		if !done {
			pending = append(pending, t)
		}
	}
	skipped := len(targets) - len(pending)
	fmt.Printf("Run %q: %d domains from %s -> %s (%d workers)\n", runID, len(pending), listPath, dbPath, workers)

	jobs := make(chan Target)
	results := make(chan Measurement)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range jobs {
				results <- prober.Probe(t.Domain, t.Sector)
			}
		}()
	}
	go func() {
		for _, t := range pending {
			jobs <- t
		}
		close(jobs)
	}()
	go func() {
		wg.Wait()
		close(results) // every worker finished: no more results
	}()

	counts := map[string]int{}
	var saveErr error
	i := 0
	for m := range results {
		i++
		if saveErr != nil {
			continue // keep draining so the workers can finish
		}
		if err := store.Save(runID, m); err != nil {
			saveErr = fmt.Errorf("saving %s: %w", m.Domain, err)
			continue
		}
		counts[m.Classification]++
		fmt.Printf("[%d/%d] %-32s %-13s %6d ms\n", i, len(pending), m.Domain, m.Classification, m.Elapsed.Milliseconds())
	}
	if saveErr != nil {
		return saveErr
	}

	fmt.Println("Summary:")
	for _, c := range []string{ClassPQCHybrid, ClassPQCPure, ClassClassical, ClassNoTLS13, ClassInconclusive, ClassUnreachable} {
		fmt.Printf("  %-13s %d\n", c, counts[c])
	}
	if skipped > 0 {
		fmt.Printf("  (skipped %d already measured in this run)\n", skipped)
	}
	return nil
}

// printMeasurement shows one result in a human-friendly way.
func printMeasurement(m Measurement) {
	fmt.Printf("Domain:          %s\n", m.Domain)
	fmt.Printf("Host tested:     %s\n", orDash(m.Host))
	fmt.Printf("IP:              %s\n", orDash(m.IP))
	fmt.Printf("TLS version:     %s\n", orDash(m.TLSVersion))
	fmt.Printf("Classical group: %s\n", orDash(m.ClassicalGroup))
	fmt.Printf("Cert signature:  %s\n", orDash(m.CertSignatureAlg))
	fmt.Printf("Browser-like:    %s\n", browserText(m))
	for _, g := range pqGroups {
		fmt.Printf("%-16s %s\n", g.String()+":", pqText(m.PQ, g))
	}
	fmt.Printf("Classification:  %s\n", m.Classification)
	fmt.Printf("Time:            %d ms\n", m.Elapsed.Milliseconds())
	for _, e := range m.Errors {
		fmt.Printf("Error:           %s\n", e)
	}
}

func pqText(pq map[tls.CurveID]*bool, g tls.CurveID) string {
	v, tested := pq[g]
	switch {
	case !tested:
		return "not tested"
	case v == nil:
		return "unknown (network error)"
	case *v:
		return "ACCEPTED"
	default:
		return "rejected"
	}
}

func browserText(m Measurement) string {
	switch {
	case m.BrowserGroup != "":
		return "worked, server chose " + m.BrowserGroup
	case m.BrowserOK != nil:
		return "REJECTED (server alert)"
	case m.TLSVersion == "TLS 1.3":
		return "FAILED (network error)"
	default:
		return "not tested"
	}
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
