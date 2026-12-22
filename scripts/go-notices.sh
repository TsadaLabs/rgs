#!/bin/sh
# Run inside the same builder as the executable, with the same build tags.
set -eu
root=$(go env GOROOT)
cache=$(go env GOMODCACHE)
mkdir -p /legal
CGO_ENABLED=0 go list -mod=readonly -deps -f '{{if .Standard}}{{.Root}} {{.Dir}}{{else if .Module}}{{if not .Module.Main}}{{.Module.Dir}} {{.Dir}}{{end}}{{end}}' ./cmd/rgs > /tmp/linked
while read -r base dir; do
  [ -n "$base" ] || continue
  # Vendored standard-library imports can also carry a module cache path.
  case "$dir" in "$root"/*) base=$root ;; esac
  [ -f "$base/LICENSE" ] || { echo "Review a new dependency license" >&2; exit 1; }
  while :; do
    for file in "$dir"/LICENSE* "$dir"/LICENCE* "$dir"/COPYING* "$dir"/NOTICE* "$dir"/PATENTS*; do
      if [ -f "$file" ] && [ ! -L "$file" ]; then printf '%s\n' "$file"; fi
    done
    [ "$dir" != "$base" ] || break
    case "$dir" in "$base"/*) dir=${dir%/*} ;; *) echo "unexpected package root $base: $dir" >&2; exit 1 ;; esac
  done
done < /tmp/linked > /tmp/notice-files
LC_ALL=C sort -u /tmp/notice-files > /tmp/sorted-notices
while read -r file; do
  case "$file" in
    "$root"/*) label="$(go env GOVERSION)/${file#"$root"/}" ;;
    "$cache"/*) label=${file#"$cache"/} ;;
    *) exit 1 ;;
  esac
  printf '\n=== %s ===\n\n' "$label"
  cat "$file"
  printf '\n'
done < /tmp/sorted-notices > /legal/go-notices.txt
test -s /legal/go-notices.txt
