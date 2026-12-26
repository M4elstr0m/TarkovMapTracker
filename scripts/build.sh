#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

app="TarkovMapTracker"
host="$(go env GOHOSTOS)"
built=()
skipped=()

has_cross_image() {
  docker image inspect wails-cross >/dev/null 2>&1
}

rm -f "bin/$app.exe" "bin/linux/$app" "bin/macos/$app"
mkdir -p bin/linux bin/macos

wails3 task windows:build ARCH=amd64
built+=(windows)

if [ "$host" = linux ] || has_cross_image; then
  wails3 task linux:build ARCH=amd64 OUTPUT="bin/linux/$app"
  built+=(linux)
else
  skipped+=(linux)
fi

if [ "$host" = darwin ] || has_cross_image; then
  wails3 task darwin:build ARCH=arm64 OUTPUT="bin/macos/$app"
  built+=(macos)
else
  skipped+=(macos)
fi

echo "built: ${built[*]}"
if [ "${#skipped[@]}" -gt 0 ]; then
  echo "skipped: ${skipped[*]} (needs Docker and the wails-cross image: wails3 task setup:docker)"
fi
