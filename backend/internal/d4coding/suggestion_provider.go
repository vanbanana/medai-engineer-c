package d4coding

import (
	"context"
	"errors"
	"strings"
)

type SuggestionRequest struct {
	RequestID  string `json:"requestId"`
	PatientRef string `json:"patientRef"`
}

// SuggestionProvider is the B/D adapter boundary. It must authorize the patient
// reference before loading any record and return only validated evidence.
type SuggestionProvider func(context.Context, Principal, SuggestionRequest) (Suggestion, error)

var ErrSuggestionDenied = errors.New("suggestion scope denied")

// SyntheticSuggestion is an explicitly labeled classroom mock; it does not
// inspect or generate clinical codes. No actual patient record is accepted.
func SyntheticSuggestion(_ context.Context, p Principal, req SuggestionRequest) (Suggestion, error) {
	if p.Tenant != "demo" || !strings.HasPrefix(req.PatientRef, "synthetic-") {
		return Suggestion{}, ErrSuggestionDenied
	}
	return Suggestion{ID: req.RequestID, PatientRef: req.PatientRef, ModelVersion: "synthetic-mock-v1", PromptVersion: "fixture-v1", Code: "DEMO-NOT-A-CLINICAL-CODE", EvidenceRef: "synthetic-fixture"}, nil
}
