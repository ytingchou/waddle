#!/bin/sh
set -eu
cd "$(dirname "$0")"
command -v go >/dev/null || { echo 'Go 1.25+ required. Install Go and reopen your terminal.' >&2; exit 1; }
dest="$HOME/.waddle/bin"
mkdir -p "$dest"
go build -o "$dest/waddle" .
"$dest/waddle" init
printf '%s\n' 'Run in your shell to use Waddle:' 'export PATH="$HOME/.waddle/bin:$PATH"' 'waddle'
apps="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
mkdir -p "$apps"
cat > "$apps/waddle.desktop" <<END
[Desktop Entry]
Type=Application
Name=Waddle
Comment=Chat with a local Pi role
Exec="$dest/waddle" web
Terminal=false
Icon=system-users
Categories=Utility;
END
echo "Open Waddle from your applications menu."
