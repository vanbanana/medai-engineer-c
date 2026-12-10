package cintegration

import (
	"encoding/json"
	"medai/internal/d2audit"
	"medai/internal/d3group"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHTTP(t *testing.T) {
	a := &d2audit.Engine{}
	g := &d3group.Engine{}
	r, e := os.ReadFile("../../config/rules.yaml")
	if e != nil {
		t.Fatal(e)
	}
	if e = a.Load(r); e != nil {
		t.Fatal(e)
	}
	r, e = os.ReadFile("../../config/groups.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = g.Load(r); e != nil {
		t.Fatal(e)
	}
	h := (Server{Audit: a, Group: g}).Handler()
	for _, c := range []struct {
		method, path, body string
		status, code       int
	}{{"GET", "/healthz", "", 200, 0}, {"GET", "/api/v1/audit/rules", "", 200, 0}, {"POST", "/api/v1/audit/check", `{"current":{"patientRef":"demo","deptId":"demo"},"details":[]}`, 200, 0}, {"POST", "/api/v1/group/calc", `{"mode":"DRG","primaryDiagnosis":"DEMO-DX","stayDays":2,"age":50,"costCents":100}`, 200, 0}, {"POST", "/api/v1/group/calc", `{"unexpected":true}`, 400, 10002}, {"POST", "/api/v1/audit/check", `{}`, 400, 10002}} {
		req := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
		req.Header.Set("X-Trace-Id", "test-trace")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		var out envelope
		if e = json.Unmarshal(w.Body.Bytes(), &out); e != nil {
			t.Fatal(e)
		}
		if w.Code != c.status || out.Code != c.code || out.TraceID != "test-trace" {
			t.Fatalf("%s %d %+v", c.path, w.Code, out)
		}
	}
}
