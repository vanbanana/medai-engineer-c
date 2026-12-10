package cintegration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	_ "github.com/lib/pq"
	"io"
	"medai/internal/d2audit"
	"medai/internal/d3group"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestPGHierarchyGovernance(t *testing.T) {
	dsn := os.Getenv("MEDAI_PG_TEST_DSN")
	if dsn == "" {
		t.Skip("requires PG16")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := &d3group.PGHierarchyRegistry{DB: db}
	actor := func(r *http.Request) (d2audit.Actor, bool) {
		id := r.Header.Get("X-Test-Actor")
		return d2audit.Actor{ID: id, Scope: "demo", Supervisor: id == "reviewer"}, id == "author" || id == "reviewer"
	}
	srv := httptest.NewServer((Server{HierarchyGovernance: HierarchyGovernanceHTTP(repo, actor)}).Handler())
	defer srv.Close()
	call := func(method, path, body, id, confirm string) (int, map[string]any) {
		t.Helper()
		r, err := http.NewRequest(method, srv.URL+path, bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("X-Test-Actor", id)
		r.Header.Set("X-Confirm", confirm)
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
	raw, err := os.ReadFile("../../config/hierarchy.json")
	if err != nil {
		t.Fatal(err)
	}
	v1 := strings.TrimSpace(string(raw))
	v2 := strings.ReplaceAll(strings.ReplaceAll(v1, "demo-hierarchy-v1", "demo-hierarchy-v2"), `"RateCents":100000`, `"RateCents":200000`)
	stage := func(pack, id string) (int, map[string]any) { return call("POST", "/demo/group/versions", pack, id, "") }
	for _, pack := range []string{v1, v2} {
		if st, out := stage(pack, "author"); st != 200 {
			t.Fatal(st, out)
		}
	}
	if st, _ := stage(strings.ReplaceAll(v1, `"RateCents":100000`, `"RateCents":300000`), "author"); st != 409 {
		t.Fatal(st)
	}
	activate := func(v, request, actor, confirm string, g int) (int, map[string]any) {
		b, _ := json.Marshal(map[string]any{"version": v, "requestId": request, "expectedGeneration": g, "reason": "review fixture"})
		return call("POST", "/demo/group/versions/activate", string(b), actor, confirm)
	}
	if st, _ := activate("demo-hierarchy-v1", "r1", "author", "1", 0); st != 403 {
		t.Fatal(st)
	}
	if st, _ := activate("demo-hierarchy-v1", "r1", "reviewer", "", 0); st != 400 {
		t.Fatal(st)
	}
	st, out := activate("demo-hierarchy-v1", "r1", "reviewer", "1", 0)
	if st != 200 || out["data"].(map[string]any)["generation"] != float64(1) {
		t.Fatal(st, out)
	}
	st, out = activate("demo-hierarchy-v2", "r2", "reviewer", "1", 1)
	if st != 200 || out["data"].(map[string]any)["generation"] != float64(2) {
		t.Fatal(st, out)
	}
	st, out = activate("demo-hierarchy-v1", "r3", "reviewer", "1", 2)
	if st != 200 || out["data"].(map[string]any)["generation"] != float64(3) {
		t.Fatal(st, out)
	}
	st, out = activate("demo-hierarchy-v2", "r2", "reviewer", "1", 1)
	if st != 200 || out["data"].(map[string]any)["generation"] != float64(2) {
		t.Fatal(st, out)
	}
	if st, _ := activate("demo-hierarchy-v2", "stale", "reviewer", "1", 1); st != 409 {
		t.Fatal(st)
	}
	cmp := `{"fromVersion":"demo-hierarchy-v1","toVersion":"demo-hierarchy-v2","case":{"mode":"DRG","primaryDiagnosis":"DEMO-DX","age":17,"stayDays":1,"costCents":20000}}`
	st, out = call("POST", "/demo/group/compare", cmp, "reviewer", "")
	if st != 200 {
		t.Fatal(st, out)
	}
	data := out["data"].(map[string]any)
	old, newer := data["before"].(map[string]any), data["after"].(map[string]any)
	if old["estimatedPaymentCents"] != float64(100000) || newer["estimatedPaymentCents"] != float64(200000) || data["paymentDeltaCents"] != float64(100000) || data["changedCode"] != false {
		t.Fatal(data)
	}
	if len(old["path"].([]any)) == 0 || len(newer["path"].([]any)) == 0 {
		t.Fatal(data)
	}
	st, out = call("GET", "/demo/group/versions", "", "reviewer", "")
	if st != 200 || out["data"].(map[string]any)["active"] != "demo-hierarchy-v1" || out["data"].(map[string]any)["generation"] != float64(3) {
		t.Fatal(st, out)
	}
	st, out = call("POST", "/demo/group/version-calc", `{"case":{"mode":"DRG","primaryDiagnosis":"DEMO-DX","age":17,"stayDays":1,"costCents":20000}}`, "reviewer", "")
	if st != 200 || out["data"].(map[string]any)["estimatedPaymentCents"] != float64(100000) {
		t.Fatal(st, out)
	}
	view, err := http.NewRequest("GET", srv.URL+"/demo/group/compare-view?fromVersion=demo-hierarchy-v1&toVersion=demo-hierarchy-v2", nil)
	if err != nil {
		t.Fatal(err)
	}
	view.Header.Set("X-Test-Actor", "reviewer")
	response, err := srv.Client().Do(view)
	if err != nil {
		t.Fatal(err)
	}
	html, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil || response.StatusCode != 200 || !strings.Contains(string(html), "100000") || !strings.Contains(string(html), "200000") || !strings.Contains(string(html), "DEMO-Y") {
		t.Fatal(response.StatusCode, string(html), err)
	}
	if path := os.Getenv("MEDAI_COMPARE_HTML"); path != "" {
		if err = os.WriteFile(path, html, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err = db.QueryRow("SELECT count(*) FROM c_hierarchy_activation").Scan(&count); err != nil || count != 3 {
		t.Fatal(count, err)
	}
	t.Logf("version compare: before=%v after=%v delta=%v active=v1 generation=3 audit=%d", old["estimatedPaymentCents"], newer["estimatedPaymentCents"], data["paymentDeltaCents"], count)
}
