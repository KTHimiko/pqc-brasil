// Command peeringdb builds the list of Brazilian ISP websites from PeeringDB.
//
// Source: the public PeeringDB API (https://www.peeringdb.com/apidocs/).
// Filter: organizations with country = BR, networks whose type includes
// "Cable/DSL/ISP" and that declare a website. The website is reduced to its
// host name, third-party platforms (social networks etc.) are dropped, and
// duplicates are merged (keeping every ASN that declared the same site).
//
// Outputs:
//   - a CSV for the collector (header: domain,sector,source);
//   - a JSON snapshot of the filtered networks, so the list can be rebuilt
//     even after PeeringDB changes.
//
// Usage (from this folder):
//
//	go run . -out ../../isp-peeringdb.csv -snapshot ../../raw/peeringdb-isp-br.json
package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"slices"
	"sort"
	"strings"
	"time"
)

const apiBase = "https://www.peeringdb.com/api"

// ispType is the PeeringDB network type for access providers.
const ispType = "Cable/DSL/ISP"

// thirdParty lists platforms that are not the ISP's own website. If a
// network declares one of these, it is excluded (and counted).
var thirdParty = []string{
	"facebook.com", "instagram.com", "linkedin.com", "youtube.com",
	"twitter.com", "x.com", "wa.me", "whatsapp.com", "linktr.ee",
	"he.net", "peeringdb.com",
}

type org struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type network struct {
	ID        int      `json:"id"`
	ASN       int      `json:"asn"`
	Name      string   `json:"name"`
	Website   string   `json:"website"`
	InfoType  string   `json:"info_type"`
	InfoTypes []string `json:"info_types"`
	OrgID     int      `json:"org_id"`
}

func main() {
	outPath := flag.String("out", "../../isp-peeringdb.csv", "CSV file to write")
	snapshotPath := flag.String("snapshot", "../../raw/peeringdb-isp-br.json", "JSON snapshot of the filtered networks")
	flag.Parse()

	retrieved := time.Now().UTC()
	client := &http.Client{Timeout: 2 * time.Minute}

	var orgs []org
	if err := getJSON(client, apiBase+"/org?country=BR&depth=0&fields=id,name", &orgs); err != nil {
		fail(err)
	}
	brOrg := map[int]bool{}
	for _, o := range orgs {
		brOrg[o.ID] = true
	}

	var nets []network
	if err := getJSON(client, apiBase+"/net?depth=0&fields=id,asn,name,website,info_type,info_types,org_id", &nets); err != nil {
		fail(err)
	}

	// Keep Brazilian ISP networks.
	var isps []network
	for _, n := range nets {
		if brOrg[n.OrgID] && isISP(n) {
			isps = append(isps, n)
		}
	}
	sort.Slice(isps, func(i, j int) bool { return isps[i].ASN < isps[j].ASN })

	// Reduce websites to host names and merge duplicates.
	asnsByHost := map[string][]int{}
	var noWebsite, excluded, invalid int
	for _, n := range isps {
		raw := strings.TrimSpace(n.Website)
		if raw == "" {
			noWebsite++
			continue
		}
		host, ok := hostOf(raw)
		if !ok {
			invalid++
			continue
		}
		if isThirdParty(host) {
			excluded++
			continue
		}
		asnsByHost[host] = append(asnsByHost[host], n.ASN)
	}

	hosts := make([]string, 0, len(asnsByHost))
	for h := range asnsByHost {
		hosts = append(hosts, h)
	}
	sort.Strings(hosts)

	if err := writeCSV(*outPath, hosts, asnsByHost, retrieved, len(orgs), len(isps), noWebsite, excluded, invalid); err != nil {
		fail(err)
	}
	if err := writeSnapshot(*snapshotPath, isps, retrieved); err != nil {
		fail(err)
	}

	fmt.Printf("Retrieved:              %s\n", retrieved.Format(time.RFC3339))
	fmt.Printf("Brazilian organizations: %d\n", len(orgs))
	fmt.Printf("Brazilian ISP networks:  %d\n", len(isps))
	fmt.Printf("  without website:       %d\n", noWebsite)
	fmt.Printf("  invalid website:       %d\n", invalid)
	fmt.Printf("  third-party website:   %d\n", excluded)
	fmt.Printf("Unique hosts in CSV:     %d -> %s\n", len(hosts), *outPath)
}

func isISP(n network) bool {
	if slices.Contains(n.InfoTypes, ispType) {
		return true
	}
	return n.InfoType == ispType
}

// hostOf extracts the lower-case host name from a website value such as
// "https://www.example.com.br/site/" -> "example.com.br". A leading "www."
// is removed so that "x.com.br" and "www.x.com.br" count once; the collector
// tries "www." by itself when the bare name does not answer.
// IP addresses are rejected.
func hostOf(raw string) (string, bool) {
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	host = strings.TrimPrefix(host, "www.")
	if host == "" || !strings.Contains(host, ".") || net.ParseIP(host) != nil {
		return "", false
	}
	return host, true
}

func isThirdParty(host string) bool {
	for _, d := range thirdParty {
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

func writeCSV(path string, hosts []string, asns map[string][]int, retrieved time.Time, nOrgs, nISPs, noWebsite, excluded, invalid int) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// Comment lines (#) are ignored by the collector but document the list.
	fmt.Fprintf(file, "# Source: PeeringDB API (%s), retrieved %s\n", apiBase, retrieved.Format(time.RFC3339))
	fmt.Fprintf(file, "# Filter: org country=BR; network type %q; website reduced to host name without \"www.\"\n", ispType)
	fmt.Fprintf(file, "# Counts: %d BR orgs, %d ISP networks, %d without website, %d invalid, %d third-party, %d unique hosts\n",
		nOrgs, nISPs, noWebsite, invalid, excluded, len(hosts))
	fmt.Fprintln(file, "# Built by listas/tools/peeringdb. Do not edit by hand.")

	w := csv.NewWriter(file)
	w.Write([]string{"domain", "sector", "source"})
	for _, h := range hosts {
		labels := make([]string, len(asns[h]))
		for i, a := range asns[h] {
			labels[i] = fmt.Sprintf("AS%d", a)
		}
		w.Write([]string{h, "isp", "peeringdb:" + strings.Join(labels, " ")})
	}
	w.Flush()
	return w.Error()
}

func writeSnapshot(path string, isps []network, retrieved time.Time) error {
	data, err := json.MarshalIndent(map[string]any{
		"source":    apiBase,
		"retrieved": retrieved.Format(time.RFC3339),
		"filter":    "org country=BR; network type " + ispType,
		"networks":  isps,
	}, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// getJSON downloads a PeeringDB API endpoint and decodes its "data" field.
func getJSON(client *http.Client, endpoint string, target any) error {
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "research-list-builder/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: HTTP %d", endpoint, resp.StatusCode)
	}
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return err
	}
	return json.Unmarshal(envelope.Data, target)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
