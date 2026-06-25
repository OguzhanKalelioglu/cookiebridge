package browser

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// Firefox is a cookie reader for Mozilla Firefox.
type Firefox struct{}

func NewFirefox() *Firefox { return &Firefox{} }

func (f *Firefox) Name() string { return "firefox" }

func (f *Firefox) ProfilePaths() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	base := filepath.Join(home, ".mozilla", "firefox")
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil, fmt.Errorf("read firefox dir: %w", err)
	}

	var paths []string
	for _, e := range entries {
		if e.IsDir() && (filepath.Base(e.Name()) != "Crash Reports" && filepath.Base(e.Name()) != "Pending Pings" && filepath.Base(e.Name()) != "systemextensionsdev") {
			profIni := filepath.Join(base, e.Name(), "profiles.ini")
			if _, err := os.Stat(profIni); err == nil {
				paths = append(paths, filepath.Join(base, e.Name()))
			}
		}
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no Firefox profile found in %s", base)
	}
	return paths, nil
}

func (f *Firefox) ReadCookies(domain string) ([]Cookie, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	// Firefox stores cookies in a single profiles.ini-managed db
	base := filepath.Join(home, ".mozilla", "firefox")
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil, fmt.Errorf("read firefox: %w", err)
	}

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		profileDir := filepath.Join(base, e.Name())
		cookiePath := filepath.Join(profileDir, "cookies.sqlite")
		if _, err := os.Stat(cookiePath); os.IsNotExist(err) {
			continue
		}

		cookies, err := f.readDB(cookiePath, domain)
		if err != nil {
			continue
		}
		if len(cookies) > 0 {
			return cookies, nil
		}
	}
	return nil, fmt.Errorf("no cookies found for %s in Firefox", domain)
}

func (f *Firefox) readDB(path, domain string) ([]Cookie, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query(
		`SELECT name, value FROM moz_cookies WHERE host LIKE ?`,
		"%"+domain+"%",
	)
	if err != nil {
		return nil, err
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
