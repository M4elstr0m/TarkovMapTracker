#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
root="$PWD"

app="TarkovMapTracker"
version="$(sed -n 's/^const CurrentTag string = "\(.*\)"/\1/p' backend/version/version.go)"
[ -n "$version" ] || { echo "could not find CurrentTag in backend/version/version.go" >&2; exit 1; }
command -v zip >/dev/null || { echo "zip required" >&2; exit 1; }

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

package "$app-$version" "bin/$app.exe"
[ -f "bin/linux/$app" ] && package "$app-$version-linux-amd64" "bin/linux/$app"
[ -f "bin/macos/$app" ] && package "$app-$version-macos-arm64" "bin/macos/$app"

rm -rf "$dist/stage"
