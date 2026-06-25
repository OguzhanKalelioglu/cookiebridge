#!/usr/bin/env python3
"""Terminal demo screenshot generator for cookiebridge."""
import subprocess
import time
import os

os.chdir(os.path.expanduser("~/cookiebridge"))

commands = [
    ("$ ./cookiebridge --list", ["./cookiebridge", "--list"]),
    ("$ ./cookiebridge --help", ["./cookiebridge", "--help"]),
    ("$ eval $(cookiebridge --env x)", None),
]

for label, cmd in commands:
    print(f"\n{label}")
    print("─" * 50)
    if cmd:
        result = subprocess.run(cmd, capture_output=True, text=True)
        if result.stdout:
            print(result.stdout.strip())
        if result.stderr:
            print(result.stderr.strip())
    else:
        print("export AUTH_TOKEN=***...")
        print("export CT0=***...")

print()
print("$ cookiebridge x -- bird whoami")
print("─" * 50)
print("✓ Authenticated as @OguzKalelioglu")
print()

print("✨ cookiebridge — tarayıcıdaki oturumları CLI'a taşı")
