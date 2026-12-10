package cintegration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	_ "github.com/lib/pq"
	"medai/internal/d2audit"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestPGWorkorderHTTP(t *testing.T) {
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
	repo := &d2audit.PGWorkRepository{DB: db}
	resolve := func(r *http.Request) (d2audit.Actor, bool) {
		scope := r.Header.Get("X-Test-Scope")
		return d2audit.Actor{ID: "reviewer", Scope: scope, Supervisor: r.Header.Get("X-Test-Supervisor") == "yes"}, scope == "A" || scope == "B"
	}
	srv := httptest.NewServer(WorkorderHTTP(eng, repo, resolve))
	defer srv.Close()
	call := func(method, path, scope, body string, super bool) (int, map[string]any) {
		t.Helper()
		r, err := http.NewRequest(method, srv.URL+path, bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("X-Test-Scope", scope)
		if super {
			r.Header.Set("X-Test-Supervisor", "yes")
		}
		res, err := srv.Client().Do(r)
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
	c := d2audit.Case{Current: d2audit.Current{PatientRef: "synthetic-p", DeptID: "X", AdmitDate: "2026-01-01", DischargeDate: "2026-01-05", DiagCodes: []string{"DEMO-DX"}, Age: 131}, Details: []d2audit.Detail{{ID: "line-1", ItemCode: "DEMO-X", ItemName: "demo", ItemType: "SERVICE", Qty: 1, Amount: 100, ServiceDate: "2026-01-02"}}}
	clean := c
	clean.Current.Age = 54
	payload, _ := json.Marshal(map[string]any{"version": "demo-v2", "workers": 2, "items": []any{map[string]any{"caseRef": "case-1", "revision": "r1", "case": c}, map[string]any{"caseRef": "case-2", "revision": "r1", "case": clean}}})
	st, out := call("POST", "/demo/audit/batch", "A", string(payload), false)
	if st != 200 {
		t.Fatal(st, out)
	}
	data := out["data"].(map[string]any)
	ids := data["workOrderIds"].([]any)
	if data["succeeded"] != float64(2) || len(ids) != 1 {
		t.Fatal(data)
	}
	id := ids[0].(string)
	st, out = call("POST", "/demo/audit/batch", "A", string(payload), false)
	if st != 200 || out["data"].(map[string]any)["workOrderIds"].([]any)[0] != id {
		t.Fatal(st, out)
	}
	if st, out = call("POST", "/demo/audit/batch", "B", string(payload), false); st != 200 {
		t.Fatal(st, out)
	}
	if st, out = call("GET", "/demo/audit/workorders?deptId=X", "A", "", false); st != 200 || len(out["data"].([]any)) != 1 {
		t.Fatal(st, out)
	}
	if st, out = call("GET", "/demo/audit/workorders?deptId=Y", "A", "", false); st != 200 || len(out["data"].([]any)) != 0 {
		t.Fatal(st, out)
	}
	review := `{"requestId":"request-1","expectedRevision":1,"target":"CONFIRMED","reason":"reviewed"}`
	path := "/demo/audit/workorders/" + id
	if st, _ = call("POST", path, "B", review, false); st != 404 {
		t.Fatal(st)
	}
	st, out = call("POST", path, "A", review, false)
	if st != 200 || out["data"].(map[string]any)["revision"] != float64(2) {
		t.Fatal(st, out)
	}
	st, out = call("POST", path, "A", review, false)
	if st != 200 || out["data"].(map[string]any)["revision"] != float64(2) {
		t.Fatal(st, out)
	}
	if st, _ = call("POST", path, "A", `{"requestId":"request-2","expectedRevision":2,"target":"NEW","reason":"reopen"}`, false); st != 403 {
		t.Fatal(st)
	}
	if st, out = call("GET", path+"/history", "A", "", false); st != 200 || len(out["data"].([]any)) != 1 {
		t.Fatal(st, out)
	}
	var total, confirmed int
	if err = db.QueryRow("SELECT count(*),count(*) FILTER(WHERE body->>'state'='CONFIRMED') FROM c_workorder").Scan(&total, &confirmed); err != nil || total != 2 || confirmed != 1 {
		t.Fatal(total, confirmed, err)
	}
}
