#!/bin/sh
# Optional per-user launcher for the Linux portable bundle.
set -eu
cd "$(dirname "$0")"
target="$HOME/.local/bin"
apps="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
mkdir -p "$target" "$apps"
install -m 755 ./WaddleChat "$target/WaddleChat"
# Quote the executable according to the Desktop Entry specification.
quoted=$(printf '%s' "$target/WaddleChat" | sed 's/[\\"$`]/\\&/g;s/\\/\\\\/g;s/%/%%/g')
cat > "$apps/waddle-chat.desktop" <<END
[Desktop Entry]
Type=Application
Name=Waddle Chat
Comment=Chat with Waddle
Exec="$quoted"
Terminal=false
Icon=system-users
Categories=Utility;
END
printf '%s\n' 'Open Waddle Chat from your applications menu.'
