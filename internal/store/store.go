// Package store is the SQLite persistence layer for links, proxies, and
// service-level settings (admin password, etc.).
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite" // pure-Go sqlite driver

	"github.com/google/uuid"

	"preview-service/internal/model"
)

// ErrNotFound is returned when a single-row lookup misses.
var ErrNotFound = errors.New("not found")

// Store wraps a *sql.DB with all persistence operations.
type Store struct {
	db *sql.DB
}

// Open opens (or creates) the SQLite database at path and runs migrations.
func Open(path string) (*Store, error) {
	// busy_timeout helps under concurrency; foreign_keys for future relations.
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// A single writer is fine for our scale; keep the pool modest.
	db.SetMaxOpenConns(1)

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

// Close releases the database handle.
func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS links (
			id          TEXT PRIMARY KEY,
			kind        TEXT NOT NULL,
			file_path   TEXT NOT NULL,
			language    TEXT NOT NULL DEFAULT '',
			expires_at  INTEGER NOT NULL DEFAULT 0,
			created_at  INTEGER NOT NULL,
			created_by  TEXT NOT NULL DEFAULT '',
			hits        INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS idx_links_expires ON links(expires_at)`,
		`CREATE INDEX IF NOT EXISTS idx_links_kind ON links(kind)`,

		`CREATE TABLE IF NOT EXISTS proxies (
			name        TEXT PRIMARY KEY,
			local_ip    TEXT NOT NULL,
			local_port  INTEGER NOT NULL,
			subdomain   TEXT NOT NULL,
			target_url  TEXT NOT NULL DEFAULT '',
			status      TEXT NOT NULL DEFAULT 'active',
			created_at  INTEGER NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_proxies_status ON proxies(status)`,

		`CREATE TABLE IF NOT EXISTS settings (
			key   TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`,
	}
	for _, q := range stmts {
		if _, err := s.db.Exec(q); err != nil {
			return fmt.Errorf("exec %q: %w", q, err)
		}
	}
	return nil
}

// ----- Links -----

// CreateLink inserts a link with a generated id (unless l.ID is set) and
// returns the stored row.
func (s *Store) CreateLink(l model.Link) (model.Link, error) {
	if l.ID == "" {
		l.ID = newID()
	}
	if l.CreatedAt.IsZero() {
		l.CreatedAt = time.Now()
	}
	if l.CreatedBy == "" {
		l.CreatedBy = "api"
	}
	const q = `INSERT INTO links(id, kind, file_path, language, expires_at, created_at, created_by, hits)
		VALUES(?,?,?,?,?,?,?,0)`
	_, err := s.db.Exec(q, l.ID, string(l.Kind), l.FilePath, l.Language, l.ExpiresAt, l.CreatedAt.Unix(), l.CreatedBy)
	if err != nil {
		return model.Link{}, fmt.Errorf("insert link: %w", err)
	}
	return l, nil
}

// GetLink returns one link by id.
func (s *Store) GetLink(id string) (model.Link, error) {
	const q = `SELECT id, kind, file_path, language, expires_at, created_at, created_by, hits
		FROM links WHERE id = ?`
	row := s.db.QueryRow(q, id)
	return scanLink(row)
}

// ListLinks returns all links ordered newest first. If kind != "" it filters
// by kind.
func (s *Store) ListLinks(kind string) ([]model.Link, error) {
	q := `SELECT id, kind, file_path, language, expires_at, created_at, created_by, hits
		FROM links`
	args := []any{}
	if kind != "" {
		q += " WHERE kind = ?"
		args = append(args, kind)
	}
	q += " ORDER BY created_at DESC"

	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, fmt.Errorf("query links: %w", err)
	}
	defer rows.Close()

	out := []model.Link{}
	for rows.Next() {
		l, err := scanLink(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// IncrementHits atomically bumps the hit counter for a link.
func (s *Store) IncrementHits(id string) error {
	_, err := s.db.Exec(`UPDATE links SET hits = hits + 1 WHERE id = ?`, id)
	return err
}

// RevokeLink marks a link expired (expires_at set 1s in the past) so it 410s on
// the very next access, regardless of sub-second timing.
func (s *Store) RevokeLink(id string) error {
	res, err := s.db.Exec(`UPDATE links SET expires_at = ? WHERE id = ?`, time.Now().Unix()-1, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteExpiredLinks removes links whose expires_at is non-zero and in the past.
// Returns the number deleted.
func (s *Store) DeleteExpiredLinks(now time.Time) (int64, error) {
	res, err := s.db.Exec(`DELETE FROM links WHERE expires_at != 0 AND expires_at < ?`, now.Unix())
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// ----- Proxies -----

// UpsertProxy inserts or replaces a proxy row.
func (s *Store) UpsertProxy(p model.Proxy) (model.Proxy, error) {
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now()
	}
	if p.Status == "" {
		p.Status = model.ProxyActive
	}
	const q = `INSERT INTO proxies(name, local_ip, local_port, subdomain, target_url, status, created_at)
		VALUES(?,?,?,?,?,?,?)
		ON CONFLICT(name) DO UPDATE SET
			local_ip=excluded.local_ip,
			local_port=excluded.local_port,
			subdomain=excluded.subdomain,
			target_url=excluded.target_url,
			status=excluded.status`
	_, err := s.db.Exec(q, p.Name, p.LocalIP, p.LocalPort, p.Subdomain, p.TargetURL, string(p.Status), p.CreatedAt.Unix())
	if err != nil {
		return model.Proxy{}, fmt.Errorf("upsert proxy: %w", err)
	}
	return p, nil
}

// GetProxy returns one proxy by name.
func (s *Store) GetProxy(name string) (model.Proxy, error) {
	const q = `SELECT name, local_ip, local_port, subdomain, target_url, status, created_at
		FROM proxies WHERE name = ?`
	row := s.db.QueryRow(q, name)
	return scanProxy(row)
}

// ListProxies returns proxies; status=="" returns all.
func (s *Store) ListProxies(status string) ([]model.Proxy, error) {
	q := `SELECT name, local_ip, local_port, subdomain, target_url, status, created_at FROM proxies`
	args := []any{}
	if status != "" {
		q += " WHERE status = ?"
		args = append(args, status)
	}
	q += " ORDER BY created_at DESC"

	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, fmt.Errorf("query proxies: %w", err)
	}
	defer rows.Close()

	out := []model.Proxy{}
	for rows.Next() {
		p, err := scanProxy(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// SetProxyStatus flips a proxy between active and stopped.
func (s *Store) SetProxyStatus(name string, status model.ProxyStatus) error {
	res, err := s.db.Exec(`UPDATE proxies SET status = ? WHERE name = ?`, string(status), name)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ----- Settings -----

// GetSetting returns the value for key, or "" if missing.
func (s *Store) GetSetting(key string) (string, error) {
	var v string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return v, err
}

// SetSetting inserts or updates a setting.
func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO settings(key,value) VALUES(?,?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// ----- scanner helpers -----

type scanner interface {
	Scan(dest ...any) error
}

func scanLink(s scanner) (model.Link, error) {
	var (
		l          model.Link
		createdAt  int64
		kind       string
		language   string
		createdBy  string
	)
	err := s.Scan(&l.ID, &kind, &l.FilePath, &language, &l.ExpiresAt, &createdAt, &createdBy, &l.Hits)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Link{}, ErrNotFound
		}
		return model.Link{}, err
	}
	l.Kind = model.LinkKind(kind)
	l.Language = language
	l.CreatedBy = createdBy
	l.CreatedAt = time.Unix(createdAt, 0)
	return l, nil
}

func scanProxy(s scanner) (model.Proxy, error) {
	var (
		p         model.Proxy
		status    string
		createdAt int64
	)
	err := s.Scan(&p.Name, &p.LocalIP, &p.LocalPort, &p.Subdomain, &p.TargetURL, &status, &createdAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Proxy{}, ErrNotFound
		}
		return model.Proxy{}, err
	}
	p.Status = model.ProxyStatus(status)
	p.CreatedAt = time.Unix(createdAt, 0)
	return p, nil
}

// newID returns an 8-character URL-safe id. uuid is plenty for collision
// resistance at our scale (~6e7 entries before 1% birthday odds).
func newID() string {
	return strings.ReplaceAll(uuid.NewString(), "-", "")[:8]
}
