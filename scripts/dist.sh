#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
root="$PWD"

app="TarkovMapTracker"
version="$(sed -n 's/^const CurrentTag string = "\(.*\)"/\1/p' backend/version/version.go)"
[ -n "$version" ] || { echo "could not find CurrentTag in backend/version/version.go" >&2; exit 1; }
command -v zip >/dev/null || { echo "zip required" >&2; exit 1; }
command -v makensis >/dev/null || { echo "makensis required to build the Windows installer" >&2; exit 1; }

bash scripts/build.sh

owner="$(sed -n 's/^const RepoOwner string = "\(.*\)"/\1/p' backend/version/version.go)"
name="$(sed -n 's/^const RepoName string = "\(.*\)"/\1/p' backend/version/version.go)"
link="https://github.com/$owner/$name"
dist="$root/dist/$version"
rm -rf "$dist"
mkdir -p "$dist"

package() {
  local name="$1" binary="$2"
  local stage="$dist/stage/$name"

  mkdir -p "$stage"
  cp README.md LICENSE.md "$stage/"
  cp -r assets "$stage/"
  printf '%s\n' '[{000214A0-0000-0000-C000-000000000046}]' 'Prop3=19,11' '[InternetShortcut]' 'IDList=' "URL=$link" >"$stage/Github.url"

  case "$binary" in
    bin/macos/*)
      local contents="$stage/$app.app/Contents"
      mkdir -p "$contents/MacOS" "$contents/Resources"
      cp "$binary" "$contents/MacOS/$app"
      chmod +x "$contents/MacOS/$app"
      cp build/darwin/Info.plist "$contents/"
      cp build/darwin/icons.icns "$contents/Resources/"
      ;;
    *)
      cp "$binary" "$stage/"
      ;;
  esac

  (cd "$stage" && zip -qr "$dist/$name.zip" .)
  echo "packaged dist/$version/$name.zip"
}

# the single file the in-app updater swaps in
update_archive() {
  local platform="$1" binary="$2" entry="$3"
  local stage="$dist/stage/update-$platform"

  mkdir -p "$stage"
  cp "$binary" "$stage/$entry"
  chmod +x "$stage/$entry"
  tar -czf "$dist/$app-$version-$platform-update.tar.gz" -C "$stage" "$entry"
  echo "packaged dist/$version/$app-$version-$platform-update.tar.gz"
}

windows_installer() {
  wails3 generate webview2bootstrapper -dir build/windows/nsis
  makensis -V2 \
    -DINFO_PRODUCTVERSION="${version#v}" \
    -DARG_WAILS_AMD64_BINARY="$root/bin/$app.exe" \
    -DOUTPUT="$dist/$app-$version-windows-amd64-installer.exe" \
    build/windows/nsis/project.nsi
}

linux_installer() {
  local output="$dist/$app-$version-linux-amd64-installer.sh"
  local stage="$dist/stage/installer-linux"

  mkdir -p "$stage"
  cp "bin/linux/$app" "$stage/$app"
  cp build/appicon.png "$stage/icon.png"
  cp scripts/linux-installer.sh "$output"
  tar -czf - -C "$stage" "$app" icon.png >>"$output"
  chmod +x "$output"
  echo "packaged dist/$version/$(basename "$output")"
}

package "$app-$version-windows-amd64-standalone" "bin/$app.exe"
windows_installer
update_archive windows-amd64 "bin/$app.exe" "$app.exe"
if [ -f "bin/linux/$app" ]; then
  package "$app-$version-linux-amd64-standalone" "bin/linux/$app"
  linux_installer
  update_archive linux-amd64 "bin/linux/$app" "$app"
fi
[ -f "bin/macos/$app" ] && package "$app-$version-macos-arm64-standalone" "bin/macos/$app"

rm -rf "$dist/stage"
(cd "$dist" && sha256sum -- * >SHA256SUMS)
