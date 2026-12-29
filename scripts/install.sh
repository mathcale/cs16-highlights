#!/usr/bin/env bash
# Installs the app, its menu entry and its icon for the current user, or removes them.
# It works from an unpacked release and, after `make app-build`, from the repository.
# usage: install.sh [--uninstall]     PREFIX changes the folder (default: ~/.local)
set -euo pipefail

id=dev.mathcale.cs16hl
prefix="${PREFIX:-$HOME/.local}"
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [ -f "$here/cs16hl-app" ]; then
  programs="$here" entry="$here/$id.desktop" icons="$here"
else
  root="$(dirname "$here")"
  programs="$root/bin" entry="$root/build/linux/$id.desktop" icons="$root/build"
fi

app="$prefix/bin/cs16hl-app"
cli="$prefix/bin/cs16hl"
menu="$prefix/share/applications/$id.desktop"
svg="$prefix/share/icons/hicolor/scalable/apps/$id.svg"
png="$prefix/share/icons/hicolor/256x256/apps/$id.png"

if [ "${1:-}" = "--uninstall" ]; then
  rm -f "$app" "$cli" "$menu" "$svg" "$png"
  echo "Removed CS 1.6 Highlights from $prefix. Your projects and videos were kept."
else
  if [ ! -f "$programs/cs16hl-app" ]; then
    echo "cs16hl-app was not found in $programs. Run 'make app-build' first." >&2
    exit 1
  fi

  install -Dm755 "$programs/cs16hl-app" "$app"
  [ ! -f "$programs/cs16hl" ] || install -Dm755 "$programs/cs16hl" "$cli"
  install -Dm644 "$icons/appicon.svg" "$svg"
  install -Dm644 "$icons/appicon.png" "$png"
  install -Dm644 "$entry" "$menu"
  # The menu may not have ~/.local/bin in its PATH, so the entry points at the program itself.
  sed -i "s|^Exec=.*|Exec=\"$app\"|" "$menu"
  echo "Installed CS 1.6 Highlights in $prefix."
fi

if command -v update-desktop-database >/dev/null; then
  update-desktop-database -q "$prefix/share/applications" || true
fi

# An icon cache that is older than its folder is ignored, so a new icon is found either way.
theme="$prefix/share/icons/hicolor"
if [ -f "$theme/icon-theme.cache" ]; then
  touch "$theme"
  if command -v gtk-update-icon-cache >/dev/null; then
    gtk-update-icon-cache --quiet --force --ignore-theme-index "$theme" || true
  fi
fi
