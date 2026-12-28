#!/usr/bin/env bash
# usage: bash <this file> [--uninstall]
set -euo pipefail

app="TarkovMapTracker"
# must match the application id in main.go, Wayland compositors find the icon through it
id="com.m4elstr0m.tarkovmaptracker"

fail() { echo "installer: $1" >&2; exit 1; }

[ "$(id -u)" -ne 0 ] || fail "run without sudo, $app is installed for your user only"

data="${XDG_DATA_HOME:-$HOME/.local/share}"
binary="$HOME/.local/bin/$app"
desktop="$data/applications/$id.desktop"
icon="$data/icons/hicolor/512x512/apps/$id.png"
uninstaller="$data/$app/uninstall.sh"

refresh_menus() {
  command -v update-desktop-database >/dev/null && update-desktop-database "$data/applications" 2>/dev/null || true
  command -v gtk-update-icon-cache >/dev/null && gtk-update-icon-cache -q -t "$data/icons/hicolor" 2>/dev/null || true
  # Plasma keeps its own cache, a Wayland window has no icon until it is rebuilt
  if command -v kbuildsycoca6 >/dev/null; then kbuildsycoca6 >/dev/null 2>&1 || true; fi
}

if [ "${1:-}" = "--uninstall" ]; then
  rm -f "$binary" "$desktop" "$icon" "$uninstaller"
  rmdir "$data/$app" 2>/dev/null || true
  refresh_menus
  echo "$app removed, your settings are still in ~/Documents/$app"
  exit 0
fi

[ $# -eq 0 ] || fail "unknown option $1"

payload="$(awk '/^__PAYLOAD__$/ { print NR + 1; exit }' "$0")"
[ -n "$payload" ] || fail "this file has no application in it, download the installer from the releases page"

stage="$(mktemp -d)"
trap 'rm -rf "$stage"' EXIT
tail -n +"$payload" "$0" | tar -xz -C "$stage"

install -Dm755 "$stage/$app" "$binary"
install -Dm644 "$stage/icon.png" "$icon"
# the header of this script, without the application, is enough to uninstall
mkdir -p "$(dirname "$uninstaller")"
head -n "$((payload - 2))" "$0" >"$uninstaller"
chmod 755 "$uninstaller"

mkdir -p "$(dirname "$desktop")"
cat >"$desktop" <<ENTRY
[Desktop Entry]
Type=Application
Name=Tarkov Map Tracker
Comment=Watch your live in-game position in Tarkov
Exec="$binary"
Icon=$id
Terminal=false
Categories=Game;
StartupWMClass=$id
ENTRY

refresh_menus

echo "$app installed in $binary"
echo "uninstall with: bash $uninstaller --uninstall"

missing=()
if command -v ldd >/dev/null; then
  while read -r library; do missing+=("$library"); done < <(ldd "$binary" | awk '/not found/ { print $1 }')
fi
if [ "${#missing[@]}" -gt 0 ]; then
  echo "warning: install GTK 4 and WebKitGTK 6.0, missing: ${missing[*]}"
fi
if [ "${XDG_SESSION_TYPE:-}" = wayland ]; then
  echo "Wayland session: if the taskbar icon is still generic, log out and back in"
fi
exit 0
__PAYLOAD__
