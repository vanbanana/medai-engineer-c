package cintegration

import (
	"database/sql"
	"errors"
	"github.com/lib/pq"
	"medai/internal/d4coding"
	"net/http"
	"time"
)

// PrincipalResolver is injected by the host; the demo never trusts identity in JSON.
type PrincipalResolver func(*http.Request) (d4coding.Principal, bool)

// RemediationHTTP is a local reference endpoint, not the production B auth adapter.
func RemediationHTTP(db *sql.DB, resolve PrincipalResolver) http.Handler {
	m := http.NewServeMux()
	handler := func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		if resolve == nil || db == nil {
			respond(w, r, start, 503, 90001, "service unavailable", nil)
			return
		}
		p, ok := resolve(r)
		if !ok || p.Tenant == "" || p.Actor == "" {
			respond(w, r, start, 401, 20001, "authentication required", nil)
			return
		}
		id := r.PathValue("id")
		if r.Method == "GET" {
			var state string
			var revision int64
			err := db.QueryRowContext(r.Context(), "SELECT state,revision FROM c_remediation WHERE tenant=$1 AND id=$2", p.Tenant, id).Scan(&state, &revision)
			if errors.Is(err, sql.ErrNoRows) {
				respond(w, r, start, 404, 30001, "not found", nil)
				return
			}
			if err != nil {
				respond(w, r, start, 503, 90001, "database unavailable", nil)
				return
			}
			respond(w, r, start, 200, 0, "ok", map[string]any{"id": id, "state": state, "revision": revision})
			return
		}
		var v struct {
			ExpectedRevision int64  `json:"expectedRevision"`
			Next             string `json:"next"`
			Reason           string `json:"reason"`
			Evidence         string `json:"evidence"`
			RequestID        string `json:"requestId"`
		}
		if decode(w, r, &v) != nil || v.ExpectedRevision < 1 || v.Next == "" || v.Reason == "" || v.Evidence == "" || v.RequestID == "" {
			respond(w, r, start, 400, 10002, "invalid request", nil)
			return
		}
		var revision int64
		err := db.QueryRowContext(r.Context(), "SELECT c_move_remediation($1,$2,$3,$4,$5,$6,$7,$8)", p.Tenant, id, v.ExpectedRevision, v.Next, p.Actor, v.Reason, v.Evidence, v.RequestID).Scan(&revision)
		if err != nil {
			var e *pq.Error
			if errors.As(err, &e) && (e.Code == "23514" || e.Code == "23505") {
				respond(w, r, start, 409, 30002, "transition rejected", nil)
				return
			}
			respond(w, r, start, 503, 90001, "database unavailable", nil)
			return
		}
		respond(w, r, start, 200, 0, "ok", map[string]any{"id": id, "revision": revision})
	}
	m.HandleFunc("GET /demo/remediation/{id}", handler)
	m.HandleFunc("POST /demo/remediation/{id}", handler)
	return m
}
