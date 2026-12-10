package cintegration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"medai/internal/d4coding"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestPGHTTPRemediation(t *testing.T) {
	dsn := os.Getenv("MEDAI_PG_TEST_DSN")
	if dsn == "" {
		t.Skip("isolated PG16 only; run sql/verify-pg-http.sh")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = db.Ping(); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(RemediationHTTP(db, func(r *http.Request) (d4coding.Principal, bool) {
		// Test-only authenticator with two predetermined synthetic credentials.
		switch r.Header.Get("Authorization") {
		case "demo-A":
			return d4coding.Principal{Tenant: "A", Actor: "submitter"}, true
		case "demo-B":
			return d4coding.Principal{Tenant: "B", Actor: "other"}, true
		case "demo-review":
			return d4coding.Principal{Tenant: "A", Actor: "reviewer"}, true
		}
		return d4coding.Principal{}, false
	}))
	defer server.Close()
	call := func(token, method, body string, want int) map[string]any {
		t.Helper()
		req, _ := http.NewRequest(method, server.URL+"/demo/remediation/same", bytes.NewBufferString(body))
		req.Header.Set("Authorization", token)
		resp, e := server.Client().Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != want {
			t.Fatalf("status %d want %d: %s", resp.StatusCode, want, raw)
		}
		var v map[string]any
		if e = json.Unmarshal(raw, &v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	body := `{"expectedRevision":1,"next":"IN_REVIEW","reason":"submitted","evidence":"ev1","requestId":"req1"}`
	call("", "POST", body, 401)
	call("demo-A", "POST", `{"tenant":"B","expectedRevision":1,"next":"IN_REVIEW","reason":"submitted","evidence":"ev1","requestId":"req1"}`, 400)
	call("demo-A", "POST", body, 200)
	call("demo-A", "POST", body, 200)
	if got := call("demo-B", "GET", "", 200)["data"].(map[string]any)["revision"]; got != float64(1) {
		t.Fatal(got)
	}
	closing := `{"expectedRevision":2,"next":"RESOLVED","reason":"verified","evidence":"ev1","requestId":"req2"}`
	call("demo-A", "POST", closing, 409)
	call("demo-review", "POST", closing, 200)
	if got := call("demo-A", "GET", "", 200)["data"].(map[string]any)["revision"]; got != float64(3) {
		t.Fatal(got)
	}
	var count int
	if err = db.QueryRow("SELECT count(*) FROM c_remediation_audit").Scan(&count); err != nil || count != 2 {
		t.Fatal(count, err)
	}
}
