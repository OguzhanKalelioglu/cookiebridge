# cookiebridge — Browser Cookie Wrapper for CLI Tools

## What is this?

cookiebridge, tarayıcındaki (Chrome/Firefox) **herhangi bir domain'in** oturum çerezlerini okuyup, 
seçtiğin bir CLI aracına ortam değişkeni olarak ileten bir Go binary'sidir.

## Problem

`bird whoami` çalıştırmak için cookie'leri manuel kopyalamak, `gh pr list` için `GITHUB_TOKEN` 
ayarlamak, `wrangler deploy` için Cloudflare API token'ı bulmak... 

Oysa bu cookie'ler zaten tarayıcında mevcut — cookiebridge onları senin yerine bulup CLI'a iletir.

## How it works

```
cookiebridge <domain> -- <command> [args...]
```

1. Tarayıcı cookie veritabanını açar (önce Chrome, sonra Firefox)
2. İstenen domain'in tüm cookie'lerini okur
3. Cookie'leri env değişkenine dönüştürür (NAME → NAME)
4. Komutu o env'lerle çalıştırır

**Hiçbir yapılandırma gerektirmez.** Herhangi bir domain adı yaz, çalışsın.

## Aliases (shorthand)

| Alias     | Domain         |
|-----------|----------------|
| `x`       | x.com          |
| `github`  | github.com     |
| `cf`      | cloudflare.com |
| `gitlab`  | gitlab.com     |
| `chatgpt` | chatgpt.com    |

...veya direkt domain yaz: `cookiebridge x.com -- bird whoami`

## Build

```bash
go build -o cookiebridge .
```

## Agent Instructions

### Project structure
```
cookiebridge/
├── main.go           # CLI entry, alias map, runner
├── browser/
│   ├── browser.go    # Cookie + Reader interface
│   ├── chrome.go     # Chrome cookie reader (SQLite)
│   └── firefox.go    # Firefox cookie reader (SQLite)
├── AGENTS.md         # This file
└── go.mod / go.sum
```

### Key design decisions
- **Any domain works**: no config, no service map — user types a domain, gets cookies
- Aliases for shorthand (x, github, cf, gitlab, chatgpt) but purely optional
- Chrome first, Firefox fallback (more users have Chrome)
- `--list-cookies <domain>` to inspect available cookies
- Zero external dependencies besides go-sqlite3
- All cookies passed as env vars (uppercase, hyphens→underscores)
