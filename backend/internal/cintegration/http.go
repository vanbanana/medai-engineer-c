package cintegration

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"medai/internal/d2audit"
	"medai/internal/d3group"
	"medai/internal/d4coding"
	"net/http"
	"time"
)

type Server struct {
	HierarchyGovernance http.Handler
	Appeal              http.Handler
	Workorders          http.Handler
	Audit               *d2audit.Engine
	Group               *d3group.Engine
	Hierarchy           *d3group.HierarchyRegistry
	Facts               *d3group.Facts
	ClickHouse          *ClickHouseReader
	Coding              *d4coding.CodingProxy
	CodingPrincipal     func(*http.Request) (d4coding.Principal, bool)
	CodingSuggest       d4coding.SuggestionProvider
}
type envelope struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
	TraceID string `json:"traceId"`
	CostMs  int64  `json:"costMs"`
}

func trace(r *http.Request) string {
	x := r.Header.Get("X-Trace-Id")
	if len(x) > 0 && len(x) <= 64 {
		return x
	}
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
func respond(w http.ResponseWriter, r *http.Request, start time.Time, status, code int, msg string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{code, msg, data, trace(r), time.Since(start).Milliseconds()})
}
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return e
	}
	var tail any
	if e := d.Decode(&tail); !errors.Is(e, io.EOF) {
		return errors.New("extra json")
	}
	return nil
}
func (s Server) Handler() http.Handler {
	m := http.NewServeMux()
	if s.HierarchyGovernance != nil {
		for _, path := range []string{"/demo/group/versions", "/demo/group/versions/activate", "/demo/group/compare", "/demo/group/version-calc", "/demo/group/compare-view"} {
			m.Handle(path, s.HierarchyGovernance)
		}
	}
	if s.Workorders != nil {
		m.Handle("/demo/audit/", s.Workorders)
	}
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		respond(w, r, time.Now(), 200, 0, "ok", map[string]any{"mode": "synthetic-demo", "notForClinicalUse": true})
	})
	m.HandleFunc("GET /api/v1/audit/rules", func(w http.ResponseWriter, r *http.Request) { respond(w, r, time.Now(), 200, 0, "ok", s.Audit.Rules()) })
	m.HandleFunc("POST /api/v1/audit/check", func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		var c d2audit.Case
		if decode(w, r, &c) != nil {
			respond(w, r, t, 400, 10002, "请求格式错误", nil)
			return
		}
		v, e := s.Audit.Check(c)
		if e != nil {
			respond(w, r, t, 400, 10002, "审核数据无效", nil)
			return
		}
		respond(w, r, t, 200, 0, "ok", v)
	})
	m.HandleFunc("POST /api/v1/group/calc", func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		var c d3group.Case
		if decode(w, r, &c) != nil {
			respond(w, r, t, 400, 10002, "请求格式错误", nil)
			return
		}
		v, e := s.Group.Calc(c)
		if e != nil {
			respond(w, r, t, 500, 90001, "分组服务异常", nil)
			return
		}
		respond(w, r, t, 200, 0, "ok", v)
	})
	m.HandleFunc("POST /demo/group/v2", func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		if s.Hierarchy == nil {
			respond(w, r, t, 503, 90001, "hierarchy unavailable", nil)
			return
		}
		var request struct {
			Version string       `json:"version"`
			Case    d3group.Case `json:"case"`
		}
		if decode(w, r, &request) != nil {
			respond(w, r, t, 400, 10002, "invalid request", nil)
			return
		}
		result, err := s.Hierarchy.Calculate(request.Version, request.Case)
		if err != nil {
			respond(w, r, t, 422, 10002, "hierarchy calculation unavailable", nil)
			return
		}
		respond(w, r, t, 200, 0, "ok", result)
	})
	m.HandleFunc("POST /demo/quality", func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		var c d4coding.Record
		if decode(w, r, &c) != nil {
			respond(w, r, t, 400, 10002, "请求格式错误", nil)
			return
		}
		respond(w, r, t, 200, 0, "ok", d4coding.Quality(c))
	})
	s.registerContractRoutes(m)
	return m
}
