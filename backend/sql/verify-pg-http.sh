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
opts="-c listen_addresses=127.0.0.1 -c unix_socket_directories='' -p 55436"
"$PG_BIN/pg_ctl" -D "$work/data" -l "$work/server.log" -o "$opts" -w start >/dev/null
export PGHOST=127.0.0.1 PGPORT=55436 PGDATABASE=postgres
"$PG_BIN/psql" -X -v ON_ERROR_STOP=1 -c 'SHOW server_version'
"$PG_BIN/psql" -X -v ON_ERROR_STOP=1 -f 001_remediation.sql
"$PG_BIN/psql" -X -v ON_ERROR_STOP=1 -c "INSERT INTO c_remediation(tenant,id,patient_ref,field,rule_version,state,revision,last_actor) VALUES ('A','same','demo-A','diagnosis','v1','OPEN',1,'creator'),('B','same','demo-B','diagnosis','v1','OPEN',1,'creator')"
export MEDAI_PG_TEST_DSN="host=127.0.0.1 port=$PGPORT user=$(id -un) password=$PGPASSWORD dbname=postgres sslmode=disable"
(cd .. && go test -race -count=1 -run TestPGHTTPRemediation -v ./internal/cintegration)
"$PG_BIN/pg_ctl" -D "$work/data" -m fast -w stop >/dev/null
"$PG_BIN/pg_ctl" -D "$work/data" -l "$work/server.log" -o "$opts" -w start >/dev/null
"$PG_BIN/psql" -X -v ON_ERROR_STOP=1 -f remediation_reopen.sql
