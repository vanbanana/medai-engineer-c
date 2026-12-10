package cintegration

import (
	"medai/internal/d4coding"
	"net/http"
	"strings"
	"time"
)

func (s Server) registerContractRoutes(m *http.ServeMux) {
	// Do not simulate a successful write when approval or shared services
	// are absent. B and D own the missing trusted integration.
	m.HandleFunc("PUT /api/v1/audit/rules/{id}", func(w http.ResponseWriter, r *http.Request) {
		respond(w, r, time.Now(), 503, 90001, "rule approval integration unavailable", nil)
	})
	m.HandleFunc("POST /api/v1/audit/appeals", func(w http.ResponseWriter, r *http.Request) {
		if s.Appeal != nil {
			s.Appeal.ServeHTTP(w, r)
			return
		}
		respond(w, r, time.Now(), 503, 90001, "trusted appeal orchestration unavailable", nil)
	})
	m.HandleFunc("POST /api/v1/coding/suggest", s.suggestCoding)
	m.HandleFunc("GET /api/v1/group/analysis", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		q := r.URL.Query()
		region, version := q.Get("region"), q.Get("version")
		if region == "" || version == "" {
			respond(w, r, start, 400, 10001, "region and version required", nil)
			return
		}
		if s.ClickHouse != nil {
			a, err := s.ClickHouse.Aggregate(r.Context(), region, version, q.Get("deptId"))
			if err != nil {
				respond(w, r, start, 503, 90001, "analytic source unavailable", nil)
				return
			}
			respond(w, r, start, 200, 0, "ok", a)
			return
		}
		if s.Facts == nil {
			respond(w, r, start, 503, 90001, "analytic source unavailable", nil)
			return
		}
		a, err := s.Facts.Aggregate(region, version, q.Get("deptId"))
		if err != nil {
			respond(w, r, start, 500, 90001, "analytic data unavailable", nil)
			return
		}
		respond(w, r, start, 200, 0, "ok", map[string]any{
			"synthetic": true, "source": "memory-demo", "region": region, "version": version,
			"count": a.Count, "groups": a.Groups, "costCents": a.Cost,
			"cmi": a.CMI, "timeIndex": a.TimeIndex, "costIndex": a.CostIndex,
			"timeCovered": a.TimeCovered, "costCovered": a.CostCovered,
		})
	})
	m.HandleFunc("GET /demo/group/detail", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		q := r.URL.Query()
		region, version := q.Get("region"), q.Get("version")
		if region == "" || version == "" {
			respond(w, r, start, 400, 10001, "region and version required", nil)
			return
		}
		if s.ClickHouse == nil {
			respond(w, r, start, 503, 90001, "analytic source unavailable", nil)
			return
		}
		rows, err := s.ClickHouse.read(r.Context(), "detail.sql", region, version, q.Get("deptId"))
		if err != nil {
			respond(w, r, start, 503, 90001, "analytic source unavailable", nil)
			return
		}
		respond(w, r, start, 200, 0, "ok", rows)
	})
	m.HandleFunc("POST /api/v1/coding/adopt", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		if s.CodingPrincipal == nil {
			respond(w, r, start, 503, 90001, "trusted identity integration unavailable", nil)
			return
		}
		p, ok := s.CodingPrincipal(r)
		if !ok || p.Actor == "" || p.Tenant == "" {
			respond(w, r, start, 401, 20001, "authentication required", nil)
			return
		}
		if r.Header.Get("X-Ai-Confirm") != "1" {
			respond(w, r, start, 400, 10001, "human confirmation required", nil)
			return
		}
		var req struct {
			SuggestionID string `json:"suggestionId"`
			Choice       string `json:"choice"`
			Reason       string `json:"reason"`
		}
		if decode(w, r, &req) != nil {
			respond(w, r, start, 400, 10002, "invalid request", nil)
			return
		}
		if strings.TrimSpace(req.SuggestionID) == "" || strings.TrimSpace(req.Reason) == "" {
			respond(w, r, start, 400, 10001, "suggestion and reason required", nil)
			return
		}
		if req.Choice != "ADOPT" && req.Choice != "REJECT" {
			respond(w, r, start, 400, 10003, "invalid choice", nil)
			return
		}
		if s.Coding == nil {
			respond(w, r, start, 503, 90001, "coding repository unavailable", nil)
			return
		}
		out, err := s.Coding.Decide(p, req.SuggestionID, req.Choice, req.Reason, true)
		if err != nil {
			if err == d4coding.ErrSuggestionNotFound {
				respond(w, r, start, 404, 30001, "suggestion not found", nil)
				return
			}
			respond(w, r, start, 409, 30002, "decision conflict", nil)
			return
		}
		respond(w, r, start, 200, 0, "ok", out)
	})
}
