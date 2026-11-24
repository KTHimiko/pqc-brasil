package main

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// Target is one line of a domain list.
type Target struct {
	Domain string
	Sector string
	Source string
}

// readList reads a CSV with the header "domain,sector,source".
// Lines starting with "#" are comments. Domains are lower-cased and
// duplicates are skipped (the first occurrence wins).
func readList(path string) ([]Target, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comment = '#'
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("%s: cannot read header: %w", path, err)
	}
	want := []string{"domain", "sector", "source"}
	if len(header) != len(want) {
		return nil, fmt.Errorf("%s: header must be %q, got %q", path, strings.Join(want, ","), strings.Join(header, ","))
	}
	for i := range want {
		if strings.TrimSpace(header[i]) != want[i] {
			return nil, fmt.Errorf("%s: header must be %q, got %q", path, strings.Join(want, ","), strings.Join(header, ","))
		}
	}

	var targets []Target
	seen := map[string]bool{}
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		domain := strings.ToLower(strings.TrimSpace(record[0]))
		if domain == "" || seen[domain] {
			continue
		}
		seen[domain] = true
		targets = append(targets, Target{
			Domain: domain,
			Sector: strings.TrimSpace(record[1]),
			Source: strings.TrimSpace(record[2]),
		})
	}
	return targets, nil
}

// sampleTargets returns n targets chosen in a reproducible "random" way:
// targets are ordered by SHA-256(seed + ":" + domain) and the first n are
// kept. The same list, n and seed always give the same sample, on any
// machine and any Go version. If n >= len(targets), all targets are returned.
func sampleTargets(targets []Target, n int, seed string) []Target {
	if n >= len(targets) {
		return targets
	}
	key := func(t Target) string {
		sum := sha256.Sum256([]byte(seed + ":" + t.Domain))
		return hex.EncodeToString(sum[:])
	}
	sorted := make([]Target, len(targets))
	copy(sorted, targets)
	sort.Slice(sorted, func(i, j int) bool { return key(sorted[i]) < key(sorted[j]) })
	return sorted[:n]
}
