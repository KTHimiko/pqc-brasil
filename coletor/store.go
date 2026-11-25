package main

import (
	"crypto/tls"
	"database/sql"
	"strings"
	"time"

	_ "modernc.org/sqlite" // pure-Go SQLite driver (no C compiler needed)
)

// schema creates the measurements table (see PRE_PROJETO_TCC.md, section 9).
// Columns asn, asn_org, ip_country, cdn and management are filled in phase F4.
const schema = `
CREATE TABLE IF NOT EXISTS measurements (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    run_id             TEXT    NOT NULL, -- which collection this row belongs to
    measured_at        TEXT    NOT NULL, -- UTC, RFC 3339
    domain             TEXT    NOT NULL,
    sector             TEXT    NOT NULL,
    host               TEXT,             -- name actually tested (domain or www.domain)
    ip                 TEXT,
    asn                INTEGER,
    asn_org            TEXT,
    ip_country         TEXT,
    cdn                TEXT,
    management         TEXT,             -- PROVIDER / SELF / UNKNOWN (F4)
    tls_version        TEXT,
    classical_group    TEXT,
    x25519mlkem768     INTEGER,          -- 1 accepted, 0 rejected, NULL unknown or not tested
    secp256r1mlkem768  INTEGER,
    mlkem1024          INTEGER,
    browser_ok         INTEGER,          -- browser-like handshake: 1 worked, 0 rejected, NULL network error or not tested
    browser_group      TEXT,             -- group the server chose in the browser-like handshake
    cert_signature_alg TEXT,
    classification     TEXT    NOT NULL,
    error              TEXT,
    elapsed_ms         INTEGER NOT NULL,
    UNIQUE (run_id, domain)
);`

// Store writes measurements to a SQLite file.
type Store struct {
	db *sql.DB
}

func openStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	if err := addMissingColumns(db); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// newColumns were added after the first pilots. Older database files get
// them with ALTER TABLE; their old rows keep NULL there.
var newColumns = map[string]string{
	"browser_ok":    "INTEGER",
	"browser_group": "TEXT",
}

func addMissingColumns(db *sql.DB) error {
	rows, err := db.Query(`SELECT name FROM pragma_table_info('measurements')`)
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return err
		}
		have[name] = true
	}
	rows.Close()
	for name, typ := range newColumns {
		if !have[name] {
			if _, err := db.Exec(`ALTER TABLE measurements ADD COLUMN ` + name + ` ` + typ); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Store) Close() error { return s.db.Close() }

// Done reports whether this domain was already measured in this run.
// It lets an interrupted collection continue where it stopped.
func (s *Store) Done(runID, domain string) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM measurements WHERE run_id = ? AND domain = ?`, runID, domain).Scan(&n)
	return n > 0, err
}

// Save inserts one measurement.
func (s *Store) Save(runID string, m Measurement) error {
	_, err := s.db.Exec(`
INSERT INTO measurements (
    run_id, measured_at, domain, sector, host, ip, tls_version, classical_group,
    x25519mlkem768, secp256r1mlkem768, mlkem1024, browser_ok, browser_group,
    cert_signature_alg, classification, error, elapsed_ms
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		runID,
		m.MeasuredAt.Format(time.RFC3339),
		m.Domain,
		m.Sector,
		nullString(m.Host),
		nullString(m.IP),
		nullString(m.TLSVersion),
		nullString(m.ClassicalGroup),
		nullBool(m.PQ[tls.X25519MLKEM768]),
		nullBool(m.PQ[tls.SecP256r1MLKEM768]),
		nullBool(m.PQ[tls.MLKEM1024]),
		nullBool(m.BrowserOK),
		nullString(m.BrowserGroup),
		nullString(m.CertSignatureAlg),
		m.Classification,
		nullString(strings.Join(m.Errors, " | ")),
		m.Elapsed.Milliseconds(),
	)
	return err
}

// nullString stores "" as NULL, so empty values are easy to find in SQL.
func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// nullBool stores true as 1, false as 0 and "unknown" (nil) as NULL.
func nullBool(b *bool) any {
	if b == nil {
		return nil
	}
	if *b {
		return 1
	}
	return 0
}
