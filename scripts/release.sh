#!/usr/bin/env bash
# usage: scripts/release.sh <version> [--dry-run|--draft|--publish]
set -euo pipefail

version="${1:?version required, e.g. v3.1.0}"
mode="${2:---dry-run}"
case "$mode" in --dry-run|--draft|--publish) ;; *) echo "unknown mode $mode" >&2; exit 2 ;; esac
[[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "version must look like v3.1.0" >&2; exit 2; }

cd "$(dirname "$0")/.."

fail() { echo "release: $1" >&2; exit 1; }

app="TarkovMapTracker"
owner="$(sed -n 's/^const RepoOwner string = "\(.*\)"/\1/p' backend/version/version.go)"
name="$(sed -n 's/^const RepoName string = "\(.*\)"/\1/p' backend/version/version.go)"
repo="$owner/$name"
notes="docs/release-notes/$version.md"
versioned=(backend/version/version.go build/windows/info.json build/config.yml build/darwin/Info.plist build/darwin/Info.dev.plist)

[ -f "$notes" ] || fail "write $notes first (the ## New features and ## Fixes sections)"

if [ "$mode" != "--dry-run" ]; then
  command -v gh >/dev/null && gh auth status >/dev/null 2>&1 || fail "gh has to be installed and logged in"
  [ "$(git branch --show-current)" = main ] || fail "releases are made from main"
  [ -z "$(git status --porcelain)" ] || fail "the working tree has changes; commit or remove them"
  git fetch --quiet origin
  [ "$(git rev-list --count HEAD..origin/main)" = 0 ] || fail "origin/main is ahead; pull first"
  gh release view "$version" --repo "$repo" >/dev/null 2>&1 && fail "$version is already released"
  latest="$(gh release view --repo "$repo" --json tagName -q .tagName)"
  [ "$(printf '%s\n%s\n' "$latest" "$version" | sort -V | tail -1)" = "$version" ] || fail "$version is older than $latest"
  if tagged="$(git rev-parse -q --verify "refs/tags/$version^{commit}")"; then
    [ "$tagged" = "$(git rev-parse HEAD)" ] || fail "the tag $version is already on another commit"
  fi
fi

backup="$(mktemp -d)"
for file in "${versioned[@]}"; do
  mkdir -p "$backup/$(dirname "$file")"
  cp "$file" "$backup/$file"
done
restore() {
  for file in "${versioned[@]}"; do cp "$backup/$file" "$file"; done
}
trap 'restore; rm -rf "$backup"' EXIT

number="${version#v}"
sed -i.tmp "s/^\(const CurrentTag string = \)\"[^\"]*\"/\1\"$version\"/" backend/version/version.go
sed -i.tmp "s/^\(  version: \)\"[^\"]*\"/\1\"$number\"/" build/config.yml
for plist in build/darwin/Info.plist build/darwin/Info.dev.plist; do
  sed -i.tmp "/<key>CFBundle\(Short\)\{0,1\}Version\(String\)\{0,1\}<\/key>/{n;s/<string>[^<]*<\/string>/<string>$number<\/string>/;}" "$plist"
done
for file in "${versioned[@]}"; do rm -f "$file.tmp"; done
go run build/sync-version.go

bash scripts/dist.sh

dist="dist/$version"
{
  echo "# **$app by $owner - $version**"
  echo
  echo "The Tarkov Map Tracker is designed to help beginners to find themselves on the huge maps of [Escape From Tarkov](https://www.escapefromtarkov.com/)"
  echo
  cat "$notes"
  echo
  echo "##"
  echo
  echo "Please check README.md for further information."
  echo
  echo "Do not hesitate to reach me, using the links on [my profile](https://github.com/$owner/)"
} > "$dist/RELEASE_NOTES.md"

echo "artifacts in $dist"
if [ "$mode" = "--dry-run" ]; then
  echo "dry run, nothing tagged or uploaded"
  exit 0
fi

trap 'rm -rf "$backup"' EXIT

git add "${versioned[@]}"
git diff --cached --quiet || git commit -qm "chore: release $version"
git rev-parse -q --verify "refs/tags/$version" >/dev/null || git tag -a "$version" -m "$version"
git push origin main "refs/tags/$version"

flags=(--repo "$repo" --title "$app-$version" --notes-file "$dist/RELEASE_NOTES.md")
if gh api "repos/$repo/commits/$(git rev-parse HEAD)" >/dev/null 2>&1; then
  flags+=(--target "$(git rev-parse HEAD)")
else
  echo "warning: $repo does not have this commit, the tag will be created on its default branch"
fi
[ "$mode" = "--draft" ] && flags+=(--draft)
gh release create "$version" "${flags[@]}" "$dist"/*.zip "$dist"/*-installer.* "$dist"/*-update.tar.gz "$dist"/SHA256SUMS
