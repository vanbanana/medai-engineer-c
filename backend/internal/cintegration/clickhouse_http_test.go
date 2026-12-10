package cintegration

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestClickHouseHTTP(t *testing.T) {
	bin := os.Getenv("CLICKHOUSE_BIN")
	if bin == "" {
		t.Skip("requires verified ClickHouse 24.8 binary")
	}
	dir := filepath.Join(t.TempDir(), "ch")
	queryDir, err := filepath.Abs("../../clickhouse")
	if err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		base := []string{"local", "--path", dir, "--max_threads", "2", "--background_pool_size", "16", "--background_schedule_pool_size", "4"}
		cmd := exec.Command(bin, append(base, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	run("--multiquery", "--queries-file", filepath.Join(queryDir, "schema.sql"))
	run("--query", "INSERT INTO med.drg_facts VALUES ('a','X','A','demo','v1',1200,4,1000,4,1000),('b','Y','A','demo','v1',1200,6,2000,4,1000),('c','X','B','demo','v1',2400,10,10000,20,20000),('a','X','A','demo','v1',1200,4,1000,4,1000)")
	source := &ClickHouseReader{Binary: bin, Path: dir, QueryDir: queryDir}
	server := httptest.NewServer((Server{ClickHouse: source}).Handler())
	defer server.Close()
	get := func(route string) (int, map[string]any) {
		t.Helper()
		res, err := http.Get(server.URL + route)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		if err = json.NewDecoder(res.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, out
	}
	st, out := get("/api/v1/group/analysis?region=demo&version=v1")
	if st != 200 {
		t.Fatal(st, out)
	}
	a := out["data"].(map[string]any)
	if a["source"] != "clickhouse-local-24.8" || a["count"] != float64(3) || a["costCents"] != float64(13000) || math.Abs(a["cmi"].(float64)-1.6) > 1e-12 || math.Abs(a["costIndex"].(float64)-7.0/6) > 1e-12 {
		t.Fatal(a)
	}
	st, out = get("/demo/group/detail?region=demo&version=v1&deptId=X")
	if st != 200 || len(out["data"].([]any)) != 2 {
		t.Fatal(st, out)
	}
	run("--query", "INSERT INTO med.drg_facts VALUES ('a','X','A','demo','v1',1200,4,1001,4,1000)")
	if st, out = get("/api/v1/group/analysis?region=demo&version=v1"); st != 503 || out["data"] != nil {
		t.Fatal(st, out)
	}
}
