package cintegration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"medai/internal/d2audit"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"testing"
	"time"
)

func TestPGWorkorderPerformance(t *testing.T) {
	dsn := os.Getenv("MEDAI_PG_TEST_DSN")
	if dsn == "" {
		t.Skip("requires PostgreSQL 16")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	eng := &d2audit.Engine{}
	raw, err := os.ReadFile("../../config/rules.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err = eng.Load(raw); err != nil {
		t.Fatal(err)
	}
	work := httptest.NewServer(WorkorderHTTP(eng, &d2audit.PGWorkRepository{DB: db}, func(*http.Request) (d2audit.Actor, bool) { return d2audit.Actor{ID: "perf", Scope: "P"}, true }))
	defer work.Close()
	single := httptest.NewServer((Server{Audit: eng}).Handler())
	defer single.Close()
	base := d2audit.Case{Current: d2audit.Current{PatientRef: "synthetic-p", DeptID: "X", AdmitDate: "2026-01-01", DischargeDate: "2026-01-05", DiagCodes: []string{"DEMO-DX"}, Age: 54}, Details: []d2audit.Detail{{ID: "line-1", ItemCode: "DEMO-X", ItemName: "demo", ItemType: "SERVICE", Qty: 1, Amount: 100, ServiceDate: "2026-01-02"}}}
	post := func(url string, v any) map[string]any {
		t.Helper()
		p, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		res, err := http.Post(url, "application/json", bytes.NewReader(p))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		if err = json.NewDecoder(res.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != 200 || out["code"] != float64(0) {
			t.Fatal(res.StatusCode, out)
		}
		return out["data"].(map[string]any)
	}
	latency := make([]time.Duration, 0, 100)
	for i := 0; i < 100; i++ {
		start := time.Now()
		post(single.URL+"/api/v1/audit/check", base)
		latency = append(latency, time.Since(start))
	}
	sort.Slice(latency, func(i, j int) bool { return latency[i] < latency[j] })
	p95 := latency[94]
	if p95 >= 800*time.Millisecond {
		t.Fatalf("local P95 too high: %v", p95)
	}
	count, hits := 0, 0
	start := time.Now()
	for first := 0; first < 10000; first += 500 {
		items := make([]any, 0, 500)
		for i := first; i < first+500; i++ {
			c := base
			if i%10 == 0 {
				c.Current.Age = 131
			}
			items = append(items, map[string]any{"caseRef": fmt.Sprintf("perf-%05d", i), "revision": "r1", "case": c})
		}
		data := post(work.URL+"/demo/audit/batch", map[string]any{"version": "demo-v2", "workers": 4, "items": items})
		if data["failed"] != float64(0) || data["skipped"] != float64(0) {
			t.Fatal(data)
		}
		count += int(data["succeeded"].(float64))
		hits += len(data["workOrderIds"].([]any))
	}
	elapsed := time.Since(start)
	var persisted int
	if err = db.QueryRow("SELECT count(*) FROM c_workorder WHERE scope='P'").Scan(&persisted); err != nil {
		t.Fatal(err)
	}
	if count != 10000 || hits != 1000 || persisted != 1000 || elapsed >= 10*time.Minute {
		t.Fatal(count, hits, persisted, elapsed)
	}
	t.Logf("synthetic single HTTP 100/100: nearest-rank P95 %.3f ms; batch HTTP 20 x 500: %d cases, %d hits persisted, elapsed %.3f ms", float64(p95)/float64(time.Millisecond), count, persisted, float64(elapsed)/float64(time.Millisecond))
}
