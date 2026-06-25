package browser

// Cookie represents a browser cookie with essential fields.
type Cookie struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Reader reads cookies for a given domain from a browser profile.
type Reader interface {
	// Name returns the browser name (e.g. "chrome", "firefox").
	Name() string
	// ReadCookies returns all cookies for the given domain.
	ReadCookies(domain string) ([]Cookie, error)
	// ProfilePaths returns possible profile directory paths for this browser.
	ProfilePaths() ([]string, error)
}
