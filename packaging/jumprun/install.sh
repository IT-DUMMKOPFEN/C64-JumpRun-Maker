#!/bin/sh
# Installs C64 JumpRun Maker for the current user (no root needed).
set -e
cd "$(dirname "$0")"
mkdir -p "$HOME/.local/bin" "$HOME/.local/share/applications" "$HOME/.local/share/icons/hicolor/256x256/apps"
install -m 755 c64jumprun "$HOME/.local/bin/c64jumprun"
install -m 644 c64jumprun.png "$HOME/.local/share/icons/hicolor/256x256/apps/c64jumprun.png"
sed "s|^Exec=c64jumprun|Exec=$HOME/.local/bin/c64jumprun|" c64jumprun.desktop > "$HOME/.local/share/applications/c64jumprun.desktop"
command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database "$HOME/.local/share/applications" || true
echo "C64 JumpRun Maker installed. Start it from your application menu or with: ~/.local/bin/c64jumprun"
