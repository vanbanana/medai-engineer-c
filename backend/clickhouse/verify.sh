#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
: "${CLICKHOUSE_BIN:?set ClickHouse 24.8 binary}"
path=$(mktemp -d)
trap 'rm -rf "$path"' EXIT
ch() { "$CLICKHOUSE_BIN" local --path "$path/db" --max_threads 2 --background_pool_size 16 --background_schedule_pool_size 4 "$@"; }
[[ "$(ch --query 'SELECT version()')" == 24.8.* ]]
ch --multiquery < schema.sql
ch --query "INSERT INTO med.drg_facts VALUES ('a','X','A','demo','v1',1200,4,1000,4,1000),('b','Y','A','demo','v1',1200,6,2000,4,1000),('c','X','B','demo','v1',2400,10,10000,20,20000),('a','X','A','demo','v1',1200,4,1000,4,1000),('a','X','A','demo','v2',999,2,999,2,999)"
ch --param_region=demo --param_version=v1 --param_dept='' --queries-file aggregate.sql > "$path/all.json"
ch --param_region=demo --param_version=v1 --param_dept=X --queries-file aggregate.sql > "$path/x.json"
ch --param_region=demo --param_version=v1 --param_dept=Z --queries-file aggregate.sql > "$path/empty.json"
ch --param_region=demo --param_version=v1 --param_dept='' --queries-file detail.sql > "$path/detail.json"
python - "$path" <<'PY'
import json,sys,math,pathlib
p=pathlib.Path(sys.argv[1])
a=json.loads((p/'all.json').read_text());x=json.loads((p/'x.json').read_text());e=json.loads((p/'empty.json').read_text())
assert a["count"]==3 and a["groups"]==2 and a["costCents"]==13000
assert abs(a["cmi"]-1.6)<1e-12 and abs(a["timeIndex"]-1)<1e-12 and abs(a["costIndex"]-7/6)<1e-12
assert x["count"]==2 and x["costCents"]==11000 and abs(x["cmi"]-1.8)<1e-12 and abs(x["timeIndex"]-.75)<1e-12 and abs(x["costIndex"]-.75)<1e-12
assert e["count"]==0 and e["cmi"] is None and e["timeIndex"] is None and e["costIndex"] is None
details=[json.loads(r) for r in (p/'detail.json').read_text().splitlines()]
assert [r["id"] for r in details]==["a","b","c"] and sum(r["costCents"] for r in details)==13000
print(json.dumps({"all":a,"deptX":x,"empty":e,"detailCount":len(details)},indent=2))
PY
ch --query "INSERT INTO med.drg_facts VALUES ('a','X','A','demo','v1',1200,4,1001,4,1000)"
if ch --param_region=demo --param_version=v1 --param_dept='' --queries-file aggregate.sql >/dev/null 2>&1; then echo 'conflict was not rejected' >&2; exit 1; fi
echo 'immutable identity conflict rejected; persisted across local processes'
