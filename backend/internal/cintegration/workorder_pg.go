package cintegration

import (
	"errors"
	"medai/internal/d2audit"
	"net/http"
	"strings"
	"time"
)

type AuditActorResolver func(*http.Request) (d2audit.Actor, bool)

func WorkorderHTTP(engine *d2audit.Engine, repo *d2audit.PGWorkRepository, resolve AuditActorResolver) http.Handler {
	m := http.NewServeMux()
	service := d2audit.WorkService{Repo: repo}
	actor := func(w http.ResponseWriter, r *http.Request, start time.Time) (d2audit.Actor, bool) {
		if engine == nil || repo == nil || resolve == nil {
			respond(w, r, start, 503, 90001, "workorder service unavailable", nil)
			return d2audit.Actor{}, false
		}
		a, ok := resolve(r)
		if !ok || a.ID == "" || a.Scope == "" {
			respond(w, r, start, 401, 20001, "authentication required", nil)
			return d2audit.Actor{}, false
		}
		return a, true
	}
	fail := func(w http.ResponseWriter, r *http.Request, start time.Time, err error) {
		switch {
		case errors.Is(err, d2audit.ErrInvalid):
			respond(w, r, start, 400, 10002, "invalid request", nil)
		case errors.Is(err, d2audit.ErrScope):
			respond(w, r, start, 403, 20003, "scope denied", nil)
		case errors.Is(err, d2audit.ErrConflict):
			respond(w, r, start, 409, 30002, "workorder conflict", nil)
		case errors.Is(err, d2audit.ErrNotFound):
			respond(w, r, start, 404, 30001, "not found", nil)
		default:
			respond(w, r, start, 503, 90001, "database or service unavailable", nil)
		}
	}
	m.HandleFunc("POST /demo/audit/batch", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		a, ok := actor(w, r, start)
		if !ok {
			return
		}
		var req struct {
			Version string `json:"version"`
			Workers int    `json:"workers"`
			Items   []struct {
				CaseRef  string       `json:"caseRef"`
				Revision string       `json:"revision"`
				Case     d2audit.Case `json:"case"`
			} `json:"items"`
		}
		if decode(w, r, &req) != nil {
			fail(w, r, start, d2audit.ErrInvalid)
			return
		}
		items := []d2audit.BatchItem{}
		for _, i := range req.Items {
			if !strings.HasPrefix(i.Case.Current.PatientRef, "synthetic-") {
				fail(w, r, start, d2audit.ErrScope)
				return
			}
			if i.Case.Scope != "" && i.Case.Scope != a.Scope {
				fail(w, r, start, d2audit.ErrScope)
				return
			}
			i.Case.Scope = a.Scope
			items = append(items, d2audit.BatchItem{Scope: a.Scope, CaseRef: i.CaseRef, Revision: i.Revision, Case: i.Case})
		}
		batch, err := engine.Batch(r.Context(), a, req.Version, items, req.Workers)
		if err != nil {
			fail(w, r, start, err)
			return
		}
		snapshots := []d2audit.BatchItem{}
		for i, o := range batch.Outcomes {
			if o.Status == "SUCCEEDED" {
				snapshots = append(snapshots, items[i])
			}
		}
		if err = repo.SaveSnapshots(r.Context(), a, snapshots); err != nil {
			fail(w, r, start, err)
			return
		}
		ids := []string{}
		for i, o := range batch.Outcomes {
			if o.Status != "SUCCEEDED" {
				continue
			}
			for _, hit := range o.Result.Hits {
				order, err := service.CreateForDepartment(r.Context(), a, o.CaseRef, o.Revision, items[i].Case.Current.DeptID, o.Result, hit)
				if err != nil {
					fail(w, r, start, err)
					return
				}
				ids = append(ids, order.ID)
			}
		}
		respond(w, r, start, 200, 0, "ok", map[string]any{"state": batch.State, "succeeded": batch.Succeeded, "failed": batch.Failed, "skipped": batch.Skipped, "workOrderIds": ids})
	})
	m.HandleFunc("GET /demo/audit/workorders", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		a, ok := actor(w, r, start)
		if !ok {
			return
		}
		rows, err := repo.List(r.Context(), a, r.URL.Query().Get("deptId"))
		if err != nil {
			fail(w, r, start, err)
			return
		}
		respond(w, r, start, 200, 0, "ok", rows)
	})
	m.HandleFunc("GET /demo/audit/workorders/{id}/history", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		a, ok := actor(w, r, start)
		if !ok {
			return
		}
		rows, err := repo.History(r.Context(), a, r.PathValue("id"))
		if err != nil {
			fail(w, r, start, err)
			return
		}
		respond(w, r, start, 200, 0, "ok", rows)
	})
	m.HandleFunc("POST /demo/audit/workorders/{id}", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		a, ok := actor(w, r, start)
		if !ok {
			return
		}
		var req struct {
			RequestID        string            `json:"requestId"`
			ExpectedRevision uint64            `json:"expectedRevision"`
			Target           d2audit.WorkState `json:"target"`
			Reason           string            `json:"reason"`
		}
		if decode(w, r, &req) != nil {
			fail(w, r, start, d2audit.ErrInvalid)
			return
		}
		traceID := r.Header.Get("X-Trace-Id")
		if traceID == "" {
			traceID = req.RequestID
		}
		row, err := service.Review(r.Context(), a, d2audit.Review{ID: r.PathValue("id"), RequestID: req.RequestID, TraceID: traceID, Reason: req.Reason, ExpectedRevision: req.ExpectedRevision, Target: req.Target})
		if err != nil {
			fail(w, r, start, err)
			return
		}
		respond(w, r, start, 200, 0, "ok", row)
	})
	return m
}
