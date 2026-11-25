// Command bcb builds the financial sector lists from Banco Central do Brasil
// open data ("Relação de Instituições em Funcionamento no País", Olinda API
// Instituicoes_em_funcionamento/v1, license ODbL).
//
// Sectors:
//   - "bank": every institution in the SedesBancoComMultCE resource (multiple,
//     commercial and exchange banks, Caixa, Banco do Brasil, foreign branches);
//   - "fintech": payment institutions, direct credit companies (SCD) and
//     peer-to-peer lending companies (SEP) from the SedesSociedades resource.
//     Brokers, DTVMs and traditional finance companies are left out.
//
// One domain per institution:
//  1. the website the institution declares (SITIO_NA_INTERNET), reduced to the
//     host name without "www.", unless it is a third-party host (messaging or
//     link shortener, see thirdPartyHosts);
//  2. otherwise, or if the declared name does not exist in DNS, the domains
//     of type "Dominio próprio" in the official DominiosVerificados resource
//     for the same CNPJ, fewest labels first, then alphabetical;
//  3. the first candidate that (or whose "www.") exists in DNS is kept.
//
// Institutions that share a domain become one line; the source column lists
// all their CNPJ roots.
//
// Usage (from this folder):
//
//	go run .
package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	olindaBase = "https://olinda.bcb.gov.br/olinda/servico/Instituicoes_em_funcionamento/versao/v1/odata/"
	// $top is above the size of every resource (the largest has ~1.9k rows),
	// so one request returns the whole resource.
	query     = "?$format=json&$top=100000"
	userAgent = "research-list-builder/1.0"

	// verifiedOwnType is the DominiosVerificados type for a domain registered
	// by the institution itself (spelling as published, without accent).
	verifiedOwnType = "Dominio próprio"
)

// fintechSegments are the SedesSociedades segments kept for "fintech".
var fintechSegments = map[string]bool{
	"Instituição de Pagamento":              true,
	"Sociedade de Crédito Direto":           true,
	"Sociedade de Empréstimo entre Pessoas": true,
}

// thirdPartyHosts are declared "websites" that belong to someone else
// (messaging apps and link shorteners). Seen in the 2026-11-25 snapshot.
var thirdPartyHosts = map[string]bool{
	"wa.me":            true,
	"api.whatsapp.com": true,
	"whatsapp.com":     true,
	"bit.ly":           true,
	"rebrand.ly":       true,
}

// institution is one row of a "Sedes*" resource.
type institution struct {
	CNPJ    string `json:"CNPJ"`
	Name    string `json:"NOME_INSTITUICAO"`
	Segment string `json:"SEGMENTO"`
	Website string `json:"SITIO_NA_INTERNET"`
}

// verifiedDomain is one row of the DominiosVerificados resource.
type verifiedDomain struct {
	CNPJ   string `json:"CNPJ"`
	Domain string `json:"DOMINIO"`
	Type   string `json:"TIPO_DE_DOMINIO"`
}

// entry is one line of an output CSV.
type entry struct {
	Domain string
	Source string
}

// resolver tells whether a name, or "www." + it, exists in DNS.
type resolver interface {
	ExistsWithWWW(name string) (bool, error)
}

func main() {
	outBank := flag.String("out-bank", "../../bank-bcb.csv", "CSV for banks")
	outFintech := flag.String("out-fintech", "../../fintech-bcb.csv", "CSV for fintechs")
	rawDir := flag.String("raw", "../../raw", "folder for snapshots of the downloaded sources")
	rate := flag.Int("dns-rate", 25, "DNS lookups per second (in total)")
	flag.Parse()

	retrieved := time.Now().UTC()
	client := &http.Client{Timeout: 2 * time.Minute}
	if err := os.MkdirAll(*rawDir, 0o755); err != nil {
		fail(err)
	}

	var banks, societies []institution
	var verified []verifiedDomain
	for _, r := range []struct {
		resource, file string
		into           any
	}{
		{"SedesBancoComMultCE", "bcb-sedes-bancos.json", &banks},
		{"SedesSociedades", "bcb-sedes-sociedades.json", &societies},
		{"DominiosVerificados", "bcb-dominios-verificados.json", &verified},
	} {
		raw, err := download(client, olindaBase+r.resource+query, filepath.Join(*rawDir, r.file))
		if err != nil {
			fail(err)
		}
		if err := decodeOData(raw, r.into); err != nil {
			fail(fmt.Errorf("%s: %w", r.resource, err))
		}
	}

	var fintechs []institution
	for _, s := range societies {
		if fintechSegments[s.Segment] {
			fintechs = append(fintechs, s)
		}
	}
	own := ownDomains(verified)
	if len(own) == 0 {
		fail(fmt.Errorf("DominiosVerificados: no row of type %q (was the label renamed?)", verifiedOwnType))
	}

	checker := newDNSChecker(*rate)
	defer checker.Stop()

	for _, list := range []struct {
		sector, path, what string
		insts              []institution
	}{
		{"bank", *outBank, "SedesBancoComMultCE (all segments)", banks},
		{"fintech", *outFintech, "SedesSociedades (payment institutions, SCD, SEP)", fintechs},
	} {
		entries, st := build(list.insts, own, checker)
		header := []string{
			fmt.Sprintf("# Source: Banco Central do Brasil, Relação de Instituições em Funcionamento no País (ODbL), %s%s + DominiosVerificados + DNS check, built %s",
				olindaBase, list.what, retrieved.Format(time.RFC3339)),
			"# Rule: declared website host (without www.), else own verified domain (DominiosVerificados, \"Dominio próprio\"); kept if it or www.<it> resolves",
			fmt.Sprintf("# Counts: %d institutions, %d declared a website, %d declared third-party/invalid, %d via declared, %d via verified, %d without domain, %d DNS errors, %d unique domains",
				st.institutions, st.declared, st.discarded, st.viaDeclared, st.viaVerified, len(st.without), st.dnsErrors, len(entries)),
			"# Built by listas/tools/bcb. Do not edit by hand.",
		}
		if err := writeCSV(list.path, header, list.sector, entries); err != nil {
			fail(err)
		}
		fmt.Printf("%-8s %d of %d institutions -> %d unique domains (declared %d, discarded %d, via declared %d, via verified %d, DNS errors %d) -> %s\n",
			list.sector, st.institutions-len(st.without), st.institutions, len(entries),
			st.declared, st.discarded, st.viaDeclared, st.viaVerified, st.dnsErrors, list.path)
		for _, w := range st.without {
			fmt.Printf("  without domain: %s\n", w)
		}
	}
	fmt.Printf("Built: %s\n", retrieved.Format(time.RFC3339))
}

type stats struct {
	institutions, declared, discarded int
	viaDeclared, viaVerified          int
	dnsErrors                         int
	without                           []string // "CNPJ name (declared: ...)"
}

// build picks one domain per institution and merges institutions that share
// a domain.
func build(insts []institution, own map[string][]string, dns resolver) ([]entry, stats) {
	st := stats{institutions: len(insts)}
	type pick struct {
		domain, origin string
		dnsErr         bool
	}
	picks := make([]pick, len(insts))
	parallel(len(insts), func(i int) {
		p := &picks[i]
		inst := insts[i]
		var candidates []string
		var origins []string
		if h, ok := normalizeHost(inst.Website); ok && !thirdPartyHosts[h] {
			candidates = append(candidates, h)
			origins = append(origins, "declared")
		}
		for _, d := range own[inst.CNPJ] {
			candidates = append(candidates, d)
			origins = append(origins, "verified")
		}
		seen := map[string]bool{}
		for k, c := range candidates {
			if seen[c] {
				continue
			}
			seen[c] = true
			ok, err := dns.ExistsWithWWW(c)
			if err != nil {
				p.dnsErr = true
				continue
			}
			if ok {
				p.domain, p.origin = c, origins[k]
				return
			}
		}
	})

	cnpjs := map[string][]string{}
	origin := map[string]string{}
	for i, inst := range insts {
		declared := strings.TrimSpace(inst.Website) != ""
		if declared {
			st.declared++
			if h, ok := normalizeHost(inst.Website); !ok || thirdPartyHosts[h] {
				st.discarded++
			}
		}
		p := picks[i]
		if p.domain == "" {
			if p.dnsErr {
				st.dnsErrors++
			}
			st.without = append(st.without, fmt.Sprintf("%s %s (declared: %q)", inst.CNPJ, inst.Name, strings.TrimSpace(inst.Website)))
			continue
		}
		if p.origin == "declared" {
			st.viaDeclared++
		} else {
			st.viaVerified++
		}
		cnpjs[p.domain] = append(cnpjs[p.domain], inst.CNPJ)
		// "declared" wins when institutions sharing a domain differ.
		if origin[p.domain] != "declared" {
			origin[p.domain] = p.origin
		}
	}

	var entries []entry
	for d, cs := range cnpjs {
		sort.Strings(cs)
		entries = append(entries, entry{Domain: d, Source: "bcb-" + origin[d] + ":" + strings.Join(cs, " ")})
	}
	return entries, st
}

// ownDomains maps CNPJ root -> normalized "Dominio próprio" domains, fewest
// labels first, then alphabetical (so brb.com.br comes before dtvm.brb.com.br).
func ownDomains(rows []verifiedDomain) map[string][]string {
	out := map[string][]string{}
	for _, r := range rows {
		if r.Type != verifiedOwnType {
			continue
		}
		h, ok := normalizeHost(r.Domain)
		if !ok {
			continue
		}
		out[r.CNPJ] = append(out[r.CNPJ], h)
	}
	for k, ds := range out {
		sort.Slice(ds, func(i, j int) bool {
			li, lj := strings.Count(ds[i], "."), strings.Count(ds[j], ".")
			if li != lj {
				return li < lj
			}
			return ds[i] < ds[j]
		})
		out[k] = ds
	}
	return out
}

var (
	schemeRe = regexp.MustCompile(`^[a-z][a-z0-9+.-]*:/+`)
	hostRe   = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)
)

// normalizeHost reduces a declared website ("HTTPS://WWW.X.COM.BR/page",
// "http:\\www.x.com.br", "x.com.br:443") to its host name without "www.".
// It reports false when no valid host name is left.
func normalizeHost(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, `\`, "/")
	s = schemeRe.ReplaceAllString(s, "")
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	if i := strings.LastIndexByte(s, ':'); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSuffix(s, ".")
	s = strings.TrimPrefix(s, "www.")
	if !hostRe.MatchString(s) {
		return "", false
	}
	return s, true
}

// decodeOData reads the "value" array of an OData JSON answer.
func decodeOData(raw []byte, into any) error {
	var wrapper struct {
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return err
	}
	if len(wrapper.Value) == 0 {
		return errors.New(`no "value" array in the answer`)
	}
	return json.Unmarshal(wrapper.Value, into)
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
	for _, e := range entries {
		w.Write([]string{e.Domain, sector, e.Source})
	}
	w.Flush()
	return w.Error()
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
