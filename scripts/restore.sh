#!/bin/sh
# Never attach to an existing database. All files are inside this test project.
set -eu
if [ -n "${RGS_DATABASE_URL:-}${DATABASE_URL:-}${PGHOST:-}${PGSERVICE:-}${WALLET_DATABASE_URL:-}" ]; then
  echo "External database settings are prohibited." >&2
  exit 2
fi
project="open-rgs-restore-$(od -An -N10 -tx1 /dev/urandom | tr -d ' ')"
compose() { docker compose -p "$project" -f deploy/test.yaml -f deploy/restore.yaml "$@"; }
db() { compose exec -T -u postgres db "$@"; }
phase() { compose run --rm -T --no-deps -e RESTORE_PHASE="$1" tests go test -tags=integration,recovery -run '^TestRestore$' -count=1 -v ./internal/server; }
trap 'compose down --volumes' EXIT
trap 'exit 1' INT TERM HUP
compose up --wait db
db createdb -U simulator rgs_test
phase seed
db pg_basebackup -U simulator -h 127.0.0.1 -D /tmp/base -X stream -c fast
db pg_verifybackup /tmp/base
phase fault
db psql -U simulator -d rgs_test -v ON_ERROR_STOP=1 <<'SQL'
SELECT pg_create_restore_point('rgs_frozen');
SELECT pg_switch_wal();
SQL
db sh -ec 'for i in $(seq 1 30); do
  if ! ls "$PGDATA"/pg_wal/archive_status/*.ready >/dev/null 2>&1; then exit 0; fi
  sleep 1
done
exit 1'
clock_ms() { db psql -XAt -U simulator -d rgs_test -c "SELECT floor(extract(epoch FROM clock_timestamp())*1000)::bigint"; }
start=$(clock_ms)
db sh -ec 'mkdir -m 700 /tmp/recovered && cp -a /tmp/base/. /tmp/recovered && touch /tmp/recovered/recovery.signal'
db sh -ec 'cat >> /tmp/recovered/postgresql.auto.conf' <<'CONF'
port=5433
archive_mode=off
restore_command='cp /tmp/wal/%f %p'
recovery_target_name='rgs_frozen'
recovery_target_action='promote'
hot_standby=off
CONF
db pg_ctl -D /tmp/recovered -w -t 40 -l /tmp/recovered.log start
echo "Physical restore to promotion: $(($(clock_ms)-start))ms"
phase verify
echo "Restore including ledger checks and application startup: $(($(clock_ms)-start))ms"
db pg_ctl -D /tmp/recovered -m fast -w stop
