package cintegration

import (
	"context"
	"errors"
	"medai/internal/d2audit"
	"net/http"
	"time"
)

// AppealDraftProvider receives only the verified evidence bundle. Production D
// may implement this interface; the explicit mock never submits an appeal.
type AppealDraftProvider func(context.Context, d2audit.AppealBundle) (string, error)

func SyntheticAppealDraft(_ context.Context, b d2audit.AppealBundle) (string, error) {
	if !b.Synthetic || len(b.Evidence) == 0 {
		return "", d2audit.ErrInvalid
	}
	return "SYNTHETIC DRAFT ONLY: review the attached evidence with an authorized human; do not submit.", nil
}
func AppealHTTP(engine *d2audit.Engine, repo *d2audit.PGWorkRepository, resolve AuditActorResolver, draft AppealDraftProvider) http.Handler {
	s := d2audit.AppealService{Engine: engine, Reader: repo}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		if engine == nil || repo == nil || resolve == nil || draft == nil {
			respond(w, r, start, 503, 90001, "appeal orchestration unavailable", nil)
			return
		}
		a, ok := resolve(r)
		if !ok || a.ID == "" || a.Scope == "" {
			respond(w, r, start, 401, 20001, "authentication required", nil)
			return
		}
		var req struct {
			DeniedItemRef string   `json:"deniedItemRef"`
			WorkOrderIDs  []string `json:"workOrderIds"`
		}
		if decode(w, r, &req) != nil || req.DeniedItemRef == "" || len(req.WorkOrderIDs) == 0 {
			respond(w, r, start, 400, 10002, "invalid request", nil)
			return
		}
		fail := func(err error) {
			switch {
			case errors.Is(err, d2audit.ErrInvalid):
				respond(w, r, start, 400, 10002, "invalid evidence request", nil)
			case errors.Is(err, d2audit.ErrScope):
				respond(w, r, start, 403, 20004, "scope denied", nil)
			case errors.Is(err, d2audit.ErrNotFound):
				respond(w, r, start, 404, 30001, "not found", nil)
			case errors.Is(err, d2audit.ErrConflict):
				respond(w, r, start, 409, 30002, "evidence not confirmed or changed", nil)
			default:
				respond(w, r, start, 503, 90001, "evidence unavailable", nil)
			}
		}
		item, err := repo.ResolveDenied(r.Context(), a, req.DeniedItemRef)
		if err != nil {
			fail(err)
			return
		}
		bundle, err := s.Assemble(r.Context(), a, d2audit.AppealRequest{DeniedItemRef: req.DeniedItemRef, Snapshot: item, WorkOrderIDs: req.WorkOrderIDs})
		if err != nil {
			fail(err)
			return
		}
		text, err := draft(r.Context(), bundle)
		if err != nil || text == "" {
			respond(w, r, start, 503, 50001, "draft generation unavailable", nil)
			return
		}
		respond(w, r, start, 200, 0, "ok", map[string]any{"status": "DRAFT_ONLY", "synthetic": true, "bundle": bundle, "draft": text})
	})
}
