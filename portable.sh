#!/bin/sh
# Build the two portable GUI packages on Linux. Never creates or pushes a tag.
set -eu
cd "$(dirname "$0")"
out="${1:-portable}"
mkdir -p "$out"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export CGO_ENABLED=0 GOARCH=amd64
GOOS=linux go build -trimpath -ldflags '-s -w -X main.entry=web' -o "$tmp/WaddleChat" .
GOOS=windows go build -trimpath -ldflags '-s -w -H=windowsgui -X main.entry=web' -o "$tmp/WaddleChat.exe" .
mkdir -p "$tmp/bin" "$tmp/skills/waddle"
cp skills/waddle/SKILL.md "$tmp/skills/waddle/"
GOOS=linux go build -trimpath -ldflags '-s -w' -o "$tmp/bin/waddle" .
GOOS=windows go build -trimpath -ldflags '-s -w' -o "$tmp/bin/waddle.exe" .
cp PDF-LICENSE.txt MCP-LICENSE.txt QUICKSTART.txt Install-Menu.sh "$tmp/"
chmod +x "$tmp/Install-Menu.sh" "$tmp/WaddleChat"
tar -C "$tmp" -czf "$out/WaddleChat-Linux-x64.tar.gz" WaddleChat Install-Menu.sh PDF-LICENSE.txt MCP-LICENSE.txt QUICKSTART.txt bin/waddle skills/waddle/SKILL.md
python3 - "$tmp" "$out" <<'PY'
from pathlib import Path
import sys, zipfile
root,out=map(Path,sys.argv[1:])
with zipfile.ZipFile(out/'WaddleChat-Windows-x64.zip','w',zipfile.ZIP_DEFLATED) as z:
 z.write(root/'WaddleChat.exe','WaddleChat.exe')
 z.write(root/'bin/waddle.exe','bin/waddle.exe')
 z.write(root/'skills/waddle/SKILL.md','skills/waddle/SKILL.md')
 for name in ("PDF-LICENSE.txt","MCP-LICENSE.txt"): z.write(root/name,name)
 z.writestr('QUICKSTART.txt',(root/'QUICKSTART.txt').read_text().encode('utf-8-sig'))
PY
(cd "$out"; sha256sum WaddleChat-Linux-x64.tar.gz WaddleChat-Windows-x64.zip > SHA256SUMS)
