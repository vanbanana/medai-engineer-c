#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
: "${PG_BIN:?set PG_BIN to PostgreSQL 16 bin directory}"
: "${PG_SHARE:?set PG_SHARE to PostgreSQL 16 share directory}"
work=$(mktemp -d)
trap '"$PG_BIN/pg_ctl" -D "$work/data" -m fast -w stop >/dev/null 2>&1 || true; rm -rf "$work"' EXIT
umask 077
export PGPASSWORD=$(openssl rand -hex 24)
printf "%s\n" "$PGPASSWORD" > "$work/password"
"$PG_BIN/initdb" -L "$PG_SHARE" -D "$work/data" -A scram-sha-256 --pwfile="$work/password" --no-locale >/dev/null
port=${PG_TEST_PORT:-55437}
opts="-c listen_addresses=127.0.0.1 -c unix_socket_directories='' -p $port"
"$PG_BIN/pg_ctl" -D "$work/data" -l "$work/server.log" -o "$opts" -w start >/dev/null
export PGHOST=127.0.0.1 PGPORT="$port" PGDATABASE=postgres
"$PG_BIN/psql" -X -v ON_ERROR_STOP=1 -c 'SHOW server_version'
"$PG_BIN/psql" -X -v ON_ERROR_STOP=1 -f 002_workorder.sql
"$PG_BIN/psql" -X -v ON_ERROR_STOP=1 -f 003_appeal_snapshot.sql
export MEDAI_PG_TEST_DSN="host=127.0.0.1 port=$PGPORT user=$(id -un) password=$PGPASSWORD dbname=postgres sslmode=disable"
(cd .. && go test -race -count=1 -run '^TestPGWorkorderHTTP$' -v ./internal/cintegration)
"$PG_BIN/pg_ctl" -D "$work/data" -m fast -w stop >/dev/null
"$PG_BIN/pg_ctl" -D "$work/data" -l "$work/server.log" -o "$opts" -w start >/dev/null
"$PG_BIN/psql" -X -v ON_ERROR_STOP=1 -c "SELECT scope,dept_id,body->>'state' AS state,body->>'revision' AS revision FROM c_workorder ORDER BY scope"
"$PG_BIN/psql" -X -v ON_ERROR_STOP=1 -c "SELECT count(*) AS review_rows FROM c_workorder_review"
[[ "$("$PG_BIN/psql" -X -At -v ON_ERROR_STOP=1 -c "SELECT string_agg(scope || ':' || (body->>'state') || ':' || (body->>'revision'),',' ORDER BY scope) FROM c_workorder")" == "A:CONFIRMED:2,B:NEW:1" ]]
[[ "$("$PG_BIN/psql" -X -At -v ON_ERROR_STOP=1 -c "SELECT count(*) FROM c_workorder_review")" == "1" ]]
(cd .. && go test -race -count=1 -run '^TestPGWorkorderPerformance$' -v ./internal/cintegration)
(cd .. && go test -race -count=1 -run '^TestPGAppeal$' -v ./internal/cintegration)
"$PG_BIN/pg_ctl" -D "$work/data" -m fast -w stop >/dev/null
"$PG_BIN/pg_ctl" -D "$work/data" -l "$work/server.log" -o "$opts" -w start >/dev/null
"$PG_BIN/psql" -X -v ON_ERROR_STOP=1 -c "SELECT scope,case_ref,case_revision,body->'current'->>'age' AS age FROM c_audit_snapshot WHERE scope='AP-A'"
[[ "$("$PG_BIN/psql" -X -At -v ON_ERROR_STOP=1 -c "SELECT body->'current'->>'age' FROM c_audit_snapshot WHERE scope='AP-A' AND case_ref='case-1' AND case_revision='r1'")" == "131" ]]
[[ "$("$PG_BIN/psql" -X -At -v ON_ERROR_STOP=1 -c "SELECT count(*) FROM c_denied_reference WHERE scope='AP-A'")" == "1" ]]
