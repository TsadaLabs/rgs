#!/bin/sh
set -eu
project="open-rgs-admin-$(od -An -N10 -tx1 /dev/urandom | tr -d ' ')"
compose() {
  docker compose -p "$project" -f deploy/demo.yaml -f deploy/browser.yaml "$@"
}
trap 'compose down --volumes --rmi local' EXIT
trap 'exit 1' INT TERM HUP
compose build api admin browser
compose up --wait api admin
if [ "${1:-}" = onboarding ]; then
  compose run --rm -T --no-deps browser sh -ec './node_modules/.bin/tsc -p /sdk --outDir /tmp/built && diff /tmp/built/index.js /sdk/browser/index.js'
  compose run --rm -T --no-deps browser node --test /sdk/client.test.mjs
  compose run --rm -T --no-deps browser node onboarding.mjs
  docker compose -p "$project" -f deploy/demo.yaml -f deploy/browser.yaml -f deploy/framed-test.yaml up --no-build -d --wait api admin
  compose run --rm -T --no-deps -v "$PWD/bin/games:/games:ro" browser node publishing.mjs
else
  compose run --rm -T --no-deps browser
fi
