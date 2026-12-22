#!/bin/sh
set -eu
case "$1" in
  load) packages=./tests/load ;;
  db) packages=./cmd/rgs ;;
  wallet) packages=./examples/operator ;;
  e2e|bench|recovery|onboarding) packages=./internal/server ;;
  *) exit 2 ;;
esac
if [ -n "${RGS_DATABASE_URL:-}${DATABASE_URL:-}${PGHOST:-}${PGSERVICE:-}${WALLET_DATABASE_URL:-}" ]; then
  echo "External database settings are prohibited during integration tests." >&2
  exit 2
fi
project="open-rgs-test-$(od -An -N10 -tx1 /dev/urandom | tr -d ' ')"
timeout=5m
long=false
if [ "$1" = load ]; then
  case "$2" in
    baseline|stress|soak)
      if [ "${RGS_DEDICATED_LOAD:-}" != yes ]; then
        echo "Long profiles require a dedicated Docker host. See docs/benchmarks/m4.md." >&2
        exit 2
      fi
      long=true
      timeout=28h
      ;;
  esac
fi
compose() {
  if [ "$long" = true ]; then
    docker compose -p "$project" -f deploy/test.yaml -f deploy/load.yaml "$@"
  else
    docker compose -p "$project" -f deploy/test.yaml "$@"
  fi
}
trap 'compose down --volumes' EXIT
trap 'exit 1' INT TERM HUP
compose up --wait db
if [ "$1" = load ] || [ "$1" = onboarding ] || [ "$1" = recovery ] || [ "$1" = e2e ] || [ "$1" = bench ]; then
  compose exec -T db createdb -U simulator rgs_test
fi
if [ "$1" = load ]; then
  compose run --rm -T --no-deps -e RGS_LOAD=isolated -e PROFILE="$2" -e RATE="$3" -e REPLICAS="$4" tests go test -count=1 -timeout="$timeout" -tags=integration -run '^TestProfileRun$' -v ./tests/load
elif [ "$1" = onboarding ]; then
  compose run --rm -T --no-deps tests go test -count=1 -tags=integration,recovery -run '^TestOnboard' -v ./internal/server
elif [ "$1" = recovery ]; then
  compose run --rm -T --no-deps tests sh -ec 'go build -o /tmp/rgs ./cmd/rgs && go test -count=1 -tags=integration,recovery -run "^TestRecovery" -v ./internal/server'
elif [ "$1" = bench ]; then
  compose run --rm -T --no-deps tests go test -tags=integration -run '^$' -bench=. -benchtime=100x ./internal/math ./internal/server
else
  compose run --rm -T --no-deps tests go test -count=1 -tags=integration -v "$packages"
fi
