#!/bin/sh
set -eu
cd "$(dirname "$0")"
command -v go >/dev/null || { echo 'Go 1.22+ required. Install Go and reopen your terminal.' >&2; exit 1; }
dest="$HOME/.waddle/bin"
mkdir -p "$dest"
go build -o "$dest/waddle" .
"$dest/waddle" init
printf '%s\n' 'Run in your shell to use Waddle:' 'export PATH="$HOME/.waddle/bin:$PATH"' 'waddle'
