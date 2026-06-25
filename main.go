package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/OguzhanKalelioglu/cookiebridge/browser"
)

// Service aliases for convenience
var aliases = map[string]string{
	"x":         "x.com",
	"twitter":   "x.com",
	"github":    "github.com",
	"gh":        "github.com",
	"cloudflare":"cloudflare.com",
	"cf":        "cloudflare.com",
	"gitlab":    "gitlab.com",
	"chatgpt":   "chatgpt.com",
	"openai":    "chatgpt.com",
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	sub := os.Args[1]

	switch sub {
	case "--help", "help", "-h":
		usage()
	case "--list-cookies", "-l":
		if len(os.Args) < 3 {
			fmt.Fprintf(os.Stderr, "Usage: cookiebridge --list-cookies <domain>\n")
			os.Exit(1)
		}
		listCookies(os.Args[2])
	default:
		// cookiebridge <domain> -- <command...>
		run(sub, os.Args[2:])
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `cookiebridge — Browser cookie wrapper for any CLI tool

Usage:
  cookiebridge <domain> -- <command> [args...]
  cookiebridge --list-cookies <domain>

Examples:
  cookiebridge x.com -- bird whoami
  cookiebridge github.com -- gh pr list
  cookiebridge cloudflare.com -- wrangler deploy

Aliases (shorthand):
`)
	for alias, domain := range aliases {
		fmt.Fprintf(os.Stderr, "  %-12s → %s\n", alias, domain)
	}
	fmt.Fprintf(os.Stderr, "\nAny domain works — no configuration needed.\n")
}

func resolveDomain(input string) string {
	// Check if it's an alias
	if d, ok := aliases[strings.ToLower(input)]; ok {
		return d
	}
	// Otherwise use as-is
	return input
}

func listCookies(domain string) {
	domain = resolveDomain(domain)
	cookies, err := readAllCookies(domain)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	type entry struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}
	var list []entry
	for _, c := range cookies {
		list = append(list, entry{Name: c.Name, Value: c.Value})
	}
	json.NewEncoder(os.Stdout).Encode(list)
}

func readAllCookies(domain string) ([]browser.Cookie, error) {
	// Try Chrome first, then Firefox
	readers := []browser.Reader{
		browser.NewChrome(),
		browser.NewFirefox(),
	}

	for _, r := range readers {
		cookies, err := r.ReadCookies(domain)
		if err == nil && len(cookies) > 0 {
			return cookies, nil
		}
	}
	return nil, fmt.Errorf("no cookies found for %s in any browser", domain)
}

func run(domain string, args []string) {
	if len(args) < 2 || args[0] != "--" {
		fmt.Fprintf(os.Stderr, "Usage: cookiebridge %s -- <command> [args...]\n", domain)
		os.Exit(1)
	}

	domain = resolveDomain(domain)
	cmdArgs := args[1:] // skip "--"

	cookies, err := readAllCookies(domain)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Prepare command
	cmd := exec.Command(cmdArgs[0], cmdArgs[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Pass through current env + add all cookies as env vars
	cmd.Env = os.Environ()
	for _, c := range cookies {
		envName := strings.ToUpper(strings.ReplaceAll(c.Name, "-", "_"))
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", envName, c.Value))
	}

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		fmt.Fprintf(os.Stderr, "Error running command: %v\n", err)
		os.Exit(1)
	}
}
