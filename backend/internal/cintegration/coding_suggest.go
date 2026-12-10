package cintegration

import (
	"errors"
	"medai/internal/d4coding"
	"net/http"
	"strings"
	"time"
)

func (s Server) suggestCoding(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	if s.CodingSuggest == nil || s.Coding == nil {
		respond(w, r, start, 503, 50001, "model integration unavailable", nil)
		return
	}
	if s.CodingPrincipal == nil {
		respond(w, r, start, 503, 90001, "trusted identity integration unavailable", nil)
		return
	}
	p, ok := s.CodingPrincipal(r)
	if !ok || p.Actor == "" || p.Tenant == "" {
		respond(w, r, start, 401, 20001, "authentication required", nil)
		return
	}
	var req d4coding.SuggestionRequest
	if decode(w, r, &req) != nil {
		respond(w, r, start, 400, 10002, "invalid request", nil)
		return
	}
	if strings.TrimSpace(req.RequestID) == "" || strings.TrimSpace(req.PatientRef) == "" {
		respond(w, r, start, 400, 10001, "request and patient references required", nil)
		return
	}
	suggest, err := s.CodingSuggest(r.Context(), p, req)
	if errors.Is(err, d4coding.ErrSuggestionDenied) {
		respond(w, r, start, 403, 20004, "scope denied", nil)
		return
	}
	if err != nil {
		respond(w, r, start, 503, 50001, "suggestion unavailable", nil)
		return
	}
	if suggest.ID != req.RequestID || suggest.PatientRef != req.PatientRef ||
		strings.TrimSpace(suggest.Code) == "" || strings.TrimSpace(suggest.EvidenceRef) == "" ||
		strings.TrimSpace(suggest.ModelVersion) == "" || strings.TrimSpace(suggest.PromptVersion) == "" {
		respond(w, r, start, 502, 50003, "invalid model response", nil)
		return
	}
	if err = s.Coding.Register(p, suggest); err != nil {
		respond(w, r, start, 409, 30002, "suggestion conflict", nil)
		return
	}
	respond(w, r, start, 200, 0, "ok", suggest)
}
