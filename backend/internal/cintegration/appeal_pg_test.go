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

func TestPGAppeal(t *testing.T) {
	dsn := os.Getenv("MEDAI_PG_TEST_DSN")
	if dsn == "" {
		t.Skip("requires PostgreSQL 16")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	raw, err := os.ReadFile("../../config/rules.yaml")
	if err != nil {
		t.Fatal(err)
	}
	eng := &d2audit.Engine{}
	if err = eng.Load(raw); err != nil {
		t.Fatal(err)
	}
	repo := &d2audit.PGWorkRepository{DB: db}
	resolve := func(r *http.Request) (d2audit.Actor, bool) {
		scope := r.Header.Get("X-Test-Scope")
		return d2audit.Actor{ID: "reviewer", Scope: scope}, scope == "AP-A" || scope == "AP-B"
	}
	srv := httptest.NewServer((Server{Audit: eng, Workorders: WorkorderHTTP(eng, repo, resolve), Appeal: AppealHTTP(eng, repo, resolve, SyntheticAppealDraft)}).Handler())
	defer srv.Close()
	call := func(route, scope, body string) (int, map[string]any) {
		t.Helper()
		req, err := http.NewRequest("POST", srv.URL+route, bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Test-Scope", scope)
		res, err := srv.Client().Do(req)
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
	body := func(c d2audit.Case) string {
		raw, _ := json.Marshal(map[string]any{"version": "demo-v2", "workers": 1, "items": []any{map[string]any{"caseRef": "case-1", "revision": "r1", "case": c}}})
		return string(raw)
	}
	st, out := call("/demo/audit/batch", "AP-A", body(c))
	if st != 200 {
		t.Fatal(st, out)
	}
	ids := out["data"].(map[string]any)["workOrderIds"].([]any)
	if len(ids) != 1 {
		t.Fatal(ids)
	}
	id := ids[0].(string)
	if _, err = db.Exec("INSERT INTO c_denied_reference(scope,ref,case_ref,case_revision) VALUES('AP-A','synthetic-denial','case-1','r1')"); err != nil {
		t.Fatal(err)
	}
	p, _ := json.Marshal(map[string]any{"deniedItemRef": "synthetic-denial", "workOrderIds": []string{id}})
	if st, _ = call("/api/v1/audit/appeals", "AP-A", string(p)); st != 409 {
		t.Fatal(st)
	}
	if st, _ = call("/api/v1/audit/appeals", "AP-B", string(p)); st != 404 {
		t.Fatal(st)
	}
	if st, _ = call("/demo/audit/workorders/"+id, "AP-A", `{"requestId":"r1","expectedRevision":1,"target":"CONFIRMED","reason":"checked"}`); st != 200 {
		t.Fatal(st)
	}
	st, out = call("/api/v1/audit/appeals", "AP-A", string(p))
	if st != 200 {
		t.Fatal(st, out)
	}
	data := out["data"].(map[string]any)
	if data["status"] != "DRAFT_ONLY" || data["synthetic"] != true {
		t.Fatal(data)
	}
	bundle := data["bundle"].(map[string]any)
	evidence := bundle["evidence"].([]any)
	if len(evidence) != 1 {
		t.Fatal(evidence)
	}
	e := evidence[0].(map[string]any)
	if e["ruleId"] != "DEMO-029" || e["fields"].([]any)[0] != "current.age" || e["workOrderId"] != id {
		t.Fatal(e)
	}
	t.Logf("verified appeal response: status=%v, rule=%v, fields=%v, caseRevision=%v, sha=%v", data["status"], e["ruleId"], e["fields"], bundle["caseRevision"], e["snapshotSha256"])
	changed := c
	changed.Current.Age = 132
	if st, _ = call("/demo/audit/batch", "AP-A", body(changed)); st != 409 {
		t.Fatal(st)
	}
	if st, _ = call("/api/v1/audit/appeals", "AP-A", `{"deniedItemRef":"synthetic-denial","workOrderIds":["`+id+`"],"snapshot":{"fake":true}}`); st != 400 {
		t.Fatal(st)
	}
}
