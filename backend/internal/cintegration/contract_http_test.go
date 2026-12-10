package cintegration

import (
	"bytes"
	"encoding/json"
	"medai/internal/d2audit"
	"medai/internal/d3group"
	"medai/internal/d4coding"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestContractRoutes(t *testing.T) {
	facts := &d3group.Facts{}
	for _, f := range []d3group.Fact{
		{ID: "a", Dept: "X", Group: "A", Region: "demo", Version: "v1", WeightMilli: 1200, Days: 4, Cost: 1000, BaseDays: 4, BaseCost: 1000},
		{ID: "b", Dept: "Y", Group: "A", Region: "demo", Version: "v1", WeightMilli: 1200, Days: 6, Cost: 2000, BaseDays: 4, BaseCost: 1000},
		{ID: "c", Dept: "X", Group: "B", Region: "demo", Version: "v1", WeightMilli: 2400, Days: 10, Cost: 10000, BaseDays: 20, BaseCost: 20000},
	} {
		if err := facts.Add(f); err != nil {
			t.Fatal(err)
		}
	}
	proxy := d4coding.NewCodingProxy(nil)
	principal := d4coding.Principal{Tenant: "demo", Actor: "reviewer"}
	if err := proxy.Register(principal, d4coding.Suggestion{ID: "s1", PatientRef: "synthetic", ModelVersion: "mock-v1", PromptVersion: "mock-v1", Code: "DEMO", EvidenceRef: "fixture"}); err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer((Server{Audit: &d2audit.Engine{}, Group: &d3group.Engine{}, Facts: facts, Coding: proxy, CodingPrincipal: func(r *http.Request) (d4coding.Principal, bool) {
		return principal, r.Header.Get("X-Test-Auth") == "yes"
	}}).Handler())
	defer s.Close()
	call := func(method, path, body, confirm, auth string) (int, map[string]any) {
		t.Helper()
		req, err := http.NewRequest(method, s.URL+path, bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Ai-Confirm", confirm)
		req.Header.Set("X-Test-Auth", auth)
		res, err := s.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		if err = json.NewDecoder(res.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		for _, field := range []string{"code", "message", "data", "traceId", "costMs"} {
			if _, ok := out[field]; !ok {
				t.Fatal(field)
			}
		}
		return res.StatusCode, out
	}
	st, out := call("GET", "/api/v1/group/analysis?region=demo&version=v1", "", "", "")
	if st != 200 {
		t.Fatal(st, out)
	}
	data := out["data"].(map[string]any)
	if data["count"] != float64(3) || data["costCents"] != float64(13000) || data["cmi"] != "8/5" || data["timeIndex"] != "1" || data["costIndex"] != "7/6" {
		t.Fatal(data)
	}
	for _, c := range []struct {
		method, path, body, confirm, auth string
		status                            int
		code                              float64
	}{
		{"GET", "/api/v1/group/analysis", "", "", "", 400, 10001},
		{"PUT", "/api/v1/audit/rules/r1", "{}", "", "", 503, 90001},
		{"POST", "/api/v1/audit/appeals", "{}", "", "", 503, 90001},
		{"POST", "/api/v1/coding/suggest", "{}", "", "", 503, 50001},
		{"POST", "/api/v1/coding/adopt", `{"suggestionId":"s1","choice":"ADOPT","reason":"demo"}`, "1", "", 401, 20001},
		{"POST", "/api/v1/coding/adopt", `{"suggestionId":"s1","choice":"ADOPT","reason":"demo"}`, "", "yes", 400, 10001},
		{"POST", "/api/v1/coding/adopt", `{"suggestionId":"s1","choice":"ADOPT","reason":"demo","actor":"fake"}`, "1", "yes", 400, 10002},
		{"POST", "/api/v1/coding/adopt", `{"suggestionId":"s1","choice":"ADOPT","reason":"demo"}`, "1", "yes", 200, 0},
		{"POST", "/api/v1/coding/adopt", `{"suggestionId":"s1","choice":"ADOPT","reason":"demo"}`, "1", "yes", 200, 0},
		{"POST", "/api/v1/coding/adopt", `{"suggestionId":"s1","choice":"REJECT","reason":"demo"}`, "1", "yes", 409, 30002},
	} {
		st, out = call(c.method, c.path, c.body, c.confirm, c.auth)
		if st != c.status || out["code"] != c.code {
			t.Fatalf("%s got %d %+v", c.path, st, out)
		}
	}
}
