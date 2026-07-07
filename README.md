# cookiebridge

Browser cookie wrapper for CLI tools. Reads session cookies from Chrome/Firefox and passes them as environment variables to any command.

![cookiebridge flow diagram](screenshot.png)

```
cookiebridge <domain> -- <command> [args...]
```

## Problem

Every CLI tool needs its own auth: `GITHUB_TOKEN`, Cloudflare API key, Twitter cookies... But these credentials are already in your browser. cookiebridge reads them for you.

## Install

```bash
# Mac/Linux
curl -L https://github.com/OguzhanKalelioglu/cookiebridge/releases/latest/download/cookiebridge-linux-amd64 -o cookiebridge && chmod +x cookiebridge

# Windows (PowerShell)
Invoke-WebRequest -Uri "https://github.com/OguzhanKalelioglu/cookiebridge/releases/latest/download/cookiebridge-windows-amd64.exe" -OutFile "cookiebridge.exe"
```

## Build from source

```bash
go build -o cookiebridge .
```

## Usage

```bash
# Any domain works
cookiebridge x.com -- bird whoami
cookiebridge github.com -- gh api user

# Built-in aliases
cookiebridge x -- bird whoami
cookiebridge github -- gh api user

# Inspect cookies
cookiebridge --list-cookies x.com
```

## How it works

1. Opens browser cookie database (Chrome first, then Firefox)
2. Reads all cookies for the requested domain
3. Passes them as environment variables (NAME=value)
4. Runs your command with those env vars

No configuration needed. No hardcoded service list. Any domain works.

## License

MIT
