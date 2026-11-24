// Command govbr builds the government domain lists.
//
// Municipal level ("gov-municipal"):
//   - every municipality from the official IBGE list (servicodados.ibge.gov.br);
//   - candidate name "<city>.<uf>.gov.br", where <city> is the name without
//     accents, spaces or punctuation (e.g. "Águas de Lindóia" -> "aguasdelindoia"),
//     and, if that does not exist, the hyphenated form ("aguas-de-lindoia");
//   - a candidate is kept when it, or "www." + it, exists in DNS.
//
// National level ("gov-federal"):
//   - the official "Domínios Gov.br" registry (last public copy: 2018, mirrored
//     on GitHub by GovBrasil/Sites), minus the official list of cancelled
//     domains (gov.br "unificação de canais");
//   - kept when the name, or "www." + it, exists in DNS;
//   - plus "gov.br" itself: the unified federal portal (www.gov.br), which now
//     hosts most federal bodies.
//
// DNS is used instead of Certificate Transparency because crt.sh truncates
// large wildcard queries (checked on 2026-11-24: adamantina.sp.gov.br has valid
// certificates but was missing from the "%.sp.gov.br" result).
//
// Usage (from this folder):
//
//	go run .
package main

import (
	"context"
	"crypto/rand"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const (
	ibgeURL      = "https://servicodados.ibge.gov.br/api/v1/localidades/municipios?view=nivelado"
	registryURL  = "https://github.com/GovBrasil/Sites/raw/refs/heads/master/dados/dominios-gov-br.csv"
	cancelledURL = "https://www.gov.br/governodigital/pt-br/estrategias-e-governanca-digital/transformacao-digital/ferramentas/unificacao-de-canais/lista-de-dominios-cancelados.csv"
	userAgent    = "research-list-builder/1.0"
)

type municipality struct {
	ID   int    `json:"municipio-id"`
	Name string `json:"municipio-nome"`
	UF   string `json:"UF-sigla"`
}

// entry is one line of an output CSV.
type entry struct {
	Domain string
	Source string
}

func main() {
	outMunicipal := flag.String("out-municipal", "../../gov-municipal.csv", "CSV for municipalities")
	outFederal := flag.String("out-federal", "../../gov-federal.csv", "CSV for the national .gov.br registry")
	rawDir := flag.String("raw", "../../raw", "folder for snapshots of the downloaded sources")
	rate := flag.Int("dns-rate", 25, "DNS lookups per second (in total)")
	flag.Parse()

	retrieved := time.Now().UTC()
	client := &http.Client{Timeout: 2 * time.Minute}
	if err := os.MkdirAll(*rawDir, 0o755); err != nil {
		fail(err)
	}

	ibgeRaw, err := download(client, ibgeURL, filepath.Join(*rawDir, "ibge-municipios.json"))
	if err != nil {
		fail(err)
	}
	registryRaw, err := download(client, registryURL, filepath.Join(*rawDir, "govbr-dominios-2018.csv"))
	if err != nil {
		fail(err)
	}
	cancelledRaw, err := download(client, cancelledURL, filepath.Join(*rawDir, "govbr-dominios-cancelados.csv"))
	if err != nil {
		fail(err)
	}

	var munis []municipality
	if err := json.Unmarshal(ibgeRaw, &munis); err != nil {
		fail(fmt.Errorf("IBGE: %w", err))
	}
	registry, err := parseRegistry(registryRaw)
	if err != nil {
		fail(err)
	}
	cancelled := parseCancelled(cancelledRaw)

	checker := newDNSChecker(*rate)
	defer checker.Stop()

	// Municipal level.
	municipal, mStats := buildMunicipal(munis, checker)
	header := []string{
		fmt.Sprintf("# Source: IBGE municipalities (%s) + DNS check, built %s", ibgeURL, retrieved.Format(time.RFC3339)),
		"# Rule: <city>.<uf>.gov.br (city name without accents/spaces/punctuation, then hyphenated form); kept if it or www.<it> resolves",
		fmt.Sprintf("# Counts: %d municipalities, %d found (%d concatenated, %d hyphenated), %d not found, %d DNS errors, %d skipped (wildcard zone: %s), %d known name collisions",
			len(munis), len(municipal), mStats.concat, mStats.hyphen, mStats.notFound, mStats.dnsErrors,
			mStats.wildcardSkipped, strings.Join(mStats.wildcardUFs, " "), mStats.collisions),
		"# Built by listas/tools/govbr. Do not edit by hand.",
	}
	if err := writeCSV(*outMunicipal, header, "gov-municipal", municipal); err != nil {
		fail(err)
	}

	// National level.
	federal, fStats := buildFederal(registry, cancelled, checker)
	header = []string{
		fmt.Sprintf("# Source: Domínios Gov.br registry (2018 copy: %s) minus cancelled list (%s) + DNS check, built %s",
			registryURL, cancelledURL, retrieved.Format(time.RFC3339)),
		"# Plus gov.br itself (unified federal portal www.gov.br)",
		fmt.Sprintf("# Counts: %d registry domains, %d cancelled removed, %d resolve, %d not found, %d DNS errors",
			fStats.registry, fStats.cancelled, fStats.found, fStats.notFound, fStats.dnsErrors),
		"# Built by listas/tools/govbr. Do not edit by hand.",
	}
	if err := writeCSV(*outFederal, header, "gov-federal", federal); err != nil {
		fail(err)
	}

	fmt.Printf("Built:       %s\n", retrieved.Format(time.RFC3339))
	fmt.Printf("Municipal:   %d of %d municipalities (concatenated %d, hyphenated %d, not found %d, DNS errors %d, wildcard-skipped %d %v, collisions %d) -> %s\n",
		len(municipal), len(munis), mStats.concat, mStats.hyphen, mStats.notFound, mStats.dnsErrors,
		mStats.wildcardSkipped, mStats.wildcardUFs, mStats.collisions, *outMunicipal)
	fmt.Printf("Federal:     %d domains (registry %d, cancelled removed %d, not found %d, DNS errors %d, +gov.br) -> %s\n",
		len(federal), fStats.registry, fStats.cancelled, fStats.notFound, fStats.dnsErrors, *outFederal)
}

type municipalStats struct {
	concat, hyphen, notFound, dnsErrors int
	wildcardUFs                         []string
	wildcardSkipped                     int
	collisions                          int
}

// knownCollisions are candidate names that exist but belong to another public
// body, not to the municipality. Each one was checked by hand (home page title).
// To look for more, compare city names with common agency words
// (saude, educacao, seguranca...).
var knownCollisions = map[string]string{
	// 2026-11-24: <title>Início | sesab</title> — Secretaria da Saúde do
	// Estado da Bahia, not the city of Saúde (BA).
	"saude.ba.gov.br": "SESAB (state health secretariat of Bahia)",
}

// wildcardZones finds state zones (<uf>.gov.br) that answer ANY name, such
// as df.gov.br. In those zones a resolving name proves nothing, so their
// municipalities are skipped. A random label is used so it cannot exist.
func wildcardZones(munis []municipality, checker *dnsChecker) map[string]bool {
	out := map[string]bool{}
	seen := map[string]bool{}
	for _, m := range munis {
		uf := strings.ToLower(m.UF)
		if seen[uf] {
			continue
		}
		seen[uf] = true
		probe := "wildcard-probe-" + randomLabel() + "." + uf + ".gov.br"
		if ok, err := checker.exists(probe); err == nil && ok {
			out[uf] = true
		}
	}
	return out
}

func randomLabel() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// buildMunicipal checks the candidate names of every municipality in parallel.
func buildMunicipal(munis []municipality, checker *dnsChecker) ([]entry, municipalStats) {
	var st municipalStats
	wildcard := wildcardZones(munis, checker)
	for uf := range wildcard {
		st.wildcardUFs = append(st.wildcardUFs, strings.ToUpper(uf))
	}
	sort.Strings(st.wildcardUFs)

	type result struct {
		entry     entry
		variant   string // "concat", "hyphen" or ""
		dnsErr    bool
		wildcard  bool
		collision bool
	}
	results := make([]result, len(munis))
	parallel(len(munis), func(i int) {
		m := munis[i]
		uf := strings.ToLower(m.UF)
		if wildcard[uf] {
			results[i] = result{wildcard: true}
			return
		}
		concat, hyphen := citySlugs(m.Name)
		variants := []struct{ name, label string }{{concat, "concat"}}
		if hyphen != concat {
			variants = append(variants, struct{ name, label string }{hyphen, "hyphen"})
		}
		anyErr := false
		for _, v := range variants {
			domain := v.name + "." + uf + ".gov.br"
			if _, collides := knownCollisions[domain]; collides {
				results[i] = result{collision: true}
				return
			}
			ok, err := checker.ExistsWithWWW(domain)
			if err != nil {
				anyErr = true
				continue
			}
			if ok {
				results[i] = result{entry: entry{domain, "ibge:" + strconv.Itoa(m.ID)}, variant: v.label}
				return
			}
		}
		results[i] = result{dnsErr: anyErr}
	})

	var out []entry
	for _, r := range results {
		switch {
		case r.wildcard:
			st.wildcardSkipped++
		case r.collision:
			st.collisions++
		case r.variant == "concat":
			st.concat++
			out = append(out, r.entry)
		case r.variant == "hyphen":
			st.hyphen++
			out = append(out, r.entry)
		case r.dnsErr:
			st.dnsErrors++
		default:
			st.notFound++
		}
	}
	return out, st
}

type federalStats struct{ registry, cancelled, found, notFound, dnsErrors int }

func buildFederal(registry []string, cancelled map[string]bool, checker *dnsChecker) ([]entry, federalStats) {
	st := federalStats{registry: len(registry)}
	var candidates []string
	for _, d := range registry {
		if cancelled[d] {
			st.cancelled++
			continue
		}
		candidates = append(candidates, d)
	}

	found := make([]bool, len(candidates))
	errs := make([]bool, len(candidates))
	parallel(len(candidates), func(i int) {
		ok, err := checker.ExistsWithWWW(candidates[i])
		found[i], errs[i] = ok, err != nil
	})

	out := []entry{{"gov.br", "manual:unified-federal-portal"}}
	for i, d := range candidates {
		switch {
		case found[i]:
			st.found++
			out = append(out, entry{d, "govbr-registry-2018"})
		case errs[i]:
			st.dnsErrors++
		default:
			st.notFound++
		}
	}
	return out, st
}

// citySlugs turns "Alta Floresta D'Oeste" into "altaflorestadoeste" and
// "alta-floresta-doeste".
func citySlugs(name string) (concat, hyphen string) {
	var words []string
	for _, w := range strings.FieldsFunc(stripAccents(strings.ToLower(name)), func(r rune) bool {
		return r == ' ' || r == '-'
	}) {
		var b strings.Builder
		for _, r := range w {
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
				b.WriteRune(r)
			}
		}
		if b.Len() > 0 {
			words = append(words, b.String())
		}
	}
	return strings.Join(words, ""), strings.Join(words, "-")
}

func stripAccents(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(s) {
		if !unicode.Is(unicode.Mn, r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// parseRegistry reads the semicolon-separated registry and returns the
// unique, lower-case domain names ending in ".gov.br".
func parseRegistry(raw []byte) ([]string, error) {
	r := csv.NewReader(strings.NewReader(string(raw)))
	r.Comma = ';'
	r.FieldsPerRecord = -1 // the 2018 file has a malformed row; we only need column 1
	r.LazyQuotes = true
	seen := map[string]bool{}
	var out []string
	first := true
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("registry: %w", err)
		}
		if first {
			first = false
			if len(rec) == 0 || strings.TrimSpace(strings.TrimPrefix(rec[0], "\ufeff")) != "dominio" {
				return nil, fmt.Errorf("registry: unexpected header %q", rec)
			}
			continue
		}
		d := strings.ToLower(strings.TrimSpace(rec[0]))
		if strings.HasSuffix(d, ".gov.br") && !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	sort.Strings(out)
	return out, nil
}

func parseCancelled(raw []byte) map[string]bool {
	out := map[string]bool{}
	for _, line := range strings.Split(string(raw), "\n") {
		d := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(line, "\ufeff")))
		if strings.HasSuffix(d, ".gov.br") {
			out[d] = true
		}
	}
	return out
}

// dnsChecker answers "does this name exist?" with a shared rate limit.
type dnsChecker struct {
	ticker   *time.Ticker
	resolver *net.Resolver
}

func newDNSChecker(perSecond int) *dnsChecker {
	if perSecond < 1 {
		perSecond = 1
	}
	return &dnsChecker{ticker: time.NewTicker(time.Second / time.Duration(perSecond)), resolver: net.DefaultResolver}
}

func (c *dnsChecker) Stop() { c.ticker.Stop() }

// ExistsWithWWW reports whether name or "www."+name has an address record.
// A definite "no such host" for both is (false, nil); a lookup failure that is
// not "no such host" (timeout, server failure) is returned as an error after
// one retry, so that it is counted apart from "not found".
func (c *dnsChecker) ExistsWithWWW(name string) (bool, error) {
	var lastErr error
	for _, host := range []string{name, "www." + name} {
		ok, err := c.exists(host)
		if err != nil {
			lastErr = err
			continue
		}
		if ok {
			return true, nil
		}
	}
	return false, lastErr
}

func (c *dnsChecker) exists(host string) (bool, error) {
	var err error
	for attempt := 0; attempt < 2; attempt++ {
		<-c.ticker.C
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, err = c.resolver.LookupHost(ctx, host)
		cancel()
		if err == nil {
			return true, nil
		}
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			return false, nil
		}
	}
	return false, err
}

// parallel runs fn(0..n-1) with a small number of goroutines. The DNS rate
// limit is shared, so more workers only help to hide slow answers.
func parallel(n int, fn func(i int)) {
	const workers = 16
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				fn(i)
			}
		}()
	}
	for i := 0; i < n; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
}

func download(client *http.Client, url, savePath string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return data, os.WriteFile(savePath, data, 0o644)
}

func writeCSV(path string, header []string, sector string, entries []entry) error {
	sort.Slice(entries, func(i, j int) bool { return entries[i].Domain < entries[j].Domain })
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	for _, h := range header {
		fmt.Fprintln(file, h)
	}
	w := csv.NewWriter(file)
	w.Write([]string{"domain", "sector", "source"})
	seen := map[string]bool{}
	for _, e := range entries {
		if seen[e.Domain] {
			continue
		}
		seen[e.Domain] = true
		w.Write([]string{e.Domain, sector, e.Source})
	}
	w.Flush()
	return w.Error()
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
