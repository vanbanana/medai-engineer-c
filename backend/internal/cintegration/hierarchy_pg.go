package cintegration

import (
	"errors"
	"io"
	"medai/internal/d3group"
	"net/http"
	"time"
)

func HierarchyGovernanceHTTP(repo *d3group.PGHierarchyRegistry, resolve AuditActorResolver) http.Handler {
	m := http.NewServeMux()
	principal := func(w http.ResponseWriter, r *http.Request, t time.Time) (d3group.VersionActor, bool) {
		if repo == nil || resolve == nil {
			respond(w, r, t, 503, 90001, "version service unavailable", nil)
			return d3group.VersionActor{}, false
		}
		a, ok := resolve(r)
		if !ok || a.ID == "" || a.Scope != "demo" {
			respond(w, r, t, 401, 20001, "demo identity required", nil)
			return d3group.VersionActor{}, false
		}
		return d3group.VersionActor{ID: a.ID, CanApprove: a.Supervisor}, true
	}
	fail := func(w http.ResponseWriter, r *http.Request, t time.Time, err error) {
		switch {
		case errors.Is(err, d3group.ErrVersionInvalid):
			respond(w, r, t, 400, 10002, "invalid request", nil)
		case errors.Is(err, d3group.ErrVersionConflict):
			respond(w, r, t, 409, 30002, "version conflict", nil)
		case errors.Is(err, d3group.ErrVersionDenied):
			respond(w, r, t, 403, 20003, "independent approval required", nil)
		case errors.Is(err, d3group.ErrVersionMissing):
			respond(w, r, t, 404, 30001, "version not found", nil)
		default:
			respond(w, r, t, 503, 90001, "version service unavailable", nil)
		}
	}
	m.HandleFunc("POST /demo/group/versions", func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		a, ok := principal(w, r, t)
		if !ok {
			return
		}
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			fail(w, r, t, d3group.ErrVersionInvalid)
			return
		}
		info, err := repo.Stage(r.Context(), a, raw)
		if err != nil {
			fail(w, r, t, err)
			return
		}
		respond(w, r, t, 200, 0, "ok", info)
	})
	m.HandleFunc("GET /demo/group/versions", func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		if _, ok := principal(w, r, t); !ok {
			return
		}
		state, err := repo.State(r.Context())
		if err != nil {
			fail(w, r, t, err)
			return
		}
		respond(w, r, t, 200, 0, "ok", state)
	})
	m.HandleFunc("POST /demo/group/versions/activate", func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		a, ok := principal(w, r, t)
		if !ok {
			return
		}
		if r.Header.Get("X-Confirm") != "1" {
			respond(w, r, t, 400, 10001, "confirmation required", nil)
			return
		}
		var req d3group.ActivationRequest
		if decode(w, r, &req) != nil {
			fail(w, r, t, d3group.ErrVersionInvalid)
			return
		}
		result, err := repo.Activate(r.Context(), a, req)
		if err != nil {
			fail(w, r, t, err)
			return
		}
		respond(w, r, t, 200, 0, "ok", result)
	})
	m.HandleFunc("POST /demo/group/compare", func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		if _, ok := principal(w, r, t); !ok {
			return
		}
		var req struct {
			From string       `json:"fromVersion"`
			To   string       `json:"toVersion"`
			Case d3group.Case `json:"case"`
		}
		if decode(w, r, &req) != nil {
			fail(w, r, t, d3group.ErrVersionInvalid)
			return
		}
		result, err := repo.Compare(r.Context(), req.From, req.To, req.Case)
		if err != nil {
			fail(w, r, t, err)
			return
		}
		respond(w, r, t, 200, 0, "ok", result)
	})
	m.HandleFunc("POST /demo/group/version-calc", func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		if _, ok := principal(w, r, t); !ok {
			return
		}
		var req struct {
			Version string       `json:"version"`
			Case    d3group.Case `json:"case"`
		}
		if decode(w, r, &req) != nil {
			fail(w, r, t, d3group.ErrVersionInvalid)
			return
		}
		result, err := repo.Calculate(r.Context(), req.Version, req.Case)
		if err != nil {
			fail(w, r, t, err)
			return
		}
		respond(w, r, t, 200, 0, "ok", result)
	})
	m.HandleFunc("GET /demo/group/compare-view", func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		if _, ok := principal(w, r, t); !ok {
			return
		}
		result, err := repo.Compare(r.Context(), r.URL.Query().Get("fromVersion"), r.URL.Query().Get("toVersion"), d3group.Case{Mode: "DRG", PrimaryDiagnosis: "DEMO-DX", Age: 17, StayDays: 1, CostCents: 20000})
		if err != nil {
			fail(w, r, t, err)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = hierarchyCompareView.Execute(w, result)
	})
	return m
}
