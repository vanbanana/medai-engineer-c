package cintegration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"medai/internal/d4coding"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestCodingSuggestVertical(t *testing.T) {
	p := d4coding.Principal{Tenant: "demo", Actor: "reviewer"}
	proxy := d4coding.NewCodingProxy(nil)
	var calls atomic.Int32
	provider := func(_ context.Context, principal d4coding.Principal, request d4coding.SuggestionRequest) (d4coding.Suggestion, error) {
		calls.Add(1)
		if principal != p {
			t.Fatalf("identity not trusted: %+v", principal)
		}
		if request.RequestID == "bad" {
			return d4coding.Suggestion{ID: "different", PatientRef: request.PatientRef, ModelVersion: "mock-v1", PromptVersion: "p1", Code: "DEMO-CODE", EvidenceRef: "fixture"}, nil
		}
		if request.RequestID == "down" {
			return d4coding.Suggestion{}, errors.New("private detail")
		}
		return d4coding.Suggestion{ID: request.RequestID, PatientRef: request.PatientRef, ModelVersion: "mock-v1", PromptVersion: "p1", Code: "DEMO-CODE", EvidenceRef: "fixture"}, nil
	}
	srv := httptest.NewServer((Server{Coding: proxy, CodingSuggest: provider, CodingPrincipal: func(r *http.Request) (d4coding.Principal, bool) { return p, r.Header.Get("X-Test-Auth") == "yes" }}).Handler())
	defer srv.Close()
	call := func(route, body, auth, confirm string) (int, map[string]any) {
		t.Helper()
		r, err := http.NewRequest("POST", srv.URL+route, bytes.NewBufferString(body))
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("X-Test-Auth", auth)
		r.Header.Set("X-Ai-Confirm", confirm)
		resp, err := srv.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out map[string]any
		if err = json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode, out
	}
	req := `{"requestId":"x1","patientRef":"synthetic-1"}`
	if st, _ := call("/api/v1/coding/suggest", req, "", ""); st != 401 || calls.Load() != 0 {
		t.Fatal(st, calls.Load())
	}
	st, out := call("/api/v1/coding/suggest", req, "yes", "")
	if st != 200 || calls.Load() != 1 {
		t.Fatal(st, out, calls.Load())
	}
	data := out["data"].(map[string]any)
	if data["suggestionId"] != "x1" || data["modelVersion"] != "mock-v1" || data["evidenceRef"] != "fixture" {
		t.Fatal(data)
	}
	if st, _ = call("/api/v1/coding/suggest", `{"requestId":"bad","patientRef":"synthetic-1"}`, "yes", ""); st != 502 {
		t.Fatal(st)
	}
	if st, out = call("/api/v1/coding/suggest", `{"requestId":"down","patientRef":"synthetic-1"}`, "yes", ""); st != 503 || out["message"] == "private detail" {
		t.Fatal(st, out)
	}
	if st, _ = call("/api/v1/coding/adopt", `{"suggestionId":"different","choice":"ADOPT","reason":"demo"}`, "yes", "1"); st != 404 {
		t.Fatal(st)
	}
	decision := `{"suggestionId":"x1","choice":"ADOPT","reason":"demo"}`
	if st, _ = call("/api/v1/coding/adopt", decision, "yes", ""); st != 400 {
		t.Fatal(st)
	}
	st, out = call("/api/v1/coding/adopt", decision, "yes", "1")
	if st != 200 || out["data"].(map[string]any)["actor"] != "reviewer" {
		t.Fatal(st, out)
	}
	st, replay := call("/api/v1/coding/adopt", decision, "yes", "1")
	if st != 200 || replay["data"].(map[string]any)["timestamp"] != out["data"].(map[string]any)["timestamp"] {
		t.Fatal(st, replay)
	}
}
