package browser

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// Chrome is a cookie reader for Google Chrome / Chromium.
type Chrome struct{}

func NewChrome() *Chrome { return &Chrome{} }

func (c *Chrome) Name() string { return "chrome" }

func (c *Chrome) ProfilePaths() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	paths := []string{
		filepath.Join(home, ".config", "google-chrome"),
		filepath.Join(home, ".config", "chromium"),
		filepath.Join(home, ".config", "BraveSoftware", "Brave-Browser"),
		filepath.Join(home, ".config", "vivaldi"),
		filepath.Join(home, "snap", "chromium", "current", ".config", "chromium"),
	}

	var valid []string
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			valid = append(valid, p)
		}
	}
	if len(valid) == 0 {
		return nil, fmt.Errorf("no Chrome/Chromium profile found")
	}
	return valid, nil
}

func (c *Chrome) ReadCookies(domain string) ([]Cookie, error) {
	profiles, err := c.ProfilePaths()
	if err != nil {
		return nil, fmt.Errorf("find chrome profiles: %w", err)
	}

	for _, profile := range profiles {
		cookies, err := c.readFromProfile(profile, domain)
		if err != nil {
			continue
		}
		if len(cookies) > 0 {
			return cookies, nil
		}
	}
	return nil, fmt.Errorf("no cookies found for domain %s in Chrome", domain)
}

func (c *Chrome) readFromProfile(profile, domain string) ([]Cookie, error) {
	cookiePath := filepath.Join(profile, "Default", "Cookies")
	if _, err := os.Stat(cookiePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("cookies db not found")
	}

	db, err := sql.Open("sqlite3", cookiePath)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	defer db.Close()

	row := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name='cookies'")
	var n int
	if err := row.Scan(&n); err != nil || n == 0 {
		return nil, fmt.Errorf("cookies table not accessible (may be encrypted)")
	}

	rows, err := db.Query(
		`SELECT name, value FROM cookies WHERE host_key LIKE ? ORDER BY creation_utc DESC`,
		"%"+domain+"%",
	)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()

	var cookies []Cookie
	for rows.Next() {
		var c Cookie
		if err := rows.Scan(&c.Name, &c.Value); err != nil {
			continue
		}
		cookies = append(cookies, c)
	}
	return cookies, nil
}
